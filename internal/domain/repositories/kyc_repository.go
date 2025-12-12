package repositories

import (
	"context"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/google/uuid"
)

// KYCRepository defines the interface for KYC data access
type KYCRepository interface {
	// KYC Providers
	GetProviders(ctx context.Context) ([]*models.KYCProvider, error)
	GetProviderByCode(ctx context.Context, code string) (*models.KYCProvider, error)

	// External KYC Profiles
	CreateProfile(ctx context.Context, profile *models.ExternalKYCProfile) error
	GetProfileByID(ctx context.Context, id uuid.UUID) (*models.ExternalKYCProfile, error)
	GetProfileByUser(ctx context.Context, userID uuid.UUID) (*models.ExternalKYCProfile, error)
	GetProfileByExternalRef(ctx context.Context, providerID int, externalRef string) (*models.ExternalKYCProfile, error)
	UpdateProfile(ctx context.Context, profile *models.ExternalKYCProfile) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.KYCStatus, riskLevel models.KYCRiskLevel, verificationLevel int) error
}
