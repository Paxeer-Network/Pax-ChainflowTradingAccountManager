package models

import (
	"time"

	"github.com/google/uuid"
)

// PromotionStatus represents the promotion request status
type PromotionStatus string

const (
	PromotionStatusPending           PromotionStatus = "PENDING"
	PromotionStatusApproved          PromotionStatus = "APPROVED"
	PromotionStatusRejected          PromotionStatus = "REJECTED"
	PromotionStatusWalletIssued      PromotionStatus = "WALLET_ISSUED"
	PromotionStatusCapitalAllocated  PromotionStatus = "CAPITAL_ALLOCATED"
	PromotionStatusCompleted         PromotionStatus = "COMPLETED"
	PromotionStatusFailed            PromotionStatus = "FAILED"
)

// PromotionRequest represents an EVAL→FUNDED promotion request
type PromotionRequest struct {
	ID                      uuid.UUID       `json:"id"`
	UserID                  uuid.UUID       `json:"user_id"`
	FromEnrollmentID        uuid.UUID       `json:"from_enrollment_id"`
	FromTraderAccountID     uuid.UUID       `json:"from_trader_account_id"`
	ToProgramID             uuid.UUID       `json:"to_program_id"`
	Status                  PromotionStatus `json:"status"`
	KYCVerified             bool            `json:"kyc_verified"`
	RiskApproved            bool            `json:"risk_approved"`
	SmartWalletAddress      *string         `json:"smart_wallet_address,omitempty"`
	SmartWalletTxHash       *string         `json:"smart_wallet_tx_hash,omitempty"`
	CapitalAllocatedAmount  *float64        `json:"capital_allocated_amount,omitempty"`
	CapitalAllocatedTxHash  *string         `json:"capital_allocated_tx_hash,omitempty"`
	ApprovedByUserID        *uuid.UUID      `json:"approved_by_user_id,omitempty"`
	ApprovedAt              *time.Time      `json:"approved_at,omitempty"`
	RejectedReason          *string         `json:"rejected_reason,omitempty"`
	CreatedAt               time.Time       `json:"created_at"`
	CompletedAt             *time.Time      `json:"completed_at,omitempty"`
}

// RiskProfile represents base risk settings for a user
type RiskProfile struct {
	ID            uuid.UUID    `json:"id"`
	UserID        uuid.UUID    `json:"user_id"`
	BaseRiskLevel KYCRiskLevel `json:"base_risk_level"`
	Notes         *string      `json:"notes,omitempty"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// RiskOverride represents a temporary risk adjustment
type RiskOverride struct {
	ID                     uuid.UUID  `json:"id"`
	UserID                 *uuid.UUID `json:"user_id,omitempty"` // Nullable for global overrides
	PropProgramID          *uuid.UUID `json:"prop_program_id,omitempty"`
	MaxLeverage            *float64   `json:"max_leverage,omitempty"`
	MaxConcurrentPositions *int       `json:"max_concurrent_positions,omitempty"`
	MaxNotional            *float64   `json:"max_notional,omitempty"`
	EffectiveFrom          time.Time  `json:"effective_from"`
	EffectiveTo            *time.Time `json:"effective_to,omitempty"`
	Reason                 *string    `json:"reason,omitempty"`
	CreatedByUserID        uuid.UUID  `json:"created_by_user_id"`
	CreatedAt              time.Time  `json:"created_at"`
}

// IsPending returns true if promotion is pending approval
func (p *PromotionRequest) IsPending() bool {
	return p.Status == PromotionStatusPending
}

// IsApproved returns true if promotion is approved
func (p *PromotionRequest) IsApproved() bool {
	return p.Status == PromotionStatusApproved
}

// IsRejected returns true if promotion was rejected
func (p *PromotionRequest) IsRejected() bool {
	return p.Status == PromotionStatusRejected
}

// IsCompleted returns true if promotion is fully completed
func (p *PromotionRequest) IsCompleted() bool {
	return p.Status == PromotionStatusCompleted
}

// CanApprove returns true if promotion can be approved
func (p *PromotionRequest) CanApprove() bool {
	return p.Status == PromotionStatusPending && p.KYCVerified && p.RiskApproved
}

// IsActive returns true if override is currently effective
func (ro *RiskOverride) IsActive() bool {
	now := time.Now()
	if now.Before(ro.EffectiveFrom) {
		return false
	}
	if ro.EffectiveTo != nil && now.After(*ro.EffectiveTo) {
		return false
	}
	return true
}
