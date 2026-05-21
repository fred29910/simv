.PHONY: help dev build build-frontend build-backend clean test lint docker-up docker-down tools install-templ install-golangci-lint

# Variables
APP_NAME := simv
GO_BUILD := go build -ldflags="-s -w"
GO_RUN := go run
TEMPL_GEN := go tool templ generate
VITE_BIN := cd frontend && npx vite

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

dev: ## Run development servers (backend + frontend concurrently)
	@echo "Starting development servers..."
	@go tool templ generate -watch &
	@cd frontend && npx vite dev --host &
	@$(GO_RUN) backend/cmd/server/main.go

build: build-frontend build-backend ## Build both frontend and backend

build-frontend: ## Build React frontend
	@echo "Building frontend..."
	@cd frontend && npm install && npx vite build

build-backend: ## Build Go backend
	@echo "Generating Templ templates..."
	@go tool templ generate
	@echo "Building backend..."
	@$(GO_BUILD) -o bin/$(APP_NAME) backend/cmd/server/main.go

clean: ## Clean build artifacts
	@rm -rf bin/
	@rm -rf frontend/dist/
	@rm -rf backend/static/
	@echo "Cleaned build artifacts"

lint: ## Run linters
	@echo "Running Go linter..."
	@go tool golangci-lint run ./...
	@echo "Running TypeScript linter..."
	@cd frontend && npx tsc --noEmit

test: ## Run tests
	@echo "Running Go tests..."
	@go test ./... -v -count=1
	@echo "Running frontend tests..."
	@cd frontend && npx vitest run

docker-up: ## Start Docker services (db, etc.)
	@docker-compose -f deployments/docker-compose.yml up -d

docker-down: ## Stop Docker services
	@docker-compose -f deployments/docker-compose.yml down

templ-gen: ## Generate Templ template code
	@go tool templ generate

# Tool installation (Go 1.24+ tool dependency management)
tools: install-templ install-golangci-lint ## Install all Go tool dependencies

install-templ: ## Install templ (Go template engine)
	go get -tool github.com/a-h/templ/cmd/templ@latest

install-golangci-lint: ## Install golangci-lint
	go get -tool github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Development convenience
db-up: ## Start PostgreSQL
	@docker-compose -f deployments/docker-compose.yml up -d postgres

db-reset: ## Reset database
	@docker-compose -f deployments/docker-compose.yml down -v
	@docker-compose -f deployments/docker-compose.yml up -d postgres
