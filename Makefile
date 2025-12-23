.PHONY: all build run test clean docker-up docker-down lint fmt swagger

# Variables
APP_NAME=wms-api
GO=go
DOCKER_COMPOSE=docker-compose

# Build the application
build:
	$(GO) build -o bin/$(APP_NAME) ./cmd/api

# Run the application
run:
	$(GO) run ./cmd/api

# Run tests
test:
	$(GO) test -v ./...

# Run tests with coverage
test-coverage:
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Format code
fmt:
	$(GO) fmt ./...

# Lint code
lint:
	golangci-lint run

# Download dependencies
deps:
	$(GO) mod tidy
	$(GO) mod download

# ===== SWAGGER =====

# Install swag CLI tool
swagger-install:
	$(GO) install github.com/swaggo/swag/cmd/swag@latest

# Generate Swagger documentation
swagger:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

# Generate Swagger and format
swagger-fmt:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal
	swag fmt

# Validate Swagger docs
swagger-validate:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal 2>&1 | grep -i error || echo "Swagger docs valid!"

# ===== DOCKER =====

# Start all Docker services
docker-up:
	$(DOCKER_COMPOSE) up -d

# Start only infrastructure services
docker-infra:
	$(DOCKER_COMPOSE) up -d postgres redis zookeeper kafka kafka-ui

# Stop all Docker services
docker-down:
	$(DOCKER_COMPOSE) down

# Stop and remove volumes
docker-clean:
	$(DOCKER_COMPOSE) down -v

# Build Docker image
docker-build:
	docker build -t $(APP_NAME) .

# View logs
logs:
	$(DOCKER_COMPOSE) logs -f

# View app logs
logs-app:
	$(DOCKER_COMPOSE) logs -f app

# Database shell
db-shell:
	docker exec -it $$(docker ps -qf "name=postgres") psql -U postgres -d wms_db

# Redis CLI
redis-cli:
	docker exec -it $$(docker ps -qf "name=redis") redis-cli

# ===== DEVELOPMENT =====

# Run with hot reload (requires air)
dev:
	air

# Generate and run
dev-swagger: swagger run

# Help
help:
	@echo "Available commands:"
	@echo ""
	@echo "  Build & Run:"
	@echo "    make build          - Build the application"
	@echo "    make run            - Run the application"
	@echo "    make dev            - Run with hot reload (requires air)"
	@echo ""
	@echo "  Testing:"
	@echo "    make test           - Run tests"
	@echo "    make test-coverage  - Run tests with coverage"
	@echo ""
	@echo "  Code Quality:"
	@echo "    make fmt            - Format code"
	@echo "    make lint           - Lint code"
	@echo "    make clean          - Clean build artifacts"
	@echo "    make deps           - Download dependencies"
	@echo ""
	@echo "  Swagger:"
	@echo "    make swagger-install - Install swag CLI tool"
	@echo "    make swagger         - Generate Swagger docs"
	@echo "    make swagger-fmt     - Generate and format Swagger docs"
	@echo "    make swagger-validate - Validate Swagger docs"
	@echo "    make dev-swagger     - Generate docs and run"
	@echo ""
	@echo "  Docker:"
	@echo "    make docker-up      - Start all Docker services"
	@echo "    make docker-infra   - Start only infrastructure"
	@echo "    make docker-down    - Stop all Docker services"
	@echo "    make docker-clean   - Stop and remove volumes"
	@echo "    make docker-build   - Build Docker image"
	@echo "    make logs           - View all logs"
	@echo "    make logs-app       - View app logs"
	@echo ""
	@echo "  Database:"
	@echo "    make db-shell       - Open PostgreSQL shell"
	@echo "    make redis-cli      - Open Redis CLI"
