package websocket

import (
	"github.com/google/uuid"
)

// MessageType represents the type of WebSocket message
type MessageType string

const (
	// Server to client messages
	MessageTypeConnected     MessageType = "connected"
	MessageTypePong          MessageType = "pong"
	MessageTypeSubscribed    MessageType = "subscribed"
	MessageTypeUnsubscribed  MessageType = "unsubscribed"
	MessageTypeKYCUpdate     MessageType = "kyc_update"
	MessageTypePromotionUpdate MessageType = "promotion_update"
	MessageTypeWalletUpdate  MessageType = "wallet_update"
	MessageTypeProfileUpdate MessageType = "profile_update"
	MessageTypeEnrollmentUpdate MessageType = "enrollment_update"
	MessageTypeError         MessageType = "error"
)

// Message represents a WebSocket message sent to clients
type Message struct {
	Type      MessageType    `json:"type"`
	UserID    *uuid.UUID     `json:"user_id,omitempty"`
	Data      map[string]any `json:"data"`
	Timestamp string         `json:"timestamp,omitempty"`
}

// IncomingMessage represents a message received from a client
type IncomingMessage struct {
	Type    string `json:"type"`
	Channel string `json:"channel,omitempty"`
	Data    map[string]any `json:"data,omitempty"`
}

// KYCUpdateData represents KYC status update data
type KYCUpdateData struct {
	ProfileID string `json:"profile_id"`
	Status    string `json:"status"`
	RiskLevel string `json:"risk_level"`
	Tier      int    `json:"verification_level"`
}

// PromotionUpdateData represents promotion status update data
type PromotionUpdateData struct {
	RequestID      string  `json:"request_id"`
	Status         string  `json:"status"`
	WalletAddress  *string `json:"wallet_address,omitempty"`
	CapitalAmount  *float64 `json:"capital_amount,omitempty"`
}

// WalletUpdateData represents wallet event data
type WalletUpdateData struct {
	WalletID string `json:"wallet_id"`
	Action   string `json:"action"` // "linked", "unlinked", "set_primary"
	ChainID  int    `json:"chain_id,omitempty"`
	Address  string `json:"address,omitempty"`
}

// ProfileUpdateData represents profile update data
type ProfileUpdateData struct {
	UserID   string `json:"user_id"`
	Username string `json:"username,omitempty"`
	Status   string `json:"status,omitempty"`
}

// EnrollmentUpdateData represents enrollment event data
type EnrollmentUpdateData struct {
	EnrollmentID string `json:"enrollment_id"`
	ProgramCode  string `json:"program_code"`
	Status       string `json:"status"`
}
