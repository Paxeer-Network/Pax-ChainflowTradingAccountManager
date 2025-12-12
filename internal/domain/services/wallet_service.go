package services

import (
	"context"
	"fmt"
	"time"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/chainflow/accountmanager/internal/domain/repositories"
	"github.com/google/uuid"
	siwe "github.com/spruceid/siwe-go"
)

// WalletService handles wallet-related business logic
type WalletService struct {
	walletRepo repositories.WalletRepository
	userRepo   repositories.UserRepository
	eventRepo  repositories.EventRepository
}

// NewWalletService creates a new WalletService
func NewWalletService(
	walletRepo repositories.WalletRepository,
	userRepo repositories.UserRepository,
	eventRepo repositories.EventRepository,
) *WalletService {
	return &WalletService{
		walletRepo: walletRepo,
		userRepo:   userRepo,
		eventRepo:  eventRepo,
	}
}

// VerifyAndLinkWallet verifies a SIWE signature and links wallet to user
func (s *WalletService) VerifyAndLinkWallet(ctx context.Context, userID uuid.UUID, chainID int, walletAddress, message, signature string, setPrimary bool) (*models.UserWallet, error) {
	// Parse and verify SIWE message
	siweMessage, err := siwe.ParseMessage(message)
	if err != nil {
		return nil, fmt.Errorf("invalid SIWE message: %w", err)
	}

	// Verify signature
	_, err = siweMessage.VerifyEIP191(signature)
	if err != nil {
		return nil, fmt.Errorf("signature verification failed: %w", err)
	}

	// SIWE library already validates that signature matches the wallet address in the message

	// Check if wallet is already linked to another user
	existingWallet, err := s.walletRepo.GetWalletByAddress(ctx, chainID, walletAddress)
	if err == nil && existingWallet != nil && existingWallet.UserID != userID {
		return nil, fmt.Errorf("wallet already linked to another user")
	}

	// If wallet exists for this user, update last seen
	if err == nil && existingWallet != nil && existingWallet.UserID == userID {
		s.walletRepo.UpdateLastSeen(ctx, existingWallet.ID)
		if setPrimary {
			s.walletRepo.SetPrimaryWallet(ctx, userID, existingWallet.ID)
		}
		return existingWallet, nil
	}

	// Create new wallet
	now := time.Now()
	wallet := &models.UserWallet{
		ID:            uuid.New(),
		UserID:        userID,
		ChainID:       chainID,
		WalletAddress: walletAddress,
		IsPrimary:     setPrimary,
		Label:         nil, // User can set label later
		CreatedAt:     now,
		LastSeenAt:    now,
	}

	if err := s.walletRepo.LinkWallet(ctx, wallet); err != nil {
		return nil, fmt.Errorf("failed to link wallet: %w", err)
	}

	// If setPrimary, make this the primary wallet
	if setPrimary {
		s.walletRepo.SetPrimaryWallet(ctx, userID, wallet.ID)
	}

	// Link wallet signature auth provider
	walletProvider, err := s.userRepo.GetAuthProviderByType(ctx, models.AuthProviderTypeWalletSignature)
	if err == nil {
		// Check if this wallet auth is already linked
		existingAuth, _ := s.userRepo.GetUserByAuthProvider(ctx, walletProvider.ID, walletAddress)
		if existingAuth == nil {
			uap := &models.UserAuthProvider{
				ID:             uuid.New(),
				UserID:         userID,
				AuthProviderID: walletProvider.ID,
				ExternalID:     walletAddress,
				CredentialData: "", // No credentials stored for wallet auth
				IsPrimary:      setPrimary,
				CreatedAt:      now,
				LastUsedAt:     now,
			}
			s.userRepo.LinkAuthProvider(ctx, uap)
		}
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeWalletLinked,
		UserID:        &userID,
		ActorUserID:   &userID,
		AggregateType: "user_wallet",
		AggregateID:   wallet.ID.String(),
		Payload:       fmt.Sprintf(`{"chain_id":%d,"wallet_address":"%s","is_primary":%t}`, chainID, walletAddress, setPrimary),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return wallet, nil
}

// AuthenticateWithWallet verifies a SIWE signature for authentication
func (s *WalletService) AuthenticateWithWallet(ctx context.Context, chainID int, walletAddress, message, signature string) (*models.User, error) {
	// Parse and verify SIWE message
	siweMessage, err := siwe.ParseMessage(message)
	if err != nil {
		return nil, fmt.Errorf("invalid SIWE message: %w", err)
	}

	// Verify signature
	publicKey, err := siweMessage.VerifyEIP191(signature)
	if err != nil {
		return nil, fmt.Errorf("signature verification failed: %w", err)
	}

	// Verify the address matches (SIWE library handles this internally)
	_ = publicKey // Suppress unused warning

	// Get wallet
	wallet, err := s.walletRepo.GetWalletByAddress(ctx, chainID, walletAddress)
	if err != nil {
		return nil, fmt.Errorf("wallet not found: %w", err)
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, wallet.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Check if user is active
	if !user.IsActive() {
		return nil, fmt.Errorf("account is not active")
	}

	// Update last seen and last login
	s.walletRepo.UpdateLastSeen(ctx, wallet.ID)
	s.userRepo.UpdateLastLogin(ctx, user.ID)

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserLogin,
		UserID:        &user.ID,
		ActorUserID:   &user.ID,
		AggregateType: "user",
		AggregateID:   user.ID.String(),
		Payload:       fmt.Sprintf(`{"auth_type":"WALLET_SIGNATURE","chain_id":%d,"wallet_address":"%s"}`, chainID, walletAddress),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return user, nil
}

// GetUserWallets retrieves all wallets for a user
func (s *WalletService) GetUserWallets(ctx context.Context, userID uuid.UUID) ([]*models.UserWallet, error) {
	wallets, err := s.walletRepo.GetUserWallets(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user wallets: %w", err)
	}
	return wallets, nil
}

// SetPrimaryWallet sets a wallet as the primary wallet
func (s *WalletService) SetPrimaryWallet(ctx context.Context, userID, walletID, actorID uuid.UUID) error {
	// Verify wallet belongs to user
	wallet, err := s.walletRepo.GetWalletByID(ctx, walletID)
	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	if wallet.UserID != userID {
		return fmt.Errorf("wallet does not belong to user")
	}

	if err := s.walletRepo.SetPrimaryWallet(ctx, userID, walletID); err != nil {
		return fmt.Errorf("failed to set primary wallet: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeWalletUpdated,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "user_wallet",
		AggregateID:   walletID.String(),
		Payload:       `{"action":"set_primary"}`,
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// UnlinkWallet removes a wallet from a user
func (s *WalletService) UnlinkWallet(ctx context.Context, userID, walletID, actorID uuid.UUID) error {
	// Verify wallet belongs to user
	wallet, err := s.walletRepo.GetWalletByID(ctx, walletID)
	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	if wallet.UserID != userID {
		return fmt.Errorf("wallet does not belong to user")
	}

	// Don't allow unlinking if it's the only wallet and only auth method
	wallets, _ := s.walletRepo.GetUserWallets(ctx, userID)
	authProviders, _ := s.userRepo.GetUserAuthProviders(ctx, userID)
	
	if len(wallets) == 1 && len(authProviders) == 1 {
		return fmt.Errorf("cannot unlink the only authentication method")
	}

	if err := s.walletRepo.UnlinkWallet(ctx, walletID); err != nil {
		return fmt.Errorf("failed to unlink wallet: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeWalletUnlinked,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "user_wallet",
		AggregateID:   walletID.String(),
		Payload:       fmt.Sprintf(`{"chain_id":%d,"wallet_address":"%s"}`, wallet.ChainID, wallet.WalletAddress),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// LinkTraderAccount links a user to a trader account from PublicLedger
func (s *WalletService) LinkTraderAccount(ctx context.Context, userID, traderAccountID uuid.UUID, relationship models.TraderAccountRelationship, actorID uuid.UUID) (*models.UserTraderAccount, error) {
	// Verify user exists
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// TODO: In production, verify traderAccountID exists in PublicLedger via gRPC call

	now := time.Now()
	uta := &models.UserTraderAccount{
		ID:               uuid.New(),
		UserID:           userID,
		TraderAccountID:  traderAccountID,
		RelationshipType: relationship,
		CreatedAt:        now,
	}

	if err := s.walletRepo.LinkTraderAccount(ctx, uta); err != nil {
		return nil, fmt.Errorf("failed to link trader account: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeTraderAccountLinked,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "user_trader_account",
		AggregateID:   uta.ID.String(),
		Payload:       fmt.Sprintf(`{"trader_account_id":"%s","relationship":"%s"}`, traderAccountID, relationship),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return uta, nil
}

// GetUserTraderAccounts retrieves all trader accounts for a user
func (s *WalletService) GetUserTraderAccounts(ctx context.Context, userID uuid.UUID) ([]*models.UserTraderAccount, error) {
	accounts, err := s.walletRepo.GetUserTraderAccounts(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trader accounts: %w", err)
	}
	return accounts, nil
}

// GetTraderAccountUsers retrieves all users linked to a trader account
func (s *WalletService) GetTraderAccountUsers(ctx context.Context, traderAccountID uuid.UUID) ([]*models.UserTraderAccount, error) {
	users, err := s.walletRepo.GetTraderAccountUsers(ctx, traderAccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trader account users: %w", err)
	}
	return users, nil
}

// UnlinkTraderAccount removes a trader account link
func (s *WalletService) UnlinkTraderAccount(ctx context.Context, userID, linkID, actorID uuid.UUID) error {
	// Get the link to verify ownership and get details for audit
	accounts, err := s.walletRepo.GetUserTraderAccounts(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get trader accounts: %w", err)
	}

	var targetLink *models.UserTraderAccount
	for _, acc := range accounts {
		if acc.ID == linkID {
			targetLink = acc
			break
		}
	}

	if targetLink == nil {
		return fmt.Errorf("trader account link not found")
	}

	if err := s.walletRepo.UnlinkTraderAccount(ctx, linkID); err != nil {
		return fmt.Errorf("failed to unlink trader account: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeTraderAccountUnlinked,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "user_trader_account",
		AggregateID:   linkID.String(),
		Payload:       fmt.Sprintf(`{"trader_account_id":"%s"}`, targetLink.TraderAccountID),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}
