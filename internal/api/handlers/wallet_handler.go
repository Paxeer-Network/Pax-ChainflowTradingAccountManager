package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/chainflow/accountmanager/internal/api/middleware"
	"github.com/chainflow/accountmanager/internal/api/response"
	"github.com/chainflow/accountmanager/internal/config"
	"github.com/chainflow/accountmanager/internal/domain/services"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type WalletHandler struct {
	walletService *services.WalletService
	logger        *zerolog.Logger
	siweConfig    *config.SIWEConfig
}

func NewWalletHandler(walletService *services.WalletService, logger *zerolog.Logger, siweConfig *config.SIWEConfig) *WalletHandler {
	return &WalletHandler{walletService: walletService, logger: logger, siweConfig: siweConfig}
}

// ListWallets GET /wallets
func (h *WalletHandler) ListWallets(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	wallets, err := h.walletService.GetUserWallets(r.Context(), userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get wallets")
		response.InternalServerError(w, r, "Failed to retrieve wallets")
		return
	}

	response.JSON(w, r, http.StatusOK, map[string]any{"wallets": wallets})
}

// LinkWallet POST /wallets
func (h *WalletHandler) LinkWallet(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	var req struct {
		ChainID       int    `json:"chain_id"`
		WalletAddress string `json:"wallet_address"`
		Message       string `json:"message"`
		Signature     string `json:"signature"`
		SetPrimary    bool   `json:"set_primary"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	wallet, err := h.walletService.VerifyAndLinkWallet(r.Context(), userID, req.ChainID, req.WalletAddress, req.Message, req.Signature, req.SetPrimary)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to link wallet")
		response.BadRequest(w, r, "Failed to link wallet: "+err.Error(), nil)
		return
	}

	response.Created(w, r, "/api/v1/wallets", wallet)
}

// UnlinkWallet DELETE /wallets/{wallet_id}
func (h *WalletHandler) UnlinkWallet(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	walletIDStr := chi.URLParam(r, "wallet_id")
	walletID, err := uuid.Parse(walletIDStr)
	if err != nil {
		response.BadRequest(w, r, "Invalid wallet ID", nil)
		return
	}

	if err := h.walletService.UnlinkWallet(r.Context(), userID, walletID, userID); err != nil {
		h.logger.Error().Err(err).Msg("Failed to unlink wallet")
		response.BadRequest(w, r, "Failed to unlink wallet: "+err.Error(), nil)
		return
	}

	response.NoContent(w, r)
}

// SetPrimaryWallet POST /wallets/{wallet_id}/set-primary
func (h *WalletHandler) SetPrimaryWallet(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	walletIDStr := chi.URLParam(r, "wallet_id")
	walletID, err := uuid.Parse(walletIDStr)
	if err != nil {
		response.BadRequest(w, r, "Invalid wallet ID", nil)
		return
	}

	if err := h.walletService.SetPrimaryWallet(r.Context(), userID, walletID, userID); err != nil {
		h.logger.Error().Err(err).Msg("Failed to set primary wallet")
		response.BadRequest(w, r, "Failed to set primary wallet: "+err.Error(), nil)
		return
	}

	response.NoContent(w, r)
}
