package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/chainflow/accountmanager/internal/domain/repositories"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository implements the repositories.UserRepository interface
type UserRepository struct {
	db *pgxpool.Pool
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *pgxpool.Pool) repositories.UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (id, email, username, status, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		user.ID,
		user.Email,
		user.Username,
		user.Status,
		user.Role,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("user with email or username already exists: %w", err)
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, email, username, status, role, created_at, updated_at, last_login_at
		FROM users
		WHERE id = $1
	`

	var user models.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Status,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, email, username, status, role, created_at, updated_at, last_login_at
		FROM users
		WHERE email = $1
	`

	var user models.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Status,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// GetByUsername retrieves a user by username
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT id, email, username, status, role, created_at, updated_at, last_login_at
		FROM users
		WHERE username = $1
	`

	var user models.User
	err := r.db.QueryRow(ctx, query, username).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Status,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// Update updates a user
func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users
		SET email = $2, username = $3, status = $4, role = $5, updated_at = $6
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		user.ID,
		user.Email,
		user.Username,
		user.Status,
		user.Role,
		user.UpdatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("email or username already exists: %w", err)
		}
		return fmt.Errorf("failed to update user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// Delete deletes a user (CASCADE will handle related records)
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// List retrieves users with pagination
func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]*models.User, int, error) {
	// Get total count
	var total int
	countQuery := `SELECT COUNT(*) FROM users WHERE status != 'DELETED'`
	err := r.db.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// Get paginated results
	query := `
		SELECT id, email, username, status, role, created_at, updated_at, last_login_at
		FROM users
		WHERE status != 'DELETED'
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Username,
			&user.Status,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.LastLoginAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &user)
	}

	return users, total, nil
}

// GetAuthProviders retrieves all auth providers
func (r *UserRepository) GetAuthProviders(ctx context.Context) ([]*models.AuthProvider, error) {
	query := `
		SELECT id, provider_type, display_name, is_enabled, created_at
		FROM auth_providers
		ORDER BY id
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get auth providers: %w", err)
	}
	defer rows.Close()

	var providers []*models.AuthProvider
	for rows.Next() {
		var provider models.AuthProvider
		err := rows.Scan(
			&provider.ID,
			&provider.Type,
			&provider.DisplayName,
			&provider.IsEnabled,
			&provider.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan auth provider: %w", err)
		}
		providers = append(providers, &provider)
	}

	return providers, nil
}

// GetAuthProviderByType retrieves an auth provider by type
func (r *UserRepository) GetAuthProviderByType(ctx context.Context, providerType models.AuthProviderType) (*models.AuthProvider, error) {
	query := `
		SELECT id, provider_type, display_name, is_enabled, created_at
		FROM auth_providers
		WHERE provider_type = $1
	`

	var provider models.AuthProvider
	err := r.db.QueryRow(ctx, query, providerType).Scan(
		&provider.ID,
		&provider.Type,
		&provider.DisplayName,
		&provider.IsEnabled,
		&provider.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("auth provider not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get auth provider: %w", err)
	}

	return &provider, nil
}

// LinkAuthProvider links a user to an auth provider
func (r *UserRepository) LinkAuthProvider(ctx context.Context, uap *models.UserAuthProvider) error {
	query := `
		INSERT INTO user_auth_providers (id, user_id, auth_provider_id, external_id, credential_data, is_primary, created_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(ctx, query,
		uap.ID,
		uap.UserID,
		uap.AuthProviderID,
		uap.ExternalID,
		uap.CredentialData,
		uap.IsPrimary,
		uap.CreatedAt,
		uap.LastUsedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("auth provider already linked: %w", err)
		}
		return fmt.Errorf("failed to link auth provider: %w", err)
	}

	return nil
}

// GetUserAuthProviders retrieves all auth providers for a user
func (r *UserRepository) GetUserAuthProviders(ctx context.Context, userID uuid.UUID) ([]*models.UserAuthProvider, error) {
	query := `
		SELECT id, user_id, auth_provider_id, external_id, credential_data, is_primary, created_at, last_used_at
		FROM user_auth_providers
		WHERE user_id = $1
		ORDER BY is_primary DESC, created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user auth providers: %w", err)
	}
	defer rows.Close()

	var providers []*models.UserAuthProvider
	for rows.Next() {
		var provider models.UserAuthProvider
		err := rows.Scan(
			&provider.ID,
			&provider.UserID,
			&provider.AuthProviderID,
			&provider.ExternalID,
			&provider.CredentialData,
			&provider.IsPrimary,
			&provider.CreatedAt,
			&provider.LastUsedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user auth provider: %w", err)
		}
		providers = append(providers, &provider)
	}

	return providers, nil
}

// GetUserByAuthProvider retrieves a user by their auth provider
func (r *UserRepository) GetUserByAuthProvider(ctx context.Context, authProviderID int, externalID string) (*models.User, error) {
	query := `
		SELECT u.id, u.email, u.username, u.status, u.role, u.created_at, u.updated_at, u.last_login_at
		FROM users u
		JOIN user_auth_providers uap ON uap.user_id = u.id
		WHERE uap.auth_provider_id = $1 AND uap.external_id = $2
	`

	var user models.User
	err := r.db.QueryRow(ctx, query, authProviderID, externalID).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Status,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get user by auth provider: %w", err)
	}

	return &user, nil
}

// UnlinkAuthProvider unlinks an auth provider from a user
func (r *UserRepository) UnlinkAuthProvider(ctx context.Context, userID uuid.UUID, authProviderID int) error {
	query := `DELETE FROM user_auth_providers WHERE user_id = $1 AND auth_provider_id = $2`

	result, err := r.db.Exec(ctx, query, userID, authProviderID)
	if err != nil {
		return fmt.Errorf("failed to unlink auth provider: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("auth provider link not found")
	}

	return nil
}

// GetPreferences retrieves user preferences
func (r *UserRepository) GetPreferences(ctx context.Context, userID uuid.UUID) (*models.UserPreferences, error) {
	query := `
		SELECT id, user_id, notification_email, notification_push, notification_sms,
		       theme, language, timezone, preferences_json, created_at, updated_at
		FROM user_preferences
		WHERE user_id = $1
	`

	var prefs models.UserPreferences
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&prefs.ID,
		&prefs.UserID,
		&prefs.NotificationEmail,
		&prefs.NotificationPush,
		&prefs.NotificationSMS,
		&prefs.Theme,
		&prefs.Language,
		&prefs.Timezone,
		&prefs.PreferencesJSON,
		&prefs.CreatedAt,
		&prefs.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("preferences not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get preferences: %w", err)
	}

	return &prefs, nil
}

// UpsertPreferences creates or updates user preferences
func (r *UserRepository) UpsertPreferences(ctx context.Context, prefs *models.UserPreferences) error {
	query := `
		INSERT INTO user_preferences (id, user_id, notification_email, notification_push, notification_sms,
		                              theme, language, timezone, preferences_json, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (user_id) DO UPDATE SET
		    notification_email = EXCLUDED.notification_email,
		    notification_push = EXCLUDED.notification_push,
		    notification_sms = EXCLUDED.notification_sms,
		    theme = EXCLUDED.theme,
		    language = EXCLUDED.language,
		    timezone = EXCLUDED.timezone,
		    preferences_json = EXCLUDED.preferences_json,
		    updated_at = EXCLUDED.updated_at
	`

	_, err := r.db.Exec(ctx, query,
		prefs.ID,
		prefs.UserID,
		prefs.NotificationEmail,
		prefs.NotificationPush,
		prefs.NotificationSMS,
		prefs.Theme,
		prefs.Language,
		prefs.Timezone,
		prefs.PreferencesJSON,
		prefs.CreatedAt,
		prefs.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to upsert preferences: %w", err)
	}

	return nil
}

// UpdateStatus updates a user's status
func (r *UserRepository) UpdateStatus(ctx context.Context, userID uuid.UUID, status models.UserStatus) error {
	query := `UPDATE users SET status = $2, updated_at = NOW() WHERE id = $1`

	result, err := r.db.Exec(ctx, query, userID, status)
	if err != nil {
		return fmt.Errorf("failed to update user status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// UpdateLastLogin updates the last login timestamp
func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE users SET last_login_at = NOW(), updated_at = NOW() WHERE id = $1`

	result, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// isUniqueViolation checks if error is a unique constraint violation
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505" // unique_violation
	}
	return false
}
