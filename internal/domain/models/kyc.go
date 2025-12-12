package models

import (
	"time"

	"github.com/google/uuid"
)

// KYCStatus represents the KYC verification status
type KYCStatus string

const (
	KYCStatusNotStarted   KYCStatus = "NOT_STARTED"
	KYCStatusPending      KYCStatus = "PENDING"
	KYCStatusApproved     KYCStatus = "APPROVED"
	KYCStatusRejected     KYCStatus = "REJECTED"
	KYCStatusExpired      KYCStatus = "EXPIRED"
	KYCStatusManualReview KYCStatus = "MANUAL_REVIEW"
)

// KYCRiskLevel represents the risk assessment level
type KYCRiskLevel string

const (
	KYCRiskLow    KYCRiskLevel = "LOW"
	KYCRiskMedium KYCRiskLevel = "MEDIUM"
	KYCRiskHigh   KYCRiskLevel = "HIGH"
	KYCRiskBanned KYCRiskLevel = "BANNED"
)

// KYCProvider represents an external KYC service provider
type KYCProvider struct {
	ID         int       `json:"id"`
	Name       string    `json:"name"`
	Code       string    `json:"code"`
	APIBaseURL *string   `json:"api_base_url,omitempty"`
	IsEnabled  bool      `json:"is_enabled"`
	CreatedAt  time.Time `json:"created_at"`
}

// ExternalKYCProfile represents a user's KYC profile at an external provider
type ExternalKYCProfile struct {
	ID                uuid.UUID     `json:"id"`
	UserID            uuid.UUID     `json:"user_id"`
	KYCProviderID     int           `json:"kyc_provider_id"`
	ExternalRef       string        `json:"external_ref"` // Opaque provider reference
	Status            KYCStatus     `json:"status"`
	RiskLevel         KYCRiskLevel  `json:"risk_level"`
	VerificationLevel int           `json:"verification_level"` // 0=none, 1=basic, 2=enhanced
	SubmittedAt       *time.Time    `json:"submitted_at,omitempty"`
	ApprovedAt        *time.Time    `json:"approved_at,omitempty"`
	RejectedAt        *time.Time    `json:"rejected_at,omitempty"`
	ExpiresAt         *time.Time    `json:"expires_at,omitempty"`
	LastCheckedAt     *time.Time    `json:"last_checked_at,omitempty"`
	Notes             *string       `json:"notes,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

// IsApproved returns true if KYC is approved
func (k *ExternalKYCProfile) IsApproved() bool {
	return k.Status == KYCStatusApproved
}

// IsExpired returns true if KYC has expired
func (k *ExternalKYCProfile) IsExpired() bool {
	if k.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*k.ExpiresAt)
}

// NeedsRenewal returns true if KYC is expired or will expire soon (within 30 days)
func (k *ExternalKYCProfile) NeedsRenewal() bool {
	if k.ExpiresAt == nil {
		return false
	}
	threshold := time.Now().AddDate(0, 0, 30) // 30 days from now
	return k.ExpiresAt.Before(threshold)
}

// IsLowRisk returns true if risk level is LOW
func (k *ExternalKYCProfile) IsLowRisk() bool {
	return k.RiskLevel == KYCRiskLow
}

// IsBanned returns true if risk level is BANNED
func (k *ExternalKYCProfile) IsBanned() bool {
	return k.RiskLevel == KYCRiskBanned
}
