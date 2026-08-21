package model

import (
	"testing"
)

func TestJobCanTransitionTo(t *testing.T) {
	tests := []struct {
		name   string
		from   JobStatus
		to     JobStatus
		expect bool
	}{
		{"queued to running", JobStatusQueued, JobStatusRunning, true},
		{"queued to cancelled", JobStatusQueued, JobStatusCancelled, true},
		{"queued to completed", JobStatusQueued, JobStatusCompleted, false},
		{"queued to failed", JobStatusQueued, JobStatusFailed, false},
		{"running to completed", JobStatusRunning, JobStatusCompleted, true},
		{"running to failed", JobStatusRunning, JobStatusFailed, true},
		{"running to cancelled", JobStatusRunning, JobStatusCancelled, true},
		{"running to queued", JobStatusRunning, JobStatusQueued, false},
		{"completed to anything", JobStatusCompleted, JobStatusRunning, false},
		{"completed to failed", JobStatusCompleted, JobStatusFailed, false},
		{"failed to anything", JobStatusFailed, JobStatusRunning, false},
		{"cancelled to anything", JobStatusCancelled, JobStatusRunning, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := &Job{Status: tt.from}
			result := job.CanTransitionTo(tt.to)
			if result != tt.expect {
				t.Errorf("CanTransitionTo(%s -> %s) = %v, want %v", tt.from, tt.to, result, tt.expect)
			}
		})
	}
}

func TestJobTransitionTo(t *testing.T) {
	t.Run("valid transition sets status", func(t *testing.T) {
		job := &Job{Status: JobStatusQueued}
		err := job.TransitionTo(JobStatusRunning)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if job.Status != JobStatusRunning {
			t.Errorf("status = %s, want %s", job.Status, JobStatusRunning)
		}
		if job.StartedAt == nil {
			t.Error("StartedAt should be set when transitioning to running")
		}
	})

	t.Run("invalid transition returns error", func(t *testing.T) {
		job := &Job{Status: JobStatusCompleted}
		err := job.TransitionTo(JobStatusRunning)
		if err != ErrInvalidTransition {
			t.Errorf("error = %v, want ErrInvalidTransition", err)
		}
	})

	t.Run("completing sets CompletedAt and DurationMs", func(t *testing.T) {
		job := &Job{Status: JobStatusQueued}
		_ = job.TransitionTo(JobStatusRunning)
		err := job.TransitionTo(JobStatusCompleted)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if job.CompletedAt == nil {
			t.Error("CompletedAt should be set")
		}
		if job.DurationMs == nil {
			t.Error("DurationMs should be set")
		}
	})
}

func TestJobIsTerminal(t *testing.T) {
	tests := []struct {
		status   JobStatus
		terminal bool
	}{
		{JobStatusQueued, false},
		{JobStatusRunning, false},
		{JobStatusCompleted, true},
		{JobStatusFailed, true},
		{JobStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			job := &Job{Status: tt.status}
			if job.IsTerminal() != tt.terminal {
				t.Errorf("IsTerminal() = %v, want %v", job.IsTerminal(), tt.terminal)
			}
		})
	}
}
