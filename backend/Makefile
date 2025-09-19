# Makefile
.PHONY: build run test clean migrate-up migrate-down docker-build docker-run

# Variables
APP_NAME=myapp
MAIN_PATH=./cmd/server/main.go
BUILD_DIR=./build
DOCKER_IMAGE=myapp:latest
DATABASE_URL=postgres://postgres:password@localhost:5432/db?sslmode=disable

## This is list of available comment for this backend application 

##  Build the application
## `make build` to build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

## `make dev` to run the application
## Run with hot reload (requires air: go install github.com/cosmtrek/air@latest)
dev:
	@echo "Starting development server..."
	go run ./cmd/main.go 

## `make test` to run the test Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

## `make test-coverage` Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

## `make fmt` to Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

## `make lint` to Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	@golangci-lint run

## `make tidy` to Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	@go mod tidy

## `make clean` to Clean build files
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

## `make migrate-up` Database migrations up
migrate-up:
	@echo "Running migrations up..."
	@migrate -path ./migrations -database "$(DATABASE_URL)" up

## `make migrate-down` Database migrations down
migrate-down:
	@echo "Running migrations down..."
	@migrate -path ./migrations -database "$(DATABASE_URL)" down

## `make migrate-create` create migration (example make migrate-create name=init-application)
migrate-create:
	@echo "Creating migration: $(name)"
	@migrate create -ext sql -dir ./migrations $(name)

## `make docker-build`  Docker commands to build image
docker-build:
	@echo "Building Docker image..."
	@docker build -f docker/Dockerfile -t $(DOCKER_IMAGE) .

## `make docker-build`  Docker commands to build image
docker-run:
	@echo "Running Docker container..."
	@docker-compose -f docker/docker-compose.yml up

docker-down:
	@echo "Stopping Docker containers..."
	@docker-compose -f docker/docker-compose.yml down

# Install tools
install-tools:
	@echo "Installing development tools..."
	@go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

gen-doc:
	@echo "generate doc"
	@swag init -g ./cmd/main.go

# Help
run-with-docs:
	@make gen-doc
	@make dev

## make migration (example run this `migrate create -ext sql -dir migrations -seq create_users_table `)
help:
	@grep -E '^##' $(MAKEFILE_LIST) | sed -e 's/## //'