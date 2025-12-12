package handlers

import (
	"net/http"

	"github.com/chainflow/accountmanager/internal/api/middleware"
	"github.com/chainflow/accountmanager/internal/api/response"
	"github.com/chainflow/accountmanager/internal/config"
	"github.com/chainflow/accountmanager/internal/domain/services"
	"github.com/rs/zerolog"
)

type KYCHandler struct {
	kycService *services.KYCService
	logger     *zerolog.Logger
	kycConfig  *config.KYCConfig
}

func NewKYCHandler(kycService *services.KYCService, logger *zerolog.Logger, kycConfig *config.KYCConfig) *KYCHandler {
	return &KYCHandler{kycService: kycService, logger: logger, kycConfig: kycConfig}
}

// GetKYCStatus GET /kyc/status
func (h *KYCHandler) GetKYCStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	profile, err := h.kycService.GetUserKYCProfile(r.Context(), userID)
	if err != nil {
		// Not found is OK - user hasn't started KYC yet
		response.JSON(w, r, http.StatusOK, map[string]any{
			"status": "NOT_STARTED",
			"profile": nil,
		})
		return
	}

	response.JSON(w, r, http.StatusOK, map[string]any{
		"status": profile.Status,
		"profile": profile,
	})
}

// InitiateKYC POST /kyc/initiate
func (h *KYCHandler) InitiateKYC(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	// Use default provider (CHAINFLOW_KYC)
	profile, err := h.kycService.InitiateKYC(r.Context(), userID, "CHAINFLOW_KYC", userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to initiate KYC")
		response.BadRequest(w, r, "Failed to initiate KYC: "+err.Error(), nil)
		return
	}

	response.Created(w, r, "/api/v1/kyc/status", profile)
}
