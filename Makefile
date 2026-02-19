.PHONY: help build run test clean docker-build docker-up docker-down migrate seed

help:
	@echo "LedgerFlow - Wallet Service Makefile"
	@echo ""
	@echo "Available commands:"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the application"
	@echo "  make test            - Run tests"
	@echo "  make test-coverage   - Run tests with coverage report"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make fmt             - Format code"
	@echo "  make lint            - Lint code"
	@echo "  make docker-build    - Build Docker image"
	@echo "  make docker-up       - Start Docker containers"
	@echo "  make docker-down     - Stop Docker containers"
	@echo "  make migrate         - Run database migrations"
	@echo "  make seed            - Seed database with initial data"
	@echo "  make dev             - Run development server with auto-reload"

build:
	@echo "Building application..."
	go build -o bin/server ./cmd/server
	@echo "Build complete: bin/server"

run: build
	@echo "Starting server..."
	./bin/server

test:
	@echo "Running tests..."
	go test -v -race -timeout 30s ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -timeout 30s -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "Format complete"

lint:
	@echo "Linting code..."
	go vet ./...
	@echo "Lint complete"

docker-build:
	@echo "Building Docker image..."
	docker-compose build

docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d
	@echo "Services started:"
	@echo "  API: http://localhost:8080"
	@echo "  Database: localhost:5432"

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

docker-logs:
	@echo "Showing Docker logs..."
	docker-compose logs -f

migrate:
	@echo "Running migrations..."
	docker-compose exec ledgerflow-api ./server migrate
	@echo "Migrations complete"

seed:
	@echo "Seeding database..."
	PGPASSWORD=postgres psql -h localhost -p 5432 -U postgres -d ledgerflow -f scripts/seed.sql
	@echo "Seeding complete"

dev:
	@echo "Starting development server..."
	go run ./cmd/server

deps:
	@echo "Downloading dependencies..."
	go mod download
	@echo "Dependencies downloaded"

vendor:
	@echo "Creating vendor directory..."
	go mod vendor
	@echo "Vendor directory created"
