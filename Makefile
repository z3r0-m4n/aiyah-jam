.PHONY: help install dev api frontend clean stop build

# Default target
help:
	@echo "Available commands:"
	@echo "  make install    - Install dependencies for both API and frontend"
	@echo "  make dev        - Run both API and frontend in development mode"
	@echo "  make api        - Run only the API server"
	@echo "  make frontend   - Run only the frontend"
	@echo "  make build      - Build both API and frontend for production"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make stop       - Stop all running processes"

# Install dependencies
install:
	@echo "Installing API dependencies..."
	cd apps/api && go mod download
	@echo "Installing frontend dependencies..."
	cd apps/frontend && npm install
	@echo "✅ All dependencies installed!"

# Run both services in development mode
dev:
	@echo "Starting API server and frontend..."
	@make -j2 api frontend

# Run API server
api:
	@echo "🚀 Starting API server on http://localhost:8080"
	cd apps/api && go run .

# Run frontend
frontend:
	@echo "🚀 Starting frontend on http://localhost:3000"
	cd apps/frontend && npm run dev

# Build for production
build:
	@echo "Building API..."
	cd apps/api && go build -o ../../bin/api .
	@echo "Building frontend..."
	cd apps/frontend && npm run build
	@echo "✅ Build complete! Binaries in ./bin/"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -rf apps/api/api
	rm -rf apps/frontend/.next
	rm -rf apps/frontend/out
	@echo "✅ Clean complete!"

# Stop all processes (for Unix-like systems)
stop:
	@echo "Stopping processes..."
	-pkill -f "go run.*apps/api"
	-pkill -f "next dev"
	@echo "✅ All processes stopped!"
