.PHONY: help build run test clean docker-build docker-up docker-down docker-deploy docker-deploy-manual migrate-up migrate-down migrate-create db-reset dev dev-infra dev-local dev-local-air migrate-docker-up auth-login auth-token api-get seed seed-docker seed-reset seed-reset-docker

# Variables
APP_NAME=goorder-backend
DOCKER_IMAGE=$(APP_NAME):latest
MAIN_PATH=./cmd/api
BASE_URL ?= http://localhost:8080/api/v1
API_LANG ?= en
TOKEN_FILE ?= .dev-access-token

# Help command
swagger: ## Generate swagger documentation
	@echo "Generating swagger..."
	@swag init -d "cmd/api,internal" -g main.go --parseDependency --parseInternal

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build the application
build: ## Build the application binary
	@echo "Building $(APP_NAME)..."
	@go build -o bin/$(APP_NAME) $(MAIN_PATH)
	@echo "Build complete: bin/$(APP_NAME)"

# Run the application
run: ## Run the application
	@echo "Running $(APP_NAME)..."
	@go run $(MAIN_PATH)

# Run in development mode with hot reload (requires air)
dev: ## Run in development mode with hot reload
	@echo "Starting development server..."
	@air

# Start only local development infrastructure (Postgres + Redis)
dev-infra: ## Start only Postgres and Redis in Docker
	@echo "Starting local dev infra (postgres, redis)..."
	@docker compose up -d postgres redis

# Run goose migrations using Docker migrate service
migrate-docker-up: ## Run goose migrations via Docker migrate service
	@echo "Running goose migrations (docker migrate service)..."
	@docker compose up migrate

# Rollback goose migrations using Docker migrate service
migrate-docker-down: ## Rollback goose migrations via Docker migrate service
	@echo "Rolling back goose migrations (docker migrate_rollback service)..."
	@docker compose run --rm migrate_rollback

# Recommended fast local workflow: infra in Docker + app locally
dev-local: ## Start infra with Docker, run migrations, then run app locally
	@$(MAKE) dev-infra
	@$(MAKE) swagger
	@$(MAKE) migrate-docker-up
	@echo "Starting API locally (fast iteration mode)..."
	@go run $(MAIN_PATH)

# Recommended fast local workflow with hot reload (requires air)
dev-local-air: ## Start infra with Docker, run migrations, then run app with air
	@$(MAKE) dev-infra
	@$(MAKE) migrate-docker-up
	@if ! command -v air >/dev/null 2>&1; then \
		echo "air is not installed. Install it with: make install-tools"; \
		echo "Falling back to go run..."; \
		go run $(MAIN_PATH); \
		exit 0; \
	fi
	@echo "Starting API locally with hot reload (air)..."
	@air

# Run tests
test: ## Run tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...

# Run tests with coverage report
test-coverage: test ## Run tests and show coverage report
	@go tool cover -html=coverage.out

# Clean build artifacts
clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out
	@echo "Clean complete"

# Install dependencies
deps: ## Install dependencies
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Format code
fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...

# Run linter (lightweight version using go vet and go fmt)
lint: ## Run linter
	@echo "Running Go vet..."
	@go vet ./...
	@echo "Checking formatting with gofmt..."
	@gofmt -l . | grep -v "\.pb\.go" | grep -v "\.pb\.gw\.go" || echo "All files properly formatted"
	@echo "Linting complete!"

# Build Docker image
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .

# Start Docker containers
docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	@docker-compose up -d

# Stop Docker containers
docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@docker-compose down

# View Docker logs
docker-logs: ## View Docker logs
	@docker-compose logs -f app

# Rebuild and restart Docker containers (force fresh image, no cache)
docker-restart: ## Rebuild and restart Docker containers
	@echo "Stopping containers and removing old image..."
	@docker-compose down --rmi local
	@echo "Building fresh image (no cache)..."
	@docker-compose build --no-cache
	@echo "Starting containers..."
	@docker-compose up -d
	@echo "Done. Run 'make docker-logs' to follow logs."

docker-deploy: ## Deploy 
	@echo "Starting deployment..."
	@echo "Step 1/3: Rebuilding and starting new app container..."
	@docker compose up -d --build --force-recreate --no-deps app
	@echo "Step 2/3: Waiting for health check..."
	@sleep 5
	@echo "Step 3/3: Verifying deployment..."
	@docker ps | grep goorder_api || (echo "Deployment failed!" && exit 1)

# Create a new migration
migrate-create: ## Create a new migration (usage: make migrate-create name=migration_name)
	@if [ -z "$(name)" ]; then \
		echo "Error: migration name is required. Usage: make migrate-create name=migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(name)"
	@migrate create -ext sql -dir migrations -seq $(name)

# Run database migrations up
migrate-up: ## Run database migrations up
	@echo "Running migrations up..."
	@migrate -path migrations -database "postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" up

# Rollback database migrations
migrate-down: ## Rollback database migrations
	@echo "Rolling back migrations..."
	@migrate -path migrations -database "postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" down 1

# Reset database (down all + up all)
db-reset: ## Reset database (drop all and reapply migrations)
	@echo "Resetting database..."
	@migrate -path migrations -database "postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" drop -f
	@migrate -path migrations -database "postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" up
	@echo "Database reset complete"

# Generate mocks (requires mockgen)
mocks: ## Generate mocks
	@echo "Generating mocks..."
	@go generate ./...

# Install development tools
install-tools: ## Install development tools
	@echo "Installing development tools..."
	@go install github.com/air-verse/air@latest
	@go install github.com/golang/mock/mockgen@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@echo "Tools installed"

# Run the application with Docker
docker-run: docker-up ## Build and run with Docker

# Show environment variables
env: ## Show environment variables
	@echo "Environment variables:"
	@cat .env.example

# Login and print tokens
auth-login: ## Login and print access/refresh tokens (usage: make auth-login EMAIL=... PASSWORD=...)
	@if [ -z "$(EMAIL)" ] || [ -z "$(PASSWORD)" ]; then \
		echo "Error: EMAIL and PASSWORD are required. Usage: make auth-login EMAIL=... PASSWORD=..."; \
		exit 1; \
	fi
	@response=$$(curl -sS -X POST "$(BASE_URL)/auth/login" \
		-H "Content-Type: application/json" \
		-H "Accept-Language: $(API_LANG)" \
		-d '{"email":"$(EMAIL)","password":"$(PASSWORD)"}'); \
	printf "%s" "$$response" | python3 -c 'import json,sys; r=json.loads(sys.stdin.read()); d=r.get("data") or {}; print("message:", r.get("message", "")); print("access_token:", d.get("access_token", "")); print("refresh_token:", d.get("refresh_token", "")); print("user_id:", (d.get("user") or {}).get("id", ""))'

# Login and save access token to a local file
auth-token: ## Login and store access token in TOKEN_FILE (usage: make auth-token EMAIL=... PASSWORD=...)
	@if [ -z "$(EMAIL)" ] || [ -z "$(PASSWORD)" ]; then \
		echo "Error: EMAIL and PASSWORD are required. Usage: make auth-token EMAIL=... PASSWORD=..."; \
		exit 1; \
	fi
	@response=$$(curl -sS -X POST "$(BASE_URL)/auth/login" \
		-H "Content-Type: application/json" \
		-H "Accept-Language: $(API_LANG)" \
		-d '{"email":"$(EMAIL)","password":"$(PASSWORD)"}'); \
	access_token=$$(printf "%s" "$$response" | python3 -c 'import json,sys; r=json.loads(sys.stdin.read()); print(((r.get("data") or {}).get("access_token") or ""))'); \
	if [ -z "$$access_token" ]; then \
		echo "Failed to fetch access token. Response:"; \
		echo "$$response"; \
		exit 1; \
	fi; \
	printf "%s" "$$access_token" > "$(TOKEN_FILE)"; \
	echo "Access token saved to $(TOKEN_FILE)"

# GET endpoint with stored bearer token
api-get: ## Send authenticated GET request (usage: make api-get API_PATH=/auth/profile)
	@if [ -z "$(API_PATH)" ]; then \
		echo "Error: API_PATH is required. Usage: make api-get API_PATH=/auth/profile"; \
		exit 1; \
	fi
	@if [ ! -f "$(TOKEN_FILE)" ]; then \
		echo "Error: token file $(TOKEN_FILE) not found. Run: make auth-token EMAIL=... PASSWORD=..."; \
		exit 1; \
	fi
	@access_token=$$(cat "$(TOKEN_FILE)"); \
	curl -sS -X GET "$(BASE_URL)$(API_PATH)" \
		-H "Authorization: Bearer $$access_token" \
		-H "Accept-Language: $(API_LANG)"

# Seed database with demo data
seed: ## Seed database with demo data
	@echo "Seeding database with demo data..."
	@go run cmd/seed/main.go

# Seed database with demo data using Dockerized Go toolchain
seed-docker: ## Seed database with demo data using Docker
	@echo "Seeding database with demo data via Docker..."
	@docker compose up -d postgres redis
	@postgres_container_id=$$(docker compose ps -q postgres); \
	network_name=$$(docker inspect -f '{{range $$k, $$v := .NetworkSettings.Networks}}{{$$k}}{{end}}' "$$postgres_container_id"); \
	if [ -z "$$network_name" ]; then \
		echo "Failed to determine Docker network for postgres service"; \
		exit 1; \
	fi; \
	docker run --rm \
		--network "$$network_name" \
		--env-file .env \
		-e DB_HOST=postgres \
		-e DB_PORT=5432 \
		-v "$$(pwd):/app" \
		-w /app \
		golang:1.25-alpine \
		sh -c "apk add --no-cache git >/dev/null && go run cmd/seed/main.go"

# Reset seeded application data via Docker while preserving registered users
seed-reset-docker: ## Truncate seeded data except users via Docker, then seed again
	@echo "Resetting seeded data via Docker while preserving users..."
	@docker compose up -d postgres redis
	@postgres_container_id=$$(docker compose ps -q postgres); \
	network_name=$$(docker inspect -f '{{range $$k, $$v := .NetworkSettings.Networks}}{{$$k}}{{end}}' "$$postgres_container_id"); \
	if [ -z "$$network_name" ]; then \
		echo "Failed to determine Docker network for postgres service"; \
		exit 1; \
	fi; \
	docker run --rm \
		--network "$$network_name" \
		--env-file .env \
		-e DB_HOST=postgres \
		-e DB_PORT=5432 \
		-v "$$(pwd):/app" \
		-w /app \
		golang:1.25-alpine \
		sh -c "apk add --no-cache git >/dev/null && go run cmd/seed/main.go --reset-preserve-users"

# Reset seeded application data but keep registered users
seed-reset: ## Truncate seeded data except users, then seed demo data again
	@echo "Resetting seeded data while preserving users..."
	@go run cmd/seed/main.go --reset-preserve-users
	@echo "Seed reset complete"
