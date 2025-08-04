# Makefile for MCP Go Gemini Server

.PHONY: build run clean test install deps

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=mcp-go-gemini
BINARY_UNIX=$(BINARY_NAME)_unix

# Build the binary
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./

# Install dependencies
deps:
	$(GOMOD) tidy
	$(GOMOD) download

# Run the application
run: build
	./$(BINARY_NAME)

# Test the application
test:
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

# Cross compilation for Linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_UNIX) -v

# Install the binary to GOPATH/bin
install:
	$(GOCMD) install

# Check for common Go issues
lint:
	golangci-lint run

# Format the code
fmt:
	$(GOCMD) fmt ./...

# Check for security vulnerabilities
security:
	gosec ./...

# Generate code coverage
coverage:
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out

# Help
help:
	@echo "Available targets:"
	@echo "  build       - Build the binary"
	@echo "  run         - Build and run the application"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean build artifacts"
	@echo "  deps        - Install dependencies"
	@echo "  build-linux - Cross compile for Linux"
	@echo "  install     - Install to GOPATH/bin"
	@echo "  lint        - Run linter"
	@echo "  fmt         - Format code"
	@echo "  security    - Check for security issues"
	@echo "  coverage    - Generate test coverage report"
	@echo "  help        - Show this help message"
