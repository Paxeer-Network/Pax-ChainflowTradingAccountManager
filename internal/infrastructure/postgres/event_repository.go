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

// EventRepository implements the repositories.EventRepository interface
type EventRepository struct {
	db *pgxpool.Pool
}

// NewEventRepository creates a new EventRepository
func NewEventRepository(db *pgxpool.Pool) repositories.EventRepository {
	return &EventRepository{db: db}
}

// CreateFlag creates a new user flag
func (r *EventRepository) CreateFlag(ctx context.Context, flag *models.UserFlag) error {
	query := `
		INSERT INTO user_flags (id, user_id, flag_type, severity, status, description, resolution_notes, created_by_user_id, resolved_by_user_id, created_at, resolved_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query, flag.ID, flag.UserID, flag.FlagType, flag.Severity, flag.Status, flag.Description, flag.ResolutionNotes, flag.CreatedByUserID, flag.ResolvedByUserID, flag.CreatedAt, flag.ResolvedAt)
	if err != nil {
		return fmt.Errorf("failed to create flag: %w", err)
	}
	return nil
}

// GetFlagByID retrieves a flag by ID
func (r *EventRepository) GetFlagByID(ctx context.Context, id uuid.UUID) (*models.UserFlag, error) {
	query := `SELECT id, user_id, flag_type, severity, status, description, resolution_notes, created_by_user_id, resolved_by_user_id, created_at, resolved_at FROM user_flags WHERE id = $1`
	var flag models.UserFlag
	err := r.db.QueryRow(ctx, query, id).Scan(&flag.ID, &flag.UserID, &flag.FlagType, &flag.Severity, &flag.Status, &flag.Description, &flag.ResolutionNotes, &flag.CreatedByUserID, &flag.ResolvedByUserID, &flag.CreatedAt, &flag.ResolvedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("flag not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get flag: %w", err)
	}
	return &flag, nil
}

// GetUserFlags retrieves flags for a user
func (r *EventRepository) GetUserFlags(ctx context.Context, userID uuid.UUID, status *models.UserFlagStatus) ([]*models.UserFlag, error) {
	query := `SELECT id, user_id, flag_type, severity, status, description, resolution_notes, created_by_user_id, resolved_by_user_id, created_at, resolved_at FROM user_flags WHERE user_id = $1 AND ($2::TEXT IS NULL OR status = $2) ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get user flags: %w", err)
	}
	defer rows.Close()

	var flags []*models.UserFlag
	for rows.Next() {
		var flag models.UserFlag
		if err := rows.Scan(&flag.ID, &flag.UserID, &flag.FlagType, &flag.Severity, &flag.Status, &flag.Description, &flag.ResolutionNotes, &flag.CreatedByUserID, &flag.ResolvedByUserID, &flag.CreatedAt, &flag.ResolvedAt); err != nil {
			return nil, fmt.Errorf("failed to scan flag: %w", err)
		}
		flags = append(flags, &flag)
	}
	return flags, nil
}

// ListOpenFlags retrieves open flags with pagination
func (r *EventRepository) ListOpenFlags(ctx context.Context, severity *models.UserFlagSeverity, limit, offset int) ([]*models.UserFlag, int, error) {
	var total int
	countQuery := `SELECT COUNT(*) FROM user_flags WHERE status IN ('OPEN', 'INVESTIGATING') AND ($1::TEXT IS NULL OR severity = $1)`
	if err := r.db.QueryRow(ctx, countQuery, severity).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count flags: %w", err)
	}

	query := `SELECT id, user_id, flag_type, severity, status, description, resolution_notes, created_by_user_id, resolved_by_user_id, created_at, resolved_at FROM user_flags WHERE status IN ('OPEN', 'INVESTIGATING') AND ($1::TEXT IS NULL OR severity = $1) ORDER BY severity DESC, created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, severity, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list flags: %w", err)
	}
	defer rows.Close()

	var flags []*models.UserFlag
	for rows.Next() {
		var flag models.UserFlag
		if err := rows.Scan(&flag.ID, &flag.UserID, &flag.FlagType, &flag.Severity, &flag.Status, &flag.Description, &flag.ResolutionNotes, &flag.CreatedByUserID, &flag.ResolvedByUserID, &flag.CreatedAt, &flag.ResolvedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan flag: %w", err)
		}
		flags = append(flags, &flag)
	}
	return flags, total, nil
}

// UpdateFlagStatus updates a flag's status
func (r *EventRepository) UpdateFlagStatus(ctx context.Context, id uuid.UUID, status models.UserFlagStatus, resolvedByUserID uuid.UUID, resolutionNotes *string) error {
	query := `UPDATE user_flags SET status = $2, resolved_by_user_id = $3, resolution_notes = $4, resolved_at = NOW() WHERE id = $1`
	result, err := r.db.Exec(ctx, query, id, status, resolvedByUserID, resolutionNotes)
	if err != nil {
		return fmt.Errorf("failed to update flag status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("flag not found")
	}
	return nil
}

// RecordEvent records an internal event
func (r *EventRepository) RecordEvent(ctx context.Context, event *models.InternalEvent) error {
	query := `INSERT INTO internal_events (event_type, user_id, actor_user_id, aggregate_type, aggregate_id, payload, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	err := r.db.QueryRow(ctx, query, event.EventType, event.UserID, event.ActorUserID, event.AggregateType, event.AggregateID, event.Payload, event.CreatedAt).Scan(&event.ID)
	if err != nil {
		return fmt.Errorf("failed to record event: %w", err)
	}
	return nil
}

// GetEventsByUser retrieves events for a user with pagination
func (r *EventRepository) GetEventsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.InternalEvent, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM internal_events WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	rows, err := r.db.Query(ctx, `SELECT id, event_type, user_id, actor_user_id, aggregate_type, aggregate_id, payload, created_at FROM internal_events WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get events: %w", err)
	}
	defer rows.Close()

	var events []*models.InternalEvent
	for rows.Next() {
		var event models.InternalEvent
		if err := rows.Scan(&event.ID, &event.EventType, &event.UserID, &event.ActorUserID, &event.AggregateType, &event.AggregateID, &event.Payload, &event.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, &event)
	}
	return events, total, nil
}

// GetEventsByActor retrieves events by actor
func (r *EventRepository) GetEventsByActor(ctx context.Context, actorUserID uuid.UUID, limit, offset int) ([]*models.InternalEvent, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM internal_events WHERE actor_user_id = $1`, actorUserID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	rows, err := r.db.Query(ctx, `SELECT id, event_type, user_id, actor_user_id, aggregate_type, aggregate_id, payload, created_at FROM internal_events WHERE actor_user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, actorUserID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get events: %w", err)
	}
	defer rows.Close()

	var events []*models.InternalEvent
	for rows.Next() {
		var event models.InternalEvent
		if err := rows.Scan(&event.ID, &event.EventType, &event.UserID, &event.ActorUserID, &event.AggregateType, &event.AggregateID, &event.Payload, &event.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, &event)
	}
	return events, total, nil
}

// GetEventsByType retrieves events by type
func (r *EventRepository) GetEventsByType(ctx context.Context, eventType models.InternalEventType, limit, offset int) ([]*models.InternalEvent, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM internal_events WHERE event_type = $1`, eventType).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	rows, err := r.db.Query(ctx, `SELECT id, event_type, user_id, actor_user_id, aggregate_type, aggregate_id, payload, created_at FROM internal_events WHERE event_type = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, eventType, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get events: %w", err)
	}
	defer rows.Close()

	var events []*models.InternalEvent
	for rows.Next() {
		var event models.InternalEvent
		if err := rows.Scan(&event.ID, &event.EventType, &event.UserID, &event.ActorUserID, &event.AggregateType, &event.AggregateID, &event.Payload, &event.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, &event)
	}
	return events, total, nil
}

// GetEventsByAggregate retrieves events by aggregate
func (r *EventRepository) GetEventsByAggregate(ctx context.Context, aggregateType, aggregateID string, limit, offset int) ([]*models.InternalEvent, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM internal_events WHERE aggregate_type = $1 AND aggregate_id = $2`, aggregateType, aggregateID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	rows, err := r.db.Query(ctx, `SELECT id, event_type, user_id, actor_user_id, aggregate_type, aggregate_id, payload, created_at FROM internal_events WHERE aggregate_type = $1 AND aggregate_id = $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4`, aggregateType, aggregateID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get events: %w", err)
	}
	defer rows.Close()

	var events []*models.InternalEvent
	for rows.Next() {
		var event models.InternalEvent
		if err := rows.Scan(&event.ID, &event.EventType, &event.UserID, &event.ActorUserID, &event.AggregateType, &event.AggregateID, &event.Payload, &event.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, &event)
	}
	return events, total, nil
}
