.PHONY: dev dev-backend dev-frontend test test-backend test-frontend lint build docker-up docker-down clean

# Development
dev: dev-backend dev-frontend

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

# Testing
test: test-backend test-frontend

test-backend:
	cd backend && go test ./... -v

test-backend-race:
	cd backend && go test -race ./... -v

test-frontend:
	cd frontend && npm test -- --run

# Linting
lint: lint-backend lint-frontend

lint-backend:
	cd backend && go vet ./...
	cd backend && gofmt -l .

lint-frontend:
	cd frontend && npm run lint

# Build
build: build-backend build-frontend

build-backend:
	cd backend && go build -o bin/goflow ./cmd/server

build-frontend:
	cd frontend && npm run build

# Docker
docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

# Utilities
clean:
	rm -rf backend/bin frontend/dist
	docker compose down -v --remove-orphans 2>/dev/null || true

fmt:
	cd backend && gofmt -w .
