.PHONY: run build test clean dev

# Development
dev:
	go run cmd/server/main.go

# Build
build:
	go build -o bin/server cmd/server/main.go

# Run
run: build
	./bin/server

# Test
test:
	go test -v ./...

# Test with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Clean
clean:
	rm -rf bin/
	rm -f coverage.out

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint
lint:
	golangci-lint run

# Database migrations (placeholder)
migrate-up:
	@echo "Database migrations not yet implemented"

migrate-down:
	@echo "Database migrations not yet implemented"

# Made with Bob
