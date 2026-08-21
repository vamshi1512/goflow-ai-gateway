package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/cache"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/repository"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/worker"
)

// JobService handles job orchestration between the API, worker pool, and persistence.
type JobService struct {
	jobRepo *repository.JobRepo
	pool    *worker.Pool
	cache   *cache.Cache
	logger  *slog.Logger

	// Callback for SSE broadcast
	onJobUpdate func(event string, data interface{})
}

// NewJobService creates a new JobService.
func NewJobService(
	jobRepo *repository.JobRepo,
	pool *worker.Pool,
	cache *cache.Cache,
	logger *slog.Logger,
	onJobUpdate func(event string, data interface{}),
) *JobService {
	svc := &JobService{
		jobRepo:     jobRepo,
		pool:        pool,
		cache:       cache,
		logger:      logger,
		onJobUpdate: onJobUpdate,
	}
	return svc
}

// CreateAndSubmit creates a job, persists it, and submits it to the worker pool.
func (s *JobService) CreateAndSubmit(ctx context.Context, userID string, req model.CreateJobRequest, provider string, maxRetries int) (*model.Job, error) {
	// Check cache for identical prompt
	promptHash := hashPrompt(req.Prompt, req.Model)
	if cached, err := s.cache.GetCachedResponse(ctx, promptHash); err == nil && cached != nil {
		s.logger.Info("cache hit for prompt", "prompt_hash", promptHash)
		// Create a completed job immediately from cache
		job := &model.Job{
			ID:           uuid.New().String(),
			UserID:       userID,
			Prompt:       req.Prompt,
			Model:        req.Model,
			Provider:     provider,
			Priority:     req.Priority,
			Status:       model.JobStatusCompleted,
			Response:     cached,
			AttemptCount: 0,
			MaxRetries:   maxRetries,
			CreatedAt:    time.Now().UTC(),
		}
		now := time.Now().UTC()
		job.StartedAt = &now
		job.CompletedAt = &now
		zero := int64(0)
		job.DurationMs = &zero

		if err := s.jobRepo.Create(ctx, job); err != nil {
			return nil, fmt.Errorf("create cached job: %w", err)
		}

		if s.onJobUpdate != nil {
			s.onJobUpdate("job_created", job)
		}
		return job, nil
	}

	// Create a new job in queued state
	if req.Model == "" {
		req.Model = "mock-gpt-4"
	}

	job := &model.Job{
		ID:           uuid.New().String(),
		UserID:       userID,
		Prompt:       req.Prompt,
		Model:        req.Model,
		Provider:     provider,
		Priority:     req.Priority,
		Status:       model.JobStatusQueued,
		AttemptCount: 0,
		MaxRetries:   maxRetries,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.jobRepo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("create job: %w", err)
	}

	if s.onJobUpdate != nil {
		s.onJobUpdate("job_created", job)
	}

	// Submit to worker pool
	if err := s.pool.Submit(job); err != nil {
		// Update status to failed if we can't submit
		errMsg := err.Error()
		_ = s.jobRepo.UpdateStatus(ctx, job.ID, model.JobStatusFailed, nil, &errMsg, nil, 0, nil)
		job.Status = model.JobStatusFailed
		job.Error = &errMsg

		if s.onJobUpdate != nil {
			s.onJobUpdate("job_updated", job)
		}

		return job, nil // Return job even though it failed to queue
	}

	return job, nil
}

// ProcessResult handles the result from a worker and updates the job.
// This is passed as the JobProcessor callback to the worker pool.
func (s *JobService) ProcessResult(jobID string, result *worker.Result) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if result.Error != nil {
		// Job failed
		errMsg := result.Error.Error()
		status := model.JobStatusFailed
		if result.Error == context.Canceled {
			status = model.JobStatusCancelled
		}

		if err := s.jobRepo.UpdateStatus(ctx, jobID, status, nil, &errMsg, nil, 0, nil); err != nil {
			s.logger.Error("failed to update job status",
				"job_id", jobID,
				"error", err.Error(),
			)
		}

		if s.onJobUpdate != nil {
			job, _ := s.jobRepo.FindByID(ctx, jobID)
			if job != nil {
				s.onJobUpdate("job_updated", job)
			}
		}
		return
	}

	// Job succeeded
	response := result.Response.Content
	var durationMs *int64

	// Get the job to calculate duration
	job, err := s.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		s.logger.Error("failed to find job for result", "job_id", jobID, "error", err.Error())
		return
	}

	if job.StartedAt != nil {
		dur := time.Now().UTC().Sub(*job.StartedAt).Milliseconds()
		durationMs = &dur
	} else {
		dur := time.Since(job.CreatedAt).Milliseconds()
		durationMs = &dur
	}

	workerID := job.WorkerID

	if err := s.jobRepo.UpdateStatus(ctx, jobID, model.JobStatusCompleted, &response, nil, workerID, job.AttemptCount, durationMs); err != nil {
		s.logger.Error("failed to update job status",
			"job_id", jobID,
			"error", err.Error(),
		)
		return
	}

	// Cache the response
	promptHash := hashPrompt(job.Prompt, job.Model)
	if err := s.cache.SetCachedResponse(ctx, promptHash, response, 30*time.Minute); err != nil {
		s.logger.Warn("failed to cache response", "job_id", jobID, "error", err.Error())
	}

	if s.onJobUpdate != nil {
		updatedJob, _ := s.jobRepo.FindByID(ctx, jobID)
		if updatedJob != nil {
			s.onJobUpdate("job_updated", updatedJob)
		}
	}

	s.logger.Info("job result processed",
		"job_id", jobID,
		"provider", result.Response.Provider,
		"tokens", result.Response.TokensUsed,
		"duration_ms", durationMs,
	)
}

func hashPrompt(prompt, model string) string {
	h := sha256.Sum256([]byte(prompt + "|" + model))
	return fmt.Sprintf("%x", h[:16])
}
