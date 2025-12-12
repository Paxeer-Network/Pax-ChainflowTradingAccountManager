package websocket

import (
	"time"

	"github.com/google/uuid"
)

// Notifier handles sending notifications to WebSocket clients
type Notifier struct {
	server *Server
}

// NewNotifier creates a new WebSocket notifier
func NewNotifier(server *Server) *Notifier {
	return &Notifier{server: server}
}

// NotifyKYCUpdate sends a KYC status update notification
func (n *Notifier) NotifyKYCUpdate(userID uuid.UUID, profileID string, status string, riskLevel string, tier int) {
	n.server.BroadcastToUser(userID, MessageTypeKYCUpdate, map[string]any{
		"profile_id":         profileID,
		"status":             status,
		"risk_level":         riskLevel,
		"verification_level": tier,
		"timestamp":          time.Now().Format(time.RFC3339),
	})
}

// NotifyPromotionUpdate sends a promotion status update notification
func (n *Notifier) NotifyPromotionUpdate(userID uuid.UUID, requestID string, status string, walletAddress *string, capitalAmount *float64) {
	data := map[string]any{
		"request_id": requestID,
		"status":     status,
		"timestamp":  time.Now().Format(time.RFC3339),
	}

	if walletAddress != nil {
		data["wallet_address"] = *walletAddress
	}
	if capitalAmount != nil {
		data["capital_amount"] = *capitalAmount
	}

	n.server.BroadcastToUser(userID, MessageTypePromotionUpdate, data)
}

// NotifyWalletLinked sends a wallet linked notification
func (n *Notifier) NotifyWalletLinked(userID uuid.UUID, walletID string, chainID int, address string) {
	n.server.BroadcastToUser(userID, MessageTypeWalletUpdate, map[string]any{
		"wallet_id": walletID,
		"action":    "linked",
		"chain_id":  chainID,
		"address":   address,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// NotifyWalletUnlinked sends a wallet unlinked notification
func (n *Notifier) NotifyWalletUnlinked(userID uuid.UUID, walletID string) {
	n.server.BroadcastToUser(userID, MessageTypeWalletUpdate, map[string]any{
		"wallet_id": walletID,
		"action":    "unlinked",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// NotifyWalletPrimaryChanged sends a primary wallet change notification
func (n *Notifier) NotifyWalletPrimaryChanged(userID uuid.UUID, walletID string) {
	n.server.BroadcastToUser(userID, MessageTypeWalletUpdate, map[string]any{
		"wallet_id": walletID,
		"action":    "set_primary",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// NotifyProfileUpdate sends a profile update notification
func (n *Notifier) NotifyProfileUpdate(userID uuid.UUID, username *string, status *string) {
	data := map[string]any{
		"user_id":   userID.String(),
		"timestamp": time.Now().Format(time.RFC3339),
	}

	if username != nil {
		data["username"] = *username
	}
	if status != nil {
		data["status"] = *status
	}

	n.server.BroadcastToUser(userID, MessageTypeProfileUpdate, data)
}

// NotifyEnrollmentUpdate sends an enrollment update notification
func (n *Notifier) NotifyEnrollmentUpdate(userID uuid.UUID, enrollmentID string, programCode string, status string) {
	n.server.BroadcastToUser(userID, MessageTypeEnrollmentUpdate, map[string]any{
		"enrollment_id": enrollmentID,
		"program_code":  programCode,
		"status":        status,
		"timestamp":     time.Now().Format(time.RFC3339),
	})
}
