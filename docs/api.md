# GoFlow AI Gateway API Reference

All requests and responses use JSON. Authenticaton is performed via a `Bearer <token>` header on the `Authorization` header.

## Error Response Envelope

All error responses return standard status codes and a structured envelope:

```json
{
  "success": false,
  "error": {
    "code": 401,
    "message": "invalid or expired token",
    "details": ""
  },
  "request_id": "8bb3d3df-83cb-4e94-abdf-c70e30bbff0c"
}
```

## Endpoints

### Authentication

#### `POST /api/auth/register`
Creates a new user.
- **Request Body**:
  ```json
  {
    "email": "user@example.com",
    "password": "securepassword123"
  }
  ```
- **Success Response (201 Created)**:
  ```json
  {
    "success": true,
    "data": {
      "token": "eyJhbGciOi...",
      "user": {
        "id": "7662c140-5a3d-4c31-97cf-e2c7a4d53896",
        "email": "user@example.com",
        "created_at": "2026-08-21T09:00:00Z"
      }
    },
    "request_id": "..."
  }
  ```

#### `POST /api/auth/login`
Authenticates a user.
- **Request Body**: Same as register.
- **Success Response (200 OK)**: Same as register.

#### `GET /api/auth/me`
Gets current authenticated user info.
- **Headers**: `Authorization: Bearer <token>`
- **Success Response (200 OK)**:
  ```json
  {
    "success": true,
    "data": {
      "id": "7662c140-5a3d-4c31-97cf-e2c7a4d53896",
      "email": "user@example.com",
      "created_at": "2026-08-21T09:00:00Z"
    },
    "request_id": "..."
  }
  ```

### Jobs

#### `POST /api/jobs`
Submits a new prompt for execution.
- **Headers**: `Authorization: Bearer <token>`
- **Request Body**:
  ```json
  {
    "prompt": "Summarize concurrency in Go",
    "model": "mock-gpt-4",
    "provider": "mock",
    "priority": 5
  }
  ```
- **Success Response (210 Created)**:
  ```json
  {
    "success": true,
    "data": {
      "id": "b3bb6f78-7546-4cb0-9e67-ea31b0c03494",
      "user_id": "7662c140-5a3d-4c31-97cf-e2c7a4d53896",
      "prompt": "Summarize concurrency in Go",
      "model": "mock-gpt-4",
      "provider": "mock",
      "priority": 5,
      "status": "queued",
      "attempt_count": 0,
      "max_retries": 3,
      "created_at": "2026-08-21T09:05:00Z"
    },
    "request_id": "..."
  }
  ```

#### `GET /api/jobs`
Lists user's jobs (newest first).
- **Query Params**: `page` (default 1), `limit` (default 20)
- **Success Response (200 OK)**:
  ```json
  {
    "success": true,
    "data": {
      "jobs": [...],
      "total": 12,
      "page": 1,
      "limit": 20
    },
    "request_id": "..."
  }
  ```

#### `GET /api/jobs/:id`
Gets detailed info of a single job.
- **Success Response (200 OK)**:
  ```json
  {
    "success": true,
    "data": {
      "id": "b3bb6f78-7546-4cb0-9e67-ea31b0c03494",
      ...
      "status": "completed",
      "response": "Here is a summary...",
      "duration_ms": 420,
      "worker_id": "worker-2",
      "started_at": "...",
      "completed_at": "..."
    },
    "request_id": "..."
  }
  ```

#### `POST /api/jobs/:id/cancel`
Cancels a running or queued job.
- **Success Response (200 OK)**: Returns the cancelled job object.

### System & Metrics

#### `GET /api/metrics`
Gets current system metrics (uptime, queues, worker pool status, provider usage).
- **Headers**: `Authorization: Bearer <token>`
- **Success Response (200 OK)**:
  ```json
  {
    "success": true,
    "data": {
      "metrics": {
        "jobs": {
          "total": 24,
          "queued": 0,
          "running": 0,
          "completed": 20,
          "failed": 2,
          "cancelled": 2,
          "avg_duration_ms": 520,
          "total_retries": 1
        },
        "workers": {
          "total": 4,
          "active": 0,
          "idle": 4
        },
        "system": {
          "queue_depth": 0,
          "uptime": "2h45m30s",
          "provider_usage": {
            "mock": 22
          }
        }
      },
      "workers": [
        { "id": "worker-1", "status": "idle" },
        ...
      ]
    },
    "request_id": "..."
  }
  ```

#### `GET /api/health`
Basic process health check.
- **Response (200 OK)**:
  ```json
  {
    "status": "ok",
    "version": "1.0.0"
  }
  ```

#### `GET /api/ready`
Database and Redis dependency readiness check.
- **Response (200 OK / 503 Service Unavailable)**:
  ```json
  {
    "status": "ready",
    "services": {
      "db": "up",
      "cache": "up"
    }
  }
  ```

#### `GET /api/events` (Server-Sent Events)
Streaming endpoint for real-time dashboard events.
- **Events**:
  - `job_created`: Sent when a job is created.
  - `job_updated`: Sent when a job status changes (queued → running → completed/failed).
