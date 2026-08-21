package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/auth"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
)

const UserIDKey contextKey = "user_id"
const UserEmailKey contextKey = "user_email"

// Auth validates JWT tokens and stores user info in context.
func Auth(jwtMgr *auth.JWTManager) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeAuthError(w, r, "authorization header missing")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				writeAuthError(w, r, "invalid authorization header format")
				return
			}

			claims, err := jwtMgr.Validate(parts[1])
			if err != nil {
				writeAuthError(w, r, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeAuthError(w http.ResponseWriter, r *http.Request, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	reqID := GetRequestID(r.Context())
	resp := model.NewErrorResponse(http.StatusUnauthorized, message, "", reqID)
	json.NewEncoder(w).Encode(resp)
}

// GetUserID extracts the user ID from the request context.
func GetUserID(ctx context.Context) string {
	if id, ok := ctx.Value(UserIDKey).(string); ok {
		return id
	}
	return ""
}

// GetUserEmail extracts the user email from the request context.
func GetUserEmail(ctx context.Context) string {
	if email, ok := ctx.Value(UserEmailKey).(string); ok {
		return email
	}
	return ""
}
