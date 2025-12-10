.PHONY: all build build-server build-client run-server run-client test clean install-deps download-xterm

# Build configuration
BINARY_DIR=bin
SERVER_BINARY=$(BINARY_DIR)/server
CLIENT_BINARY=$(BINARY_DIR)/client

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get

all: clean install-deps download-xterm build test

# Install Go dependencies
install-deps:
	@echo "Installing Go dependencies..."
	$(GOGET) -v ./...
	@echo "Dependencies installed successfully!"

# Download xterm.js library
download-xterm:
	@echo "Downloading xterm.js library..."
	@mkdir -p web/static/lib
	@curl -L https://cdn.jsdelivr.net/npm/xterm@5.3.0/css/xterm.css -o web/static/lib/xterm.css 2>/dev/null || echo "Downloaded xterm.css"
	@curl -L https://cdn.jsdelivr.net/npm/xterm@5.3.0/lib/xterm.js -o web/static/lib/xterm.js 2>/dev/null || echo "Downloaded xterm.js"
	@curl -L https://cdn.jsdelivr.net/npm/@xterm/addon-fit@0.10.0/lib/addon-fit.js -o web/static/lib/xterm-addon-fit.js 2>/dev/null || echo "Downloaded xterm-addon-fit.js"
	@curl -L https://cdn.jsdelivr.net/npm/@xterm/addon-web-links@0.11.0/lib/addon-web-links.js -o web/static/lib/xterm-addon-web-links.js 2>/dev/null || echo "Downloaded xterm-addon-web-links.js"
	@echo "xterm.js library downloaded successfully!"

# Build both server and client
build: build-server build-client

# Build server
build-server:
	@echo "Building server..."
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(SERVER_BINARY) -v ./cmd/server
	@echo "Server built successfully: $(SERVER_BINARY)"

# Build client
build-client:
	@echo "Building client..."
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(CLIENT_BINARY) -v ./cmd/client
	@echo "Client built successfully: $(CLIENT_BINARY)"

# Run server
run-server: build-server
	@echo "Starting server..."
	./$(SERVER_BINARY)

# Run client
run-client: build-client
	@echo "Starting client..."
	./$(CLIENT_BINARY)

# Run server with custom parameters
run-server-custom: build-server
	./$(SERVER_BINARY) -host 0.0.0.0 -port 8443 -token my-secret-token

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html
	@echo "Clean complete!"

# Install client as systemd service (Linux only)
install-client-service:
	@echo "Installing client as systemd service..."
	sudo cp scripts/systemd/terminal-client.service /etc/systemd/system/
	sudo systemctl daemon-reload
	sudo systemctl enable terminal-client.service
	@echo "Client service installed. Start with: sudo systemctl start terminal-client"

# Build for multiple platforms
build-all:
	@echo "Building for multiple platforms..."
	@mkdir -p $(BINARY_DIR)
	# Linux amd64
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_DIR)/server-linux-amd64 ./cmd/server
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_DIR)/client-linux-amd64 ./cmd/client
	# Linux arm64
	GOOS=linux GOARCH=arm64 $(GOBUILD) -o $(BINARY_DIR)/server-linux-arm64 ./cmd/server
	GOOS=linux GOARCH=arm64 $(GOBUILD) -o $(BINARY_DIR)/client-linux-arm64 ./cmd/client
	# macOS amd64
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_DIR)/server-darwin-amd64 ./cmd/server
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_DIR)/client-darwin-amd64 ./cmd/client
	# macOS arm64
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BINARY_DIR)/server-darwin-arm64 ./cmd/server
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BINARY_DIR)/client-darwin-arm64 ./cmd/client
	@echo "Cross-platform builds complete!"

# Development mode - run server with auto-reload
dev-server:
	@which air > /dev/null || (echo "Installing air..." && go install github.com/cosmtrek/air@latest)
	air -c .air.toml

# Format code
fmt:
	@echo "Formatting code..."
	$(GOCMD) fmt ./...
	@echo "Code formatted!"

# Lint code
lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not found. Install from https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run ./...
	@echo "Linting complete!"

# Show help
help:
	@echo "Available targets:"
	@echo "  all                  - Clean, install deps, download xterm, build and test"
	@echo "  install-deps         - Install Go dependencies"
	@echo "  download-xterm       - Download xterm.js library files"
	@echo "  build                - Build both server and client"
	@echo "  build-server         - Build server only"
	@echo "  build-client         - Build client only"
	@echo "  build-all            - Build for multiple platforms"
	@echo "  run-server           - Build and run server"
	@echo "  run-client           - Build and run client"
	@echo "  test                 - Run tests"
	@echo "  test-coverage        - Run tests with coverage"
	@echo "  clean                - Clean build artifacts"
	@echo "  fmt                  - Format code"
	@echo "  lint                 - Run linter"
	@echo "  help                 - Show this help message"

