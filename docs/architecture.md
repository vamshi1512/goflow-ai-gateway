# GoFlow AI Gateway Architecture

This document describes the high-level architecture and flow of the GoFlow AI Gateway.

## System Overview

```text
React + TypeScript Frontend
          |
          v
      Go REST API
          |
    -----------------
    |       |       |
 Auth   Job Queue  Metrics
          |
     Worker Pool
          |
   AI Provider Layer
          |
   ------------------
   |                |
Mock Provider   OpenAI-Compatible Provider
          |
    PostgreSQL
          |
       Redis
```

The application is structured around a Go REST API backend and a React/TypeScript frontend:
- **Frontend**: A dashboard that provides monitoring capabilities for queue status, worker state, metrics, and prompt submission.
- **Go REST API**: Handlers expose REST endpoints, protected by JWT authentication and Redis sliding-window rate limiting.
- **Job Queue**: A channel-buffered queue where incoming requests are placed.
- **Worker Pool**: A fixed size pool of worker goroutines reading from the job channel and processing AI requests concurrently.
- **AI Provider Layer**: Abstract interface implemented by a Mock Provider (for demos/testing) and an OpenAI-Compatible Provider.
- **PostgreSQL**: Durable storage for user registers and jobs status records.
- **Redis**: Fast sliding-window rate limit counters and caching of AI prompt responses to avoid redundant expensive API calls.

## Request & Job Lifecycle

```text
User submits prompt
       ↓
Frontend validates
       ↓
Go API validates
       ↓
Authentication / Rate Limit
       ↓
Create job in Postgres (queued status)
       ↓
Submit job to Worker Pool channel
       ↓
Available Worker receives job
       ↓
Worker updates status to 'running' and records StartedAt
       ↓
AI provider is invoked (respects timeouts/cancellation context)
       ↓
Success / Error Retry logic (exponential backoff)
       ↓
Result / Error persisted to Postgres (updates CompletedAt, DurationMs)
       ↓
Redis Cache updated (for success results)
       ↓
SSE Hub broadcasts event (job_created/job_updated)
       ↓
Frontend receives updates in real time and redraws
```

## Go Concurrency Design

- **Goroutines**: Each worker is spawned in its own goroutine when the worker pool starts. SSE clients are also managed concurrently.
- **Channels**: A buffered channel is used to pass jobs from the HTTP handlers to the worker pool. Workers receive and block on this channel.
- **Worker Pool**: A configurable number of workers (via `WORKER_COUNT`) run concurrently. Each worker tracks its state (idle or busy with a job ID).
- **Context Cancellation**: Each job execution has a cancellation context stored in a thread-safe map (`sync.Map`). If the user calls `/api/jobs/:id/cancel`, the cancel function is retrieved and invoked, which cancels the HTTP request to the AI provider and halts any retries.
- **Graceful Shutdown**: The main entry point intercepts OS signals (`SIGINT`, `SIGTERM`). It shutdowns the HTTP server first to refuse new traffic, drains and stops the worker pool (allowing running jobs to finish), closes the Redis cache connection, and finally releases the PostgreSQL connection pool.
