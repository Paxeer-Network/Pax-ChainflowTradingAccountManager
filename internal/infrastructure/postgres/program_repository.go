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

// ProgramRepository implements the repositories.ProgramRepository interface
type ProgramRepository struct {
	db *pgxpool.Pool
}

// NewProgramRepository creates a new ProgramRepository
func NewProgramRepository(db *pgxpool.Pool) repositories.ProgramRepository {
	return &ProgramRepository{db: db}
}

// CreateProgram creates a new program
func (r *ProgramRepository) CreateProgram(ctx context.Context, program *models.PropProgram) error {
	query := `
		INSERT INTO prop_programs (id, code, display_name, description, program_mode, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(ctx, query,
		program.ID,
		program.Code,
		program.DisplayName,
		program.Description,
		program.ProgramMode,
		program.Status,
		program.CreatedAt,
		program.UpdatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("program code already exists: %w", err)
		}
		return fmt.Errorf("failed to create program: %w", err)
	}

	return nil
}

// GetProgramByID retrieves a program by ID
func (r *ProgramRepository) GetProgramByID(ctx context.Context, id uuid.UUID) (*models.PropProgram, error) {
	query := `
		SELECT id, code, display_name, description, program_mode, status, created_at, updated_at
		FROM prop_programs
		WHERE id = $1
	`

	var program models.PropProgram
	err := r.db.QueryRow(ctx, query, id).Scan(
		&program.ID,
		&program.Code,
		&program.DisplayName,
		&program.Description,
		&program.ProgramMode,
		&program.Status,
		&program.CreatedAt,
		&program.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("program not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get program: %w", err)
	}

	return &program, nil
}

// GetProgramByCode retrieves a program by code
func (r *ProgramRepository) GetProgramByCode(ctx context.Context, code string) (*models.PropProgram, error) {
	query := `
		SELECT id, code, display_name, description, program_mode, status, created_at, updated_at
		FROM prop_programs
		WHERE code = $1
	`

	var program models.PropProgram
	err := r.db.QueryRow(ctx, query, code).Scan(
		&program.ID,
		&program.Code,
		&program.DisplayName,
		&program.Description,
		&program.ProgramMode,
		&program.Status,
		&program.CreatedAt,
		&program.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("program not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get program: %w", err)
	}

	return &program, nil
}

// ListPrograms retrieves programs with optional filters
func (r *ProgramRepository) ListPrograms(ctx context.Context, mode *models.ProgramMode, status *models.PropProgramStatus) ([]*models.PropProgram, error) {
	query := `
		SELECT id, code, display_name, description, program_mode, status, created_at, updated_at
		FROM prop_programs
		WHERE ($1::TEXT IS NULL OR program_mode = $1)
		  AND ($2::TEXT IS NULL OR status = $2)
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, mode, status)
	if err != nil {
		return nil, fmt.Errorf("failed to list programs: %w", err)
	}
	defer rows.Close()

	var programs []*models.PropProgram
	for rows.Next() {
		var program models.PropProgram
		err := rows.Scan(
			&program.ID,
			&program.Code,
			&program.DisplayName,
			&program.Description,
			&program.ProgramMode,
			&program.Status,
			&program.CreatedAt,
			&program.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan program: %w", err)
		}
		programs = append(programs, &program)
	}

	return programs, nil
}

// UpdateProgram updates a program
func (r *ProgramRepository) UpdateProgram(ctx context.Context, program *models.PropProgram) error {
	query := `
		UPDATE prop_programs
		SET display_name = $2, description = $3, status = $4, updated_at = $5
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		program.ID,
		program.DisplayName,
		program.Description,
		program.Status,
		program.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update program: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("program not found")
	}

	return nil
}

// CreateVersion creates a new program version
func (r *ProgramRepository) CreateVersion(ctx context.Context, version *models.PropProgramVersion) error {
	query := `
		INSERT INTO prop_program_versions (id, prop_program_id, version, rules_json, effective_from, effective_to, created_by_user_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(ctx, query,
		version.ID,
		version.PropProgramID,
		version.Version,
		version.RulesJSON,
		version.EffectiveFrom,
		version.EffectiveTo,
		version.CreatedByID,
		version.CreatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("program version already exists: %w", err)
		}
		return fmt.Errorf("failed to create program version: %w", err)
	}

	return nil
}

// GetVersionByID retrieves a program version by ID
func (r *ProgramRepository) GetVersionByID(ctx context.Context, id uuid.UUID) (*models.PropProgramVersion, error) {
	query := `
		SELECT id, prop_program_id, version, rules_json, effective_from, effective_to, created_by_user_id, created_at
		FROM prop_program_versions
		WHERE id = $1
	`

	var version models.PropProgramVersion
	err := r.db.QueryRow(ctx, query, id).Scan(
		&version.ID,
		&version.PropProgramID,
		&version.Version,
		&version.RulesJSON,
		&version.EffectiveFrom,
		&version.EffectiveTo,
		&version.CreatedByID,
		&version.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("program version not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get program version: %w", err)
	}

	return &version, nil
}

// GetCurrentVersion retrieves the current version for a program
func (r *ProgramRepository) GetCurrentVersion(ctx context.Context, programID uuid.UUID) (*models.PropProgramVersion, error) {
	query := `
		SELECT id, prop_program_id, version, rules_json, effective_from, effective_to, created_by_user_id, created_at
		FROM prop_program_versions
		WHERE prop_program_id = $1 AND effective_to IS NULL
		ORDER BY effective_from DESC
		LIMIT 1
	`

	var version models.PropProgramVersion
	err := r.db.QueryRow(ctx, query, programID).Scan(
		&version.ID,
		&version.PropProgramID,
		&version.Version,
		&version.RulesJSON,
		&version.EffectiveFrom,
		&version.EffectiveTo,
		&version.CreatedByID,
		&version.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("current program version not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get current program version: %w", err)
	}

	return &version, nil
}

// GetVersionHistory retrieves all versions for a program
func (r *ProgramRepository) GetVersionHistory(ctx context.Context, programID uuid.UUID) ([]*models.PropProgramVersion, error) {
	query := `
		SELECT id, prop_program_id, version, rules_json, effective_from, effective_to, created_by_user_id, created_at
		FROM prop_program_versions
		WHERE prop_program_id = $1
		ORDER BY effective_from DESC
	`

	rows, err := r.db.Query(ctx, query, programID)
	if err != nil {
		return nil, fmt.Errorf("failed to get version history: %w", err)
	}
	defer rows.Close()

	var versions []*models.PropProgramVersion
	for rows.Next() {
		var version models.PropProgramVersion
		err := rows.Scan(
			&version.ID,
			&version.PropProgramID,
			&version.Version,
			&version.RulesJSON,
			&version.EffectiveFrom,
			&version.EffectiveTo,
			&version.CreatedByID,
			&version.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan program version: %w", err)
		}
		versions = append(versions, &version)
	}

	return versions, nil
}

// CreateEnrollment creates a new enrollment
func (r *ProgramRepository) CreateEnrollment(ctx context.Context, enrollment *models.UserProgramEnrollment) error {
	query := `
		INSERT INTO user_program_enrollments (id, user_id, prop_program_id, prop_program_version_id, trader_account_id, status, enrolled_at, completed_at, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.Exec(ctx, query,
		enrollment.ID,
		enrollment.UserID,
		enrollment.PropProgramID,
		enrollment.PropProgramVersionID,
		enrollment.TraderAccountID,
		enrollment.Status,
		enrollment.EnrolledAt,
		enrollment.CompletedAt,
		enrollment.Notes,
		enrollment.CreatedAt,
		enrollment.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create enrollment: %w", err)
	}

	return nil
}

// GetEnrollmentByID retrieves an enrollment by ID
func (r *ProgramRepository) GetEnrollmentByID(ctx context.Context, id uuid.UUID) (*models.UserProgramEnrollment, error) {
	query := `
		SELECT id, user_id, prop_program_id, prop_program_version_id, trader_account_id, status, enrolled_at, completed_at, notes, created_at, updated_at
		FROM user_program_enrollments
		WHERE id = $1
	`

	var enrollment models.UserProgramEnrollment
	err := r.db.QueryRow(ctx, query, id).Scan(
		&enrollment.ID,
		&enrollment.UserID,
		&enrollment.PropProgramID,
		&enrollment.PropProgramVersionID,
		&enrollment.TraderAccountID,
		&enrollment.Status,
		&enrollment.EnrolledAt,
		&enrollment.CompletedAt,
		&enrollment.Notes,
		&enrollment.CreatedAt,
		&enrollment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("enrollment not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get enrollment: %w", err)
	}

	return &enrollment, nil
}

// GetUserEnrollments retrieves enrollments for a user
func (r *ProgramRepository) GetUserEnrollments(ctx context.Context, userID uuid.UUID, status *models.EnrollmentStatus) ([]*models.UserProgramEnrollment, error) {
	query := `
		SELECT id, user_id, prop_program_id, prop_program_version_id, trader_account_id, status, enrolled_at, completed_at, notes, created_at, updated_at
		FROM user_program_enrollments
		WHERE user_id = $1 AND ($2::TEXT IS NULL OR status = $2)
		ORDER BY enrolled_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get user enrollments: %w", err)
	}
	defer rows.Close()

	var enrollments []*models.UserProgramEnrollment
	for rows.Next() {
		var enrollment models.UserProgramEnrollment
		err := rows.Scan(
			&enrollment.ID,
			&enrollment.UserID,
			&enrollment.PropProgramID,
			&enrollment.PropProgramVersionID,
			&enrollment.TraderAccountID,
			&enrollment.Status,
			&enrollment.EnrolledAt,
			&enrollment.CompletedAt,
			&enrollment.Notes,
			&enrollment.CreatedAt,
			&enrollment.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan enrollment: %w", err)
		}
		enrollments = append(enrollments, &enrollment)
	}

	return enrollments, nil
}

// GetProgramEnrollments retrieves enrollments for a program with pagination
func (r *ProgramRepository) GetProgramEnrollments(ctx context.Context, programID uuid.UUID, status *models.EnrollmentStatus, limit, offset int) ([]*models.UserProgramEnrollment, int, error) {
	// Get total count
	var total int
	countQuery := `
		SELECT COUNT(*) 
		FROM user_program_enrollments
		WHERE prop_program_id = $1 AND ($2::TEXT IS NULL OR status = $2)
	`
	err := r.db.QueryRow(ctx, countQuery, programID, status).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count enrollments: %w", err)
	}

	// Get paginated results
	query := `
		SELECT id, user_id, prop_program_id, prop_program_version_id, trader_account_id, status, enrolled_at, completed_at, notes, created_at, updated_at
		FROM user_program_enrollments
		WHERE prop_program_id = $1 AND ($2::TEXT IS NULL OR status = $2)
		ORDER BY enrolled_at DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(ctx, query, programID, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get program enrollments: %w", err)
	}
	defer rows.Close()

	var enrollments []*models.UserProgramEnrollment
	for rows.Next() {
		var enrollment models.UserProgramEnrollment
		err := rows.Scan(
			&enrollment.ID,
			&enrollment.UserID,
			&enrollment.PropProgramID,
			&enrollment.PropProgramVersionID,
			&enrollment.TraderAccountID,
			&enrollment.Status,
			&enrollment.EnrolledAt,
			&enrollment.CompletedAt,
			&enrollment.Notes,
			&enrollment.CreatedAt,
			&enrollment.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan enrollment: %w", err)
		}
		enrollments = append(enrollments, &enrollment)
	}

	return enrollments, total, nil
}

// UpdateEnrollmentStatus updates an enrollment's status
func (r *ProgramRepository) UpdateEnrollmentStatus(ctx context.Context, id uuid.UUID, status models.EnrollmentStatus) error {
	query := `
		UPDATE user_program_enrollments
		SET status = $2, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("failed to update enrollment status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("enrollment not found")
	}

	return nil
}

// UpdateEnrollment updates an enrollment
func (r *ProgramRepository) UpdateEnrollment(ctx context.Context, enrollment *models.UserProgramEnrollment) error {
	query := `
		UPDATE user_program_enrollments
		SET status = $2, completed_at = $3, notes = $4, updated_at = $5
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		enrollment.ID,
		enrollment.Status,
		enrollment.CompletedAt,
		enrollment.Notes,
		enrollment.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update enrollment: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("enrollment not found")
	}

	return nil
}
