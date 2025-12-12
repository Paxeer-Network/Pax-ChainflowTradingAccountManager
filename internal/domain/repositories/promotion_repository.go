package repositories

import (
	"context"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/google/uuid"
)

// PromotionRepository defines the interface for promotion data access
type PromotionRepository interface {
	// Promotion Requests
	CreatePromotionRequest(ctx context.Context, req *models.PromotionRequest) error
	GetPromotionByID(ctx context.Context, id uuid.UUID) (*models.PromotionRequest, error)
	GetUserPromotions(ctx context.Context, userID uuid.UUID) ([]*models.PromotionRequest, error)
	ListPendingPromotions(ctx context.Context, limit, offset int) ([]*models.PromotionRequest, int, error)
	UpdatePromotionStatus(ctx context.Context, id uuid.UUID, status models.PromotionStatus) error
	UpdatePromotion(ctx context.Context, req *models.PromotionRequest) error

	// Risk Profiles
	CreateRiskProfile(ctx context.Context, profile *models.RiskProfile) error
	GetRiskProfile(ctx context.Context, userID uuid.UUID) (*models.RiskProfile, error)
	UpdateRiskProfile(ctx context.Context, profile *models.RiskProfile) error

	// Risk Overrides
	CreateRiskOverride(ctx context.Context, override *models.RiskOverride) error
	GetActiveRiskOverrides(ctx context.Context, userID uuid.UUID, programID *uuid.UUID) ([]*models.RiskOverride, error)
	GetRiskOverrideHistory(ctx context.Context, userID uuid.UUID) ([]*models.RiskOverride, error)
}
