package services

import (
	"context"
	"fmt"
	"time"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/chainflow/accountmanager/internal/domain/repositories"
	"github.com/google/uuid"
)

// ProgramService handles program and enrollment business logic
type ProgramService struct {
	programRepo repositories.ProgramRepository
	userRepo    repositories.UserRepository
	kycRepo     repositories.KYCRepository
	eventRepo   repositories.EventRepository
}

// NewProgramService creates a new ProgramService
func NewProgramService(
	programRepo repositories.ProgramRepository,
	userRepo repositories.UserRepository,
	kycRepo repositories.KYCRepository,
	eventRepo repositories.EventRepository,
) *ProgramService {
	return &ProgramService{
		programRepo: programRepo,
		userRepo:    userRepo,
		kycRepo:     kycRepo,
		eventRepo:   eventRepo,
	}
}

// GetAvailablePrograms retrieves programs available for enrollment
func (s *ProgramService) GetAvailablePrograms(ctx context.Context, mode *models.ProgramMode) ([]*models.PropProgram, error) {
	activeStatus := models.PropProgramStatusActive
	programs, err := s.programRepo.ListPrograms(ctx, mode, &activeStatus)
	if err != nil {
		return nil, fmt.Errorf("failed to list programs: %w", err)
	}
	return programs, nil
}

// GetProgramWithCurrentRules retrieves a program with its current version
func (s *ProgramService) GetProgramWithCurrentRules(ctx context.Context, programCode string) (*models.PropProgram, *models.PropProgramVersion, error) {
	program, err := s.programRepo.GetProgramByCode(ctx, programCode)
	if err != nil {
		return nil, nil, fmt.Errorf("program not found: %w", err)
	}

	version, err := s.programRepo.GetCurrentVersion(ctx, program.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("no active version found: %w", err)
	}

	return program, version, nil
}

// EnrollUser enrolls a user in a program
func (s *ProgramService) EnrollUser(ctx context.Context, userID uuid.UUID, programCode string, traderAccountID *uuid.UUID, actorID uuid.UUID) (*models.UserProgramEnrollment, error) {
	// Verify user exists and is active
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsActive() {
		return nil, fmt.Errorf("user account is not active")
	}

	// Get program
	program, err := s.programRepo.GetProgramByCode(ctx, programCode)
	if err != nil {
		return nil, fmt.Errorf("program not found: %w", err)
	}

	if !program.IsActive() {
		return nil, fmt.Errorf("program is not active")
	}

	// Check program-specific requirements
	if program.ProgramMode == models.ProgramModeFUNDED {
		// FUNDED programs require KYC approval
		kycProfile, err := s.kycRepo.GetProfileByUser(ctx, userID)
		if err != nil || !kycProfile.IsApproved() || kycProfile.IsExpired() {
			return nil, fmt.Errorf("KYC verification required for FUNDED programs")
		}

		// FUNDED programs require trader account ID
		if traderAccountID == nil {
			return nil, fmt.Errorf("trader account required for FUNDED programs")
		}
	}

	// Get current version
	version, err := s.programRepo.GetCurrentVersion(ctx, program.ID)
	if err != nil {
		return nil, fmt.Errorf("no active version found: %w", err)
	}

	// Check if user is already enrolled in this program
	existingEnrollments, _ := s.programRepo.GetUserEnrollments(ctx, userID, nil)
	for _, enrollment := range existingEnrollments {
		if enrollment.PropProgramID == program.ID && enrollment.IsActive() {
			return nil, fmt.Errorf("user is already enrolled in this program")
		}
	}

	// Create enrollment
	now := time.Now()
	enrollment := &models.UserProgramEnrollment{
		ID:                   uuid.New(),
		UserID:               userID,
		PropProgramID:        program.ID,
		PropProgramVersionID: version.ID,
		TraderAccountID:      traderAccountID,
		Status:               models.EnrollmentStatusActive,
		EnrolledAt:           now,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := s.programRepo.CreateEnrollment(ctx, enrollment); err != nil {
		return nil, fmt.Errorf("failed to create enrollment: %w", err)
	}

	// Record audit event
	var traderAccountStr string
	if traderAccountID != nil {
		traderAccountStr = traderAccountID.String()
	}

	event := &models.InternalEvent{
		EventType:     models.EventTypeProgramEnrolled,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "enrollment",
		AggregateID:   enrollment.ID.String(),
		Payload:       fmt.Sprintf(`{"program_code":"%s","mode":"%s","trader_account_id":"%s"}`, programCode, program.ProgramMode, traderAccountStr),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return enrollment, nil
}

// GetUserEnrollments retrieves all enrollments for a user
func (s *ProgramService) GetUserEnrollments(ctx context.Context, userID uuid.UUID, status *models.EnrollmentStatus) ([]*models.UserProgramEnrollment, error) {
	enrollments, err := s.programRepo.GetUserEnrollments(ctx, userID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get user enrollments: %w", err)
	}
	return enrollments, nil
}

// CompleteEnrollment marks an enrollment as completed
func (s *ProgramService) CompleteEnrollment(ctx context.Context, enrollmentID, actorID uuid.UUID, notes string) error {
	enrollment, err := s.programRepo.GetEnrollmentByID(ctx, enrollmentID)
	if err != nil {
		return fmt.Errorf("enrollment not found: %w", err)
	}

	if !enrollment.IsActive() {
		return fmt.Errorf("enrollment is not active")
	}

	now := time.Now()
	enrollment.Status = models.EnrollmentStatusCompleted
	enrollment.CompletedAt = &now
	enrollment.Notes = &notes
	enrollment.UpdatedAt = now

	if err := s.programRepo.UpdateEnrollment(ctx, enrollment); err != nil {
		return fmt.Errorf("failed to update enrollment: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeProgramCompleted,
		UserID:        &enrollment.UserID,
		ActorUserID:   &actorID,
		AggregateType: "enrollment",
		AggregateID:   enrollmentID.String(),
		Payload:       fmt.Sprintf(`{"notes":"%s"}`, notes),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// FailEnrollment marks an enrollment as failed
func (s *ProgramService) FailEnrollment(ctx context.Context, enrollmentID, actorID uuid.UUID, reason string) error {
	enrollment, err := s.programRepo.GetEnrollmentByID(ctx, enrollmentID)
	if err != nil {
		return fmt.Errorf("enrollment not found: %w", err)
	}

	if !enrollment.IsActive() {
		return fmt.Errorf("enrollment is not active")
	}

	now := time.Now()
	enrollment.Status = models.EnrollmentStatusFailed
	enrollment.CompletedAt = &now
	enrollment.Notes = &reason
	enrollment.UpdatedAt = now

	if err := s.programRepo.UpdateEnrollment(ctx, enrollment); err != nil {
		return fmt.Errorf("failed to update enrollment: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeProgramFailed,
		UserID:        &enrollment.UserID,
		ActorUserID:   &actorID,
		AggregateType: "enrollment",
		AggregateID:   enrollmentID.String(),
		Payload:       fmt.Sprintf(`{"reason":"%s"}`, reason),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// CancelEnrollment cancels an active enrollment
func (s *ProgramService) CancelEnrollment(ctx context.Context, enrollmentID, actorID uuid.UUID) error {
	enrollment, err := s.programRepo.GetEnrollmentByID(ctx, enrollmentID)
	if err != nil {
		return fmt.Errorf("enrollment not found: %w", err)
	}

	if !enrollment.IsActive() {
		return fmt.Errorf("enrollment is not active")
	}

	now := time.Now()
	enrollment.Status = models.EnrollmentStatusCancelled
	enrollment.UpdatedAt = now

	if err := s.programRepo.UpdateEnrollment(ctx, enrollment); err != nil {
		return fmt.Errorf("failed to update enrollment: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeProgramCancelled,
		UserID:        &enrollment.UserID,
		ActorUserID:   &actorID,
		AggregateType: "enrollment",
		AggregateID:   enrollmentID.String(),
		Payload:       `{}`,
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// CreateProgramVersion creates a new version of a program
func (s *ProgramService) CreateProgramVersion(ctx context.Context, programID uuid.UUID, version string, rulesJSON string, effectiveFrom time.Time, createdByUserID uuid.UUID) (*models.PropProgramVersion, error) {
	// Verify program exists
	_, err := s.programRepo.GetProgramByID(ctx, programID)
	if err != nil {
		return nil, fmt.Errorf("program not found: %w", err)
	}

	// Get current version and end-date it
	currentVersion, err := s.programRepo.GetCurrentVersion(ctx, programID)
	if err == nil && currentVersion != nil {
		// End-date the current version
		effectiveTo := effectiveFrom.Add(-1 * time.Second)
		currentVersion.EffectiveTo = &effectiveTo
		// Note: UpdateVersion would need to be added to repository interface
	}

	// Create new version
	createdByPtr := createdByUserID
	newVersion := &models.PropProgramVersion{
		ID:            uuid.New(),
		PropProgramID: programID,
		Version:       version,
		RulesJSON:     rulesJSON,
		EffectiveFrom: effectiveFrom,
		EffectiveTo:   nil, // NULL = current version
		CreatedByID:   &createdByPtr,
		CreatedAt:     time.Now(),
	}

	if err := s.programRepo.CreateVersion(ctx, newVersion); err != nil {
		return nil, fmt.Errorf("failed to create version: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeProgramUpdated,
		ActorUserID:   &createdByPtr,
		AggregateType: "program_version",
		AggregateID:   newVersion.ID.String(),
		Payload:       fmt.Sprintf(`{"version":"%s","effective_from":"%s"}`, version, effectiveFrom.Format(time.RFC3339)),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return newVersion, nil
}

// GetProgramEnrollmentStats retrieves enrollment statistics for a program
func (s *ProgramService) GetProgramEnrollmentStats(ctx context.Context, programID uuid.UUID) (map[string]int, error) {
	// Get all enrollments
	enrollments, _, err := s.programRepo.GetProgramEnrollments(ctx, programID, nil, 10000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get enrollments: %w", err)
	}

	// Count by status
	stats := map[string]int{
		"active":    0,
		"completed": 0,
		"failed":    0,
		"cancelled": 0,
		"promoted":  0,
	}

	for _, e := range enrollments {
		switch e.Status {
		case models.EnrollmentStatusActive:
			stats["active"]++
		case models.EnrollmentStatusCompleted:
			stats["completed"]++
		case models.EnrollmentStatusFailed:
			stats["failed"]++
		case models.EnrollmentStatusCancelled:
			stats["cancelled"]++
		case models.EnrollmentStatusPromoted:
			stats["promoted"]++
		}
	}

	return stats, nil
}
