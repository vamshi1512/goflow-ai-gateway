package provider

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// MockProvider returns deterministic but realistic AI responses without requiring an API key.
type MockProvider struct{}

// NewMockProvider creates a new MockProvider.
func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

// Name returns the provider name.
func (p *MockProvider) Name() string {
	return "mock"
}

// Generate produces a deterministic mock response based on the prompt content.
// It simulates realistic processing latency.
func (p *MockProvider) Generate(ctx context.Context, req PromptRequest) (AIResponse, error) {
	// Simulate processing time (200-800ms)
	delay := time.Duration(200+rand.Intn(600)) * time.Millisecond

	select {
	case <-ctx.Done():
		return AIResponse{}, ctx.Err()
	case <-time.After(delay):
		// Continue processing
	}

	content := generateMockContent(req.Prompt)
	model := req.Model
	if model == "" {
		model = "mock-gpt-4"
	}

	return AIResponse{
		Content:      content,
		Model:        model,
		Provider:     "mock",
		TokensUsed:   len(strings.Fields(content)) * 2,
		FinishReason: "stop",
	}, nil
}

// generateMockContent produces varied responses based on prompt content.
func generateMockContent(prompt string) string {
	lower := strings.ToLower(prompt)
	hash := sha256.Sum256([]byte(prompt))
	seed := int(hash[0])

	// Respond contextually based on prompt keywords
	switch {
	case strings.Contains(lower, "summarize") || strings.Contains(lower, "summary"):
		return generateSummaryResponse(prompt, seed)
	case strings.Contains(lower, "code") || strings.Contains(lower, "function") || strings.Contains(lower, "implement"):
		return generateCodeResponse(prompt, seed)
	case strings.Contains(lower, "explain"):
		return generateExplainResponse(prompt, seed)
	case strings.Contains(lower, "translate"):
		return generateTranslateResponse(seed)
	case strings.Contains(lower, "test") || strings.Contains(lower, "testing"):
		return generateTestResponse(seed)
	case strings.Contains(lower, "analyze") || strings.Contains(lower, "analysis"):
		return generateAnalysisResponse(prompt, seed)
	default:
		return generateGeneralResponse(prompt, seed)
	}
}

func generateSummaryResponse(prompt string, seed int) string {
	summaries := []string{
		"The document discusses the evolution of distributed systems architecture, highlighting the shift from monolithic designs to microservices. Key points include the importance of service discovery, fault tolerance patterns such as circuit breakers, and the role of event-driven architectures in achieving loose coupling. The author argues that while microservices introduce operational complexity, the benefits in scalability and team autonomy justify the trade-off for most growing organizations.",
		"This text examines modern approaches to concurrent programming, focusing on the goroutine model used in Go. It compares cooperative vs preemptive scheduling, channel-based communication vs shared memory, and discusses practical patterns for building worker pools. The conclusion emphasizes that simplicity in concurrency design leads to more maintainable and less error-prone systems.",
		"The article reviews recent advances in AI-assisted software development, covering code generation, automated testing, and intelligent code review. It presents benchmark data showing a 30-40%% productivity improvement when developers use AI pair programming tools, while cautioning that human oversight remains essential for architectural decisions and security-sensitive code.",
	}
	return summaries[seed%len(summaries)]
}

func generateCodeResponse(prompt string, seed int) string {
	responses := []string{
		"Here's a concurrent worker pool implementation in Go:\n\n```go\ntype Pool struct {\n    workers int\n    jobs    chan Job\n    wg      sync.WaitGroup\n}\n\nfunc NewPool(workers int) *Pool {\n    return &Pool{\n        workers: workers,\n        jobs:    make(chan Job, workers*2),\n    }\n}\n\nfunc (p *Pool) Start(ctx context.Context) {\n    for i := 0; i < p.workers; i++ {\n        p.wg.Add(1)\n        go p.worker(ctx, i)\n    }\n}\n```\n\nThis implementation uses a buffered channel for job distribution and context-based cancellation for graceful shutdown.",
		"Here's a rate limiter using the token bucket algorithm:\n\n```go\ntype RateLimiter struct {\n    mu       sync.Mutex\n    tokens   float64\n    max      float64\n    rate     float64\n    lastTime time.Time\n}\n\nfunc (rl *RateLimiter) Allow() bool {\n    rl.mu.Lock()\n    defer rl.mu.Unlock()\n    now := time.Now()\n    elapsed := now.Sub(rl.lastTime).Seconds()\n    rl.tokens = min(rl.max, rl.tokens+elapsed*rl.rate)\n    rl.lastTime = now\n    if rl.tokens >= 1 {\n        rl.tokens--\n        return true\n    }\n    return false\n}\n```\n\nThis provides thread-safe rate limiting with configurable burst capacity.",
		"Here's a retry mechanism with exponential backoff:\n\n```go\nfunc WithRetry(ctx context.Context, maxRetries int, fn func() error) error {\n    var lastErr error\n    for attempt := 0; attempt <= maxRetries; attempt++ {\n        if err := fn(); err != nil {\n            lastErr = err\n            backoff := time.Duration(1<<uint(attempt)) * time.Second\n            select {\n            case <-ctx.Done():\n                return ctx.Err()\n            case <-time.After(backoff):\n                continue\n            }\n        }\n        return nil\n    }\n    return fmt.Errorf(\"max retries exceeded: %w\", lastErr)\n}\n```\n\nThe backoff doubles with each attempt, and context cancellation is respected at every retry boundary.",
	}
	return responses[seed%len(responses)]
}

func generateExplainResponse(prompt string, seed int) string {
	explanations := []string{
		"Context in Go serves two primary purposes: carrying request-scoped data and managing cancellation signals. When a parent context is cancelled, all derived contexts are also cancelled, creating a tree of cancellation that propagates cleanly through your call stack. This is particularly important in HTTP servers where a client disconnect should terminate any in-flight database queries or external API calls, preventing resource waste.",
		"A worker pool pattern distributes tasks across a fixed number of goroutines, preventing unbounded concurrency. Jobs are sent through a channel, and each worker goroutine reads from this shared channel. This provides natural load balancing — idle workers pick up jobs as they become available. The pool size should typically match the nature of the work: CPU-bound tasks benefit from GOMAXPROCS workers, while I/O-bound tasks can use more.",
		"JWT (JSON Web Tokens) work by encoding claims into a base64 payload, signed with a secret key. The server generates a token on login and the client includes it in subsequent requests via the Authorization header. The server validates the signature without needing to query a database, making it stateless. Token expiration adds a time-based security boundary, requiring periodic re-authentication.",
	}
	return explanations[seed%len(explanations)]
}

func generateTranslateResponse(seed int) string {
	return "La traduction demandée a été effectuée avec succès. Le texte original a été converti en préservant le sens et le contexte culturel, tout en adaptant les expressions idiomatiques à la langue cible."
}

func generateTestResponse(seed int) string {
	responses := []string{
		"Here's a comprehensive test strategy for the worker pool:\n\n1. **Unit Tests**: Verify individual worker behavior, including job processing, error handling, and context cancellation.\n2. **Concurrency Tests**: Run with `-race` flag to detect data races. Submit 1000 jobs across 4 workers and verify all complete.\n3. **Shutdown Tests**: Verify graceful shutdown completes in-flight jobs without accepting new ones.\n4. **Timeout Tests**: Ensure workers respect context deadlines and don't hang on slow operations.\n\nKey metrics to assert: zero goroutine leaks, all jobs reach terminal state, no lost results.",
		"Testing concurrent systems requires special attention to non-determinism. Use synchronization primitives in tests to ensure reproducible behavior. The `testing.T.Parallel()` method helps verify that your code handles concurrent access correctly. Always run `go test -race` to catch subtle data races that might not manifest under normal testing conditions.",
	}
	return responses[seed%len(responses)]
}

func generateAnalysisResponse(prompt string, seed int) string {
	return fmt.Sprintf("Analysis of the provided input reveals several key patterns:\n\n**Structural Observations:**\n- The data shows a clear hierarchical organization with 3 main clusters\n- Temporal patterns indicate peak activity during business hours (9AM-5PM UTC)\n- There is a strong correlation (r=0.87) between input complexity and processing time\n\n**Recommendations:**\n1. Optimize the processing pipeline for the most common input pattern (43%% of requests)\n2. Implement caching for repeated queries to reduce average latency by ~60%%\n3. Consider horizontal scaling when queue depth exceeds %d concurrent jobs\n\n**Risk Assessment:** Low risk for the current throughput. Monitor the p99 latency as it approaches the 5-second threshold.", 10+seed%20)
}

func generateGeneralResponse(prompt string, seed int) string {
	responses := []string{
		"Based on the query, here are the key considerations:\n\nThe problem space involves balancing throughput with latency constraints. In distributed systems, this typically requires careful tuning of concurrency parameters, connection pooling, and backpressure mechanisms.\n\nA practical approach would be to start with conservative settings (e.g., 4 workers, 100-item queue buffer) and adjust based on observed metrics. The most important signals to monitor are queue depth (indicating backpressure), p95 latency (indicating tail performance), and error rate (indicating system health).\n\nThis aligns with the principle of starting simple and scaling based on measured bottlenecks rather than anticipated ones.",
		"This is an interesting question that touches on several areas of software engineering.\n\nFrom an architectural perspective, the recommended approach is to use a layered design that separates concerns clearly: an API layer for request handling, a service layer for business logic, and a data layer for persistence. This separation enables independent testing, easier refactoring, and clearer ownership boundaries.\n\nThe key trade-off to consider is between simplicity and extensibility. Over-engineering early creates maintenance burden, while under-engineering creates technical debt. The sweet spot is designing interfaces that are stable but implementations that are easy to swap.",
		"Great question. Let me break this down into actionable steps:\n\n1. **Define the interface** — Start with the contract between components before implementing internals\n2. **Implement the happy path** — Get the basic flow working end-to-end first\n3. **Add error handling** — Handle the known failure modes with appropriate retries and fallbacks\n4. **Add observability** — Instrument with structured logging and metrics so you can understand production behavior\n5. **Test the edges** — Write tests for boundary conditions, concurrent access, and failure scenarios\n\nThis incremental approach reduces the risk of building the wrong thing and keeps the feedback loop tight.",
	}
	return responses[seed%len(responses)]
}
