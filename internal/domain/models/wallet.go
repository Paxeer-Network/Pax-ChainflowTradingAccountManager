package models

import (
	"time"

	"github.com/google/uuid"
)

// UserWallet represents a wallet address linked to a user
type UserWallet struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"user_id"`
	ChainID       int       `json:"chain_id"`
	WalletAddress string    `json:"wallet_address"`
	IsPrimary     bool      `json:"is_primary"`
	Label         *string   `json:"label,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	LastSeenAt    time.Time `json:"last_seen_at"`
}

// TraderAccountRelationship represents the relationship type
type TraderAccountRelationship string

const (
	RelationshipOwner    TraderAccountRelationship = "OWNER"
	RelationshipDelegate TraderAccountRelationship = "DELEGATE"
	RelationshipViewOnly TraderAccountRelationship = "VIEW_ONLY"
)

// UserTraderAccount links a private user to a public ledger trader account
type UserTraderAccount struct {
	ID               uuid.UUID                 `json:"id"`
	UserID           uuid.UUID                 `json:"user_id"`
	TraderAccountID  uuid.UUID                 `json:"trader_account_id"`
	RelationshipType TraderAccountRelationship `json:"relationship_type"`
	CreatedAt        time.Time                 `json:"created_at"`
}

// IsPrimaryWallet returns true if this is the user's primary wallet
func (w *UserWallet) IsPrimaryWallet() bool {
	return w.IsPrimary
}

// IsOwner returns true if relationship is OWNER
func (uta *UserTraderAccount) IsOwner() bool {
	return uta.RelationshipType == RelationshipOwner
}

// CanTrade returns true if relationship allows trading
func (uta *UserTraderAccount) CanTrade() bool {
	return uta.RelationshipType == RelationshipOwner || uta.RelationshipType == RelationshipDelegate
}
