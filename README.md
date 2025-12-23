# WMS - Warehouse Management System API

A production-ready Go backend project following Clean Architecture principles with PostgreSQL, Redis, and Kafka.

## 🏗️ Optimized Project Structure

```
wms/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
│
├── internal/                       # Private application code
│   ├── app/
│   │   └── app.go                  # Application container (DI)
│   │
│   ├── config/
│   │   └── config.go               # Configuration management
│   │
│   ├── domain/                     # Domain layer (core business)
│   │   ├── product.go              # Domain entities
│   │   ├── errors.go               # Domain errors with codes
│   │   └── ports.go                # Interfaces (Ports & Adapters)
│   │
│   ├── dto/                        # Data Transfer Objects
│   │   └── product_dto.go          # Request/Response DTOs + Mappers
│   │
│   ├── handler/                    # HTTP handlers (adapters)
│   │   ├── product_handler.go
│   │   └── health_handler.go
│   │
│   ├── middleware/
│   │   └── middleware.go           # HTTP middleware
│   │
│   ├── repository/                 # Data access (adapters)
│   │   └── product_repository.go
│   │
│   ├── router/
│   │   └── router.go               # Route definitions
│   │
│   └── service/                    # Use cases (application layer)
│       └── product_service.go
│
├── pkg/                            # Public/shared packages
│   ├── cache/
│   │   └── redis.go                # Redis client
│   ├── database/
│   │   └── postgres.go             # PostgreSQL client
│   ├── logger/
│   │   └── logger.go               # Logger interface + implementation
│   ├── messaging/
│   │   └── kafka.go                # Kafka producer/consumer
│   └── response/
│       └── response.go             # Standard API response helpers
│
├── migrations/
│   └── init.sql                    # Database migrations
│
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── go.mod
└── README.md
```

## 🎯 Architecture Principles

### Clean Architecture Layers

```
┌────────────────────────────────────────────────────────┐
│                    Handlers (HTTP)                      │
│              Adapters - Driving Side                    │
├────────────────────────────────────────────────────────┤
│                      DTOs                               │
│            Request/Response Mapping                     │
├────────────────────────────────────────────────────────┤
│                    Services                             │
│              Application/Use Cases                      │
├────────────────────────────────────────────────────────┤
│                     Domain                              │
│       Entities + Ports (Interfaces) + Errors           │
├────────────────────────────────────────────────────────┤
│                  Repositories                           │
│              Adapters - Driven Side                     │
├────────────────────────────────────────────────────────┤
│                 Infrastructure                          │
│          PostgreSQL, Redis, Kafka                       │
└────────────────────────────────────────────────────────┘
```

### Key Design Patterns

| Pattern | Implementation |
|---------|----------------|
| **Dependency Inversion** | Interfaces defined in `domain/ports.go` |
| **Repository Pattern** | `repository/` implements domain interfaces |
| **DTO Pattern** | Separate `dto/` package for API contracts |
| **Factory Pattern** | `app/app.go` for dependency injection |
| **Strategy Pattern** | Logger, Cache interfaces |

### SOLID Principles Applied

- **S**ingle Responsibility: Each package has one purpose
- **O**pen/Closed: Extend via interfaces, not modification
- **L**iskov Substitution: Interfaces allow impl swapping
- **I**nterface Segregation: Small, focused interfaces
- **D**ependency Inversion: Domain defines interfaces

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose

### 1. Start Infrastructure

```bash
docker-compose up -d postgres redis zookeeper kafka
```

### 2. Run Application

```bash
go mod tidy
go run cmd/api/main.go
```

### 3. Or Use Docker

```bash
docker-compose up -d --build
```

## 📡 API Endpoints

### Health Checks

| Method | Endpoint  | Description |
|--------|-----------|-------------|
| GET    | `/health` | Full health check |
| GET    | `/live`   | Kubernetes liveness |
| GET    | `/ready`  | Kubernetes readiness |

### Products API

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST   | `/api/v1/products` | Create product |
| GET    | `/api/v1/products` | List products (paginated) |
| GET    | `/api/v1/products/:id` | Get by ID |
| PUT    | `/api/v1/products/:id` | Update product |
| DELETE | `/api/v1/products/:id` | Delete product |

### Example Requests

```bash
# Create product
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "SKU-001",
    "name": "Laptop Dell XPS",
    "price": 1499.99,
    "quantity": 50,
    "category": "Electronics"
  }'

# List with pagination and filters
curl "http://localhost:8080/api/v1/products?page=1&page_size=10&category=Electronics"

# Search
curl "http://localhost:8080/api/v1/products?search=laptop"
```

## 🔄 Request Flow

```
┌──────────┐     ┌────────────┐     ┌─────────┐     ┌────────────┐
│  Client  │────▶│  Handler   │────▶│ Service │────▶│ Repository │
└──────────┘     └────────────┘     └─────────┘     └────────────┘
                       │                  │                │
                       ▼                  ▼                ▼
                  ┌─────────┐       ┌──────────┐     ┌───────────┐
                  │   DTO   │       │  Redis   │     │ PostgreSQL│
                  │ Mapping │       │  Cache   │     │           │
                  └─────────┘       └──────────┘     └───────────┘
                                         │
                                         ▼
                                   ┌──────────┐
                                   │  Kafka   │
                                   │  Event   │
                                   └──────────┘
```

## 🔒 Error Handling

Standardized error responses with error codes:

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Product not found"
  }
}
```

| Error Code | HTTP Status | Description |
|------------|-------------|-------------|
| `NOT_FOUND` | 404 | Resource not found |
| `ALREADY_EXISTS` | 409 | Duplicate resource |
| `INVALID_INPUT` | 400 | Validation error |
| `VALIDATION_FAILED` | 400 | Request validation failed |
| `INTERNAL_ERROR` | 500 | Server error |

## 🐳 Docker Services

| Service | Port | Description |
|---------|------|-------------|
| app | 8080 | WMS API |
| postgres | 5432 | PostgreSQL |
| redis | 6379 | Redis Cache |
| kafka | 9092 | Kafka |
| zookeeper | 2181 | Zookeeper |
| kafka-ui | 8090 | Kafka UI |

## 🧪 Development

```bash
# Run tests
go test ./...

# Run with race detector
go test -race ./...

# Format code
go fmt ./...

# Lint (requires golangci-lint)
golangci-lint run

# Generate mocks (requires mockgen)
go generate ./...
```

## 📋 Makefile Commands

```bash
make run          # Run application
make build        # Build binary
make test         # Run tests
make docker-infra # Start infrastructure
make docker-up    # Start all services
make docker-down  # Stop services
make db-shell     # PostgreSQL shell
make redis-cli    # Redis CLI
```

## ✨ Optimizations Applied

1. **Interface in Domain** - Dependency Inversion Principle
2. **Separate DTOs** - Clean API contracts
3. **Logger Interface** - Easy testing & implementation swap
4. **Error Codes** - Consistent error handling
5. **Response Helpers** - Standardized API responses
6. **App Container** - Centralized dependency injection
7. **Graceful Shutdown** - Proper resource cleanup

## 📝 License

MIT License
