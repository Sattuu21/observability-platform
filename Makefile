.PHONY: build run test clean help

# Build variables
BINARY_NAME=observability-server
BUILD_DIR=bin
CMD_DIR=cmd/server

# Default target
all: build

## build: Build the server binary
build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "✅ Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

## run: Build and run the server
run: build
	@echo "🚀 Starting server..."
	@./$(BUILD_DIR)/$(BINARY_NAME)

## dev: Run in development mode with auto-reload (requires entr)
dev:
	@echo "🔄 Running in development mode..."
	@find . -name "*.go" | entr -r make run

## test: Run all tests
test:
	@echo "🧪 Running tests..."
	@go test -v ./...

## test-cover: Run tests with coverage
test-cover:
	@echo "📊 Running tests with coverage..."
	@go test -cover ./...
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"

## bench: Run benchmarks
bench:
	@echo "⚡ Running benchmarks..."
	@go test -bench=. -benchmem ./...

## lint: Run linter
lint:
	@echo "🔍 Running linter..."
	@golangci-lint run ./...

## fmt: Format code
fmt:
	@echo "✨ Formatting code..."
	@go fmt ./...

## tidy: Tidy Go modules
tidy:
	@echo "🧹 Tidying modules..."
	@go mod tidy

## clean: Clean build artifacts
clean:
	@echo "🗑️  Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -rf data/
	@rm -f coverage.out coverage.html
	@echo "✅ Clean complete"

## example-client: Build and run the example client
example-client:
	@echo "🔨 Building example client..."
	@go build -o $(BUILD_DIR)/client examples/client.go
	@echo "🚀 Running example client..."
	@./$(BUILD_DIR)/client

## docker-build: Build Docker image
docker-build:
	@echo "🐳 Building Docker image..."
	@docker build -t observability-platform:latest .

## docker-run: Run Docker container
docker-run:
	@echo "🐳 Running Docker container..."
	@docker run -p 8080:8080 observability-platform:latest

## help: Show this help message
help:
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*##"; printf "\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  %-20s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""
