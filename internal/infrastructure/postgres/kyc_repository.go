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

// KYCRepository implements the repositories.KYCRepository interface
type KYCRepository struct {
	db *pgxpool.Pool
}

// NewKYCRepository creates a new KYCRepository
func NewKYCRepository(db *pgxpool.Pool) repositories.KYCRepository {
	return &KYCRepository{db: db}
}

// GetProviders retrieves all KYC providers
func (r *KYCRepository) GetProviders(ctx context.Context) ([]*models.KYCProvider, error) {
	query := `
		SELECT id, name, code, api_base_url, is_enabled, created_at
		FROM kyc_providers
		ORDER BY id
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get KYC providers: %w", err)
	}
	defer rows.Close()

	var providers []*models.KYCProvider
	for rows.Next() {
		var provider models.KYCProvider
		err := rows.Scan(
			&provider.ID,
			&provider.Name,
			&provider.Code,
			&provider.APIBaseURL,
			&provider.IsEnabled,
			&provider.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan KYC provider: %w", err)
		}
		providers = append(providers, &provider)
	}

	return providers, nil
}

// GetProviderByCode retrieves a KYC provider by code
func (r *KYCRepository) GetProviderByCode(ctx context.Context, code string) (*models.KYCProvider, error) {
	query := `
		SELECT id, name, code, api_base_url, is_enabled, created_at
		FROM kyc_providers
		WHERE code = $1
	`

	var provider models.KYCProvider
	err := r.db.QueryRow(ctx, query, code).Scan(
		&provider.ID,
		&provider.Name,
		&provider.Code,
		&provider.APIBaseURL,
		&provider.IsEnabled,
		&provider.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("KYC provider not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get KYC provider: %w", err)
	}

	return &provider, nil
}

// CreateProfile creates a new KYC profile
func (r *KYCRepository) CreateProfile(ctx context.Context, profile *models.ExternalKYCProfile) error {
	query := `
		INSERT INTO external_kyc_profiles (
			id, user_id, kyc_provider_id, external_ref, status, risk_level, verification_level,
			submitted_at, approved_at, rejected_at, expires_at, last_checked_at, notes, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	_, err := r.db.Exec(ctx, query,
		profile.ID,
		profile.UserID,
		profile.KYCProviderID,
		profile.ExternalRef,
		profile.Status,
		profile.RiskLevel,
		profile.VerificationLevel,
		profile.SubmittedAt,
		profile.ApprovedAt,
		profile.RejectedAt,
		profile.ExpiresAt,
		profile.LastCheckedAt,
		profile.Notes,
		profile.CreatedAt,
		profile.UpdatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("KYC profile already exists: %w", err)
		}
		return fmt.Errorf("failed to create KYC profile: %w", err)
	}

	return nil
}

// GetProfileByID retrieves a KYC profile by ID
func (r *KYCRepository) GetProfileByID(ctx context.Context, id uuid.UUID) (*models.ExternalKYCProfile, error) {
	query := `
		SELECT id, user_id, kyc_provider_id, external_ref, status, risk_level, verification_level,
		       submitted_at, approved_at, rejected_at, expires_at, last_checked_at, notes, created_at, updated_at
		FROM external_kyc_profiles
		WHERE id = $1
	`

	var profile models.ExternalKYCProfile
	err := r.db.QueryRow(ctx, query, id).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.KYCProviderID,
		&profile.ExternalRef,
		&profile.Status,
		&profile.RiskLevel,
		&profile.VerificationLevel,
		&profile.SubmittedAt,
		&profile.ApprovedAt,
		&profile.RejectedAt,
		&profile.ExpiresAt,
		&profile.LastCheckedAt,
		&profile.Notes,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("KYC profile not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get KYC profile: %w", err)
	}

	return &profile, nil
}

// GetProfileByUser retrieves a KYC profile for a user
func (r *KYCRepository) GetProfileByUser(ctx context.Context, userID uuid.UUID) (*models.ExternalKYCProfile, error) {
	query := `
		SELECT id, user_id, kyc_provider_id, external_ref, status, risk_level, verification_level,
		       submitted_at, approved_at, rejected_at, expires_at, last_checked_at, notes, created_at, updated_at
		FROM external_kyc_profiles
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	var profile models.ExternalKYCProfile
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.KYCProviderID,
		&profile.ExternalRef,
		&profile.Status,
		&profile.RiskLevel,
		&profile.VerificationLevel,
		&profile.SubmittedAt,
		&profile.ApprovedAt,
		&profile.RejectedAt,
		&profile.ExpiresAt,
		&profile.LastCheckedAt,
		&profile.Notes,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("KYC profile not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get KYC profile: %w", err)
	}

	return &profile, nil
}

// GetProfileByExternalRef retrieves a KYC profile by external reference
func (r *KYCRepository) GetProfileByExternalRef(ctx context.Context, providerID int, externalRef string) (*models.ExternalKYCProfile, error) {
	query := `
		SELECT id, user_id, kyc_provider_id, external_ref, status, risk_level, verification_level,
		       submitted_at, approved_at, rejected_at, expires_at, last_checked_at, notes, created_at, updated_at
		FROM external_kyc_profiles
		WHERE kyc_provider_id = $1 AND external_ref = $2
	`

	var profile models.ExternalKYCProfile
	err := r.db.QueryRow(ctx, query, providerID, externalRef).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.KYCProviderID,
		&profile.ExternalRef,
		&profile.Status,
		&profile.RiskLevel,
		&profile.VerificationLevel,
		&profile.SubmittedAt,
		&profile.ApprovedAt,
		&profile.RejectedAt,
		&profile.ExpiresAt,
		&profile.LastCheckedAt,
		&profile.Notes,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("KYC profile not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get KYC profile: %w", err)
	}

	return &profile, nil
}

// UpdateProfile updates a KYC profile
func (r *KYCRepository) UpdateProfile(ctx context.Context, profile *models.ExternalKYCProfile) error {
	query := `
		UPDATE external_kyc_profiles
		SET status = $2, risk_level = $3, verification_level = $4,
		    submitted_at = $5, approved_at = $6, rejected_at = $7, expires_at = $8,
		    last_checked_at = $9, notes = $10, updated_at = $11
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		profile.ID,
		profile.Status,
		profile.RiskLevel,
		profile.VerificationLevel,
		profile.SubmittedAt,
		profile.ApprovedAt,
		profile.RejectedAt,
		profile.ExpiresAt,
		profile.LastCheckedAt,
		profile.Notes,
		profile.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update KYC profile: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("KYC profile not found")
	}

	return nil
}

// UpdateStatus updates KYC status, risk level, and verification level
func (r *KYCRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.KYCStatus, riskLevel models.KYCRiskLevel, verificationLevel int) error {
	query := `
		UPDATE external_kyc_profiles
		SET status = $2, risk_level = $3, verification_level = $4, last_checked_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id, status, riskLevel, verificationLevel)
	if err != nil {
		return fmt.Errorf("failed to update KYC status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("KYC profile not found")
	}

	return nil
}
