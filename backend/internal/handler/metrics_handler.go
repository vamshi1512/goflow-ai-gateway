package handler

import (
	"net/http"
	"time"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/middleware"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/repository"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/worker"
)

// MetricsHandler handles metrics-related HTTP requests.
type MetricsHandler struct {
	jobRepo     *repository.JobRepo
	pool        *worker.Pool
	workerCount int
	startTime   time.Time
}

// NewMetricsHandler creates a new MetricsHandler.
func NewMetricsHandler(jobRepo *repository.JobRepo, pool *worker.Pool, workerCount int) *MetricsHandler {
	return &MetricsHandler{
		jobRepo:     jobRepo,
		pool:        pool,
		workerCount: workerCount,
		startTime:   time.Now(),
	}
}

// Metrics handles GET /api/metrics.
func (h *MetricsHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())

	jobMetrics, err := h.jobRepo.GetMetrics(r.Context())
	if err != nil {
		jobMetrics = &model.JobMetrics{}
	}

	// Add retries from worker pool
	jobMetrics.Retries = h.pool.TotalRetries()

	activeWorkers := h.pool.ActiveWorkerCount()
	idleWorkers := h.workerCount - activeWorkers

	workerStates := h.pool.WorkerStates()
	workerInfos := make([]model.WorkerInfo, len(workerStates))
	for i, ws := range workerStates {
		workerInfos[i] = model.WorkerInfo{
			ID:     ws.ID,
			Status: ws.Status,
			JobID:  ws.JobID,
		}
	}

	resp := model.Metrics{
		Jobs: *jobMetrics,
		Workers: model.WorkerMetrics{
			Total:  h.workerCount,
			Active: activeWorkers,
			Idle:   idleWorkers,
		},
		System: model.SystemMetrics{
			QueueDepth:    h.pool.QueueDepth(),
			Uptime:        time.Since(h.startTime).Round(time.Second).String(),
			ProviderUsage: h.pool.ProviderUsage(),
		},
	}

	writeJSON(w, http.StatusOK, model.NewSuccessResponse(struct {
		Metrics model.Metrics  `json:"metrics"`
		Workers []model.WorkerInfo `json:"workers"`
	}{
		Metrics: resp,
		Workers: workerInfos,
	}, reqID))
}
