package worker

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/provider"
)

type mockSuccessProvider struct{}

func (p *mockSuccessProvider) Name() string { return "mock-success" }
func (p *mockSuccessProvider) Generate(ctx context.Context, req provider.PromptRequest) (provider.AIResponse, error) {
	return provider.AIResponse{
		Content:  "success: " + req.Prompt,
		Model:    req.Model,
		Provider: "mock-success",
	}, nil
}

type mockSlowProvider struct {
	delay time.Duration
}

func (p *mockSlowProvider) Name() string { return "mock-slow" }
func (p *mockSlowProvider) Generate(ctx context.Context, req provider.PromptRequest) (provider.AIResponse, error) {
	select {
	case <-ctx.Done():
		return provider.AIResponse{}, ctx.Err()
	case <-time.After(p.delay):
		return provider.AIResponse{
			Content:  "slow response",
			Model:    req.Model,
			Provider: "mock-slow",
		}, nil
	}
}

func TestWorkerPoolExecution(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))

	var mu sync.Mutex
	results := make(map[string]*Result)
	var wg sync.WaitGroup

	processor := func(jobID string, res *Result) {
		mu.Lock()
		results[jobID] = res
		mu.Unlock()
		wg.Done()
	}

	p := NewPool(2, 10, &mockSuccessProvider{}, processor, logger, 0, 10*time.Millisecond, 1*time.Second)
	p.Start()
	defer p.Stop()

	job := &model.Job{
		ID:     "job-1",
		Prompt: "hello",
		Model:  "model-1",
		Status: model.JobStatusQueued,
	}

	wg.Add(1)
	err := p.Submit(job)
	if err != nil {
		t.Fatalf("Failed to submit job: %v", err)
	}

	wg.Wait()

	mu.Lock()
	res, exists := results["job-1"]
	mu.Unlock()

	if !exists {
		t.Fatal("Job was not processed")
	}
	if res.Error != nil {
		t.Fatalf("Job failed with error: %v", res.Error)
	}
	if res.Response.Content != "success: hello" {
		t.Errorf("Expected response 'success: hello', got '%s'", res.Response.Content)
	}
}

func TestWorkerPoolJobCancellation(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))

	var mu sync.Mutex
	var cancelledResult *Result
	var wg sync.WaitGroup

	processor := func(jobID string, res *Result) {
		mu.Lock()
		if res.Error != nil && (errors.Is(res.Error, context.Canceled) || res.Error.Error() == "context canceled") {
			cancelledResult = res
		}
		mu.Unlock()
		wg.Done()
	}

	// Slow provider simulates long-running job (1 second delay)
	slowProv := &mockSlowProvider{delay: 1 * time.Second}
	p := NewPool(1, 10, slowProv, processor, logger, 0, 10*time.Millisecond, 2*time.Second)
	p.Start()
	defer p.Stop()

	job := &model.Job{
		ID:     "job-cancel",
		Prompt: "slow task",
		Status: model.JobStatusQueued,
	}

	wg.Add(1)
	_ = p.Submit(job)

	// Wait briefly for worker to start processing
	time.Sleep(50 * time.Millisecond)

	// Cancel the job
	cancelled := p.CancelJob("job-cancel")
	if !cancelled {
		t.Error("Failed to cancel job")
	}

	wg.Wait()

	mu.Lock()
	res := cancelledResult
	mu.Unlock()

	if res == nil {
		t.Fatal("Job was not reported as cancelled")
	}
}
