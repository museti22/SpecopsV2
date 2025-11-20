.PHONY: build install test clean run help

# Variables
BINARY_NAME=specops
BUILD_DIR=bin
GO_FILES=$(shell find . -name '*.go' -type f)

# Default target
all: build

## build: Build the CLI binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/specops
	@echo "✅ Built: $(BUILD_DIR)/$(BINARY_NAME)"

## install: Install the CLI globally
install:
	@echo "Installing $(BINARY_NAME)..."
	@go install ./cmd/specops
	@echo "✅ Installed: $(BINARY_NAME) is now available globally"

## test: Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean
	@echo "✅ Cleaned"

## run: Run the CLI (for development)
run: build
	@$(BUILD_DIR)/$(BINARY_NAME)

## tidy: Tidy and download dependencies
tidy:
	@echo "Tidying dependencies..."
	@go mod tidy
	@go mod download
	@echo "✅ Dependencies updated"

## fmt: Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "✅ Code formatted"

## lint: Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	@golangci-lint run || echo "⚠️ golangci-lint not installed"

## help: Display this help message
help:
	@echo "SpecOps v2 CLI - Makefile Commands"
	@echo ""
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'
