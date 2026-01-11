.PHONY: help setup start-infra stop-infra run-consumer run-api build test clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

setup: ## Setup infrastructure (Docker + RabbitMQ topology)
	@echo "🐳 Starting Docker containers..."
	docker compose up -d
	@echo "⏳ Waiting for services to be ready..."
	sleep 10
	@echo "🐰 Setting up RabbitMQ topology..."
	./scripts/rabbitmq-setup.sh
	@echo "🗄️  Setting up immudb..."
	go run cmd/setup/main.go
	@echo "✅ Infrastructure setup complete!"

start-infra: ## Start Docker containers
	docker compose up -d

stop-infra: ## Stop Docker containers
	docker compose down

clean-infra: ## Stop and remove all data
	docker compose down -v

run-consumer: ## Run the consumer service
	@echo "🚀 Starting consumer service..."
	go run cmd/consumer/main.go

run-api: ## Run the API service
	@echo "🚀 Starting API service..."
	go run cmd/api/main.go

build-consumer: ## Build consumer binary
	@echo "🔨 Building consumer..."
	go build -o bin/consumer cmd/consumer/main.go

build-api: ## Build API binary
	@echo "🔨 Building API..."
	go build -o bin/api cmd/api/main.go

build: build-consumer build-api ## Build all binaries

test: ## Run tests
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-integration: ## Run integration tests
	@echo "🧪 Running integration tests..."
	./scripts/test/integration_test.sh

test-e2e: ## Run end-to-end tests
	@echo "🧪 Running E2E tests..."
	./scripts/test/e2e_test.sh

generate-jwt: ## Generate a JWT token for API testing
	@echo "🔑 Generating JWT token..."
	go run scripts/test/generate_jwt.go

publish-test-logs: ## Publish test logs to RabbitMQ
	@echo "📤 Publishing test logs..."
	python3 scripts/test/publish_test_logs.py

lint: ## Run linter
	golangci-lint run

deps: ## Download dependencies
	go mod download
	go mod tidy

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html

dev: setup ## Start development environment
	@echo "✅ Development environment ready!"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Run consumer: make run-consumer"
	@echo "  2. Run API (in another terminal): make run-api"
	@echo "  3. Access RabbitMQ UI: http://localhost:15672 (admin/admin123)"

logs-rabbitmq: ## Show RabbitMQ logs
	docker compose logs -f rabbitmq

logs-immudb: ## Show immudb logs
	docker compose logs -f immudb
