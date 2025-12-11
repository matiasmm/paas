# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=main
BINARY_UNIX=$(BINARY_NAME)_unix

# Build the project
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./...

# Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

# Run the application
run:
	$(GOCMD) run main.go

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out

# Download dependencies
deps:
	$(GOMOD) download

# Tidy dependencies
tidy:
	$(GOMOD) tidy

# Update dependencies
update:
	$(GOGET) -u ./...
	$(GOMOD) tidy

# Generate swagger docs
swagger:
	$(GOCMD) run github.com/swaggo/swag/cmd/swag@latest init

# Build for Linux
build-linux:
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_UNIX) -v ./...

# Hot reload with air (install: go install github.com/cosmtrek/air@latest)
dev:
	air

# Install air for hot reload
install-air:
	$(GOCMD) install github.com/cosmtrek/air@latest

# Docker build
docker-build:
	docker build -t api .

# Docker run
docker-run:
	docker run -p 9001:9001 api

# Format code
fmt:
	$(GOCMD) fmt ./...

# Vet code
vet:
	$(GOCMD) vet ./...

# Lint (requires golangci-lint: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
lint:
	golangci-lint run

# Install linter
install-linter:
	$(GOCMD) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Check if database exists
check-db:
	@if [ -f "./auth.db" ]; then echo "Database exists"; else echo "Database not found"; fi

# Reset database (removes existing db)
reset-db:
	rm -f ./auth.db
	@echo "Database reset. Run 'make run' to recreate."

# Full development setup
setup: deps install-air install-linter
	@echo "Development setup complete!"

# Quick checks before commit
pre-commit: fmt vet test
	@echo "Pre-commit checks passed!"

# Show help
help:
	@echo "Available commands:"
	@echo "  build         - Build the binary"
	@echo "  clean         - Clean build files"
	@echo "  run           - Run the application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  deps          - Download dependencies"
	@echo "  tidy          - Tidy dependencies"
	@echo "  update        - Update dependencies"
	@echo "  swagger       - Generate swagger docs"
	@echo "  dev           - Run with hot reload (requires air)"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  fmt           - Format code"
	@echo "  vet           - Vet code"
	@echo "  lint          - Lint code"
	@echo "  setup         - Full development setup"
	@echo "  pre-commit    - Run pre-commit checks"
	@echo "  reset-db      - Reset database"
	@echo "  help          - Show this help"

.PHONY: build clean run test test-coverage deps tidy update swagger build-linux dev install-air docker-build docker-run fmt vet lint install-linter check-db reset-db setup pre-commit help