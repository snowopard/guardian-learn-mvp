.PHONY: build test lint clean

# Variables
GO=go
APP_NAME=policy-engine
BINARY_NAME=policy-engine
VERSION=$(shell git describe --tags --always)

# Build
build:
	@echo "Building $(APP_NAME)..."
	$(GO) build -o bin/$(BINARY_NAME) -ldflags="-w -s" ./main.go

# Test
test:
	@echo "Running tests..."
	$(GO) test ./... -v

# Lint
lint:
	@echo "Running linters..."
	golangci-lint run

# Clean
clean:
	@echo "Cleaning..."
	rm -rf bin/

# Run
run:
	@echo "Running $(APP_NAME)..."
	$(GO) run main.go

# Docker build
docker-build:
	docker build -t $(APP_NAME):$(VERSION) -t $(APP_NAME):latest .

# Policy test
test-policies:
	opa test ./policies -v

# Bundle policies
bundle:
	opa build -o bundles/main.tar.gz -t wasm ./policies

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  test           - Run tests"
	@echo "  lint           - Run linters"
	@echo "  clean          - Clean build artifacts"
	@echo "  run            - Run the application"
	@echo "  docker-build   - Build Docker image"
	@echo "  test-policies  - Test Rego policies"
	@echo "  bundle         - Bundle policies"