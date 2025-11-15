.PHONY: help build run test clean docker-build docker-up docker-down proto migrate lint

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

proto: ## Generate protobuf code
	@echo "Generating protobuf code..."
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/proto/*.proto
	@echo "Protobuf code generated successfully"

deps: ## Install Go dependencies
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies installed"

build: deps ## Build the application binary
	@echo "Building application..."
	@mkdir -p bin
	@go build -o bin/shipment-tracker ./cmd/server
	@echo "Build complete: bin/shipment-tracker"

run: ## Run the application locally
	@echo "Starting shipment tracker service..."
	@go run ./cmd/server/main.go

test: ## Run all tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@echo "Tests completed"

test-coverage: test ## Run tests and show coverage report
	@go tool cover -html=coverage.out

test-unit: ## Run only unit tests
	@go test -v -short ./tests/...

test-integration: ## Run integration tests
	@go test -v -run Integration ./...

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	@golangci-lint run --timeout=5m
	@echo "Linting complete"

format: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@gofmt -s -w .
	@echo "Code formatted"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t shipment-tracker:latest .
	@echo "Docker image built: shipment-tracker:latest"

docker-up: ## Start all services with Docker Compose
	@echo "Starting Docker Compose services..."
	@docker-compose up -d
	@echo "Services started. Application available at http://localhost:8080"
	@echo "Prometheus metrics at http://localhost:9091/metrics"
	@echo "Grafana at http://localhost:3001 (admin/admin)"

docker-down: ## Stop all Docker Compose services
	@echo "Stopping Docker Compose services..."
	@docker-compose down
	@echo "Services stopped"

docker-logs: ## Show logs from all services
	@docker-compose logs -f

docker-restart: ## Restart the application service
	@echo "Restarting application service..."
	@docker-compose restart app
	@echo "Application service restarted"

docker-clean: docker-down ## Stop services and remove volumes
	@echo "Cleaning up Docker resources..."
	@docker-compose down -v
	@docker system prune -f
	@echo "Docker cleanup complete"

migrate-up: ## Run database migrations (requires running postgres)
	@echo "Running database migrations..."
	@docker-compose exec postgres psql -U shipment_user -d shipment_db -f /docker-entrypoint-initdb.d/001_init.sql
	@echo "Migrations complete"

db-shell: ## Connect to PostgreSQL shell
	@docker-compose exec postgres psql -U shipment_user -d shipment_db

redis-cli: ## Connect to Redis CLI
	@docker-compose exec redis redis-cli

clean: ## Clean build artifacts and test cache
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out
	@go clean -testcache
	@echo "Clean complete"

dev: ## Run in development mode with live reload (requires air)
	@echo "Starting development server with live reload..."
	@air

install-tools: ## Install development tools
	@echo "Installing development tools..."
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Tools installed"

api-test: ## Test API endpoints (requires running server)
	@echo "Testing API endpoints..."
	@echo "\n=== Health Check ==="
	@curl -s http://localhost:8080/health | jq .
	@echo "\n=== Register User ==="
	@curl -s -X POST http://localhost:8080/api/v1/auth/register \
		-H "Content-Type: application/json" \
		-d '{"username":"testuser","email":"test@example.com","password":"password123","role":"customer"}' | jq .
	@echo "\n=== Login ==="
	@curl -s -X POST http://localhost:8080/api/v1/auth/login \
		-H "Content-Type: application/json" \
		-d '{"username":"testuser","password":"password123"}' | jq .

grpc-test: ## Test gRPC endpoint (requires grpcurl)
	@echo "Testing gRPC endpoints..."
	@grpcurl -plaintext -d '{"tracking_number":"TEST123","courier_id":"COURIER1","status":2}' \
		localhost:9090 shipment.ShipmentService/UpdateShipment

metrics: ## Show Prometheus metrics
	@curl -s http://localhost:9091/metrics

watch-logs: docker-logs ## Watch all service logs

all: deps build test ## Run all build and test tasks

.DEFAULT_GOAL := help
