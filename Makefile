.PHONY: help build test clean run migrate-up migrate-down docker-build docker-run lint

# Variables
APP_NAME=accountmanager
HTTP_PORT=8001
POSTGRES_URL=postgresql://chain-flow:fRZx-VA0IqVWGiFHTCFZa7OSLMsd3IoL@localhost:16380/chainflow_account_manager

help: ## Display this help message
	@echo "ChainFlow-v2 AccountManager - Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the HTTP server
	@echo "Building AccountManager..."
	@mkdir -p build
	@go build -o build/server ./cmd/server
	@go build -o build/migrate ./cmd/migrate
	@echo "✅ Build complete:"
	@echo "   - build/server"
	@echo "   - build/migrate"

test: ## Run all tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-integration: ## Run integration tests only
	@echo "Running integration tests..."
	@go test -v -tags=integration ./test/integration/...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf build/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

run: ## Run the HTTP server
	@echo "Starting AccountManager server on :$(HTTP_PORT)..."
	@go run ./cmd/server

migrate-up: ## Run database migrations up
	@echo "Running migrations up..."
	@./scripts/migrate.sh up

migrate-down: ## Rollback last migration
	@echo "Rolling back migration..."
	@./scripts/migrate.sh down

migrate-reset: ## Drop all tables and re-run migrations
	@./scripts/migrate.sh reset

migrate-status: ## Show database migration status
	@./scripts/migrate.sh status

migrate-create: ## Create a new migration (usage: make migrate-create name=add_users_table)
	@if [ -z "$(name)" ]; then \
		echo "Error: name parameter required. Usage: make migrate-create name=your_migration_name"; \
		exit 1; \
	fi
	@migrate create -ext sql -dir migrations -seq $(name)
	@echo "Migration created in migrations/"

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./...

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@goimports -w .

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t chainflow/accountmanager:latest -f deployments/Dockerfile .

docker-run: ## Run with Docker Compose
	@echo "Starting services with Docker Compose..."
	@docker-compose -f deployments/docker-compose.yml up -d

docker-stop: ## Stop Docker Compose services
	@echo "Stopping services..."
	@docker-compose -f deployments/docker-compose.yml down

.DEFAULT_GOAL := help
