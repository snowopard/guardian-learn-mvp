.PHONY: build test lint clean

# Variables
GO=go
APP_NAME=agentic-gateway
BINARY_NAME=gateway
VERSION=$(shell git describe --tags --always)

# Build
build:
	@echo "Building $(APP_NAME)..."
	$(GO) build -o bin/$(BINARY_NAME) -ldflags="-w -s -X main.Version=$(VERSION)" ./cmd/gateway

# Test
test:
	@echo "Running tests..."
	$(GO) test ./... -v -coverprofile=coverage.out

# Coverage
coverage:
	$(GO) tool cover -html=coverage.out -o coverage.html

# Lint
lint:
	@echo "Running linters..."
	golangci-lint run

# Format
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...

# Clean
clean:
	@echo "Cleaning..."
	rm -rf bin/ coverage.out coverage.html

# Run
run:
	@echo "Running $(APP_NAME)..."
	$(GO) run ./cmd/gateway

# Docker build
docker-build:
	docker build -t $(APP_NAME):$(VERSION) -t $(APP_NAME):latest .

# Migrations
migrate-up:
	@echo "Running migrations..."
	$(GO) run ./cmd/migrate/main.go up

migrate-down:
	@echo "Rolling back migrations..."
	$(GO) run ./cmd/migrate/main.go down

# Generate
generate:
	@echo "Generating code..."
	$(GO) generate ./...

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  test           - Run tests"
	@echo "  coverage       - Generate coverage report"
	@echo "  lint           - Run linters"
	@echo "  fmt            - Format code"
	@echo "  clean          - Clean build artifacts"
	@echo "  run            - Run the application"
	@echo "  docker-build   - Build Docker image"
	@echo "  migrate-up     - Run database migrations"
	@echo "  migrate-down   - Rollback migrations"
	@echo "  generate       - Generate code"