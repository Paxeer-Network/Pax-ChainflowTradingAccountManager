package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/chainflow/accountmanager/internal/api/response"
	"github.com/chainflow/accountmanager/internal/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
)

// AuthMiddleware handles JWT authentication
type AuthMiddleware struct {
	logger    *zerolog.Logger
	jwtConfig *config.JWTConfig
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(logger *zerolog.Logger, jwtConfig *config.JWTConfig) *AuthMiddleware {
	return &AuthMiddleware{
		logger:    logger,
		jwtConfig: jwtConfig,
	}
}

// Authenticate validates JWT tokens and adds user ID to context
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.Error(w, r, http.StatusUnauthorized, "missing_authorization", "Authorization header required", nil)
			return
		}

		// Check Bearer prefix
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(w, r, http.StatusUnauthorized, "invalid_authorization", "Authorization header must use Bearer scheme", nil)
			return
		}

		tokenString := parts[1]

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Validate signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(m.jwtConfig.Secret), nil
		})

		if err != nil || !token.Valid {
			response.Error(w, r, http.StatusUnauthorized, "invalid_token", "Invalid or expired token", nil)
			return
		}

		// Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response.Error(w, r, http.StatusUnauthorized, "invalid_claims", "Invalid token claims", nil)
			return
		}

		// Extract user ID
		userIDStr, ok := claims["sub"].(string)
		if !ok {
			response.Error(w, r, http.StatusUnauthorized, "missing_subject", "Token missing user ID", nil)
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			response.Error(w, r, http.StatusUnauthorized, "invalid_subject", "Invalid user ID format", nil)
			return
		}

		// Add user ID to context
		ctx := context.WithValue(r.Context(), UserIDKey, userID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserIDFromContext extracts user ID from request context
func GetUserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(UserIDKey).(uuid.UUID)
	return userID, ok
}
