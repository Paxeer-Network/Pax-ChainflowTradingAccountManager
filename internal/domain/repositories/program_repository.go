package repositories

import (
	"context"

	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/google/uuid"
)

// ProgramRepository defines the interface for program data access
type ProgramRepository interface {
	// Programs
	CreateProgram(ctx context.Context, program *models.PropProgram) error
	GetProgramByID(ctx context.Context, id uuid.UUID) (*models.PropProgram, error)
	GetProgramByCode(ctx context.Context, code string) (*models.PropProgram, error)
	ListPrograms(ctx context.Context, mode *models.ProgramMode, status *models.PropProgramStatus) ([]*models.PropProgram, error)
	UpdateProgram(ctx context.Context, program *models.PropProgram) error

	// Program Versions
	CreateVersion(ctx context.Context, version *models.PropProgramVersion) error
	GetVersionByID(ctx context.Context, id uuid.UUID) (*models.PropProgramVersion, error)
	GetCurrentVersion(ctx context.Context, programID uuid.UUID) (*models.PropProgramVersion, error)
	GetVersionHistory(ctx context.Context, programID uuid.UUID) ([]*models.PropProgramVersion, error)

	// Enrollments
	CreateEnrollment(ctx context.Context, enrollment *models.UserProgramEnrollment) error
	GetEnrollmentByID(ctx context.Context, id uuid.UUID) (*models.UserProgramEnrollment, error)
	GetUserEnrollments(ctx context.Context, userID uuid.UUID, status *models.EnrollmentStatus) ([]*models.UserProgramEnrollment, error)
	GetProgramEnrollments(ctx context.Context, programID uuid.UUID, status *models.EnrollmentStatus, limit, offset int) ([]*models.UserProgramEnrollment, int, error)
	UpdateEnrollmentStatus(ctx context.Context, id uuid.UUID, status models.EnrollmentStatus) error
	UpdateEnrollment(ctx context.Context, enrollment *models.UserProgramEnrollment) error
}
