package models

import (
	"time"

	"github.com/google/uuid"
)

// ProgramMode represents the program type
type ProgramMode string

const (
	ProgramModeEVAL   ProgramMode = "EVAL"
	ProgramModeFUNDED ProgramMode = "FUNDED"
)

// PropProgramStatus represents the program availability status
type PropProgramStatus string

const (
	PropProgramStatusActive   PropProgramStatus = "ACTIVE"
	PropProgramStatusPaused   PropProgramStatus = "PAUSED"
	PropProgramStatusArchived PropProgramStatus = "ARCHIVED"
)

// PropProgram represents a trading program (EVAL or FUNDED)
type PropProgram struct {
	ID          uuid.UUID         `json:"id"`
	Code        string            `json:"code"`
	DisplayName string            `json:"display_name"`
	Description *string           `json:"description,omitempty"`
	ProgramMode ProgramMode       `json:"program_mode"`
	Status      PropProgramStatus `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// PropProgramVersion represents a versioned set of program rules
type PropProgramVersion struct {
	ID            uuid.UUID  `json:"id"`
	PropProgramID uuid.UUID  `json:"prop_program_id"`
	Version       string     `json:"version"`
	RulesJSON     string     `json:"rules_json"` // Stored as JSONB in DB
	EffectiveFrom time.Time  `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to,omitempty"`
	CreatedByID   *uuid.UUID `json:"created_by_id,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// EnrollmentStatus represents the user's enrollment status
type EnrollmentStatus string

const (
	EnrollmentStatusActive    EnrollmentStatus = "ACTIVE"
	EnrollmentStatusCompleted EnrollmentStatus = "COMPLETED"
	EnrollmentStatusFailed    EnrollmentStatus = "FAILED"
	EnrollmentStatusCancelled EnrollmentStatus = "CANCELLED"
	EnrollmentStatusPromoted  EnrollmentStatus = "PROMOTED"
)

// UserProgramEnrollment represents a user's enrollment in a program
type UserProgramEnrollment struct {
	ID                   uuid.UUID        `json:"id"`
	UserID               uuid.UUID        `json:"user_id"`
	PropProgramID        uuid.UUID        `json:"prop_program_id"`
	PropProgramVersionID uuid.UUID        `json:"prop_program_version_id"`
	TraderAccountID      *uuid.UUID       `json:"trader_account_id,omitempty"` // Nullable for EVAL
	Status               EnrollmentStatus `json:"status"`
	EnrolledAt           time.Time        `json:"enrolled_at"`
	CompletedAt          *time.Time       `json:"completed_at,omitempty"`
	Notes                *string          `json:"notes,omitempty"`
	CreatedAt            time.Time        `json:"created_at"`
	UpdatedAt            time.Time        `json:"updated_at"`
}

// IsActive returns true if program is active
func (p *PropProgram) IsActive() bool {
	return p.Status == PropProgramStatusActive
}

// IsEVAL returns true if program is EVAL mode
func (p *PropProgram) IsEVAL() bool {
	return p.ProgramMode == ProgramModeEVAL
}

// IsFunded returns true if program is FUNDED mode
func (p *PropProgram) IsFunded() bool {
	return p.ProgramMode == ProgramModeFUNDED
}

// IsCurrent returns true if version is currently effective
func (pv *PropProgramVersion) IsCurrent() bool {
	now := time.Now()
	if now.Before(pv.EffectiveFrom) {
		return false
	}
	if pv.EffectiveTo != nil && now.After(*pv.EffectiveTo) {
		return false
	}
	return true
}

// IsActive returns true if enrollment is active
func (e *UserProgramEnrollment) IsActive() bool {
	return e.Status == EnrollmentStatusActive
}

// IsCompleted returns true if enrollment is completed (passed)
func (e *UserProgramEnrollment) IsCompleted() bool {
	return e.Status == EnrollmentStatusCompleted
}

// IsFailed returns true if enrollment failed
func (e *UserProgramEnrollment) IsFailed() bool {
	return e.Status == EnrollmentStatusFailed
}

// IsPromoted returns true if user was promoted to funded
func (e *UserProgramEnrollment) IsPromoted() bool {
	return e.Status == EnrollmentStatusPromoted
}
