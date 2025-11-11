.PHONY: help deps-up deps-down migrate-up migrate-down migrate-create run test-unit test-integration test-concurrency test-all lint clean

# Default target
help:
	@echo "Available commands:"
	@echo "  make deps-up           - Start PostgreSQL with Docker Compose"
	@echo "  make deps-down         - Stop Docker services"
	@echo "  make migrate-up        - Run database migrations"
	@echo "  make migrate-down      - Rollback database migrations"
	@echo "  make migrate-create    - Create a new migration file"
	@echo "  make run               - Run the server"
	@echo "  make test-unit         - Run unit tests"
	@echo "  make test-integration  - Run integration tests"
	@echo "  make test-concurrency  - Run concurrency tests"
	@echo "  make test-all          - Run all tests"
	@echo "  make lint              - Run linter"
	@echo "  make clean             - Clean build artifacts"

# Start PostgreSQL with Docker Compose
deps-up:
	docker-compose up -d
	@echo "Waiting for PostgreSQL to be ready..."
	@timeout /t 5 /nobreak > nul
	@echo "PostgreSQL is ready!"

# Stop Docker services
deps-down:
	docker-compose down

# Run database migrations using golang-migrate
migrate-up:
	@echo "Running migrations..."
	@go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest -path=./migrations -database "$(DATABASE_URL)" up

# Rollback database migrations
migrate-down:
	@echo "Rolling back migrations..."
	@go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest -path=./migrations -database "$(DATABASE_URL)" down

# Create a new migration file
migrate-create:
	@read -p "Enter migration name: " name; \
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest create -ext sql -dir ./migrations -seq $$name

# Run the server
run:
	go run cmd/server/main.go

# Run unit tests
test-unit:
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./internal/...

# Run integration tests
test-integration:
	go test -v -race -tags=integration ./tests/integration/...

# Run concurrency tests
test-concurrency:
	go test -v -race -tags=concurrency ./tests/concurrency/...

# Run all tests
test-all: test-unit test-integration test-concurrency

# Run linter
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

# Clean build artifacts
clean:
	rm -f coverage.txt
	go clean
