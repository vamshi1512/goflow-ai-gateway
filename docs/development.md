# GoFlow Development Guide

This guide contains local development setup instructions, database migrations, and testing workflows for GoFlow.

## Prerequisites

- **Go**: v1.22+
- **Node.js**: v20+
- **PostgreSQL**: Local server or Docker instance
- **Redis**: Local server or Docker instance

## Environment Setup

1. Copy `.env.example` to `.env` in the root:
   ```bash
   cp .env.example .env
   ```
2. Adjust environment variables inside `.env` to match your local setup.

## Running Locally

To run frontend and backend simultaneously without Docker:

```bash
# Starts both frontend dev server and Go backend
make dev
```

Alternatively, you can run them individually:

```bash
# Run backend
make dev-backend

# Run frontend
make dev-frontend
```

## Running with Docker

To spin up the entire stack including databases:

```bash
# Start all containers in background
make docker-up

# Check logs
make docker-logs

# Tear down
make docker-down
```

## Migrations

GoFlow runs migrations automatically on backend startup. If you need to manually apply migrations, you can use `golang-migrate` command line tool or connect to PostgreSQL directly and run the `.sql` files in `backend/migrations`.

## Running Tests

### Go Backend

```bash
# Run unit tests
make test-backend

# Run tests with race detector
make test-backend-race
```

### React Frontend

```bash
# Run Vitest unit tests
make test-frontend
```
