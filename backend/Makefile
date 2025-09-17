# Makefile
.PHONY: build run test clean migrate-up migrate-down docker-build docker-run

# Variables
APP_NAME=myapp
MAIN_PATH=./cmd/server/main.go
BUILD_DIR=./build
DOCKER_IMAGE=myapp:latest

##  Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

# Run the application
run:
	@echo "Running $(APP_NAME)..."
	@go run $(MAIN_PATH)

# Run with hot reload (requires air: go install github.com/cosmtrek/air@latest)
dev:
	@echo "Starting development server..."
	go run ./cmd/main.go 

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	@golangci-lint run

# Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	@go mod tidy

# Clean build files
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

# Database migrations
migrate-up:
	@echo "Running migrations up..."
	@migrate -path ./migrations -database "$(DATABASE_URL)" up

migrate-down:
	@echo "Running migrations down..."
	@migrate -path ./migrations -database "$(DATABASE_URL)" down

migrate-create:
	@echo "Creating migration: $(name)"
	@migrate create -ext sql -dir ./migrations $(name)

# Docker commands
docker-build:
	@echo "Building Docker image..."
	@docker build -f docker/Dockerfile -t $(DOCKER_IMAGE) .

docker-run:
	@echo "Running Docker container..."
	@docker-compose -f docker/docker-compose.yml up

docker-down:
	@echo "Stopping Docker containers..."
	@docker-compose -f docker/docker-compose.yml down

# Install tools
install-tools:
	@echo "Installing development tools..."
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

gen-doc:
	@echo "generate doc"
	@swag init -g ./cmd/main.go

# Help
run-with-docs:
	@make gen-doc
	@make dev

help:
	@grep -E '^##' $(MAKEFILE_LIST) | sed -e 's/## //'

help-old:
	@echo "Available commands:"
	@echo "  build          - Build the application"
	@echo "  run            - Run the application"
	@echo "  dev            - Run with hot reload"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage"
	@echo "  fmt            - Format code"
	@echo "  lint           - Lint code"
	@echo "  tidy           - Tidy dependencies"
	@echo "  clean          - Clean build files"
	@echo "  migrate-up     - Run database migrations up"
	@echo "  migrate-down   - Run database migrations down"
	@echo "  migrate-create - Create new migration (use: make migrate-create name=migration_name)"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run with Docker Compose"
	@echo "  docker-down    - Stop Docker containers"
	@echo "  install-tools  - Install development tools"
	@echo "  gen-doc		- Generate documentation"
	@echo "  help           - Show this help"
