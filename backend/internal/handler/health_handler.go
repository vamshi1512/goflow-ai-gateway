package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/cache"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
)

type HealthHandler struct {
	db        *pgxpool.Pool
	cache     *cache.Cache
	version   string
	startTime time.Time
}

func NewHealthHandler(db *pgxpool.Pool, cache *cache.Cache, version string) *HealthHandler {
	return &HealthHandler{
		db:        db,
		cache:     cache,
		version:   version,
		startTime: time.Now(),
	}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	resp := model.HealthResponse{
		Status:  "ok",
		Version: h.version,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "up"
	if err := h.db.Ping(ctx); err != nil {
		dbStatus = "down"
	}

	cacheStatus := "up"
	if err := h.cache.Ping(ctx); err != nil {
		cacheStatus = "down"
	}

	status := "ready"
	httpStatus := http.StatusOK
	if dbStatus == "down" || cacheStatus == "down" {
		status = "not_ready"
		httpStatus = http.StatusServiceUnavailable
	}

	resp := model.ReadyResponse{
		Status: status,
		Services: map[string]string{
			"db":    dbStatus,
			"cache": cacheStatus,
		},
	}
	writeJSON(w, httpStatus, resp)
}
