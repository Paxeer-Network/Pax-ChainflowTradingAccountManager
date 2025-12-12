package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/chainflow/accountmanager/internal/api/middleware"
	"github.com/chainflow/accountmanager/internal/api/response"
	"github.com/chainflow/accountmanager/internal/domain/services"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type PromotionHandler struct {
	promotionService *services.PromotionService
	logger           *zerolog.Logger
}

func NewPromotionHandler(promotionService *services.PromotionService, logger *zerolog.Logger) *PromotionHandler {
	return &PromotionHandler{promotionService: promotionService, logger: logger}
}

// ListPromotionRequests GET /promotion/requests
func (h *PromotionHandler) ListPromotionRequests(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	promotions, err := h.promotionService.GetUserPromotions(r.Context(), userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to list promotions")
		response.InternalServerError(w, r, "Failed to retrieve promotions")
		return
	}

	response.JSON(w, r, http.StatusOK, map[string]any{"promotions": promotions})
}

// RequestPromotion POST /promotion/requests
func (h *PromotionHandler) RequestPromotion(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	var req struct {
		FromEnrollmentID string `json:"from_enrollment_id"`
		ToProgramID      string `json:"to_program_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	fromEnrollmentID, err := uuid.Parse(req.FromEnrollmentID)
	if err != nil {
		response.BadRequest(w, r, "Invalid enrollment ID", nil)
		return
	}

	toProgramID, err := uuid.Parse(req.ToProgramID)
	if err != nil {
		response.BadRequest(w, r, "Invalid program ID", nil)
		return
	}

	promotion, err := h.promotionService.RequestPromotion(r.Context(), userID, fromEnrollmentID, toProgramID, userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to create promotion request")
		response.BadRequest(w, r, "Failed to create promotion request: "+err.Error(), nil)
		return
	}

	response.Created(w, r, "/api/v1/promotion/requests/"+promotion.ID.String(), promotion)
}

// GetPromotionRequest GET /promotion/requests/{request_id}
func (h *PromotionHandler) GetPromotionRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	requestIDStr := chi.URLParam(r, "request_id")
	requestID, err := uuid.Parse(requestIDStr)
	if err != nil {
		response.BadRequest(w, r, "Invalid request ID", nil)
		return
	}

	// Get all user promotions and find the requested one
	promotions, err := h.promotionService.GetUserPromotions(r.Context(), userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get promotions")
		response.InternalServerError(w, r, "Failed to retrieve promotion")
		return
	}

	for _, promo := range promotions {
		if promo.ID == requestID {
			response.JSON(w, r, http.StatusOK, promo)
			return
		}
	}

	response.NotFound(w, r, "Promotion request not found")
}
