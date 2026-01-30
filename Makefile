.PHONY: help build run clean test docker-build docker-run docker-clean format lint

# Variables
APP_NAME := arbeitsagentur-parser
DOCKER_IMAGE := $(APP_NAME):latest
GO_FILES := $(shell find . -name '*.go' -not -path "./vendor/*")

# Default target
help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the Go application
	@echo "Building $(APP_NAME)..."
	go build -o $(APP_NAME) .
	@echo "✅ Build complete: $(APP_NAME)"

run: build ## Build and run the application
	@echo "Running $(APP_NAME)..."
	./$(APP_NAME)

clean: ## Remove build artifacts and output files
	@echo "Cleaning up..."
	rm -f $(APP_NAME)
	rm -f $(APP_NAME).exe
	rm -f page_source.html
	rm -f page_content.txt
	rm -f page_screenshot.png
	rm -f debug_screenshot.png
	rm -f jobs.html
	@echo "✅ Cleanup complete"

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

format: ## Format Go code
	@echo "Formatting code..."
	gofmt -s -w $(GO_FILES)
	@echo "✅ Code formatted"

lint: ## Run linter
	@echo "Running linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "⚠️  golangci-lint not installed. Install it from: https://golangci-lint.run/usage/install/"; \
	fi

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies updated"

docker-build: ## Build Docker image
	@echo "Building Docker image: $(DOCKER_IMAGE)..."
	docker build -t $(DOCKER_IMAGE) .
	@echo "✅ Docker image built: $(DOCKER_IMAGE)"

docker-run: ## Run application in Docker container
	@echo "Running $(APP_NAME) in Docker..."
	docker run --rm \
		-v $(PWD)/output:/app/output \
		--security-opt seccomp=unconfined \
		$(DOCKER_IMAGE)

docker-run-shell: ## Open shell in Docker container
	@echo "Opening shell in container..."
	docker run --rm -it \
		-v $(PWD)/output:/app/output \
		--security-opt seccomp=unconfined \
		--entrypoint /bin/sh \
		$(DOCKER_IMAGE)

docker-clean: ## Remove Docker image
	@echo "Removing Docker image: $(DOCKER_IMAGE)..."
	docker rmi $(DOCKER_IMAGE) 2>/dev/null || true
	@echo "✅ Docker image removed"

install: build ## Install the binary to GOPATH/bin
	@echo "Installing $(APP_NAME)..."
	go install
	@echo "✅ Installed to $(GOPATH)/bin/$(APP_NAME)"

all: clean deps build ## Clean, download dependencies, and build

# Windows-specific targets
build-windows: ## Build for Windows
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o $(APP_NAME).exe .
	@echo "✅ Windows build complete: $(APP_NAME).exe"

# Linux-specific targets
build-linux: ## Build for Linux
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o $(APP_NAME) .
	@echo "✅ Linux build complete: $(APP_NAME)"

# macOS-specific targets
build-mac: ## Build for macOS
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o $(APP_NAME) .
	@echo "✅ macOS build complete: $(APP_NAME)"

build-all: build-windows build-linux build-mac ## Build for all platforms
	@echo "✅ All platform builds complete"

