.PHONY: build run test clean docker-build dev up down logs fmt help deps db-create rebuild

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOFMT=$(GOCMD) fmt
BINARY_NAME=server
DOCKER_IMAGE=test_auth-app

# Build the application
build:
	@echo "Building application..."
	@if not exist "build" mkdir build
	$(GOBUILD) -o build/$(BINARY_NAME).exe cmd/server/main.go
	@echo "Build complete: build/$(BINARY_NAME).exe"

# Build for Linux (for Docker)
build-linux:
	@echo "Building for Linux..."
	@if not exist "build" mkdir build
	set CGO_ENABLED=0&& set GOOS=linux&& $(GOBUILD) -a -installsuffix cgo -o build/$(BINARY_NAME) cmd/server/main.go
	@echo "Linux build complete: build/$(BINARY_NAME)"

# Run the application locally
run:
	@echo "Starting application locally..."
	$(GOCMD) run cmd/server/main.go

# Test the application
test:
	@echo "Running tests..."
	$(GOTEST) -v ./tests/...

# Test with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -coverprofile=coverage.out ./tests/...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Clean build files
clean:
	@echo "Cleaning up..."
	$(GOCLEAN)
	@if exist "build\$(BINARY_NAME).exe" del /f "build\$(BINARY_NAME).exe"
	@if exist "build\$(BINARY_NAME)" del /f "build\$(BINARY_NAME)"
	@if exist "coverage.out" del /f "coverage.out"
	@if exist "coverage.html" del /f "coverage.html"
	docker-compose down -v
	@echo "Cleanup complete"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOCMD) mod download
	$(GOCMD) mod tidy
	@echo "Dependencies updated"

# Docker commands
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

# Rebuild Docker image (force rebuild)
rebuild:
	@echo "Rebuilding Docker image..."
	docker build --no-cache -t $(DOCKER_IMAGE) .
	@echo "Docker image rebuilt: $(DOCKER_IMAGE)"

# Start all services (databases + app)
up:
	@echo "Starting all services..."
	docker-compose up -d
	@echo "Services started. Check with: make logs"

# Start only databases for development
dev:
	@echo "Starting databases for development..."
	docker-compose up -d postgres redis
	@echo "Databases started. Run 'make run' to start the app locally."

# Stop all services
down:
	@echo "Stopping all services..."
	docker-compose down
	@echo "All services stopped"

# Stop and remove volumes
down-clean:
	@echo "Stopping services and removing volumes..."
	docker-compose down -v
	@echo "Services stopped and volumes removed"

# View application logs
logs:
	docker-compose logs -f app

# View all service logs
logs-all:
	docker-compose logs -f

# Create database
db-create:
	@echo "Creating database..."
	powershell -ExecutionPolicy Bypass -File ./scripts/create_db.ps1

# Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...
	@echo "Code formatted"

# Check application status
status:
	@echo "Checking service status..."
	docker-compose ps

# Restart services
restart:
	@echo "Restarting services..."
	docker-compose restart
	@echo "Services restarted"

# Quick development workflow
quick: down dev run

# Help
help:
	@echo "=== Test Auth Project - Available Commands ==="
	@echo ""
	@echo "Build & Run:"
	@echo "  build         - Build the application for Windows"
	@echo "  build-linux   - Build the application for Linux/Docker"
	@echo "  run           - Run application locally"
	@echo "  quick         - Quick dev setup (down, dev, run)"
	@echo ""
	@echo "Testing:"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo ""
	@echo "Docker & Services:"
	@echo "  dev           - Start databases only (for local development)"
	@echo "  up            - Start all services (databases + app)"
	@echo "  down          - Stop all services"
	@echo "  down-clean    - Stop services and remove volumes"
	@echo "  restart       - Restart all services"
	@echo "  status        - Check service status"
	@echo "  logs          - View application logs"
	@echo "  logs-all      - View all service logs"
	@echo ""
	@echo "Docker Build:"
	@echo "  docker-build  - Build Docker image"
	@echo "  rebuild       - Force rebuild Docker image"
	@echo ""
	@echo "Development:"
	@echo "  deps          - Download and update dependencies"
	@echo "  fmt           - Format Go code"
	@echo "  db-create     - Create PostgreSQL database"
	@echo ""
	@echo "Maintenance:"
	@echo "  clean         - Clean build files and containers"
	@echo "  help          - Show this help message"
