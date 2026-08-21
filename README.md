# GoFlow AI Gateway

[![Go](https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=flat&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![React](https://img.shields.io/badge/React-20232A?style=flat&logo=react&logoColor=61DAFB)](https://react.dev/)
[![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat&logo=docker&logoColor=white)](https://www.docker.com/)
[![CI](https://github.com/vamshi1512/goflow-ai-gateway/actions/workflows/ci.yml/badge.svg)](https://github.com/vamshi1512/goflow-ai-gateway/actions/workflows/ci.yml)

> **Concurrent AI Service Orchestration Platform** — Built with Go (concurrency, worker pools), PostgreSQL, Redis, React, and TypeScript.

---

## Why I Built This

GoFlow is a portfolio-ready engineering project designed to demonstrate real-world systems architecture, Go backend engineering, and modern React dashboard design. It solves the problem of orchestrating concurrent AI model requests safely under traffic spikes, showcasing how to manage backpressure, transient API failures, resource cleanup, caching, and rate limiting in a robust production style.

Key areas demonstrated:
* **Go Concurrency & Backpressure**: Custom worker pools using goroutines and buffered channels rather than spawning unbounded goroutines.
* **Context-Aware Lifecycle**: Deadlines, timeouts, and user cancellation propagating cleanly across HTTP and background layers.
* **Durable & Fast Storage**: PostgreSQL for job and user records combined with Redis for sliding-window rate limiting and response caching.
* **Modern Developer Tooling**: Multi-stage Docker builds, Makefiles, Vitest, Go testing, and GitHub Actions CI.

---

## Architecture

```mermaid
flowchart TD
    UI[React + TypeScript Frontend] -->|REST API Requests| API[Go API Gateway]
    UI -->|Event Stream| SSE[SSE Hub Event Stream]
    
    subgraph HTTP Layer [HTTP Middleware & Security]
        API --> Auth[JWT Authentication]
        API --> Rate[Redis Sliding-Window Rate Limiting]
    end
    
    API -->|Enqueue Job| Queue[Channel-Buffered Queue]
    
    subgraph Concurrent Processing [Go Concurrency Engine]
        Queue -->|Pull Job| Workers[Go Worker Pool]
        Workers -->|State Tracking| States[Worker Status map]
    end

    subgraph Service Layer [AI Provider Abstraction]
        Workers -->|Invoke prompt| Provider[AI Provider Layer]
        Provider --> Mock[Mock AI Provider]
        Provider --> OpenAI[OpenAI-Compatible Provider]
    end

    subgraph Storage [Persistence & Caching]
        Workers -->|Save state| PG[(PostgreSQL)]
        Workers -->|Cache responses| Redis[(Redis Cache)]
    end
    
    Workers -->|Broadcast Update| SSE
```

### Request Lifecycle

1. **Submit**: The frontend validates parameters and submits a prompt request to the backend.
2. **Authorize & Rate Limit**: Backend middleware verifies the user JWT and checks sliding-window Redis rate limits.
3. **Queue**: The backend registers a database entry in the `queued` state and enqueues it to the buffered channel.
4. **Acquire**: An idle worker goroutine acquires the job, sets its state to `busy`, and marks the job status as `running` in PostgreSQL.
5. **Execute**: The worker invokes the AI provider, applying a configurable timeout context and exponential backoff retry logic.
6. **Persist & Cache**: On success, the response is saved in PostgreSQL and cached in Redis. If a duplicate prompt is submitted later, it immediately hits the Redis cache instead of querying the AI provider.
7. **Notify**: Updates are broadcasted via Server-Sent Events (SSE) to notify the React frontend in real-time.

---

## Go Concurrency Design

### Custom Worker Pool
Spawning goroutines per request causes resource exhaustion under load. GoFlow implements a worker pool of size $N$ (`WORKER_COUNT`) reading from a buffered channel of size $M$ (`QUEUE_SIZE`). This maintains a constant memory footprint and enforces backpressure on requests once the queue is saturated.

### Context Propagation & Cancellation
Each job is given a cancellation context that is saved in a thread-safe `sync.Map`. If a user invokes `/api/jobs/:id/cancel` via the frontend:
1. The cancel function is retrieved and called.
2. The context cancel signal propagates to the active HTTP client call.
3. The HTTP connection to the AI provider is immediately aborted.
4. Any pending retry loops are exited cleanly, freeing the worker.

### Graceful Shutdown
When the service receives a `SIGINT` or `SIGTERM` signal:
1. The HTTP server terminates new request admission but finishes handling in-flight HTTP connections.
2. The worker pool closes the job channel and drains all active jobs currently in flight.
3. Once workers finish, the Redis client and PostgreSQL connection pool are safely closed.
4. The process exits without dropping transactions or leaking resources.

---

## Technology Stack

| Area | Technology | Purpose |
| --- | --- | --- |
| **Backend** | Go (golang) | High-performance, concurrent service gateway |
| **HTTP Router** | Chi Router | Lightweight, idiomatic HTTP routing |
| **Database** | PostgreSQL | Durable relational persistence |
| **Caching / Rate Limit** | Redis | Fast sliding-window limit counters & TTL cache |
| **Frontend** | React (Vite + TypeScript) | Premium, dark-first management dashboard |
| **Charts / Graphs** | Recharts | Render worker utilization & latency distributions |
| **Animations** | Framer Motion | Fluid micro-animations for worker state changes |
| **DevOps** | Docker + Docker Compose | Single-command stack spin up |
| **CI/CD** | GitHub Actions | Automated build, formatting, vetting, and unit testing |

---

## Repository Structure

```text
goflow-ai-gateway/
├── backend/
│   ├── cmd/server/main.go          # Application Entry Point & Lifecycle Boot
│   ├── internal/
│   │   ├── auth/                   # JWT & Password utility code
│   │   ├── cache/                  # Redis driver & Sliding window logic
│   │   ├── config/                 # Env-based config validation
│   │   ├── handler/                # REST endpoints & SSE Hub controller
│   │   ├── middleware/             # Recovery, CORS, Logging, Request ID, Rate Limiting
│   │   ├── model/                  # Domain Structs & Job State transitions
│   │   ├── provider/               # Provider interface, Mock & OpenAI drivers
│   │   ├── repository/             # Relational Database PGX queries
│   │   ├── server/                 # Chi Router setup
│   │   ├── service/                # Core Orchestration Service
│   │   └── validator/              # Basic input format checking
│   └── migrations/                 # PostgreSQL Database Migrations (.sql)
├── frontend/
│   ├── src/
│   │   ├── api/                    # Axios API Client & SSE Listener
│   │   ├── components/             # Reusable Layout components
│   │   ├── context/                # Auth & Theme states
│   │   └── pages/                  # Dashboard, Analytics & Jobs screens
│   └── vitest.config.ts            # Frontend test definitions
├── docs/                           # Architectural, API & Dev instructions
├── Makefile                        # Dev automation targets
└── docker-compose.yml              # Multi-container stack compose
```

---

## Quick Start

### 1. Setup Environment
```bash
cp .env.example .env
```

### 2. Run the Stack (Docker)
```bash
docker compose up --build
```
* **Frontend**: `http://localhost:3000`
* **Go Backend**: `http://localhost:8080`
* **PostgreSQL**: `localhost:5432`
* **Redis**: `localhost:6379`

### 3. Demo Mode (Mock AI)
By default, the `.env` uses:
```env
AI_PROVIDER=mock
```
This requires **no external API keys** or configuration to demonstrate the platform. The mock provider returns realistic, context-specific responses while simulating natural model latency (200-800ms) to showcase the concurrent worker visualizations.

---

## API Documentation

Summary of core REST endpoints:

* `POST /api/auth/register` - Create new user account.
* `POST /api/auth/login` - Authenticate and obtain JWT.
* `GET /api/auth/me` - Fetch details of logged-in user.
* `POST /api/jobs` - Submit prompt to queue.
* `GET /api/jobs` - List paginated user jobs.
* `GET /api/jobs/:id` - Inspect specific job inputs, response, status, duration, and worker metadata.
* `POST /api/jobs/:id/cancel` - Cancel queued/running job.
* `GET /api/metrics` - Fetch real-time worker states, provider usage, and jobs telemetry.
* `GET /api/health` - Basic health test.
* `GET /api/ready` - Readiness check verifying databases are reachable.
* `GET /api/events` - SSE event stream.

*For full API details, see [api.md](docs/api.md).*

---

## Verification & Testing

### Run Backend Tests (with Race Detection)
```bash
make test-backend-race
```

### Run Frontend Tests
```bash
make test-frontend
```

---

## Security

* **Hashing**: Plaintext passwords are never stored. Bcrypt (cost 12) is utilized.
* **Token Auth**: Routes are protected by stateless JWT bearer tokens.
* **Rate Limiting**: Sliding-window limiter backed by Redis protects against DDoS and brute force.
* **Input Isolation**: Strict schema checking using custom validators limits buffer sizes (max request body 1MB).
* **Stack Safe**: Panic recovery middleware intercepts panic signals, logging the stack trace internally while returning a clean `500 Internal Server Error` to the client.
