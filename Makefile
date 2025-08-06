# Variables
BINARY_NAME=monitoring
BUILD_DIR=build
DOCKER_IMAGE=system-monitoring
DOCKER_TAG=latest

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build flags
LDFLAGS=-ldflags "-X main.Version=$(shell git describe --tags --always --dirty) -X main.BuildTime=$(shell date -u '+%Y-%m-%d_%H:%M:%S')"

.PHONY: all build clean test coverage deps lint format run docker-build docker-run docker-stop help

# Default target
all: clean deps build

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	@echo "Clean complete"

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Format code
format:
	@echo "Formatting code..."
	$(GOCMD) fmt ./...
	$(GOCMD) vet ./...

# Run the application
run:
	@echo "Running $(BINARY_NAME)..."
	$(GOCMD) run main.go

# Run with specific config
run-dev:
	@echo "Running in development mode..."
	ENVIRONMENT=development LOG_LEVEL=debug $(GOCMD) run main.go

# Docker build
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

# Docker run
docker-run:
	@echo "Running Docker container..."
	docker run -d --name $(BINARY_NAME) \
		-p 8080:8080 \
		-p 9090:9090 \
		-v $(PWD)/config.yaml:/app/config.yaml:ro \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

# Docker stop
docker-stop:
	@echo "Stopping Docker container..."
	docker stop $(BINARY_NAME) || true
	docker rm $(BINARY_NAME) || true

# Docker compose up
compose-up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# Docker compose down
compose-down:
	@echo "Stopping services with Docker Compose..."
	docker-compose down

# Docker compose logs
compose-logs:
	docker-compose logs -f

# Install development tools
install-tools:
	@echo "Installing development tools..."
	$(GOCMD) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GOCMD) install github.com/go-delve/delve/cmd/dlv@latest

# Generate mocks (if using mockery)
mocks:
	@echo "Generating mocks..."
	mockery --all

# Security scan
security-scan:
	@echo "Running security scan..."
	gosec ./...

# Performance benchmark
benchmark:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# Create release
release:
	@echo "Creating release..."
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 main.go
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe main.go
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 main.go

# Check for updates
check-updates:
	@echo "Checking for dependency updates..."
	$(GOCMD) list -u -m all

# Update dependencies
update-deps:
	@echo "Updating dependencies..."
	$(GOCMD) get -u ./...
	$(GOMOD) tidy

# Show help
help:
	@echo "Available targets:"
	@echo "  all              - Clean, install deps, and build"
	@echo "  build            - Build the application"
	@echo "  clean            - Clean build artifacts"
	@echo "  test             - Run tests"
	@echo "  coverage         - Run tests with coverage report"
	@echo "  deps             - Install dependencies"
	@echo "  lint             - Lint code"
	@echo "  format           - Format code"
	@echo "  run              - Run the application"
	@echo "  run-dev          - Run in development mode"
	@echo "  docker-build     - Build Docker image"
	@echo "  docker-run       - Run Docker container"
	@echo "  docker-stop      - Stop Docker container"
	@echo "  compose-up       - Start services with Docker Compose"
	@echo "  compose-down     - Stop services with Docker Compose"
	@echo "  compose-logs     - Show Docker Compose logs"
	@echo "  install-tools    - Install development tools"
	@echo "  mocks            - Generate mocks"
	@echo "  security-scan    - Run security scan"
	@echo "  benchmark        - Run benchmarks"
	@echo "  release          - Create release binaries"
	@echo "  check-updates    - Check for dependency updates"
	@echo "  update-deps      - Update dependencies"
	@echo "  help             - Show this help message" 