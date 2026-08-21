package model

// APIResponse is the standard envelope for all API responses.
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     *APIError   `json:"error,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
}

// APIError represents a structured error response.
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// NewSuccessResponse creates a standard success response.
func NewSuccessResponse(data interface{}, requestID string) APIResponse {
	return APIResponse{
		Success:   true,
		Data:      data,
		RequestID: requestID,
	}
}

// NewErrorResponse creates a standard error response.
func NewErrorResponse(code int, message, details, requestID string) APIResponse {
	return APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
		RequestID: requestID,
	}
}

// Metrics represents system-wide operational metrics.
type Metrics struct {
	Jobs    JobMetrics    `json:"jobs"`
	Workers WorkerMetrics `json:"workers"`
	System  SystemMetrics `json:"system"`
}

// JobMetrics tracks job-related statistics.
type JobMetrics struct {
	Total     int64   `json:"total"`
	Queued    int64   `json:"queued"`
	Running   int64   `json:"running"`
	Completed int64   `json:"completed"`
	Failed    int64   `json:"failed"`
	Cancelled int64   `json:"cancelled"`
	AvgDurMs  float64 `json:"avg_duration_ms"`
	Retries   int64   `json:"total_retries"`
}

// WorkerMetrics tracks worker pool statistics.
type WorkerMetrics struct {
	Total  int `json:"total"`
	Active int `json:"active"`
	Idle   int `json:"idle"`
}

// WorkerInfo represents the current state of a single worker.
type WorkerInfo struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	JobID  string `json:"job_id,omitempty"`
}

// SystemMetrics tracks system-level statistics.
type SystemMetrics struct {
	QueueDepth    int    `json:"queue_depth"`
	Uptime        string `json:"uptime"`
	ProviderUsage map[string]int64 `json:"provider_usage"`
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// ReadyResponse represents the readiness check response.
type ReadyResponse struct {
	Status   string            `json:"status"`
	Services map[string]string `json:"services"`
}
