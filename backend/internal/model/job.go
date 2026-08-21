package model

import (
	"errors"
	"time"
)

// JobStatus represents the current state of a job.
type JobStatus string

const (
	JobStatusQueued    JobStatus = "queued"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// validTransitions defines allowed state transitions for jobs.
var validTransitions = map[JobStatus][]JobStatus{
	JobStatusQueued:    {JobStatusRunning, JobStatusCancelled},
	JobStatusRunning:   {JobStatusCompleted, JobStatusFailed, JobStatusCancelled},
	JobStatusCompleted: {},
	JobStatusFailed:    {},
	JobStatusCancelled: {},
}

// ErrInvalidTransition is returned when an invalid job state transition is attempted.
var ErrInvalidTransition = errors.New("invalid job state transition")

// Job represents an AI processing job.
type Job struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id"`
	Prompt       string     `json:"prompt"`
	Model        string     `json:"model"`
	Provider     string     `json:"provider"`
	Priority     int        `json:"priority"`
	Status       JobStatus  `json:"status"`
	Response     *string    `json:"response,omitempty"`
	Error        *string    `json:"error,omitempty"`
	WorkerID     *string    `json:"worker_id,omitempty"`
	AttemptCount int        `json:"attempt_count"`
	MaxRetries   int        `json:"max_retries"`
	DurationMs   *int64     `json:"duration_ms,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
}

// CanTransitionTo checks whether a job can transition to the given target state.
func (j *Job) CanTransitionTo(target JobStatus) bool {
	allowed, ok := validTransitions[j.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == target {
			return true
		}
	}
	return false
}

// TransitionTo attempts to transition the job to the given target state.
// Returns ErrInvalidTransition if the transition is not allowed.
func (j *Job) TransitionTo(target JobStatus) error {
	if !j.CanTransitionTo(target) {
		return ErrInvalidTransition
	}
	j.Status = target
	now := time.Now().UTC()
	switch target {
	case JobStatusRunning:
		j.StartedAt = &now
	case JobStatusCompleted, JobStatusFailed, JobStatusCancelled:
		j.CompletedAt = &now
		if j.StartedAt != nil {
			dur := now.Sub(*j.StartedAt).Milliseconds()
			j.DurationMs = &dur
		}
	}
	return nil
}

// IsTerminal returns true if the job is in a terminal state.
func (j *Job) IsTerminal() bool {
	return j.Status == JobStatusCompleted ||
		j.Status == JobStatusFailed ||
		j.Status == JobStatusCancelled
}

// CreateJobRequest represents a request to create a new job.
type CreateJobRequest struct {
	Prompt   string `json:"prompt" validate:"required,min=1,max=4096"`
	Model    string `json:"model" validate:"omitempty,max=64"`
	Provider string `json:"provider" validate:"omitempty,oneof=mock openai"`
	Priority int    `json:"priority" validate:"omitempty,min=0,max=10"`
}

// JobListResponse wraps a list of jobs with pagination info.
type JobListResponse struct {
	Jobs  []Job `json:"jobs"`
	Total int   `json:"total"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
}
