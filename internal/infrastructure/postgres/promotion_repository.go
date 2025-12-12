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

// PromotionRepository implements the repositories.PromotionRepository interface
type PromotionRepository struct {
	db *pgxpool.Pool
}

// NewPromotionRepository creates a new PromotionRepository
func NewPromotionRepository(db *pgxpool.Pool) repositories.PromotionRepository {
	return &PromotionRepository{db: db}
}

// CreatePromotionRequest creates a new promotion request
func (r *PromotionRepository) CreatePromotionRequest(ctx context.Context, req *models.PromotionRequest) error {
	query := `
		INSERT INTO promotion_requests (
			id, user_id, from_enrollment_id, from_trader_account_id, to_program_id,
			status, kyc_verified, risk_approved, smart_wallet_address, smart_wallet_tx_hash,
			capital_allocated_amount, capital_allocated_tx_hash, approved_by_user_id,
			approved_at, rejected_reason, created_at, completed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`

	_, err := r.db.Exec(ctx, query,
		req.ID,
		req.UserID,
		req.FromEnrollmentID,
		req.FromTraderAccountID,
		req.ToProgramID,
		req.Status,
		req.KYCVerified,
		req.RiskApproved,
		req.SmartWalletAddress,
		req.SmartWalletTxHash,
		req.CapitalAllocatedAmount,
		req.CapitalAllocatedTxHash,
		req.ApprovedByUserID,
		req.ApprovedAt,
		req.RejectedReason,
		req.CreatedAt,
		req.CompletedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create promotion request: %w", err)
	}

	return nil
}

// GetPromotionByID retrieves a promotion request by ID
func (r *PromotionRepository) GetPromotionByID(ctx context.Context, id uuid.UUID) (*models.PromotionRequest, error) {
	query := `
		SELECT id, user_id, from_enrollment_id, from_trader_account_id, to_program_id,
		       status, kyc_verified, risk_approved, smart_wallet_address, smart_wallet_tx_hash,
		       capital_allocated_amount, capital_allocated_tx_hash, approved_by_user_id,
		       approved_at, rejected_reason, created_at, completed_at
		FROM promotion_requests
		WHERE id = $1
	`

	var req models.PromotionRequest
	err := r.db.QueryRow(ctx, query, id).Scan(
		&req.ID,
		&req.UserID,
		&req.FromEnrollmentID,
		&req.FromTraderAccountID,
		&req.ToProgramID,
		&req.Status,
		&req.KYCVerified,
		&req.RiskApproved,
		&req.SmartWalletAddress,
		&req.SmartWalletTxHash,
		&req.CapitalAllocatedAmount,
		&req.CapitalAllocatedTxHash,
		&req.ApprovedByUserID,
		&req.ApprovedAt,
		&req.RejectedReason,
		&req.CreatedAt,
		&req.CompletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("promotion request not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get promotion request: %w", err)
	}

	return &req, nil
}

// GetUserPromotions retrieves all promotion requests for a user
func (r *PromotionRepository) GetUserPromotions(ctx context.Context, userID uuid.UUID) ([]*models.PromotionRequest, error) {
	query := `
		SELECT id, user_id, from_enrollment_id, from_trader_account_id, to_program_id,
		       status, kyc_verified, risk_approved, smart_wallet_address, smart_wallet_tx_hash,
		       capital_allocated_amount, capital_allocated_tx_hash, approved_by_user_id,
		       approved_at, rejected_reason, created_at, completed_at
		FROM promotion_requests
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user promotions: %w", err)
	}
	defer rows.Close()

	var requests []*models.PromotionRequest
	for rows.Next() {
		var req models.PromotionRequest
		err := rows.Scan(
			&req.ID,
			&req.UserID,
			&req.FromEnrollmentID,
			&req.FromTraderAccountID,
			&req.ToProgramID,
			&req.Status,
			&req.KYCVerified,
			&req.RiskApproved,
			&req.SmartWalletAddress,
			&req.SmartWalletTxHash,
			&req.CapitalAllocatedAmount,
			&req.CapitalAllocatedTxHash,
			&req.ApprovedByUserID,
			&req.ApprovedAt,
			&req.RejectedReason,
			&req.CreatedAt,
			&req.CompletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan promotion request: %w", err)
		}
		requests = append(requests, &req)
	}

	return requests, nil
}

// ListPendingPromotions retrieves pending promotion requests with pagination
func (r *PromotionRepository) ListPendingPromotions(ctx context.Context, limit, offset int) ([]*models.PromotionRequest, int, error) {
	// Get total count
	var total int
	countQuery := `
		SELECT COUNT(*) 
		FROM promotion_requests
		WHERE status NOT IN ('COMPLETED', 'REJECTED')
	`
	err := r.db.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count pending promotions: %w", err)
	}

	// Get paginated results
	query := `
		SELECT id, user_id, from_enrollment_id, from_trader_account_id, to_program_id,
		       status, kyc_verified, risk_approved, smart_wallet_address, smart_wallet_tx_hash,
		       capital_allocated_amount, capital_allocated_tx_hash, approved_by_user_id,
		       approved_at, rejected_reason, created_at, completed_at
		FROM promotion_requests
		WHERE status NOT IN ('COMPLETED', 'REJECTED')
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list pending promotions: %w", err)
	}
	defer rows.Close()

	var requests []*models.PromotionRequest
	for rows.Next() {
		var req models.PromotionRequest
		err := rows.Scan(
			&req.ID,
			&req.UserID,
			&req.FromEnrollmentID,
			&req.FromTraderAccountID,
			&req.ToProgramID,
			&req.Status,
			&req.KYCVerified,
			&req.RiskApproved,
			&req.SmartWalletAddress,
			&req.SmartWalletTxHash,
			&req.CapitalAllocatedAmount,
			&req.CapitalAllocatedTxHash,
			&req.ApprovedByUserID,
			&req.ApprovedAt,
			&req.RejectedReason,
			&req.CreatedAt,
			&req.CompletedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan promotion request: %w", err)
		}
		requests = append(requests, &req)
	}

	return requests, total, nil
}

// UpdatePromotionStatus updates a promotion request's status
func (r *PromotionRepository) UpdatePromotionStatus(ctx context.Context, id uuid.UUID, status models.PromotionStatus) error {
	query := `
		UPDATE promotion_requests
		SET status = $2
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("failed to update promotion status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("promotion request not found")
	}

	return nil
}

// UpdatePromotion updates a promotion request
func (r *PromotionRepository) UpdatePromotion(ctx context.Context, req *models.PromotionRequest) error {
	query := `
		UPDATE promotion_requests
		SET status = $2, kyc_verified = $3, risk_approved = $4,
		    smart_wallet_address = $5, smart_wallet_tx_hash = $6,
		    capital_allocated_amount = $7, capital_allocated_tx_hash = $8,
		    approved_by_user_id = $9, approved_at = $10,
		    rejected_reason = $11, completed_at = $12
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		req.ID,
		req.Status,
		req.KYCVerified,
		req.RiskApproved,
		req.SmartWalletAddress,
		req.SmartWalletTxHash,
		req.CapitalAllocatedAmount,
		req.CapitalAllocatedTxHash,
		req.ApprovedByUserID,
		req.ApprovedAt,
		req.RejectedReason,
		req.CompletedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update promotion request: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("promotion request not found")
	}

	return nil
}

// CreateRiskProfile creates a new risk profile
func (r *PromotionRepository) CreateRiskProfile(ctx context.Context, profile *models.RiskProfile) error {
	query := `
		INSERT INTO risk_profiles (id, user_id, base_risk_level, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.Exec(ctx, query,
		profile.ID,
		profile.UserID,
		profile.BaseRiskLevel,
		profile.Notes,
		profile.CreatedAt,
		profile.UpdatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("risk profile already exists: %w", err)
		}
		return fmt.Errorf("failed to create risk profile: %w", err)
	}

	return nil
}

// GetRiskProfile retrieves a risk profile by user ID
func (r *PromotionRepository) GetRiskProfile(ctx context.Context, userID uuid.UUID) (*models.RiskProfile, error) {
	query := `
		SELECT id, user_id, base_risk_level, notes, created_at, updated_at
		FROM risk_profiles
		WHERE user_id = $1
	`

	var profile models.RiskProfile
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.BaseRiskLevel,
		&profile.Notes,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("risk profile not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get risk profile: %w", err)
	}

	return &profile, nil
}

// UpdateRiskProfile updates a risk profile
func (r *PromotionRepository) UpdateRiskProfile(ctx context.Context, profile *models.RiskProfile) error {
	query := `
		UPDATE risk_profiles
		SET base_risk_level = $2, notes = $3, updated_at = $4
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		profile.ID,
		profile.BaseRiskLevel,
		profile.Notes,
		profile.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update risk profile: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("risk profile not found")
	}

	return nil
}

// CreateRiskOverride creates a new risk override
func (r *PromotionRepository) CreateRiskOverride(ctx context.Context, override *models.RiskOverride) error {
	query := `
		INSERT INTO risk_overrides (
			id, user_id, prop_program_id, max_leverage, max_concurrent_positions,
			max_notional, effective_from, effective_to, reason, created_by_user_id, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.Exec(ctx, query,
		override.ID,
		override.UserID,
		override.PropProgramID,
		override.MaxLeverage,
		override.MaxConcurrentPositions,
		override.MaxNotional,
		override.EffectiveFrom,
		override.EffectiveTo,
		override.Reason,
		override.CreatedByUserID,
		override.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create risk override: %w", err)
	}

	return nil
}

// GetActiveRiskOverrides retrieves active risk overrides for a user
func (r *PromotionRepository) GetActiveRiskOverrides(ctx context.Context, userID uuid.UUID, programID *uuid.UUID) ([]*models.RiskOverride, error) {
	query := `
		SELECT id, user_id, prop_program_id, max_leverage, max_concurrent_positions,
		       max_notional, effective_from, effective_to, reason, created_by_user_id, created_at
		FROM risk_overrides
		WHERE user_id = $1
		  AND ($2::UUID IS NULL OR prop_program_id = $2)
		  AND effective_from <= NOW()
		  AND (effective_to IS NULL OR effective_to > NOW())
		ORDER BY effective_from DESC
	`

	rows, err := r.db.Query(ctx, query, userID, programID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active risk overrides: %w", err)
	}
	defer rows.Close()

	var overrides []*models.RiskOverride
	for rows.Next() {
		var override models.RiskOverride
		err := rows.Scan(
			&override.ID,
			&override.UserID,
			&override.PropProgramID,
			&override.MaxLeverage,
			&override.MaxConcurrentPositions,
			&override.MaxNotional,
			&override.EffectiveFrom,
			&override.EffectiveTo,
			&override.Reason,
			&override.CreatedByUserID,
			&override.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan risk override: %w", err)
		}
		overrides = append(overrides, &override)
	}

	return overrides, nil
}

// GetRiskOverrideHistory retrieves all risk overrides for a user
func (r *PromotionRepository) GetRiskOverrideHistory(ctx context.Context, userID uuid.UUID) ([]*models.RiskOverride, error) {
	query := `
		SELECT id, user_id, prop_program_id, max_leverage, max_concurrent_positions,
		       max_notional, effective_from, effective_to, reason, created_by_user_id, created_at
		FROM risk_overrides
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get risk override history: %w", err)
	}
	defer rows.Close()

	var overrides []*models.RiskOverride
	for rows.Next() {
		var override models.RiskOverride
		err := rows.Scan(
			&override.ID,
			&override.UserID,
			&override.PropProgramID,
			&override.MaxLeverage,
			&override.MaxConcurrentPositions,
			&override.MaxNotional,
			&override.EffectiveFrom,
			&override.EffectiveTo,
			&override.Reason,
			&override.CreatedByUserID,
			&override.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan risk override: %w", err)
		}
		overrides = append(overrides, &override)
	}

	return overrides, nil
}
