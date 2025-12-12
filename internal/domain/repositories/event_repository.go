package repositories

import (
	"context"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/google/uuid"
)

// EventRepository defines the interface for event/audit data access
type EventRepository interface {
	// User Flags
	CreateFlag(ctx context.Context, flag *models.UserFlag) error
	GetFlagByID(ctx context.Context, id uuid.UUID) (*models.UserFlag, error)
	GetUserFlags(ctx context.Context, userID uuid.UUID, status *models.UserFlagStatus) ([]*models.UserFlag, error)
	ListOpenFlags(ctx context.Context, severity *models.UserFlagSeverity, limit, offset int) ([]*models.UserFlag, int, error)
	UpdateFlagStatus(ctx context.Context, id uuid.UUID, status models.UserFlagStatus, resolvedByUserID uuid.UUID, resolutionNotes *string) error

	// Internal Events (Audit Log)
	RecordEvent(ctx context.Context, event *models.InternalEvent) error
	GetEventsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.InternalEvent, int, error)
	GetEventsByActor(ctx context.Context, actorUserID uuid.UUID, limit, offset int) ([]*models.InternalEvent, int, error)
	GetEventsByType(ctx context.Context, eventType models.InternalEventType, limit, offset int) ([]*models.InternalEvent, int, error)
	GetEventsByAggregate(ctx context.Context, aggregateType, aggregateID string, limit, offset int) ([]*models.InternalEvent, int, error)
}
