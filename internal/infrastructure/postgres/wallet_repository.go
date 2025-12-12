package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/chainflow/accountmanager/internal/domain/repositories"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WalletRepository implements the repositories.WalletRepository interface
type WalletRepository struct {
	db *pgxpool.Pool
}

// NewWalletRepository creates a new WalletRepository
func NewWalletRepository(db *pgxpool.Pool) repositories.WalletRepository {
	return &WalletRepository{db: db}
}

// LinkWallet links a wallet to a user
func (r *WalletRepository) LinkWallet(ctx context.Context, wallet *models.UserWallet) error {
	query := `
		INSERT INTO user_wallets (id, user_id, chain_id, wallet_address, is_primary, label, created_at, last_seen_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(ctx, query,
		wallet.ID,
		wallet.UserID,
		wallet.ChainID,
		wallet.WalletAddress,
		wallet.IsPrimary,
		wallet.Label,
		wallet.CreatedAt,
		wallet.LastSeenAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("wallet already linked: %w", err)
		}
		return fmt.Errorf("failed to link wallet: %w", err)
	}

	return nil
}

// GetWalletByID retrieves a wallet by ID
func (r *WalletRepository) GetWalletByID(ctx context.Context, id uuid.UUID) (*models.UserWallet, error) {
	query := `
		SELECT id, user_id, chain_id, wallet_address, is_primary, label, created_at, last_seen_at
		FROM user_wallets
		WHERE id = $1
	`

	var wallet models.UserWallet
	err := r.db.QueryRow(ctx, query, id).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.ChainID,
		&wallet.WalletAddress,
		&wallet.IsPrimary,
		&wallet.Label,
		&wallet.CreatedAt,
		&wallet.LastSeenAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("wallet not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return &wallet, nil
}

// GetWalletByAddress retrieves a wallet by chain ID and address
func (r *WalletRepository) GetWalletByAddress(ctx context.Context, chainID int, address string) (*models.UserWallet, error) {
	query := `
		SELECT id, user_id, chain_id, wallet_address, is_primary, label, created_at, last_seen_at
		FROM user_wallets
		WHERE chain_id = $1 AND wallet_address = $2
	`

	var wallet models.UserWallet
	err := r.db.QueryRow(ctx, query, chainID, address).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.ChainID,
		&wallet.WalletAddress,
		&wallet.IsPrimary,
		&wallet.Label,
		&wallet.CreatedAt,
		&wallet.LastSeenAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("wallet not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return &wallet, nil
}

// GetUserWallets retrieves all wallets for a user
func (r *WalletRepository) GetUserWallets(ctx context.Context, userID uuid.UUID) ([]*models.UserWallet, error) {
	query := `
		SELECT id, user_id, chain_id, wallet_address, is_primary, label, created_at, last_seen_at
		FROM user_wallets
		WHERE user_id = $1
		ORDER BY is_primary DESC, created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user wallets: %w", err)
	}
	defer rows.Close()

	var wallets []*models.UserWallet
	for rows.Next() {
		var wallet models.UserWallet
		err := rows.Scan(
			&wallet.ID,
			&wallet.UserID,
			&wallet.ChainID,
			&wallet.WalletAddress,
			&wallet.IsPrimary,
			&wallet.Label,
			&wallet.CreatedAt,
			&wallet.LastSeenAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan wallet: %w", err)
		}
		wallets = append(wallets, &wallet)
	}

	return wallets, nil
}

// GetPrimaryWallet retrieves the primary wallet for a user
func (r *WalletRepository) GetPrimaryWallet(ctx context.Context, userID uuid.UUID) (*models.UserWallet, error) {
	query := `
		SELECT id, user_id, chain_id, wallet_address, is_primary, label, created_at, last_seen_at
		FROM user_wallets
		WHERE user_id = $1 AND is_primary = TRUE
	`

	var wallet models.UserWallet
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.ChainID,
		&wallet.WalletAddress,
		&wallet.IsPrimary,
		&wallet.Label,
		&wallet.CreatedAt,
		&wallet.LastSeenAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("primary wallet not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get primary wallet: %w", err)
	}

	return &wallet, nil
}

// SetPrimaryWallet sets a wallet as primary (unsets others)
func (r *WalletRepository) SetPrimaryWallet(ctx context.Context, userID uuid.UUID, walletID uuid.UUID) error {
	// Use transaction to ensure atomicity
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Unset all primary wallets for user
	_, err = tx.Exec(ctx, `UPDATE user_wallets SET is_primary = FALSE WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("failed to unset primary wallets: %w", err)
	}

	// Set new primary wallet
	result, err := tx.Exec(ctx, `UPDATE user_wallets SET is_primary = TRUE WHERE id = $1 AND user_id = $2`, walletID, userID)
	if err != nil {
		return fmt.Errorf("failed to set primary wallet: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("wallet not found or does not belong to user")
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// UnlinkWallet removes a wallet
func (r *WalletRepository) UnlinkWallet(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM user_wallets WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to unlink wallet: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("wallet not found")
	}

	return nil
}

// UpdateLastSeen updates the last seen timestamp
func (r *WalletRepository) UpdateLastSeen(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE user_wallets SET last_seen_at = NOW() WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to update last seen: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("wallet not found")
	}

	return nil
}

// LinkTraderAccount links a trader account to a user
func (r *WalletRepository) LinkTraderAccount(ctx context.Context, uta *models.UserTraderAccount) error {
	query := `
		INSERT INTO user_trader_accounts (id, user_id, trader_account_id, relationship_type, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(ctx, query,
		uta.ID,
		uta.UserID,
		uta.TraderAccountID,
		uta.RelationshipType,
		uta.CreatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("trader account already linked: %w", err)
		}
		return fmt.Errorf("failed to link trader account: %w", err)
	}

	return nil
}

// GetUserTraderAccounts retrieves all trader accounts for a user
func (r *WalletRepository) GetUserTraderAccounts(ctx context.Context, userID uuid.UUID) ([]*models.UserTraderAccount, error) {
	query := `
		SELECT id, user_id, trader_account_id, relationship_type, created_at
		FROM user_trader_accounts
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user trader accounts: %w", err)
	}
	defer rows.Close()

	var accounts []*models.UserTraderAccount
	for rows.Next() {
		var account models.UserTraderAccount
		err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.TraderAccountID,
			&account.RelationshipType,
			&account.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan trader account: %w", err)
		}
		accounts = append(accounts, &account)
	}

	return accounts, nil
}

// GetTraderAccountUsers retrieves all users linked to a trader account
func (r *WalletRepository) GetTraderAccountUsers(ctx context.Context, traderAccountID uuid.UUID) ([]*models.UserTraderAccount, error) {
	query := `
		SELECT id, user_id, trader_account_id, relationship_type, created_at
		FROM user_trader_accounts
		WHERE trader_account_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, traderAccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trader account users: %w", err)
	}
	defer rows.Close()

	var accounts []*models.UserTraderAccount
	for rows.Next() {
		var account models.UserTraderAccount
		err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.TraderAccountID,
			&account.RelationshipType,
			&account.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user trader account: %w", err)
		}
		accounts = append(accounts, &account)
	}

	return accounts, nil
}

// UnlinkTraderAccount removes a trader account link
func (r *WalletRepository) UnlinkTraderAccount(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM user_trader_accounts WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to unlink trader account: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("trader account link not found")
	}

	return nil
}
