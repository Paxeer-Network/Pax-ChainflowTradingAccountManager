package handlers

import (
	"net/http"

	"github.com/chainflow/accountmanager/internal/api/middleware"
	"github.com/chainflow/accountmanager/internal/api/response"
	"github.com/chainflow/accountmanager/internal/domain/models"
	"github.com/chainflow/accountmanager/internal/domain/services"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type ProgramHandler struct {
	programService *services.ProgramService
	logger         *zerolog.Logger
}

func NewProgramHandler(programService *services.ProgramService, logger *zerolog.Logger) *ProgramHandler {
	return &ProgramHandler{programService: programService, logger: logger}
}

// ListPrograms GET /programs
func (h *ProgramHandler) ListPrograms(w http.ResponseWriter, r *http.Request) {
	modeParam := r.URL.Query().Get("mode")
	var mode *models.ProgramMode
	if modeParam != "" {
		m := models.ProgramMode(modeParam)
		mode = &m
	}

	programs, err := h.programService.GetAvailablePrograms(r.Context(), mode)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to list programs")
		response.InternalServerError(w, r, "Failed to retrieve programs")
		return
	}

	response.JSON(w, r, http.StatusOK, map[string]any{"programs": programs})
}

// GetProgram GET /programs/{program_id}
func (h *ProgramHandler) GetProgram(w http.ResponseWriter, r *http.Request) {
	programCode := chi.URLParam(r, "program_id")

	program, version, err := h.programService.GetProgramWithCurrentRules(r.Context(), programCode)
	if err != nil {
		response.NotFound(w, r, "Program not found")
		return
	}

	response.JSON(w, r, http.StatusOK, map[string]any{
		"program": program,
		"version": version,
	})
}

// ListEnrollments GET /programs/enrollments
func (h *ProgramHandler) ListEnrollments(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	statusParam := r.URL.Query().Get("status")
	var status *models.EnrollmentStatus
	if statusParam != "" {
		s := models.EnrollmentStatus(statusParam)
		status = &s
	}

	enrollments, err := h.programService.GetUserEnrollments(r.Context(), userID, status)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to list enrollments")
		response.InternalServerError(w, r, "Failed to retrieve enrollments")
		return
	}

	response.JSON(w, r, http.StatusOK, map[string]any{"enrollments": enrollments})
}

// EnrollInProgram POST /programs/{program_id}/enroll
func (h *ProgramHandler) EnrollInProgram(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	programCode := chi.URLParam(r, "program_id")

	// Parse optional trader_account_id from query params
	var traderAccountID *uuid.UUID
	if taIDStr := r.URL.Query().Get("trader_account_id"); taIDStr != "" {
		taID, err := uuid.Parse(taIDStr)
		if err == nil {
			traderAccountID = &taID
		}
	}

	enrollment, err := h.programService.EnrollUser(r.Context(), userID, programCode, traderAccountID, userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to enroll in program")
		response.BadRequest(w, r, "Failed to enroll: "+err.Error(), nil)
		return
	}

	response.Created(w, r, "/api/v1/programs/enrollments", enrollment)
}
