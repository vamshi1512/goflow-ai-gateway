package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/cache"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
)

// NewRateLimiter creates a Redis-backed rate limiting middleware.
// Uses per-user rate limiting when authenticated, per-IP otherwise.
func NewRateLimiter(c *cache.Cache, requests int, window time.Duration) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := GetUserID(r.Context())
			if key == "" {
				key = r.RemoteAddr
			}

			cacheKey := fmt.Sprintf("ratelimit:%s", key)

			allowed, remaining, err := c.CheckRateLimit(r.Context(), cacheKey, requests, window)
			if err != nil {
				// Allow request on Redis error (graceful degradation)
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", requests))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

			if !allowed {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", fmt.Sprintf("%.0f", window.Seconds()))
				w.WriteHeader(http.StatusTooManyRequests)
				reqID := GetRequestID(r.Context())
				resp := model.NewErrorResponse(http.StatusTooManyRequests, "rate limit exceeded", "", reqID)
				json.NewEncoder(w).Encode(resp)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
