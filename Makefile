# CORS Test Application Makefile

# Binary name
BINARY_NAME=cors-test

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt

# Build targets
.PHONY: all build clean test coverage deps help install build-linux build-windows build-darwin

# Default target
all: deps fmt vet test build

# Build the binary for current platform
build:
	$(GOBUILD) -o $(BINARY_NAME) -v .

# Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-*

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Run go vet
vet:
	$(GOCMD) vet ./...

# Format code
fmt:
	$(GOFMT) ./...

# Tidy and verify dependencies
deps:
	$(GOMOD) tidy
	$(GOMOD) verify

# Install dependencies
install-deps:
	$(GOGET) -u ./...

# Cross-platform builds
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_NAME)-linux-amd64 .
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_NAME)-linux-arm64 .

build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_NAME)-windows-amd64.exe .
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_NAME)-windows-arm64.exe .

build-darwin:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_NAME)-darwin-amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GOBUILD) -ldflags="-s -w" -o $(BINARY_NAME)-darwin-arm64 .

# Build for all platforms
build-all: build-linux build-windows build-darwin

# Install the binary to GOPATH/bin
install: build
	$(GOCMD) install .

# Development workflow
dev: fmt vet test build

# Quick test run
quick-test:
	./$(BINARY_NAME) -url https://httpbin.org/get

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build binary for current platform"
	@echo "  build-all    - Build binaries for all platforms"
	@echo "  build-linux  - Build Linux binaries (amd64, arm64)"
	@echo "  build-windows- Build Windows binaries (amd64, arm64)"
	@echo "  build-darwin - Build macOS binaries (amd64, arm64)"
	@echo "  test         - Run tests"
	@echo "  coverage     - Run tests with coverage report"
	@echo "  vet          - Run go vet"
	@echo "  fmt          - Format code"
	@echo "  deps         - Tidy and verify dependencies"
	@echo "  clean        - Clean build files"
	@echo "  install      - Install binary to GOPATH/bin"
	@echo "  dev          - Run full development workflow (fmt, vet, test, build)"
	@echo "  quick-test   - Quick test with httpbin.org"
	@echo "  help         - Show this help message"