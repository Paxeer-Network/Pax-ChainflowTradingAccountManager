package services

import (
	"context"
	"fmt"
	"time"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/chainflow/accountmanager/internal/domain/repositories"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserService handles user-related business logic
type UserService struct {
	userRepo  repositories.UserRepository
	eventRepo repositories.EventRepository
}

// NewUserService creates a new UserService
func NewUserService(
	userRepo repositories.UserRepository,
	eventRepo repositories.EventRepository,
) *UserService {
	return &UserService{
		userRepo:  userRepo,
		eventRepo: eventRepo,
	}
}

// RegisterWithEmail registers a new user with email/password
func (s *UserService) RegisterWithEmail(ctx context.Context, email, username, password string) (*models.User, error) {
	// Check if email already exists
	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	now := time.Now()
	user := &models.User{
		ID:        uuid.New(),
		Email:     &email,
		Username:  username,
		Status:    models.UserStatusActive,
		Role:      models.UserRoleTrader,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Get password auth provider
	passwordProvider, err := s.userRepo.GetAuthProviderByType(ctx, models.AuthProviderTypePassword)
	if err != nil {
		return nil, fmt.Errorf("failed to get password provider: %w", err)
	}

	// Link password auth
	uap := &models.UserAuthProvider{
		ID:             uuid.New(),
		UserID:         user.ID,
		AuthProviderID: passwordProvider.ID,
		ExternalID:     user.ID.String(), // Use user ID as external ID for password auth
		CredentialData: string(hashedPassword),
		IsPrimary:      true,
		CreatedAt:      now,
		LastUsedAt:     now,
	}

	if err := s.userRepo.LinkAuthProvider(ctx, uap); err != nil {
		return nil, fmt.Errorf("failed to link password auth: %w", err)
	}

	// Create default preferences
	prefs := &models.UserPreferences{
		ID:                uuid.New(),
		UserID:            user.ID,
		NotificationEmail: true,
		NotificationPush:  true,
		NotificationSMS:   false,
		Theme:             "dark",
		Language:          "en",
		Timezone:          "UTC",
		PreferencesJSON:   "{}",
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.userRepo.UpsertPreferences(ctx, prefs); err != nil {
		return nil, fmt.Errorf("failed to create preferences: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserRegistered,
		UserID:        &user.ID,
		ActorUserID:   &user.ID,
		AggregateType: "user",
		AggregateID:   user.ID.String(),
		Payload:       fmt.Sprintf(`{"email":"%s","username":"%s","auth_type":"PASSWORD"}`, email, username),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return user, nil
}

// RegisterWithOAuth registers a new user via OAuth provider
func (s *UserService) RegisterWithOAuth(ctx context.Context, providerType models.AuthProviderType, externalID, email, username string) (*models.User, error) {
	// Check if user already exists with this OAuth provider
	provider, err := s.userRepo.GetAuthProviderByType(ctx, providerType)
	if err != nil {
		return nil, fmt.Errorf("failed to get OAuth provider: %w", err)
	}

	existing, err := s.userRepo.GetUserByAuthProvider(ctx, provider.ID, externalID)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("OAuth account already linked to another user")
	}

	// Create user
	now := time.Now()
	user := &models.User{
		ID:        uuid.New(),
		Email:     &email,
		Username:  username,
		Status:    models.UserStatusActive,
		Role:      models.UserRoleTrader,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Link OAuth provider
	uap := &models.UserAuthProvider{
		ID:             uuid.New(),
		UserID:         user.ID,
		AuthProviderID: provider.ID,
		ExternalID:     externalID,
		CredentialData: "", // OAuth tokens stored by provider
		IsPrimary:      true,
		CreatedAt:      now,
		LastUsedAt:     now,
	}

	if err := s.userRepo.LinkAuthProvider(ctx, uap); err != nil {
		return nil, fmt.Errorf("failed to link OAuth provider: %w", err)
	}

	// Create default preferences
	prefs := &models.UserPreferences{
		ID:                uuid.New(),
		UserID:            user.ID,
		NotificationEmail: true,
		NotificationPush:  true,
		NotificationSMS:   false,
		Theme:             "dark",
		Language:          "en",
		Timezone:          "UTC",
		PreferencesJSON:   "{}",
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	s.userRepo.UpsertPreferences(ctx, prefs)

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserRegistered,
		UserID:        &user.ID,
		ActorUserID:   &user.ID,
		AggregateType: "user",
		AggregateID:   user.ID.String(),
		Payload:       fmt.Sprintf(`{"email":"%s","username":"%s","auth_type":"%s","external_id":"%s"}`, email, username, providerType, externalID),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return user, nil
}

// AuthenticateWithPassword authenticates a user with email/password
func (s *UserService) AuthenticateWithPassword(ctx context.Context, email, password string) (*models.User, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive() {
		return nil, fmt.Errorf("account is not active")
	}

	// Get password auth provider
	passwordProvider, err := s.userRepo.GetAuthProviderByType(ctx, models.AuthProviderTypePassword)
	if err != nil {
		return nil, fmt.Errorf("authentication method not available")
	}

	// Get user's auth providers
	authProviders, err := s.userRepo.GetUserAuthProviders(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get auth providers")
	}

	// Find password auth
	var passwordAuth *models.UserAuthProvider
	for _, ap := range authProviders {
		if ap.AuthProviderID == passwordProvider.ID {
			passwordAuth = ap
			break
		}
	}

	if passwordAuth == nil {
		return nil, fmt.Errorf("password authentication not configured")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(passwordAuth.CredentialData), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Update last login
	s.userRepo.UpdateLastLogin(ctx, user.ID)

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserLogin,
		UserID:        &user.ID,
		ActorUserID:   &user.ID,
		AggregateType: "user",
		AggregateID:   user.ID.String(),
		Payload:       fmt.Sprintf(`{"email":"%s","auth_type":"PASSWORD"}`, email),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return user, nil
}

// AuthenticateWithOAuth authenticates a user via OAuth provider
func (s *UserService) AuthenticateWithOAuth(ctx context.Context, providerType models.AuthProviderType, externalID string) (*models.User, error) {
	// Get OAuth provider
	provider, err := s.userRepo.GetAuthProviderByType(ctx, providerType)
	if err != nil {
		return nil, fmt.Errorf("authentication provider not available")
	}

	// Get user by OAuth provider
	user, err := s.userRepo.GetUserByAuthProvider(ctx, provider.ID, externalID)
	if err != nil {
		return nil, fmt.Errorf("user not found for this OAuth account")
	}

	// Check if user is active
	if !user.IsActive() {
		return nil, fmt.Errorf("account is not active")
	}

	// Update last login
	s.userRepo.UpdateLastLogin(ctx, user.ID)

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserLogin,
		UserID:        &user.ID,
		ActorUserID:   &user.ID,
		AggregateType: "user",
		AggregateID:   user.ID.String(),
		Payload:       fmt.Sprintf(`{"auth_type":"%s","external_id":"%s"}`, providerType, externalID),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return user, nil
}

// GetUserProfile retrieves a user's full profile
func (s *UserService) GetUserProfile(ctx context.Context, userID uuid.UUID) (*models.User, []*models.UserAuthProvider, *models.UserPreferences, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get user: %w", err)
	}

	authProviders, err := s.userRepo.GetUserAuthProviders(ctx, userID)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get auth providers: %w", err)
	}

	prefs, err := s.userRepo.GetPreferences(ctx, userID)
	if err != nil {
		// Preferences are optional, create default if not found
		now := time.Now()
		prefs = &models.UserPreferences{
			ID:                uuid.New(),
			UserID:            userID,
			NotificationEmail: true,
			NotificationPush:  true,
			NotificationSMS:   false,
			Theme:             "dark",
			Language:          "en",
			Timezone:          "UTC",
			PreferencesJSON:   "{}",
			CreatedAt:         now,
			UpdatedAt:         now,
		}
		s.userRepo.UpsertPreferences(ctx, prefs)
	}

	return user, authProviders, prefs, nil
}

// UpdateUserProfile updates user information
func (s *UserService) UpdateUserProfile(ctx context.Context, userID uuid.UUID, username *string, actorID uuid.UUID) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if username != nil && *username != user.Username {
		user.Username = *username
	}

	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserUpdated,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "user",
		AggregateID:   userID.String(),
		Payload:       fmt.Sprintf(`{"username":"%s"}`, user.Username),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// UpdateUserPreferences updates user preferences
func (s *UserService) UpdateUserPreferences(ctx context.Context, prefs *models.UserPreferences) error {
	prefs.UpdatedAt = time.Now()

	if err := s.userRepo.UpsertPreferences(ctx, prefs); err != nil {
		return fmt.Errorf("failed to update preferences: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserUpdated,
		UserID:        &prefs.UserID,
		ActorUserID:   &prefs.UserID,
		AggregateType: "user_preferences",
		AggregateID:   prefs.ID.String(),
		Payload:       fmt.Sprintf(`{"theme":"%s","language":"%s","timezone":"%s"}`, prefs.Theme, prefs.Language, prefs.Timezone),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// SuspendUser suspends a user account
func (s *UserService) SuspendUser(ctx context.Context, userID, actorID uuid.UUID, reason string) error {
	if err := s.userRepo.UpdateStatus(ctx, userID, models.UserStatusSuspended); err != nil {
		return fmt.Errorf("failed to suspend user: %w", err)
	}

	// Create user flag
	actorPtr := actorID
	flag := &models.UserFlag{
		ID:              uuid.New(),
		UserID:          userID,
		FlagType:        models.UserFlagTypeManualBan,
		Severity:        models.UserFlagSeverityHigh,
		Status:          models.UserFlagStatusOpen,
		Description:     reason,
		CreatedByUserID: &actorPtr,
		CreatedAt:       time.Now(),
	}
	s.eventRepo.CreateFlag(ctx, flag)

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserSuspended,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "user",
		AggregateID:   userID.String(),
		Payload:       fmt.Sprintf(`{"reason":"%s"}`, reason),
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// ReactivateUser reactivates a suspended user
func (s *UserService) ReactivateUser(ctx context.Context, userID, actorID uuid.UUID) error {
	if err := s.userRepo.UpdateStatus(ctx, userID, models.UserStatusActive); err != nil {
		return fmt.Errorf("failed to reactivate user: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserReactivated,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "user",
		AggregateID:   userID.String(),
		Payload:       `{}`,
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// DeleteUser soft deletes a user
func (s *UserService) DeleteUser(ctx context.Context, userID, actorID uuid.UUID) error {
	if err := s.userRepo.UpdateStatus(ctx, userID, models.UserStatusDeleted); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// Record audit event
	event := &models.InternalEvent{
		EventType:     models.EventTypeUserDeleted,
		UserID:        &userID,
		ActorUserID:   &actorID,
		AggregateType: "user",
		AggregateID:   userID.String(),
		Payload:       `{}`,
		CreatedAt:     time.Now(),
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}

// LinkAdditionalAuthProvider adds another auth method to existing user
func (s *UserService) LinkAdditionalAuthProvider(ctx context.Context, userID uuid.UUID, providerType models.AuthProviderType, externalID string, actorID uuid.UUID) error {
	provider, err := s.userRepo.GetAuthProviderByType(ctx, providerType)
	if err != nil {
		return fmt.Errorf("auth provider not found: %w", err)
	}

	// Check if already linked
	existing, _ := s.userRepo.GetUserByAuthProvider(ctx, provider.ID, externalID)
	if existing != nil && existing.ID != userID {
		return fmt.Errorf("this auth provider is already linked to another user")
	}

	now := time.Now()
	uap := &models.UserAuthProvider{
		ID:             uuid.New(),
		UserID:         userID,
		AuthProviderID: provider.ID,
		ExternalID:     externalID,
		CredentialData: "",
		IsPrimary:      false,
		CreatedAt:      now,
		LastUsedAt:     now,
	}

	if err := s.userRepo.LinkAuthProvider(ctx, uap); err != nil {
		return fmt.Errorf("failed to link auth provider: %w", err)
	}

	// Record audit event
	actorPtr := actorID
	event := &models.InternalEvent{
		EventType:     models.EventTypeAuthProviderLinked,
		UserID:        &userID,
		ActorUserID:   &actorPtr,
		AggregateType: "user_auth_provider",
		AggregateID:   uap.ID.String(),
		Payload:       fmt.Sprintf(`{"provider_type":"%s","external_id":"%s"}`, providerType, externalID),
		CreatedAt:     now,
	}
	s.eventRepo.RecordEvent(ctx, event)

	return nil
}
