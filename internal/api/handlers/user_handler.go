package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/chainflow/accountmanager/internal/api/middleware"
	"github.com/chainflow/accountmanager/internal/api/response"
	"github.com/chainflow/accountmanager/internal/domain/services"
	"github.com/rs/zerolog"
)

type UserHandler struct {
	userService *services.UserService
	logger      *zerolog.Logger
}

func NewUserHandler(userService *services.UserService, logger *zerolog.Logger) *UserHandler {
	return &UserHandler{userService: userService, logger: logger}
}

// GetCurrentUser GET /users/me
func (h *UserHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	user, authProviders, prefs, err := h.userService.GetUserProfile(r.Context(), userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user profile")
		response.InternalServerError(w, r, "Failed to retrieve user profile")
		return
	}

	response.JSON(w, r, http.StatusOK, map[string]any{
		"user":           user,
		"auth_providers": authProviders,
		"preferences":    prefs,
	})
}

// UpdateCurrentUser PATCH /users/me
func (h *UserHandler) UpdateCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	var req struct {
		Username *string `json:"username"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	if err := h.userService.UpdateUserProfile(r.Context(), userID, req.Username, userID); err != nil {
		h.logger.Error().Err(err).Msg("Failed to update user")
		response.InternalServerError(w, r, "Failed to update user profile")
		return
	}

	// Get updated user
	user, _, _, _ := h.userService.GetUserProfile(r.Context(), userID)
	response.JSON(w, r, http.StatusOK, user)
}

// GetUserPreferences GET /users/me/preferences
func (h *UserHandler) GetUserPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	_, _, prefs, err := h.userService.GetUserProfile(r.Context(), userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get preferences")
		response.InternalServerError(w, r, "Failed to retrieve preferences")
		return
	}

	response.JSON(w, r, http.StatusOK, prefs)
}

// UpdateUserPreferences PUT /users/me/preferences
func (h *UserHandler) UpdateUserPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Unauthorized(w, r, "User not authenticated")
		return
	}

	var prefs struct {
		NotificationEmail bool   `json:"notification_email"`
		NotificationPush  bool   `json:"notification_push"`
		NotificationSMS   bool   `json:"notification_sms"`
		Theme             string `json:"theme"`
		Language          string `json:"language"`
		Timezone          string `json:"timezone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&prefs); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	// Get existing preferences
	_, _, existingPrefs, _ := h.userService.GetUserProfile(r.Context(), userID)

	// Update fields
	existingPrefs.NotificationEmail = prefs.NotificationEmail
	existingPrefs.NotificationPush = prefs.NotificationPush
	existingPrefs.NotificationSMS = prefs.NotificationSMS
	existingPrefs.Theme = prefs.Theme
	existingPrefs.Language = prefs.Language
	existingPrefs.Timezone = prefs.Timezone

	if err := h.userService.UpdateUserPreferences(r.Context(), existingPrefs); err != nil {
		h.logger.Error().Err(err).Msg("Failed to update preferences")
		response.InternalServerError(w, r, "Failed to update preferences")
		return
	}

	response.JSON(w, r, http.StatusOK, existingPrefs)
}
