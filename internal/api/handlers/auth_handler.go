package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/chainflow/accountmanager/internal/api/response"
	"github.com/chainflow/accountmanager/internal/config"
	"github.com/chainflow/accountmanager/internal/domain/services"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type AuthHandler struct {
	userService   *services.UserService
	walletService *services.WalletService
	logger        *zerolog.Logger
	jwtConfig     *config.JWTConfig
	siweConfig    *config.SIWEConfig
}

func NewAuthHandler(
	userService *services.UserService,
	walletService *services.WalletService,
	logger *zerolog.Logger,
	jwtConfig *config.JWTConfig,
	siweConfig *config.SIWEConfig,
) *AuthHandler {
	return &AuthHandler{
		userService:   userService,
		walletService: walletService,
		logger:        logger,
		jwtConfig:     jwtConfig,
		siweConfig:    siweConfig,
	}
}

// Register POST /auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email        string  `json:"email"`
		Username     string  `json:"username"`
		Password     string  `json:"password"`
		ReferralCode *string `json:"referral_code"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	// Validate input
	if req.Email == "" || req.Username == "" || req.Password == "" {
		response.BadRequest(w, r, "Email, username, and password are required", nil)
		return
	}

	if len(req.Password) < 8 {
		response.BadRequest(w, r, "Password must be at least 8 characters", nil)
		return
	}

	// Register user
	user, err := h.userService.RegisterWithEmail(r.Context(), req.Email, req.Username, req.Password)
	if err != nil {
		if err.Error() == "email already registered" {
			response.Conflict(w, r, "Email already registered")
			return
		}
		h.logger.Error().Err(err).Msg("Failed to register user")
		response.InternalServerError(w, r, "Failed to register user")
		return
	}

	// Generate JWT tokens
	accessToken, refreshToken, err := h.generateTokens(user.ID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate tokens")
		response.InternalServerError(w, r, "Failed to generate tokens")
		return
	}

	authResp := map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    int(h.jwtConfig.Expiry.Seconds()),
		"user": map[string]any{
			"id":       user.ID,
			"email":    user.Email,
			"username": user.Username,
			"status":   user.Status,
			"role":     user.Role,
		},
	}

	response.Created(w, r, fmt.Sprintf("/api/v1/users/%s", user.ID), authResp)
}

// Login POST /auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	// Authenticate
	user, err := h.userService.AuthenticateWithPassword(r.Context(), req.Email, req.Password)
	if err != nil {
		response.Unauthorized(w, r, "Invalid credentials")
		return
	}

	// Generate tokens
	accessToken, refreshToken, err := h.generateTokens(user.ID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate tokens")
		response.InternalServerError(w, r, "Failed to generate tokens")
		return
	}

	authResp := map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    int(h.jwtConfig.Expiry.Seconds()),
		"user": map[string]any{
			"id":       user.ID,
			"email":    user.Email,
			"username": user.Username,
			"status":   user.Status,
			"role":     user.Role,
		},
	}

	response.JSON(w, r, http.StatusOK, authResp)
}

// RequestWalletChallenge POST /auth/wallet/challenge
func (h *AuthHandler) RequestWalletChallenge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WalletAddress string `json:"wallet_address"`
		ChainID       int    `json:"chain_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	// Generate SIWE message
	nonce := uuid.New().String()
	issuedAt := time.Now().UTC().Format(time.RFC3339)
	expirationTime := time.Now().Add(10 * time.Minute).UTC().Format(time.RFC3339)

	message := fmt.Sprintf("%s wants you to sign in with your Ethereum account:\n%s\n\nSign in to ChainFlow\n\nURI: %s\nVersion: 1\nChain ID: %d\nNonce: %s\nIssued At: %s\nExpiration Time: %s",
		h.siweConfig.Domain,
		req.WalletAddress,
		h.siweConfig.Domain,
		req.ChainID,
		nonce,
		issuedAt,
		expirationTime,
	)

	response.JSON(w, r, http.StatusOK, map[string]any{
		"message": message,
		"nonce":   nonce,
	})
}

// VerifyWalletSignature POST /auth/wallet/verify
func (h *AuthHandler) VerifyWalletSignature(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WalletAddress string `json:"wallet_address"`
		ChainID       int    `json:"chain_id"`
		Message       string `json:"message"`
		Signature     string `json:"signature"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	// Authenticate with wallet
	user, err := h.walletService.AuthenticateWithWallet(r.Context(), req.ChainID, req.WalletAddress, req.Message, req.Signature)
	if err != nil {
		response.Unauthorized(w, r, "Invalid wallet signature")
		return
	}

	// Generate tokens
	accessToken, refreshToken, err := h.generateTokens(user.ID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate tokens")
		response.InternalServerError(w, r, "Failed to generate tokens")
		return
	}

	authResp := map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    int(h.jwtConfig.Expiry.Seconds()),
		"user": map[string]any{
			"id":       user.ID,
			"email":    user.Email,
			"username": user.Username,
			"status":   user.Status,
			"role":     user.Role,
		},
	}

	response.JSON(w, r, http.StatusOK, authResp)
}

// RefreshToken POST /auth/refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req struct{
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request body", nil)
		return
	}

	// Parse refresh token
	token, err := jwt.Parse(req.RefreshToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(h.jwtConfig.Secret), nil
	})

	if err != nil || !token.Valid {
		response.Unauthorized(w, r, "Invalid refresh token")
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		response.Unauthorized(w, r, "Invalid token claims")
		return
	}

	userIDStr, ok := claims["sub"].(string)
	if !ok {
		response.Unauthorized(w, r, "Invalid user ID in token")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.Unauthorized(w, r, "Invalid user ID format")
		return
	}

	// Generate new tokens
	accessToken, refreshToken, err := h.generateTokens(userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate tokens")
		response.InternalServerError(w, r, "Failed to generate tokens")
		return
	}

	response.JSON(w, r, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    int(h.jwtConfig.Expiry.Seconds()),
	})
}

// Logout POST /auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// In a production system, you would invalidate the token here
	// For now, just return success
	response.NoContent(w, r)
}

// generateTokens creates JWT access and refresh tokens
func (h *AuthHandler) generateTokens(userID uuid.UUID) (string, string, error) {
	now := time.Now()

	// Access token
	accessClaims := jwt.MapClaims{
		"sub": userID.String(),
		"iat": now.Unix(),
		"exp": now.Add(h.jwtConfig.Expiry).Unix(),
		"type": "access",
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(h.jwtConfig.Secret))
	if err != nil {
		return "", "", err
	}

	// Refresh token
	refreshClaims := jwt.MapClaims{
		"sub": userID.String(),
		"iat": now.Unix(),
		"exp": now.Add(h.jwtConfig.RefreshExpiry).Unix(),
		"type": "refresh",
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(h.jwtConfig.Secret))
	if err != nil {
		return "", "", err
	}

	return accessTokenString, refreshTokenString, nil
}
