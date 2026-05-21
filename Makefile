.PHONY: help dev build build-css build-frontend build-backend clean test lint docker-up docker-down tools install-templ install-golangci-lint

# Variables
APP_NAME := simv
GO_BUILD := go build -ldflags="-s -w"
GO_RUN := go run
TEMPL_GEN := go tool templ generate
VITE_BIN := cd frontend && npx vite

# Tailwind CSS standalone CLI
TAILWIND_BIN := ./bin/tailwindcss
TAILWIND_VERSION := v3.4.17
UNAME_OS := $(shell uname -s)
UNAME_ARCH := $(shell uname -m)

# Map OS/arch to Tailwind binary name
TAILWIND_PLATFORM := $(UNAME_OS)-$(UNAME_ARCH)
ifeq ($(UNAME_OS),Linux)
  ifeq ($(UNAME_ARCH),x86_64)
    TAILWIND_PLATFORM := linux-x64
  else ifeq ($(UNAME_ARCH),aarch64)
    TAILWIND_PLATFORM := linux-arm64
  endif
else ifeq ($(UNAME_OS),Darwin)
  ifeq ($(UNAME_ARCH),arm64)
    TAILWIND_PLATFORM := macos-arm64
  else
    TAILWIND_PLATFORM := macos-x64
  endif
endif

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Auto-download Tailwind standalone CLI if not present
$(TAILWIND_BIN):
	@mkdir -p bin
	@echo "Downloading TailwindCSS $(TAILWIND_VERSION) for $(TAILWIND_PLATFORM)..."
	@curl -sL "https://github.com/tailwindlabs/tailwindcss/releases/download/$(TAILWIND_VERSION)/tailwindcss-$(TAILWIND_PLATFORM)" -o $(TAILWIND_BIN)
	@chmod +x $(TAILWIND_BIN)
	@echo "Downloaded: $(TAILWIND_BIN)"

build-css: $(TAILWIND_BIN) ## Build Tailwind CSS
	@echo "Building Tailwind CSS..."
	@$(TAILWIND_BIN) -c frontend/tailwind.config.js -i frontend/src/styles/input.css -o backend/static/styles.css --minify

dev-css: $(TAILWIND_BIN) ## Build Tailwind CSS and watch for changes
	@echo "Starting Tailwind CSS watcher..."
	@$(TAILWIND_BIN) -c frontend/tailwind.config.js -i frontend/src/styles/input.css -o backend/static/styles.css --watch

dev: ## Run development servers (backend + frontend concurrently)
	@echo "Starting development servers..."
	@go tool templ generate -watch &
	@$(TAILWIND_BIN) -c frontend/tailwind.config.js -i frontend/src/styles/input.css -o backend/static/styles.css --watch &
	@cd frontend && npx vite dev --host &
	@$(GO_RUN) backend/cmd/server/main.go

build: build-frontend build-css build-backend ## Build both frontend and backend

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
