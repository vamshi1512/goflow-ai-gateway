package worker

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/provider"
)

// WorkerState represents the current state of a worker.
type WorkerState struct {
	ID     string `json:"id"`
	Status string `json:"status"` // "idle" or "busy"
	JobID  string `json:"job_id,omitempty"`
}

// Result represents the outcome of a worker processing a job.
type Result struct {
	JobID    string
	Response *provider.AIResponse
	Error    error
}

// JobProcessor is the callback invoked after a worker finishes processing a job.
type JobProcessor func(jobID string, result *Result)

// Pool manages a pool of worker goroutines that process jobs concurrently.
// Jobs are distributed via a channel. Workers pull jobs from the channel,
// invoke the AI provider, and send results through a callback.
type Pool struct {
	workerCount int
	jobChan     chan *model.Job
	cancelFuncs sync.Map // jobID -> context.CancelFunc
	provider    provider.AIProvider
	processor   JobProcessor
	logger      *slog.Logger

	// Worker state tracking
	workerStates []WorkerState
	stateMu      sync.RWMutex

	// Metrics
	activeWorkers atomic.Int64
	totalRetries  atomic.Int64
	providerUsage sync.Map // provider name -> count

	// Lifecycle
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Configuration
	maxRetries     int
	retryBaseDelay time.Duration
	aiTimeout      time.Duration
}

// NewPool creates a new worker pool.
func NewPool(
	workerCount int,
	queueSize int,
	aiProvider provider.AIProvider,
	processor JobProcessor,
	logger *slog.Logger,
	maxRetries int,
	retryBaseDelay time.Duration,
	aiTimeout time.Duration,
) *Pool {
	ctx, cancel := context.WithCancel(context.Background())

	states := make([]WorkerState, workerCount)
	for i := 0; i < workerCount; i++ {
		states[i] = WorkerState{
			ID:     fmt.Sprintf("worker-%d", i+1),
			Status: "idle",
		}
	}

	return &Pool{
		workerCount:    workerCount,
		jobChan:        make(chan *model.Job, queueSize),
		provider:       aiProvider,
		processor:      processor,
		logger:         logger,
		workerStates:   states,
		ctx:            ctx,
		cancel:         cancel,
		maxRetries:     maxRetries,
		retryBaseDelay: retryBaseDelay,
		aiTimeout:      aiTimeout,
	}
}

// Start launches all worker goroutines.
func (p *Pool) Start() {
	p.logger.Info("starting worker pool", "workers", p.workerCount)

	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// Submit adds a job to the processing queue.
// Returns an error if the queue is full or the pool is shutting down.
func (p *Pool) Submit(job *model.Job) error {
	select {
	case <-p.ctx.Done():
		return fmt.Errorf("worker pool is shutting down")
	case p.jobChan <- job:
		p.logger.Info("job submitted to queue",
			"job_id", job.ID,
			"prompt_length", len(job.Prompt),
			"queue_depth", len(p.jobChan),
		)
		return nil
	default:
		return fmt.Errorf("job queue is full (capacity: %d)", cap(p.jobChan))
	}
}

// CancelJob cancels a specific job if it is currently being processed.
func (p *Pool) CancelJob(jobID string) bool {
	if cancelFn, ok := p.cancelFuncs.LoadAndDelete(jobID); ok {
		cancelFn.(context.CancelFunc)()
		p.logger.Info("job cancelled", "job_id", jobID)
		return true
	}
	return false
}

// Stop gracefully shuts down the worker pool.
// It stops accepting new jobs and waits for in-flight jobs to complete.
func (p *Pool) Stop() {
	p.logger.Info("stopping worker pool")
	p.cancel()
	close(p.jobChan)
	p.wg.Wait()
	p.logger.Info("worker pool stopped")
}

// QueueDepth returns the current number of jobs waiting in the queue.
func (p *Pool) QueueDepth() int {
	return len(p.jobChan)
}

// ActiveWorkerCount returns the number of workers currently processing jobs.
func (p *Pool) ActiveWorkerCount() int {
	return int(p.activeWorkers.Load())
}

// TotalRetries returns the total number of retries across all jobs.
func (p *Pool) TotalRetries() int64 {
	return p.totalRetries.Load()
}

// WorkerStates returns the current state of all workers.
func (p *Pool) WorkerStates() []WorkerState {
	p.stateMu.RLock()
	defer p.stateMu.RUnlock()
	result := make([]WorkerState, len(p.workerStates))
	copy(result, p.workerStates)
	return result
}

// ProviderUsage returns usage counts per provider.
func (p *Pool) ProviderUsage() map[string]int64 {
	usage := make(map[string]int64)
	p.providerUsage.Range(func(key, value interface{}) bool {
		usage[key.(string)] = value.(int64)
		return true
	})
	return usage
}

// worker is the main goroutine loop for each worker in the pool.
func (p *Pool) worker(id int) {
	defer p.wg.Done()
	workerID := fmt.Sprintf("worker-%d", id+1)
	logger := p.logger.With("worker_id", workerID)
	logger.Info("worker started")

	for job := range p.jobChan {
		// Check if pool is shutting down
		select {
		case <-p.ctx.Done():
			logger.Info("worker shutting down, skipping job", "job_id", job.ID)
			return
		default:
		}

		p.processJob(id, workerID, job, logger)
	}

	logger.Info("worker stopped")
}

// processJob handles the execution of a single job with retry logic.
func (p *Pool) processJob(id int, workerID string, job *model.Job, logger *slog.Logger) {
	// Mark worker as busy
	p.setWorkerState(id, "busy", job.ID)
	p.activeWorkers.Add(1)

	defer func() {
		p.setWorkerState(id, "idle", "")
		p.activeWorkers.Add(-1)
	}()

	// Create a cancellable context for this job
	jobCtx, jobCancel := context.WithCancel(p.ctx)
	defer jobCancel()

	// Store cancel function so the job can be externally cancelled
	p.cancelFuncs.Store(job.ID, jobCancel)
	defer p.cancelFuncs.Delete(job.ID)

	logger = logger.With("job_id", job.ID)
	logger.Info("processing job", "prompt_length", len(job.Prompt))

	// Set worker ID on job
	job.WorkerID = &workerID

	// Attempt processing with retries
	var lastErr error
	for attempt := 0; attempt <= p.maxRetries; attempt++ {
		if attempt > 0 {
			p.totalRetries.Add(1)
			backoff := p.calculateBackoff(attempt)
			logger.Info("retrying job",
				"attempt", attempt+1,
				"backoff", backoff.String(),
			)

			select {
			case <-jobCtx.Done():
				p.processor(job.ID, &Result{
					JobID: job.ID,
					Error: jobCtx.Err(),
				})
				return
			case <-time.After(backoff):
			}
		}

		job.AttemptCount = attempt + 1

		// Create a timeout context for the AI call
		aiCtx, aiCancel := context.WithTimeout(jobCtx, p.aiTimeout)

		resp, err := p.provider.Generate(aiCtx, provider.PromptRequest{
			Prompt: job.Prompt,
			Model:  job.Model,
		})
		aiCancel()

		if err == nil {
			// Track provider usage
			p.incrementProviderUsage(resp.Provider)

			p.processor(job.ID, &Result{
				JobID:    job.ID,
				Response: &resp,
			})
			logger.Info("job completed",
				"attempt", attempt+1,
				"provider", resp.Provider,
				"tokens", resp.TokensUsed,
			)
			return
		}

		lastErr = err
		logger.Warn("job attempt failed",
			"attempt", attempt+1,
			"error", err.Error(),
		)

		// Don't retry on context cancellation
		if jobCtx.Err() != nil {
			break
		}
	}

	// All attempts exhausted
	p.processor(job.ID, &Result{
		JobID: job.ID,
		Error: fmt.Errorf("max retries (%d) exceeded: %w", p.maxRetries, lastErr),
	})
	logger.Error("job failed after all retries",
		"attempts", job.AttemptCount,
		"error", lastErr.Error(),
	)
}

// calculateBackoff returns the backoff duration for a given attempt using
// exponential backoff with jitter.
func (p *Pool) calculateBackoff(attempt int) time.Duration {
	backoff := float64(p.retryBaseDelay) * math.Pow(2, float64(attempt-1))
	jitter := rand.Float64() * float64(p.retryBaseDelay)
	return time.Duration(backoff + jitter)
}

// setWorkerState updates the state of a specific worker.
func (p *Pool) setWorkerState(id int, status, jobID string) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	if id < len(p.workerStates) {
		p.workerStates[id].Status = status
		p.workerStates[id].JobID = jobID
	}
}

// incrementProviderUsage atomically increments usage counter for a provider.
func (p *Pool) incrementProviderUsage(providerName string) {
	for {
		val, _ := p.providerUsage.LoadOrStore(providerName, int64(0))
		current := val.(int64)
		if p.providerUsage.CompareAndSwap(providerName, current, current+1) {
			return
		}
	}
}
