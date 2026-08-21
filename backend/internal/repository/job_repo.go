package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
)

type JobRepo struct {
	pool *pgxpool.Pool
}

func NewJobRepo(pool *pgxpool.Pool) *JobRepo {
	return &JobRepo{pool: pool}
}

func (r *JobRepo) Create(ctx context.Context, job *model.Job) error {
	query := `INSERT INTO jobs (id, user_id, prompt, model, provider, priority, status, response, error, worker_id, attempt_count, max_retries, duration_ms, created_at, started_at, completed_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`
	_, err := r.pool.Exec(ctx, query, job.ID, job.UserID, job.Prompt, job.Model, job.Provider, job.Priority, job.Status, job.Response, job.Error, job.WorkerID, job.AttemptCount, job.MaxRetries, job.DurationMs, job.CreatedAt, job.StartedAt, job.CompletedAt)
	return err
}

func (r *JobRepo) FindByID(ctx context.Context, id string) (*model.Job, error) {
	var job model.Job
	query := `SELECT id, user_id, prompt, model, provider, priority, status, response, error, worker_id, attempt_count, max_retries, duration_ms, created_at, started_at, completed_at FROM jobs WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&job.ID, &job.UserID, &job.Prompt, &job.Model, &job.Provider, &job.Priority, &job.Status, &job.Response, &job.Error, &job.WorkerID, &job.AttemptCount, &job.MaxRetries, &job.DurationMs, &job.CreatedAt, &job.StartedAt, &job.CompletedAt,
	)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &job, nil
}

func (r *JobRepo) ListByUserID(ctx context.Context, userID string, page, limit int) ([]model.Job, int, error) {
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	var total int
	countQuery := `SELECT COUNT(*) FROM jobs WHERE user_id = $1`
	if err := r.pool.QueryRow(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT id, user_id, prompt, model, provider, priority, status, response, error, worker_id, attempt_count, max_retries, duration_ms, created_at, started_at, completed_at FROM jobs WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var jobs []model.Job
	for rows.Next() {
		var job model.Job
		err := rows.Scan(
			&job.ID, &job.UserID, &job.Prompt, &job.Model, &job.Provider, &job.Priority, &job.Status, &job.Response, &job.Error, &job.WorkerID, &job.AttemptCount, &job.MaxRetries, &job.DurationMs, &job.CreatedAt, &job.StartedAt, &job.CompletedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		jobs = append(jobs, job)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return jobs, total, nil
}

func (r *JobRepo) UpdateStatus(ctx context.Context, id string, status model.JobStatus, response *string, errorMsg *string, workerID *string, attemptCount int, durationMs *int64) error {
	query := `UPDATE jobs SET status = $1, response = $2, error = $3, worker_id = $4, attempt_count = $5, duration_ms = $6 WHERE id = $7`
	_, err := r.pool.Exec(ctx, query, status, response, errorMsg, workerID, attemptCount, durationMs, id)
	return err
}

func (r *JobRepo) GetMetrics(ctx context.Context) (*model.JobMetrics, error) {
	var m model.JobMetrics
	query := `SELECT 
		COUNT(*) as total, 
		COUNT(*) FILTER (WHERE status = 'queued') as queued,
		COUNT(*) FILTER (WHERE status = 'running') as running,
		COUNT(*) FILTER (WHERE status = 'completed') as completed,
		COUNT(*) FILTER (WHERE status = 'failed') as failed,
		COUNT(*) FILTER (WHERE status = 'cancelled') as cancelled,
		COALESCE(AVG(duration_ms), 0) as avg_duration_ms,
		COALESCE(SUM(attempt_count), 0) as retries
	FROM jobs`
	
	err := r.pool.QueryRow(ctx, query).Scan(
		&m.Total, &m.Queued, &m.Running, &m.Completed, &m.Failed, &m.Cancelled, &m.AvgDurMs, &m.Retries,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
