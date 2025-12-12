package models

import (
	"time"

	"github.com/google/uuid"
)

// UserFlagType represents the type of user flag
type UserFlagType string

const (
	UserFlagTypeAbuseReport        UserFlagType = "ABUSE_REPORT"
	UserFlagTypeSuspiciousActivity UserFlagType = "SUSPICIOUS_ACTIVITY"
	UserFlagTypeManualBan          UserFlagType = "MANUAL_BAN"
	UserFlagTypeRuleViolation      UserFlagType = "RULE_VIOLATION"
	UserFlagTypeChargeback         UserFlagType = "CHARGEBACK"
	UserFlagTypeRiskLevelChange    UserFlagType = "RISK_LEVEL_CHANGE"
	UserFlagTypeOther              UserFlagType = "OTHER"
)

// UserFlagSeverity represents the severity level
type UserFlagSeverity string

const (
	UserFlagSeverityLow      UserFlagSeverity = "LOW"
	UserFlagSeverityMedium   UserFlagSeverity = "MEDIUM"
	UserFlagSeverityHigh     UserFlagSeverity = "HIGH"
	UserFlagSeverityCritical UserFlagSeverity = "CRITICAL"
)

// UserFlagStatus represents the flag resolution status
type UserFlagStatus string

const (
	UserFlagStatusOpen          UserFlagStatus = "OPEN"
	UserFlagStatusInvestigating UserFlagStatus = "INVESTIGATING"
	UserFlagStatusResolved      UserFlagStatus = "RESOLVED"
	UserFlagStatusDismissed     UserFlagStatus = "DISMISSED"
)

// UserFlag represents a moderation flag
type UserFlag struct {
	ID              uuid.UUID        `json:"id"`
	UserID          uuid.UUID        `json:"user_id"`
	FlagType        UserFlagType     `json:"flag_type"`
	Severity        UserFlagSeverity `json:"severity"`
	Status          UserFlagStatus   `json:"status"`
	Description     string           `json:"description"`
	ResolutionNotes *string          `json:"resolution_notes,omitempty"`
	CreatedByUserID *uuid.UUID       `json:"created_by_user_id,omitempty"`
	ResolvedByUserID *uuid.UUID      `json:"resolved_by_user_id,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	ResolvedAt      *time.Time       `json:"resolved_at,omitempty"`
}

// InternalEventType represents the type of internal event
type InternalEventType string

const (
	EventTypeUserRegistered           InternalEventType = "USER_REGISTERED"
	EventTypeUserLogin                InternalEventType = "USER_LOGIN"
	EventTypeUserUpdated              InternalEventType = "USER_UPDATED"
	EventTypeUserDeleted              InternalEventType = "USER_DELETED"
	EventTypeUserSuspended            InternalEventType = "USER_SUSPENDED"
	EventTypeUserReactivated          InternalEventType = "USER_REACTIVATED"
	EventTypeAuthProviderLinked       InternalEventType = "AUTH_PROVIDER_LINKED"
	EventTypeWalletLinked             InternalEventType = "WALLET_LINKED"
	EventTypeWalletUnlinked           InternalEventType = "WALLET_UNLINKED"
	EventTypeWalletUpdated            InternalEventType = "WALLET_UPDATED"
	EventTypeTraderAccountLinked      InternalEventType = "TRADER_ACCOUNT_LINKED"
	EventTypeTraderAccountUnlinked    InternalEventType = "TRADER_ACCOUNT_UNLINKED"
	EventTypeProgramEnrolled          InternalEventType = "PROGRAM_ENROLLED"
	EventTypeProgramCompleted         InternalEventType = "PROGRAM_COMPLETED"
	EventTypeProgramFailed            InternalEventType = "PROGRAM_FAILED"
	EventTypeProgramCancelled         InternalEventType = "PROGRAM_CANCELLED"
	EventTypeProgramUpdated           InternalEventType = "PROGRAM_UPDATED"
	EventTypePromotionRequested       InternalEventType = "PROMOTION_REQUESTED"
	EventTypePromotionApproved        InternalEventType = "PROMOTION_APPROVED"
	EventTypePromotionRejected        InternalEventType = "PROMOTION_REJECTED"
	EventTypePromotionCompleted       InternalEventType = "PROMOTION_COMPLETED"
	EventTypeSmartWalletIssued        InternalEventType = "SMART_WALLET_ISSUED"
	EventTypeCapitalAllocated         InternalEventType = "CAPITAL_ALLOCATED"
	EventTypeKYCSubmitted             InternalEventType = "KYC_SUBMITTED"
	EventTypeKYCApproved              InternalEventType = "KYC_APPROVED"
	EventTypeKYCRejected              InternalEventType = "KYC_REJECTED"
	EventTypeKYCUpdated               InternalEventType = "KYC_UPDATED"
	EventTypeKYCRenewed               InternalEventType = "KYC_RENEWED"
	EventTypeRiskOverrideCreated      InternalEventType = "RISK_OVERRIDE_CREATED"
	EventTypeRiskProfileUpdated       InternalEventType = "RISK_PROFILE_UPDATED"
	EventTypeUserFlagCreated          InternalEventType = "USER_FLAG_CREATED"
	EventTypeUserFlagResolved         InternalEventType = "USER_FLAG_RESOLVED"
)

// InternalEvent represents an audit log entry
type InternalEvent struct {
	ID            int64             `json:"id"`
	EventType     InternalEventType `json:"event_type"`
	UserID        *uuid.UUID        `json:"user_id,omitempty"`
	ActorUserID   *uuid.UUID        `json:"actor_user_id,omitempty"`
	AggregateType string            `json:"aggregate_type"`
	AggregateID   string            `json:"aggregate_id"`
	Payload       string            `json:"payload"` // JSON string
	CreatedAt     time.Time         `json:"created_at"`
}

// IsOpen returns true if flag is open
func (f *UserFlag) IsOpen() bool {
	return f.Status == UserFlagStatusOpen
}

// IsResolved returns true if flag is resolved
func (f *UserFlag) IsResolved() bool {
	return f.Status == UserFlagStatusResolved
}

// IsCritical returns true if severity is critical
func (f *UserFlag) IsCritical() bool {
	return f.Severity == UserFlagSeverityCritical
}
