.PHONY: help build run test clean docker-build docker-up docker-down migrate-up migrate-down migrate-create db-reset dev

# Variables
APP_NAME=goorder-backend
DOCKER_IMAGE=$(APP_NAME):latest
MAIN_PATH=./cmd/api/main.go

# Help command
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

# Run linter (requires golangci-lint)
lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run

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
	@echo "Tools installed"

# Run the application with Docker
docker-run: docker-up ## Build and run with Docker

# Show environment variables
env: ## Show environment variables
	@echo "Environment variables:"
	@cat .env.example
