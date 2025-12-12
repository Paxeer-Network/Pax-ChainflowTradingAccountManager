package repositories

import (
	"context"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/google/uuid"
)

// WalletRepository defines the interface for wallet data access
type WalletRepository interface {
	// User Wallets
	LinkWallet(ctx context.Context, wallet *models.UserWallet) error
	GetWalletByID(ctx context.Context, id uuid.UUID) (*models.UserWallet, error)
	GetWalletByAddress(ctx context.Context, chainID int, address string) (*models.UserWallet, error)
	GetUserWallets(ctx context.Context, userID uuid.UUID) ([]*models.UserWallet, error)
	GetPrimaryWallet(ctx context.Context, userID uuid.UUID) (*models.UserWallet, error)
	SetPrimaryWallet(ctx context.Context, userID uuid.UUID, walletID uuid.UUID) error
	UnlinkWallet(ctx context.Context, id uuid.UUID) error
	UpdateLastSeen(ctx context.Context, id uuid.UUID) error

	// Trader Accounts
	LinkTraderAccount(ctx context.Context, uta *models.UserTraderAccount) error
	GetUserTraderAccounts(ctx context.Context, userID uuid.UUID) ([]*models.UserTraderAccount, error)
	GetTraderAccountUsers(ctx context.Context, traderAccountID uuid.UUID) ([]*models.UserTraderAccount, error)
	UnlinkTraderAccount(ctx context.Context, id uuid.UUID) error
}
