package repositories

import (
	"context"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/google/uuid"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	// User CRUD
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]*models.User, int, error)

	// Auth Providers
	GetAuthProviders(ctx context.Context) ([]*models.AuthProvider, error)
	GetAuthProviderByType(ctx context.Context, providerType models.AuthProviderType) (*models.AuthProvider, error)
	
	// User Auth Providers
	LinkAuthProvider(ctx context.Context, uap *models.UserAuthProvider) error
	GetUserAuthProviders(ctx context.Context, userID uuid.UUID) ([]*models.UserAuthProvider, error)
	GetUserByAuthProvider(ctx context.Context, authProviderID int, externalID string) (*models.User, error)
	UnlinkAuthProvider(ctx context.Context, userID uuid.UUID, authProviderID int) error

	// Preferences
	GetPreferences(ctx context.Context, userID uuid.UUID) (*models.UserPreferences, error)
	UpsertPreferences(ctx context.Context, prefs *models.UserPreferences) error

	// Status management
	UpdateStatus(ctx context.Context, userID uuid.UUID, status models.UserStatus) error
	UpdateLastLogin(ctx context.Context, userID uuid.UUID) error
}
