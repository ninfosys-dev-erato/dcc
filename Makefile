# ==========================================
# Digital Citizen Charter (DCC) - Development Makefile
# ==========================================

# Environment variables
-include .env
export

# Database configuration
DB_HOST ?= localhost
DB_PORT ?= 5433
DB_USER ?= dcc_user
DB_PASSWORD ?= dcc_password
DB_NAME ?= dcc
DB_SSL_MODE ?= disable
DB_URL ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)

# OpenFGA Database configuration
OPENFGA_DB_USER ?= openfga_user
OPENFGA_DB_PASSWORD ?= openfga_password
OPENFGA_DB_NAME ?= openfga
OPENFGA_DB_URL ?= postgres://$(OPENFGA_DB_USER):$(OPENFGA_DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(OPENFGA_DB_NAME)?sslmode=$(DB_SSL_MODE)

# Tool versions
GQLGEN_VERSION ?= v0.17.80
SQLC_VERSION ?= v1.25.0
GOOSE_VERSION ?= v3.25.0
AIR_VERSION ?= v1.49.0

# Colors for output
BLUE=\033[34m
YELLOW=\033[33m
GREEN=\033[32m
RED=\033[31m
RESET=\033[0m

.PHONY: help setup install-tools tools env clean
.PHONY: dev run build test lint format
.PHONY: gen graphql-gen sqlc-gen
.PHONY: migrate-up migrate-down migrate-create migrate-status migrate-reset
.PHONY: docker-build docker-build-all docker-build-no-cache docker-up docker-down docker-logs docker-clean docker-rebuild
.PHONY: frontend-dev frontend-build frontend-install admin-dev admin-build admin-install
.PHONY: db-reset db-seed db-backup db-restore db-init db-connect openfga-connect
.PHONY: setup-certs setup-hosts verify-setup

# ==========================================
# Help and Setup
# ==========================================

help: ## Show this help message
	@echo "$(BLUE)Digital Citizen Charter (DCC) - Development Commands$(RESET)"
	@echo ""
	@echo "$(YELLOW)Quick Start:$(RESET)"
	@echo "  make setup          # Complete development setup"
	@echo "  make docker-up       # Start all services"
	@echo "  make dev            # Start development server"
	@echo ""
	@echo "$(YELLOW)Available Commands:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "}; /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: tools setup-env setup-certs setup-hosts ## Complete setup for local development
	@echo "$(GREEN)🎉 Setup complete!$(RESET)"
	@echo ""
	@echo "$(YELLOW)📋 Next steps:$(RESET)"
	@echo "  1. $(BLUE)make docker-up$(RESET)     # Start all services"
	@echo "  2. $(BLUE)make db-setup$(RESET)      # Setup database with sample data"
	@echo "  3. $(BLUE)make dev$(RESET)           # Start development server"
	@echo "  4. Visit: $(BLUE)https://dcc.local$(RESET)"

verify-setup: ## Verify development environment setup
	@echo "$(YELLOW)🔍 Verifying development environment...$(RESET)"
	@command -v go >/dev/null 2>&1 || { echo "$(RED)❌ Go is not installed$(RESET)"; exit 1; }
	@command -v docker >/dev/null 2>&1 || { echo "$(RED)❌ Docker is not installed$(RESET)"; exit 1; }
	@command -v docker-compose >/dev/null 2>&1 || { echo "$(RED)❌ Docker Compose is not installed$(RESET)"; exit 1; }
	@command -v pnpm >/dev/null 2>&1 || { echo "$(RED)❌ pnpm is not installed$(RESET)"; exit 1; }
	@echo "$(GREEN)✅ All required tools are installed$(RESET)"

# ==========================================
# Environment Setup
# ==========================================

setup-env: ## Create .env files from templates
	@echo "$(YELLOW)📝 Setting up environment files...$(RESET)"
	@if [ ! -f .env ]; then cp .env.example .env && echo "$(GREEN)✅ Created .env$(RESET)"; fi
	@if [ ! -f web/.env ]; then cp web/.env.example web/.env && echo "$(GREEN)✅ Created web/.env$(RESET)"; fi
	@if [ ! -f admin/.env ]; then cp admin/.env.example admin/.env && echo "$(GREEN)✅ Created admin/.env$(RESET)"; fi

env: setup-env ## Alias for setup-env

# ==========================================
# Tool Installation
# ==========================================

install-tools: tools ## Install all required development tools

tools: ## Install Go development tools (gqlgen, sqlc, goose, air)
	@echo "$(YELLOW)🔧 Installing development tools...$(RESET)"
	@go install github.com/99designs/gqlgen@$(GQLGEN_VERSION)
	@go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	@go install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	@go install github.com/cosmtrek/air@$(AIR_VERSION)
	@echo "$(GREEN)✅ Tools installed successfully!$(RESET)"

# ==========================================
# Development
# ==========================================

dev: ## Start development server with hot reload
	@echo "$(YELLOW)🚀 Starting development server...$(RESET)"
	air

run: ## Run the application directly
	@echo "$(YELLOW)🏃 Running application...$(RESET)"
	go run cmd/app/main.go

build: ## Build the application binary
	@echo "$(YELLOW)🔨 Building application...$(RESET)"
	@mkdir -p bin
	go build -o bin/app cmd/app/main.go
	@echo "$(GREEN)✅ Built: bin/app$(RESET)"

test: ## Run all tests
	@echo "$(YELLOW)🧪 Running tests...$(RESET)"
	go test -v ./...

lint: ## Run linting checks
	@echo "$(YELLOW)🔍 Running linting...$(RESET)"
	@command -v golangci-lint >/dev/null 2>&1 || { echo "$(RED)❌ golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest$(RESET)"; exit 1; }
	golangci-lint run

format: ## Format Go code
	@echo "$(YELLOW)✨ Formatting code...$(RESET)"
	go fmt ./...
	goimports -w .

clean: ## Clean build artifacts
	@echo "$(YELLOW)🧹 Cleaning build artifacts...$(RESET)"
	rm -rf bin/
	rm -rf web/dist/
	rm -rf admin/dist/
	@echo "$(GREEN)✅ Cleaned$(RESET)"

# ==========================================
# Code Generation
# ==========================================

gen: graphql-gen sqlc-gen ## Generate all code (GraphQL and SQL)

graphql-gen: ## Generate GraphQL resolvers and types
	@echo "$(YELLOW)📝 Generating GraphQL code...$(RESET)"
	gqlgen generate
	@echo "$(GREEN)✅ GraphQL code generated$(RESET)"

sqlc-gen: ## Generate SQL code with sqlc
	@echo "$(YELLOW)📝 Generating SQL code...$(RESET)"
	sqlc generate
	@echo "$(GREEN)✅ SQL code generated$(RESET)"

# ==========================================
# Database Operations
# ==========================================

migrate-up: ## Run database migrations up
	@echo "$(YELLOW)⬆️  Running migrations up...$(RESET)"
	goose -dir migrations postgres "$(DB_URL)" up
	@echo "$(GREEN)✅ Migrations applied$(RESET)"

migrate-down: ## Run database migrations down
	@echo "$(YELLOW)⬇️  Running migrations down...$(RESET)"
	goose -dir migrations postgres "$(DB_URL)" down
	@echo "$(GREEN)✅ Migration rolled back$(RESET)"

migrate-create: ## Create a new migration file (usage: make migrate-create NAME=migration_name)
	@if [ -z "$(NAME)" ]; then echo "$(RED)❌ Usage: make migrate-create NAME=migration_name$(RESET)"; exit 1; fi
	@echo "$(YELLOW)📝 Creating migration: $(NAME)$(RESET)"
	goose -dir migrations create $(NAME) sql
	@echo "$(GREEN)✅ Migration created$(RESET)"

migrate-status: ## Show migration status
	@echo "$(YELLOW)📊 Migration status:$(RESET)"
	goose -dir migrations postgres "$(DB_URL)" status

migrate-reset: ## Reset database (down all + up all)
	@echo "$(YELLOW)🔄 Resetting database...$(RESET)"
	goose -dir migrations postgres "$(DB_URL)" reset
	@echo "$(GREEN)✅ Database reset complete$(RESET)"

migrate-version: ## Show current migration version
	@echo "$(YELLOW)📊 Current migration version:$(RESET)"
	goose -dir migrations postgres "$(DB_URL)" version

db-init: ## Initialize databases with proper users and permissions
	@echo "$(YELLOW)🔧 Initializing databases...$(RESET)"
	@docker exec yb-tserver /home/yugabyte/postgres/bin/psql -h yb-tserver-n1 -p 5433 -U yugabyte -f /scripts/init-databases.sql
	@echo "$(GREEN)✅ Databases initialized$(RESET)"

db-setup: db-init migrate-up db-seed ## Setup database with initialization, migrations and sample data

db-seed: ## Seed database with sample data
	@echo "$(YELLOW)🌱 Seeding database...$(RESET)"
	@docker exec yb-tserver /home/yugabyte/postgres/bin/ysqlsh -h yb-tserver-n1 -p 5433 -U $(DB_USER) -d $(DB_NAME) -f - < scripts/seed.sql
	@echo "$(GREEN)✅ Database seeded$(RESET)"

db-reset: ## Reset database and reseed
	@echo "$(YELLOW)🔄 Resetting database...$(RESET)"
	@docker exec yb-tserver /home/yugabyte/postgres/bin/ysqlsh -h yb-tserver-n1 -p 5433 -U $(DB_USER) -d $(DB_NAME) -c "DELETE FROM notices;"
	@make db-seed

db-backup: ## Backup database
	@echo "$(YELLOW)💾 Backing up database...$(RESET)"
	@mkdir -p backups
	@docker exec yb-tserver /home/yugabyte/postgres/bin/pg_dump -h yb-tserver-n1 -p 5433 -U $(DB_USER) $(DB_NAME) > backups/dcc_backup_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "$(GREEN)✅ Database backed up$(RESET)"

db-connect: ## Connect to DCC database via psql
	@echo "$(YELLOW)🔗 Connecting to DCC database...$(RESET)"
	@docker exec -it yb-tserver /home/yugabyte/postgres/bin/psql -h yb-tserver-n1 -p 5433 -U $(DB_USER) -d $(DB_NAME)

openfga-connect: ## Connect to OpenFGA database via psql
	@echo "$(YELLOW)🔗 Connecting to OpenFGA database...$(RESET)"
	@docker exec -it yb-tserver /home/yugabyte/postgres/bin/psql -h yb-tserver-n1 -p 5433 -U $(OPENFGA_DB_USER) -d $(OPENFGA_DB_NAME)

# ==========================================
# Frontend Development
# ==========================================

frontend-install: ## Install frontend dependencies
	@echo "$(YELLOW)📦 Installing frontend dependencies...$(RESET)"
	cd web && pnpm install
	@echo "$(GREEN)✅ Frontend dependencies installed$(RESET)"

frontend-dev: ## Start frontend development server
	@echo "$(YELLOW)🚀 Starting frontend development server...$(RESET)"
	cd web && pnpm dev

frontend-build: ## Build frontend for production
	@echo "$(YELLOW)🔨 Building frontend...$(RESET)"
	cd web && pnpm build
	@echo "$(GREEN)✅ Frontend built$(RESET)"

frontend-lint: ## Lint frontend code
	@echo "$(YELLOW)🔍 Linting frontend...$(RESET)"
	cd web && pnpm lint

admin-install: ## Install admin dependencies
	@echo "$(YELLOW)📦 Installing admin dependencies...$(RESET)"
	cd admin && pnpm install
	@echo "$(GREEN)✅ Admin dependencies installed$(RESET)"

admin-dev: ## Start admin development server
	@echo "$(YELLOW)🚀 Starting admin development server...$(RESET)"
	cd admin && pnpm dev

admin-build: ## Build admin for production
	@echo "$(YELLOW)🔨 Building admin...$(RESET)"
	cd admin && pnpm build
	@echo "$(GREEN)✅ Admin built$(RESET)"

admin-lint: ## Lint admin code
	@echo "$(YELLOW)🔍 Linting admin...$(RESET)"
	cd admin && pnpm lint

# ==========================================
# Docker Operations
# ==========================================

docker-build: ## Build main Docker images
	@echo "$(YELLOW)🐳 Building Docker images...$(RESET)"
	docker build -t dcc-app:latest .
	cd web && docker build -t dcc-web:latest .

docker-build-all: ## Build all Docker images including admin
	@echo "$(YELLOW)🐳 Building all Docker images...$(RESET)"
	docker-compose build

docker-build-no-cache: ## Build Docker images without cache
	@echo "$(YELLOW)🐳 Building Docker images (no cache)...$(RESET)"
	docker-compose build --no-cache

docker-up: ## Start all services with Docker Compose
	@echo "$(YELLOW)🚀 Starting all services...$(RESET)"
	docker-compose up -d
	@echo "$(GREEN)✅ All services started$(RESET)"
	@echo "$(BLUE)🌐 Available at:$(RESET)"
	@echo "  - Citizens Portal: $(BLUE)https://dcc.local$(RESET)"
	@echo "  - Admin Portal:    $(BLUE)https://admin.dcc.local$(RESET)"
	@echo "  - API:             $(BLUE)https://api.dcc.local$(RESET)"
	@echo "  - Traefik:         $(BLUE)https://traefik.dcc.local$(RESET)"
	@echo "  - OpenFGA API:     $(BLUE)https://fga.dcc.local$(RESET)"
	@echo "  - FGA Playground:  $(BLUE)https://fga.dcc.local/playground$(RESET) or $(BLUE)https://fga-playground.dcc.local$(RESET)"

docker-down: ## Stop all services
	@echo "$(YELLOW)🛑 Stopping all services...$(RESET)"
	docker-compose down
	@echo "$(GREEN)✅ All services stopped$(RESET)"

docker-logs: ## View logs from all services
	@echo "$(YELLOW)📋 Viewing service logs...$(RESET)"
	docker-compose logs -f

docker-logs-app: ## View backend application logs
	docker-compose logs -f dcc-app

docker-logs-web: ## View web frontend logs
	docker-compose logs -f dcc-web

docker-logs-admin: ## View admin frontend logs
	docker-compose logs -f dcc-admin

docker-clean: ## Clean Docker resources
	@echo "$(YELLOW)🧹 Cleaning Docker resources...$(RESET)"
	docker-compose down -v --remove-orphans
	docker system prune -f
	@echo "$(GREEN)✅ Docker resources cleaned$(RESET)"

docker-rebuild: docker-down docker-build-all docker-up ## Rebuild and restart all services

docker-reset: docker-clean docker-build-all docker-up db-setup ## Complete Docker reset with database setup

# ==========================================
# SSL Certificate Setup
# ==========================================

setup-certs: ## Generate self-signed certificates for local development
	@echo "$(YELLOW)🔒 Setting up SSL certificates...$(RESET)"
	@if [ ! -f scripts/generate-certs.sh ]; then echo "$(RED)❌ scripts/generate-certs.sh not found$(RESET)"; exit 1; fi
	@chmod +x scripts/generate-certs.sh
	@./scripts/generate-certs.sh
	@echo "$(GREEN)✅ SSL certificates generated$(RESET)"

setup-hosts: ## Display /etc/hosts entries needed for local development
	@echo "$(YELLOW)📝 Required /etc/hosts entries:$(RESET)"
	@echo ""
	@echo "$(BLUE)Add these entries to your /etc/hosts file:$(RESET)"
	@echo "127.0.0.1 dcc.local"
	@echo "127.0.0.1 admin.dcc.local"
	@echo "127.0.0.1 auth.dcc.local"
	@echo "127.0.0.1 api.dcc.local"
	@echo "127.0.0.1 traefik.dcc.local"
	@echo "127.0.0.1 fga.dcc.local"
	@echo "127.0.0.1 fga-playground.dcc.local"
	@echo ""
	@echo "$(YELLOW)💡 Quick add command:$(RESET)"
	@echo "echo '127.0.0.1 dcc.local admin.dcc.local auth.dcc.local api.dcc.local traefik.dcc.local fga.dcc.local fga-playground.dcc.local' | sudo tee -a /etc/hosts"

# ==========================================
# Convenience Aliases
# ==========================================

start: docker-up ## Alias for docker-up
stop: docker-down ## Alias for docker-down
restart: docker-rebuild ## Alias for docker-rebuild
logs: docker-logs ## Alias for docker-logs