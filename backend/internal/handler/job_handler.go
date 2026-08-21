package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/cache"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/middleware"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/repository"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/validator"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/worker"
)

// JobHandler handles job-related HTTP requests.
type JobHandler struct {
	jobRepo  *repository.JobRepo
	pool     *worker.Pool
	cache    *cache.Cache
	logger   *slog.Logger
	sseHub   *SSEHub
	provider string
}

// NewJobHandler creates a new JobHandler.
func NewJobHandler(jobRepo *repository.JobRepo, pool *worker.Pool, cache *cache.Cache, logger *slog.Logger, sseHub *SSEHub) *JobHandler {
	return &JobHandler{
		jobRepo:  jobRepo,
		pool:     pool,
		cache:    cache,
		logger:   logger,
		sseHub:   sseHub,
		provider: "mock",
	}
}

// Create handles POST /api/jobs.
func (h *JobHandler) Create(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	userID := middleware.GetUserID(r.Context())

	var req model.CreateJobRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", reqID)
		return
	}

	// Validate input
	if err := validator.ValidatePrompt(req.Prompt); err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), reqID)
		return
	}
	if err := validator.ValidateModel(req.Model); err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), reqID)
		return
	}
	if err := validator.ValidateProvider(req.Provider); err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), reqID)
		return
	}

	// Set defaults
	if req.Model == "" {
		req.Model = "mock-gpt-4"
	}
	prov := req.Provider
	if prov == "" {
		prov = h.provider
	}

	// Create job
	job := &model.Job{
		ID:           uuid.New().String(),
		UserID:       userID,
		Prompt:       req.Prompt,
		Model:        req.Model,
		Provider:     prov,
		Priority:     req.Priority,
		Status:       model.JobStatusQueued,
		AttemptCount: 0,
		MaxRetries:   3,
		CreatedAt:    time.Now().UTC(),
	}

	if err := h.jobRepo.Create(r.Context(), job); err != nil {
		h.logger.Error("failed to create job", "error", err.Error(), "request_id", reqID)
		writeError(w, http.StatusInternalServerError, "internal server error", reqID)
		return
	}

	// Submit to worker pool
	if err := h.pool.Submit(job); err != nil {
		h.logger.Warn("failed to submit job to pool", "job_id", job.ID, "error", err.Error())
		errMsg := err.Error()
		_ = h.jobRepo.UpdateStatus(r.Context(), job.ID, model.JobStatusFailed, nil, &errMsg, nil, 0, nil)
		job.Status = model.JobStatusFailed
		job.Error = &errMsg
	}

	// Broadcast SSE event
	h.sseHub.Broadcast("job_created", job)

	h.logger.Info("job created",
		"job_id", job.ID,
		"user_id", userID,
		"prompt_length", len(req.Prompt),
		"request_id", reqID,
	)

	writeJSON(w, http.StatusCreated, model.NewSuccessResponse(job, reqID))
}

// List handles GET /api/jobs.
func (h *JobHandler) List(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	userID := middleware.GetUserID(r.Context())

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	jobs, total, err := h.jobRepo.ListByUserID(r.Context(), userID, page, limit)
	if err != nil {
		h.logger.Error("failed to list jobs", "error", err.Error(), "request_id", reqID)
		writeError(w, http.StatusInternalServerError, "internal server error", reqID)
		return
	}

	if jobs == nil {
		jobs = []model.Job{}
	}

	resp := model.JobListResponse{
		Jobs:  jobs,
		Total: total,
		Page:  page,
		Limit: limit,
	}

	writeJSON(w, http.StatusOK, model.NewSuccessResponse(resp, reqID))
}

// Get handles GET /api/jobs/{id}.
func (h *JobHandler) Get(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	userID := middleware.GetUserID(r.Context())
	jobID := chi.URLParam(r, "id")

	job, err := h.jobRepo.FindByID(r.Context(), jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, "job not found", reqID)
		return
	}

	if job.UserID != userID {
		writeError(w, http.StatusForbidden, "access denied", reqID)
		return
	}

	writeJSON(w, http.StatusOK, model.NewSuccessResponse(job, reqID))
}

// Cancel handles POST /api/jobs/{id}/cancel.
func (h *JobHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	userID := middleware.GetUserID(r.Context())
	jobID := chi.URLParam(r, "id")

	job, err := h.jobRepo.FindByID(r.Context(), jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, "job not found", reqID)
		return
	}

	if job.UserID != userID {
		writeError(w, http.StatusForbidden, "access denied", reqID)
		return
	}

	if !job.CanTransitionTo(model.JobStatusCancelled) {
		writeError(w, http.StatusBadRequest, "job cannot be cancelled in its current state", reqID)
		return
	}

	// Cancel in worker pool (if running)
	h.pool.CancelJob(job.ID)

	// Update status in database
	if err := h.jobRepo.UpdateStatus(r.Context(), job.ID, model.JobStatusCancelled, nil, nil, nil, job.AttemptCount, nil); err != nil {
		h.logger.Error("failed to cancel job", "error", err.Error(), "request_id", reqID)
		writeError(w, http.StatusInternalServerError, "internal server error", reqID)
		return
	}

	job.Status = model.JobStatusCancelled
	h.sseHub.Broadcast("job_updated", job)

	h.logger.Info("job cancelled", "job_id", job.ID, "request_id", reqID)
	writeJSON(w, http.StatusOK, model.NewSuccessResponse(job, reqID))
}
