package services

import (
	"context"
	"fmt"
	"time"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/chainflow/accountmanager/internal/domain/repositories"
	"github.com/google/uuid"
)

// KYCService handles KYC-related business logic
type KYCService struct {
	kycRepo   repositories.KYCRepository
	userRepo  repositories.UserRepository
	eventRepo repositories.EventRepository
}

// NewKYCService creates a new KYCService
func NewKYCService(
	kycRepo repositories.KYCRepository,
	userRepo repositories.UserRepository,
	eventRepo repositories.EventRepository,
) *KYCService {
	return &KYCService{
		kycRepo:   kycRepo,
		userRepo:  userRepo,
		eventRepo: eventRepo,
	}
}

// InitiateKYC creates a new KYC profile for a user
func (s *KYCService) InitiateKYC(ctx context.Context, userID uuid.UUID, providerCode string, actorID uuid.UUID) (*models.ExternalKYCProfile, error) {
	// Verify user exists and is active
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsActive() {
		return nil, fmt.Errorf("user account is not active")
	}

	// Check if user already has a KYC profile
	existing, _ := s.kycRepo.GetProfileByUser(ctx, userID)
	if existing != nil && existing.Status == models.KYCStatusApproved && !existing.IsExpired() {
		return existing, nil // Already KYC verified
	}

	// Get provider
	provider, err := s.kycRepo.GetProviderByCode(ctx, providerCode)
	if err != nil {
		return nil, fmt.Errorf("KYC provider not found: %w", err)
	}

	if !provider.IsEnabled {
		return nil, fmt.Errorf("KYC provider is not enabled")
	}

	// Create KYC profile
	now := time.Now()
	externalRef := fmt.Sprintf("kyc_%s_%s", userID.String(), now.Format("20060102150405"))
	
	profile := &models.ExternalKYCProfile{
		ID:                uuid.New(),
		UserID:            userID,
		KYCProviderID:     provider.ID,
		ExternalRef:       externalRef,
		Status:            models.KYCStatusPending,
		RiskLevel:         models.KYCRiskMedium, // Default to medium
		VerificationLevel: 0,
		SubmittedAt:       &now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.kycRepo.CreateProfile(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to create KYC profile: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeKYCSubmitted,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "kyc_profile",
		AggregateID:   profile.ID.String(),
		Payload:       fmt.Sprintf(`{"provider_code":"%s","external_ref":"%s"}`, providerCode, externalRef),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	// TODO: In production, initiate KYC flow with external provider via HTTP API
	// This would involve:
	// 1. Calling provider.APIBaseURL to create KYC session
	// 2. Returning session URL to user for identity verification
	// 3. Provider will call webhook when verification is complete

	return profile, nil
}

// HandleKYCWebhook processes a webhook from an external KYC provider
func (s *KYCService) HandleKYCWebhook(ctx context.Context, providerCode, externalRef string, status models.KYCStatus, riskLevel models.KYCRiskLevel, verificationLevel int) error {
	// Get provider
	provider, err := s.kycRepo.GetProviderByCode(ctx, providerCode)
	if err != nil {
		return fmt.Errorf("KYC provider not found: %w", err)
	}

	// Get profile by external ref
	profile, err := s.kycRepo.GetProfileByExternalRef(ctx, provider.ID, externalRef)
	if err != nil {
		return fmt.Errorf("KYC profile not found: %w", err)
	}

	// Update profile
	now := time.Now()
	profile.Status = status
	profile.RiskLevel = riskLevel
	profile.VerificationLevel = verificationLevel
	profile.LastCheckedAt = &now
	profile.UpdatedAt = now

	// Set approved/rejected timestamps
	if status == models.KYCStatusApproved && profile.ApprovedAt == nil {
		profile.ApprovedAt = &now
		
		// Set expiration (365 days from approval)
		expiresAt := now.AddDate(1, 0, 0)
		profile.ExpiresAt = &expiresAt
	} else if status == models.KYCStatusRejected && profile.RejectedAt == nil {
		profile.RejectedAt = &now
	}

	if err := s.kycRepo.UpdateProfile(ctx, profile); err != nil {
		return fmt.Errorf("failed to update KYC profile: %w", err)
	}

	// Create flags for high risk or banned users
	if riskLevel == models.KYCRiskBanned {
		flag := &models.UserFlag{
			ID:          uuid.New(),
			UserID:      profile.UserID,
			FlagType:    models.UserFlagTypeManualBan,
			Severity:    models.UserFlagSeverityCritical,
			Status:      models.UserFlagStatusOpen,
			Description: "User banned by KYC provider",
			CreatedAt:   now,
		}
		s.eventRepo.CreateFlag(ctx, flag)

		// Suspend user
		s.userRepo.UpdateStatus(ctx, profile.UserID, models.UserStatusSuspended)
	}

	// Record appropriate audit event based on status
	var eventType models.InternalEventType
	switch status {
	case models.KYCStatusApproved:
		eventType = models.EventTypeKYCApproved
	case models.KYCStatusRejected:
		eventType = models.EventTypeKYCRejected
	default:
		eventType = models.EventTypeKYCUpdated
	}

	event := &models.InternalEvent{
		EventType:     eventType,
		UserID:        &profile.UserID,
		AggregateType: "kyc_profile",
		AggregateID:   profile.ID.String(),
		Payload:       fmt.Sprintf(`{"status":"%s","risk_level":"%s","verification_level":%d}`, status, riskLevel, verificationLevel),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// GetUserKYCProfile retrieves a user's KYC profile
func (s *KYCService) GetUserKYCProfile(ctx context.Context, userID uuid.UUID) (*models.ExternalKYCProfile, error) {
	profile, err := s.kycRepo.GetProfileByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("KYC profile not found: %w", err)
	}
	return profile, nil
}

// CheckKYCExpiration checks if a user's KYC has expired
func (s *KYCService) CheckKYCExpiration(ctx context.Context, userID uuid.UUID) (bool, error) {
	profile, err := s.kycRepo.GetProfileByUser(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("KYC profile not found: %w", err)
	}

	if profile.Status != models.KYCStatusApproved {
		return false, nil // Not approved, so not expired
	}

	return profile.IsExpired(), nil
}

// RenewKYC renews an expired or expiring KYC profile
func (s *KYCService) RenewKYC(ctx context.Context, userID, actorID uuid.UUID) (*models.ExternalKYCProfile, error) {
	profile, err := s.kycRepo.GetProfileByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("KYC profile not found: %w", err)
	}

	// Check if renewal is needed
	if profile.Status == models.KYCStatusApproved && !profile.NeedsRenewal() {
		return profile, nil // Still valid
	}

	// Update status to pending renewal
	now := time.Now()
	profile.Status = models.KYCStatusPending
	profile.SubmittedAt = &now
	profile.UpdatedAt = now
	profile.ApprovedAt = nil
	profile.RejectedAt = nil
	profile.ExpiresAt = nil

	if err := s.kycRepo.UpdateProfile(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update KYC profile: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeKYCRenewed,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "kyc_profile",
		AggregateID:   profile.ID.String(),
		Payload:       `{"action":"renewal_initiated"}`,
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	// TODO: In production, initiate renewal flow with external provider

	return profile, nil
}

// UpdateKYCRiskLevel manually updates a user's risk level (admin only)
func (s *KYCService) UpdateKYCRiskLevel(ctx context.Context, userID uuid.UUID, riskLevel models.KYCRiskLevel, actorID uuid.UUID, reason string) error {
	profile, err := s.kycRepo.GetProfileByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("KYC profile not found: %w", err)
	}

	oldRiskLevel := profile.RiskLevel
	profile.RiskLevel = riskLevel
	profile.UpdatedAt = time.Now()

	// Append reason to notes
	if profile.Notes == nil {
		notes := reason
		profile.Notes = &notes
	} else {
		notes := *profile.Notes + "\n" + time.Now().Format("2006-01-02 15:04:05") + ": " + reason
		profile.Notes = &notes
	}

	if err := s.kycRepo.UpdateProfile(ctx, profile); err != nil {
		return fmt.Errorf("failed to update KYC profile: %w", err)
	}

	// Create flag if risk level increased
	if riskLevel > oldRiskLevel {
		severity := models.UserFlagSeverityMedium
		if riskLevel == models.KYCRiskBanned {
			severity = models.UserFlagSeverityCritical
		} else if riskLevel == models.KYCRiskHigh {
			severity = models.UserFlagSeverityHigh
		}

		flag := &models.UserFlag{
			ID:              uuid.New(),
			UserID:          userID,
			FlagType:        models.UserFlagTypeRiskLevelChange,
			Severity:        severity,
			Status:          models.UserFlagStatusOpen,
			Description:     fmt.Sprintf("KYC risk level changed from %s to %s: %s", oldRiskLevel, riskLevel, reason),
			CreatedByUserID: &actorID,
			CreatedAt:       time.Now(),
		}
		s.eventRepo.CreateFlag(ctx, flag)
	}

	// Suspend user if banned
	if riskLevel == models.KYCRiskBanned {
		s.userRepo.UpdateStatus(ctx, userID, models.UserStatusSuspended)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeKYCUpdated,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "kyc_profile",
		AggregateID:   profile.ID.String(),
		Payload:       fmt.Sprintf(`{"action":"risk_level_update","old_level":"%s","new_level":"%s","reason":"%s"}`, oldRiskLevel, riskLevel, reason),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// ManuallyApproveKYC manually approves a KYC profile (admin only)
func (s *KYCService) ManuallyApproveKYC(ctx context.Context, userID, actorID uuid.UUID, verificationLevel int, notes string) error {
	profile, err := s.kycRepo.GetProfileByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("KYC profile not found: %w", err)
	}

	now := time.Now()
	expiresAt := now.AddDate(1, 0, 0)

	profile.Status = models.KYCStatusApproved
	profile.VerificationLevel = verificationLevel
	profile.ApprovedAt = &now
	profile.ExpiresAt = &expiresAt
	profile.UpdatedAt = now

	if notes != "" {
		if profile.Notes == nil {
			profile.Notes = &notes
		} else {
			notesStr := *profile.Notes + "\n" + now.Format("2006-01-02 15:04:05") + ": " + notes
			profile.Notes = &notesStr
		}
	}

	if err := s.kycRepo.UpdateProfile(ctx, profile); err != nil {
		return fmt.Errorf("failed to update KYC profile: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeKYCApproved,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "kyc_profile",
		AggregateID:   profile.ID.String(),
		Payload:       fmt.Sprintf(`{"action":"manual_approval","verification_level":%d,"notes":"%s"}`, verificationLevel, notes),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// RejectKYC rejects a KYC profile
func (s *KYCService) RejectKYC(ctx context.Context, userID, actorID uuid.UUID, reason string) error {
	profile, err := s.kycRepo.GetProfileByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("KYC profile not found: %w", err)
	}

	now := time.Now()
	profile.Status = models.KYCStatusRejected
	profile.RejectedAt = &now
	profile.UpdatedAt = now

	if profile.Notes == nil {
		profile.Notes = &reason
	} else {
		notes := *profile.Notes + "\n" + now.Format("2006-01-02 15:04:05") + ": REJECTED - " + reason
		profile.Notes = &notes
	}

	if err := s.kycRepo.UpdateProfile(ctx, profile); err != nil {
		return fmt.Errorf("failed to update KYC profile: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeKYCRejected,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "kyc_profile",
		AggregateID:   profile.ID.String(),
		Payload:       fmt.Sprintf(`{"reason":"%s"}`, reason),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// GetKYCProviders retrieves all available KYC providers
func (s *KYCService) GetKYCProviders(ctx context.Context) ([]*models.KYCProvider, error) {
	providers, err := s.kycRepo.GetProviders(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get KYC providers: %w", err)
	}
	return providers, nil
}
