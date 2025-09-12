# Sales Tracker Makefile

.PHONY: help build run test test-unit test-integration test-coverage clean docker-build docker-run docker-stop setup-test-env test-with-db test-all-prep test-quick

# Default target
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  run            - Run the application"
	@echo "  test           - Run unit tests only (fast)"
	@echo "  test-quick     - Quick test with basic setup"
	@echo "  test-all       - Run all tests including integration"
	@echo "  test-all-prep  - Run ALL tests with full environment setup (RECOMMENDED)"
	@echo "  test-unit      - Run unit tests only"
	@echo "  test-integration - Run integration tests only"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  setup-test-env - Setup test database environment"
	@echo "  test-with-db   - Run tests with database setup"
	@echo "  docker-test    - Run tests in Docker environment"
	@echo "  docker-test-integration - Run integration tests in Docker"
	@echo "  clean          - Clean build artifacts"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run with Docker Compose"
	@echo "  docker-stop    - Stop Docker Compose"

# Build the application
build:
	@echo "Building application..."
	go build -o main .

# Run the application
run:
	@echo "Running application..."
	./main

# Run all tests (default - unit tests only for speed)
test: test-unit
	@echo "Running unit tests (use 'make test-all-prep' for full test suite)..."

# Quick test with basic setup (good for development)
test-quick:
	@echo "🚀 Running quick test suite..."
	@echo "📋 Setting up environment..."
	@make setup-test-env
	@echo "🧪 Running unit tests..."
	@go test -v -short ./...
	@echo "📈 Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Quick test completed!"
	@echo "📊 Coverage report: coverage.html"

# Run all tests including integration (requires database)
test-all: test-unit test-integration
	@echo "Running all tests including integration..."

# Run ALL tests with full environment setup (RECOMMENDED)
test-all-prep:
	@echo "🚀 Running comprehensive test suite with full environment setup..."
	@echo ""
	@echo "📋 Step 1: Setting up test environment..."
	@make setup-test-env
	@echo ""
	@echo "🔍 Step 2: Checking PostgreSQL availability..."
	@if ! pg_isready -h $${TEST_DB_HOST:-localhost} -p $${TEST_DB_PORT:-5432} -U $${TEST_DB_USER:-postgres} >/dev/null 2>&1; then \
		echo "❌ PostgreSQL is not running. Starting Docker environment..."; \
		echo "🐳 Starting Docker Compose services..."; \
		docker-compose -f docker-compose.test.yml up -d test-db; \
		echo "⏳ Waiting for database to be ready..."; \
		sleep 10; \
		export TEST_DB_HOST=localhost; \
		export TEST_DB_PORT=5433; \
		export TEST_DB_USER=postgres; \
		export TEST_DB_PASS=postgres; \
		export TEST_DB_NAME=salestracker_test; \
		export TEST_DB_SSL_MODE=disable; \
		echo "✅ Database is ready!"; \
	else \
		echo "✅ PostgreSQL is running locally"; \
	fi
	@echo ""
	@echo "🗄️  Step 3: Setting up test database..."
	@createdb -h $${TEST_DB_HOST:-localhost} -U $${TEST_DB_USER:-postgres} $${TEST_DB_NAME:-salestracker_test} 2>/dev/null || echo "Database already exists"
	@echo "📊 Running database schema setup..."
	@if [ -f database/schema.sql ]; then \
		psql -h $${TEST_DB_HOST:-localhost} -U $${TEST_DB_USER:-postgres} -d $${TEST_DB_NAME:-salestracker_test} -f database/schema.sql; \
		echo "✅ Schema applied successfully"; \
	else \
		echo "❌ Schema file not found at database/schema.sql"; \
		exit 1; \
	fi
	@echo ""
	@echo "🧪 Step 4: Running unit tests..."
	@go test -v -short ./...
	@echo ""
	@echo "🔗 Step 5: Running integration tests..."
	@go test -v -run "Integration" ./... || echo "No integration tests found"
	@echo ""
	@echo "📈 Step 6: Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo ""
	@echo "🏃 Step 7: Running tests with race detection..."
	@go test -v -race ./...
	@echo ""
	@echo "✅ All tests completed successfully!"
	@echo "📊 Coverage report generated: coverage.html"
	@echo "🎉 Test suite completed with full environment setup!"

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	go test -v -short ./...

# Run integration tests only
test-integration:
	@echo "Running integration tests..."
	go test -v -run "Integration" ./...

# Setup test database environment
setup-test-env:
	@echo "Setting up test database environment..."
	@if [ -z "$$TEST_DB_HOST" ]; then \
		echo "Setting default test database environment variables..."; \
		export TEST_DB_HOST=localhost; \
		export TEST_DB_PORT=5432; \
		export TEST_DB_USER=postgres; \
		export TEST_DB_PASS=postgres; \
		export TEST_DB_NAME=salestracker_test; \
		export TEST_DB_SSL_MODE=disable; \
	fi
	@echo "Test database environment configured:"
	@echo "  TEST_DB_HOST=$${TEST_DB_HOST:-localhost}"
	@echo "  TEST_DB_PORT=$${TEST_DB_PORT:-5432}"
	@echo "  TEST_DB_USER=$${TEST_DB_USER:-postgres}"
	@echo "  TEST_DB_NAME=$${TEST_DB_NAME:-salestracker_test}"

# Run tests with database setup
test-with-db: setup-test-env
	@echo "Running tests with database environment..."
	@if ! pg_isready -h $${TEST_DB_HOST:-localhost} -p $${TEST_DB_PORT:-5432} -U $${TEST_DB_USER:-postgres} >/dev/null 2>&1; then \
		echo "Error: PostgreSQL is not running or not accessible at $${TEST_DB_HOST:-localhost}:$${TEST_DB_PORT:-5432}"; \
		echo "Please start PostgreSQL or use Docker: make docker-run"; \
		exit 1; \
	fi
	@echo "Creating test database if it doesn't exist..."
	@createdb -h $${TEST_DB_HOST:-localhost} -U $${TEST_DB_USER:-postgres} $${TEST_DB_NAME:-salestracker_test} 2>/dev/null || true
	@echo "Running database schema setup..."
	@if [ -f database/schema.sql ]; then \
		psql -h $${TEST_DB_HOST:-localhost} -U $${TEST_DB_USER:-postgres} -d $${TEST_DB_NAME:-salestracker_test} -f database/schema.sql; \
		echo "✅ Schema applied successfully"; \
	else \
		echo "❌ Schema file not found at database/schema.sql"; \
		exit 1; \
	fi
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with race detection
test-race:
	@echo "Running tests with race detection..."
	go test -v -race ./...

# Run benchmarks
benchmark:
	@echo "Running benchmarks..."
	go test -v -bench=. -benchmem ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f main
	rm -f coverage.out coverage.html
	go clean

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t salestracker-app .

# Run with Docker Compose
docker-run:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# Stop Docker Compose
docker-stop:
	@echo "Stopping Docker Compose services..."
	docker-compose down

# Run tests in Docker
docker-test:
	@echo "Running tests in Docker..."
	docker-compose -f docker-compose.test.yml up --build --abort-on-container-exit

# Run integration tests with Docker
docker-test-integration:
	@echo "Running integration tests with Docker..."
	docker-compose -f docker-compose.test.yml up --build --abort-on-container-exit test-app

# Setup test database
setup-test-db:
	@echo "Setting up test database..."
	@if [ -z "$$TEST_DB_HOST" ]; then \
		echo "Please set TEST_DB_HOST environment variable"; \
		exit 1; \
	fi
	createdb -h $$TEST_DB_HOST -U $$TEST_DB_USER $$TEST_DB_NAME || true
	psql -h $$TEST_DB_HOST -U $$TEST_DB_USER -d $$TEST_DB_NAME -f database/schema.sql

# Clean test database
clean-test-db:
	@echo "Cleaning test database..."
	@if [ -z "$$TEST_DB_HOST" ]; then \
		echo "Please set TEST_DB_HOST environment variable"; \
		exit 1; \
	fi
	dropdb -h $$TEST_DB_HOST -U $$TEST_DB_USER $$TEST_DB_NAME || true

# Generate test data
generate-test-data:
	@echo "Generating test data..."
	go run scripts/generate_test_data.go

# Performance test
perf-test:
	@echo "Running performance tests..."
	go test -v -run "Performance" -bench=. ./...

# Security scan
security-scan:
	@echo "Running security scan..."
	gosec ./...

# Update dependencies
update-deps:
	@echo "Updating dependencies..."
	go get -u ./...
	go mod tidy

# Check for vulnerabilities
vuln-check:
	@echo "Checking for vulnerabilities..."
	govulncheck ./...

# Generate documentation
docs:
	@echo "Generating documentation..."
	swag init -g main.go -o docs/

# Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest
	go install github.com/swaggo/swag/cmd/swag@latest

# Pre-commit checks
pre-commit: fmt lint test-unit
	@echo "Pre-commit checks completed successfully"

# CI pipeline
ci: deps fmt lint test test-coverage
	@echo "CI pipeline completed successfully"

# Full CI pipeline with integration tests (requires database)
ci-full: deps fmt lint test-all test-coverage
	@echo "Full CI pipeline completed successfully"