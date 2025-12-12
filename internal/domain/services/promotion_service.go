package services

import (
	"context"
	"fmt"
	"time"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/chainflow/accountmanager/internal/domain/repositories"
	"github.com/google/uuid"
)

// PromotionService handles EVAL→FUNDED promotion workflow
type PromotionService struct {
	promotionRepo repositories.PromotionRepository
	programRepo   repositories.ProgramRepository
	userRepo      repositories.UserRepository
	kycRepo       repositories.KYCRepository
	eventRepo     repositories.EventRepository
}

// NewPromotionService creates a new PromotionService
func NewPromotionService(
	promotionRepo repositories.PromotionRepository,
	programRepo repositories.ProgramRepository,
	userRepo repositories.UserRepository,
	kycRepo repositories.KYCRepository,
	eventRepo repositories.EventRepository,
) *PromotionService {
	return &PromotionService{
		promotionRepo: promotionRepo,
		programRepo:   programRepo,
		userRepo:      userRepo,
		kycRepo:       kycRepo,
		eventRepo:     eventRepo,
	}
}

// RequestPromotion creates a new promotion request from EVAL to FUNDED
func (s *PromotionService) RequestPromotion(ctx context.Context, userID, fromEnrollmentID, toProgramID, actorID uuid.UUID) (*models.PromotionRequest, error) {
	// Verify user exists and is active
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsActive() {
		return nil, fmt.Errorf("user account is not active")
	}

	// Verify enrollment exists and is completed
	enrollment, err := s.programRepo.GetEnrollmentByID(ctx, fromEnrollmentID)
	if err != nil {
		return nil, fmt.Errorf("enrollment not found: %w", err)
	}

	if enrollment.UserID != userID {
		return nil, fmt.Errorf("enrollment does not belong to user")
	}

	if !enrollment.IsCompleted() {
		return nil, fmt.Errorf("enrollment must be completed before promotion")
	}

	// Verify source program is EVAL
	fromProgram, err := s.programRepo.GetProgramByID(ctx, enrollment.PropProgramID)
	if err != nil {
		return nil, fmt.Errorf("source program not found: %w", err)
	}

	if !fromProgram.IsEVAL() {
		return nil, fmt.Errorf("can only promote from EVAL programs")
	}

	// Verify target program is FUNDED
	toProgram, err := s.programRepo.GetProgramByID(ctx, toProgramID)
	if err != nil {
		return nil, fmt.Errorf("target program not found: %w", err)
	}

	if !toProgram.IsFunded() {
		return nil, fmt.Errorf("can only promote to FUNDED programs")
	}

	// Check if user already has a pending promotion
	existingPromotions, _ := s.promotionRepo.GetUserPromotions(ctx, userID)
	for _, promo := range existingPromotions {
		if promo.IsPending() || promo.IsApproved() {
			return nil, fmt.Errorf("user already has a pending or approved promotion")
		}
	}

	// Check KYC status
	kycVerified := false
	kycProfile, err := s.kycRepo.GetProfileByUser(ctx, userID)
	if err == nil && kycProfile.IsApproved() && !kycProfile.IsExpired() {
		kycVerified = true
	}

	// Get or create base risk profile
	riskProfile, err := s.promotionRepo.GetRiskProfile(ctx, userID)
	if err != nil {
		// Create default risk profile
		now := time.Now()
		riskProfile = &models.RiskProfile{
			ID:            uuid.New(),
			UserID:        userID,
			BaseRiskLevel: models.KYCRiskMedium, // Default to medium
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		s.promotionRepo.CreateRiskProfile(ctx, riskProfile)
	}

	// Check risk approval - auto-approve low risk, manual review for medium/high
	riskApproved := riskProfile.BaseRiskLevel == models.KYCRiskLow

	// Create promotion request
	now := time.Now()
	request := &models.PromotionRequest{
		ID:                   uuid.New(),
		UserID:               userID,
		FromEnrollmentID:     fromEnrollmentID,
		FromTraderAccountID:  *enrollment.TraderAccountID,
		ToProgramID:          toProgramID,
		Status:               models.PromotionStatusPending,
		KYCVerified:          kycVerified,
		RiskApproved:         riskApproved,
		CreatedAt:            now,
	}

	if err := s.promotionRepo.CreatePromotionRequest(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to create promotion request: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypePromotionRequested,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "promotion_request",
		AggregateID:   request.ID.String(),
		Payload:       fmt.Sprintf(`{"from_program_id":"%s","to_program_id":"%s","kyc_verified":%t,"risk_approved":%t}`, fromProgram.ID, toProgramID, kycVerified, riskApproved),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	// If both KYC and risk are approved, auto-approve
	if kycVerified && riskApproved {
		s.ApprovePromotion(ctx, request.ID, actorID, "Auto-approved: KYC and risk checks passed")
	}

	return request, nil
}

// ApprovePromotion approves a promotion request (transitions to APPROVED)
func (s *PromotionService) ApprovePromotion(ctx context.Context, promotionID, approvedByUserID uuid.UUID, notes string) error {
	request, err := s.promotionRepo.GetPromotionByID(ctx, promotionID)
	if err != nil {
		return fmt.Errorf("promotion request not found: %w", err)
	}

	if !request.CanApprove() {
		return fmt.Errorf("promotion cannot be approved in current state: %s", request.Status)
	}

	// Verify KYC
	if !request.KYCVerified {
		return fmt.Errorf("KYC verification required before approval")
	}

	// Verify risk approval
	if !request.RiskApproved {
		return fmt.Errorf("risk approval required before approval")
	}

	now := time.Now()
	request.Status = models.PromotionStatusApproved
	request.ApprovedByUserID = &approvedByUserID
	request.ApprovedAt = &now

	if err := s.promotionRepo.UpdatePromotion(ctx, request); err != nil {
		return fmt.Errorf("failed to update promotion: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypePromotionApproved,
		UserID:        &request.UserID,
		ActorUserID:   &approvedByUserID,
		AggregateType: "promotion_request",
		AggregateID:   promotionID.String(),
		Payload:       fmt.Sprintf(`{"notes":"%s"}`, notes),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	// TODO: In production, trigger smart wallet creation workflow
	// This would involve calling the on-chain contract deployment service

	return nil
}

// RejectPromotion rejects a promotion request
func (s *PromotionService) RejectPromotion(ctx context.Context, promotionID, rejectedByUserID uuid.UUID, reason string) error {
	request, err := s.promotionRepo.GetPromotionByID(ctx, promotionID)
	if err != nil {
		return fmt.Errorf("promotion request not found: %w", err)
	}

	if request.IsRejected() || request.IsCompleted() {
		return fmt.Errorf("promotion is already %s", request.Status)
	}

	now := time.Now()
	request.Status = models.PromotionStatusRejected
	request.RejectedReason = &reason
	request.CompletedAt = &now

	if err := s.promotionRepo.UpdatePromotion(ctx, request); err != nil {
		return fmt.Errorf("failed to update promotion: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypePromotionRejected,
		UserID:        &request.UserID,
		ActorUserID:   &rejectedByUserID,
		AggregateType: "promotion_request",
		AggregateID:   promotionID.String(),
		Payload:       fmt.Sprintf(`{"reason":"%s"}`, reason),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// RecordSmartWalletIssued records that a smart wallet was issued (transitions to WALLET_ISSUED)
func (s *PromotionService) RecordSmartWalletIssued(ctx context.Context, promotionID uuid.UUID, walletAddress, txHash string, actorID uuid.UUID) error {
	request, err := s.promotionRepo.GetPromotionByID(ctx, promotionID)
	if err != nil {
		return fmt.Errorf("promotion request not found: %w", err)
	}

	if request.Status != models.PromotionStatusApproved {
		return fmt.Errorf("promotion must be approved before wallet issuance")
	}

	request.Status = models.PromotionStatusWalletIssued
	request.SmartWalletAddress = &walletAddress
	request.SmartWalletTxHash = &txHash

	if err := s.promotionRepo.UpdatePromotion(ctx, request); err != nil {
		return fmt.Errorf("failed to update promotion: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeSmartWalletIssued,
		UserID:        &request.UserID,
		ActorUserID:   &actorID,
		AggregateType: "promotion_request",
		AggregateID:   promotionID.String(),
		Payload:       fmt.Sprintf(`{"wallet_address":"%s","tx_hash":"%s"}`, walletAddress, txHash),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// RecordCapitalAllocated records that capital was allocated (transitions to CAPITAL_ALLOCATED)
func (s *PromotionService) RecordCapitalAllocated(ctx context.Context, promotionID uuid.UUID, amount float64, txHash string, actorID uuid.UUID) error {
	request, err := s.promotionRepo.GetPromotionByID(ctx, promotionID)
	if err != nil {
		return fmt.Errorf("promotion request not found: %w", err)
	}

	if request.Status != models.PromotionStatusWalletIssued {
		return fmt.Errorf("smart wallet must be issued before capital allocation")
	}

	request.Status = models.PromotionStatusCapitalAllocated
	request.CapitalAllocatedAmount = &amount
	request.CapitalAllocatedTxHash = &txHash

	if err := s.promotionRepo.UpdatePromotion(ctx, request); err != nil {
		return fmt.Errorf("failed to update promotion: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeCapitalAllocated,
		UserID:        &request.UserID,
		ActorUserID:   &actorID,
		AggregateType: "promotion_request",
		AggregateID:   promotionID.String(),
		Payload:       fmt.Sprintf(`{"amount":%f,"tx_hash":"%s"}`, amount, txHash),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// CompletePromotion marks a promotion as completed
func (s *PromotionService) CompletePromotion(ctx context.Context, promotionID, actorID uuid.UUID) error {
	request, err := s.promotionRepo.GetPromotionByID(ctx, promotionID)
	if err != nil {
		return fmt.Errorf("promotion request not found: %w", err)
	}

	if request.Status != models.PromotionStatusCapitalAllocated {
		return fmt.Errorf("capital must be allocated before completion")
	}

	now := time.Now()
	request.Status = models.PromotionStatusCompleted
	request.CompletedAt = &now

	if err := s.promotionRepo.UpdatePromotion(ctx, request); err != nil {
		return fmt.Errorf("failed to update promotion: %w", err)
	}

	// Update original enrollment to PROMOTED status
	s.programRepo.UpdateEnrollmentStatus(ctx, request.FromEnrollmentID, models.EnrollmentStatusPromoted)

	// Create new enrollment in FUNDED program
	enrollment := &models.UserProgramEnrollment{
		ID:              uuid.New(),
		UserID:          request.UserID,
		PropProgramID:   request.ToProgramID,
		TraderAccountID: &request.FromTraderAccountID, // Carry over trader account
		Status:          models.EnrollmentStatusActive,
		EnrolledAt:      now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	// Get current version of target program
	version, _ := s.programRepo.GetCurrentVersion(ctx, request.ToProgramID)
	if version != nil {
		enrollment.PropProgramVersionID = version.ID
	}

	s.programRepo.CreateEnrollment(ctx, enrollment)

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypePromotionCompleted,
		UserID:        &request.UserID,
		ActorUserID:   &actorID,
		AggregateType: "promotion_request",
		AggregateID:   promotionID.String(),
		Payload:       `{}`,
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// GetUserPromotions retrieves all promotion requests for a user
func (s *PromotionService) GetUserPromotions(ctx context.Context, userID uuid.UUID) ([]*models.PromotionRequest, error) {
	promotions, err := s.promotionRepo.GetUserPromotions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user promotions: %w", err)
	}
	return promotions, nil
}

// ListPendingPromotions retrieves pending promotion requests (for admin review)
func (s *PromotionService) ListPendingPromotions(ctx context.Context, limit, offset int) ([]*models.PromotionRequest, int, error) {
	promotions, total, err := s.promotionRepo.ListPendingPromotions(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list pending promotions: %w", err)
	}
	return promotions, total, nil
}

// CreateRiskOverride creates a temporary risk parameter override
func (s *PromotionService) CreateRiskOverride(ctx context.Context, userID, programID *uuid.UUID, maxLeverage *float64, maxConcurrentPositions *int, maxNotional *float64, effectiveFrom, effectiveTo time.Time, reason string, createdByUserID uuid.UUID) (*models.RiskOverride, error) {
	// Verify user exists
	if userID != nil {
		_, err := s.userRepo.GetByID(ctx, *userID)
		if err != nil {
			return nil, fmt.Errorf("user not found: %w", err)
		}
	}

	// Verify program exists if specified
	if programID != nil {
		_, err := s.programRepo.GetProgramByID(ctx, *programID)
		if err != nil {
			return nil, fmt.Errorf("program not found: %w", err)
		}
	}

	override := &models.RiskOverride{
		ID:                     uuid.New(),
		UserID:                 userID,
		PropProgramID:          programID,
		MaxLeverage:            maxLeverage,
		MaxConcurrentPositions: maxConcurrentPositions,
		MaxNotional:            maxNotional,
		EffectiveFrom:          effectiveFrom,
		EffectiveTo:            &effectiveTo,
		Reason:                 &reason,
		CreatedByUserID:        createdByUserID,
		CreatedAt:              time.Now(),
	}

	if err := s.promotionRepo.CreateRiskOverride(ctx, override); err != nil {
		return nil, fmt.Errorf("failed to create risk override: %w", err)
	}

	// Record audit event
	var userIDStr, programIDStr string
	if userID != nil {
		userIDStr = userID.String()
	}
	if programID != nil {
		programIDStr = programID.String()
	}

	event := &models.InternalEvent{
		EventType:     models.EventTypeRiskOverrideCreated,
		UserID:        userID,
		ActorUserID:   &createdByUserID,
		AggregateType: "risk_override",
		AggregateID:   override.ID.String(),
		Payload:       fmt.Sprintf(`{"user_id":"%s","program_id":"%s","reason":"%s"}`, userIDStr, programIDStr, reason),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return override, nil
}

// GetActiveRiskOverrides retrieves active risk overrides for a user
func (s *PromotionService) GetActiveRiskOverrides(ctx context.Context, userID uuid.UUID, programID *uuid.UUID) ([]*models.RiskOverride, error) {
	overrides, err := s.promotionRepo.GetActiveRiskOverrides(ctx, userID, programID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active risk overrides: %w", err)
	}
	return overrides, nil
}

// UpdateRiskProfile updates a user's base risk profile
func (s *PromotionService) UpdateRiskProfile(ctx context.Context, userID uuid.UUID, riskLevel models.KYCRiskLevel, notes string, updatedByUserID uuid.UUID) error {
	profile, err := s.promotionRepo.GetRiskProfile(ctx, userID)
	if err != nil {
		// Create if doesn't exist
		profile = &models.RiskProfile{
			ID:            uuid.New(),
			UserID:        userID,
			BaseRiskLevel: riskLevel,
			Notes:         &notes,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		s.promotionRepo.CreateRiskProfile(ctx, profile)
	} else {
		profile.BaseRiskLevel = riskLevel
		if notes != "" {
			profile.Notes = &notes
		}
		profile.UpdatedAt = time.Now()
		s.promotionRepo.UpdateRiskProfile(ctx, profile)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeRiskProfileUpdated,
		UserID:        &userID,
		ActorUserID:   &updatedByUserID,
		AggregateType: "risk_profile",
		AggregateID:   profile.ID.String(),
		Payload:       fmt.Sprintf(`{"risk_level":"%s","notes":"%s"}`, riskLevel, notes),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}
