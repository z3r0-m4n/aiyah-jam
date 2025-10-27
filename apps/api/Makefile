.PHONY: help swagger build run clean test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

swagger: ## Generate swagger documentation
	@echo "Generating swagger documentation..."
	swag init -g cmd/api/main.go -o docs
	@echo "Swagger documentation generated successfully!"

build: ## Build the application
	@echo "Building application..."
	go build -o bin/api cmd/api/main.go
	@echo "Build complete!"

run: ## Run the application
	@echo "Starting server..."
	go run cmd/api/main.go

clean: ## Clean build artifacts and generated files
	@echo "Cleaning..."
	rm -rf bin/
	rm -rf docs/
	@echo "Clean complete!"

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

deps: ## Install dependencies
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies installed!"

dev: swagger run ## Generate swagger docs and run the server
