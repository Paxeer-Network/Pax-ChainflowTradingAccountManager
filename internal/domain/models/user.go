package models

import (
	"time"

	"github.com/google/uuid"
)

// UserStatus represents the user account status
type UserStatus string

const (
	UserStatusActive    UserStatus = "ACTIVE"
	UserStatusSuspended UserStatus = "SUSPENDED"
	UserStatusDeleted   UserStatus = "DELETED"
)

// UserRole represents the user's role in the system
type UserRole string

const (
	UserRoleTrader   UserRole = "TRADER"
	UserRoleAdmin    UserRole = "ADMIN"
	UserRoleOperator UserRole = "OPERATOR"
	UserRoleAuditor  UserRole = "AUDITOR"
)

// User represents a user in the system
type User struct {
	ID          uuid.UUID  `json:"id"`
	Email       *string    `json:"email"`       // Nullable for wallet-only users
	Username    string     `json:"username"`
	Status      UserStatus `json:"status"`
	Role        UserRole   `json:"role"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

// AuthProviderType represents the type of authentication provider
type AuthProviderType string

const (
	AuthProviderTypePassword        AuthProviderType = "PASSWORD"
	AuthProviderTypeOAuthGoogle     AuthProviderType = "OAUTH_GOOGLE"
	AuthProviderTypeOAuthDiscord    AuthProviderType = "OAUTH_DISCORD"
	AuthProviderTypeOAuthTwitter    AuthProviderType = "OAUTH_TWITTER"
	AuthProviderTypeWalletSignature AuthProviderType = "WALLET_SIGNATURE"
)

// AuthProvider represents a supported authentication method
type AuthProvider struct {
	ID          int              `json:"id"`
	Type        AuthProviderType `json:"type"`
	DisplayName string           `json:"display_name"`
	IsEnabled   bool             `json:"is_enabled"`
	CreatedAt   time.Time        `json:"created_at"`
}

// UserAuthProvider links a user to an authentication method
type UserAuthProvider struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	AuthProviderID int       `json:"auth_provider_id"`
	ExternalID     string    `json:"external_id"` // Clerk ID, wallet address, OAuth sub
	CredentialData string    `json:"credential_data,omitempty"` // Stored as JSONB
	IsPrimary      bool      `json:"is_primary"`
	CreatedAt      time.Time `json:"created_at"`
	LastUsedAt     time.Time `json:"last_used_at"`
}

// UserPreferences represents user settings
type UserPreferences struct {
	ID                uuid.UUID `json:"id"`
	UserID            uuid.UUID `json:"user_id"`
	NotificationEmail bool      `json:"notification_email"`
	NotificationPush  bool      `json:"notification_push"`
	NotificationSMS   bool      `json:"notification_sms"`
	Theme             string    `json:"theme"`
	Language          string    `json:"language"`
	Timezone          string    `json:"timezone"`
	PreferencesJSON   string    `json:"preferences_json,omitempty"` // Stored as JSONB
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// IsActive returns true if the user is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsSuspended returns true if the user is suspended
func (u *User) IsSuspended() bool {
	return u.Status == UserStatusSuspended
}

// IsAdmin returns true if the user has admin role
func (u *User) IsAdmin() bool {
	return u.Role == UserRoleAdmin
}

// IsOperator returns true if the user has operator role
func (u *User) IsOperator() bool {
	return u.Role == UserRoleOperator
}

// HasElevatedPrivileges returns true if user is admin or operator
func (u *User) HasElevatedPrivileges() bool {
	return u.IsAdmin() || u.IsOperator()
}
