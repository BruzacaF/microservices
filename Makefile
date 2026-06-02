.PHONY: help build run test clean docker-build docker-up docker-down

help:
	@echo "gRPC Order Service - Available Commands"
	@echo "========================================"
	@echo "make build         - Build the Go application"
	@echo "make run           - Run the service locally"
	@echo "make test          - Run test commands"
	@echo "make clean         - Clean build artifacts"
	@echo "make docker-build  - Build Docker image"
	@echo "make docker-up     - Start services with docker-compose"
	@echo "make docker-down   - Stop docker-compose services"

install-deps:
	@echo "Installing Go dependencies..."
	go mod download
	go mod tidy

build: install-deps
	@echo "Building application..."
	go build -o order cmd/main.go
	@echo "Build complete: ./order"

run: install-deps
	@echo "Starting Order Service..."
	DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/order" \
	APPLICATION_PORT=3000 \
	ENV=development \
	go run cmd/main.go

clean:
	@echo "Cleaning build artifacts..."
	rm -f order
	go clean

docker-build:
	@echo "Building Docker image..."
	docker build -t order-service:latest .

docker-up:
	@echo "Starting Docker Compose services..."
	docker-compose up -d

docker-down:
	@echo "Stopping Docker Compose services..."
	docker-compose down

.DEFAULT_GOAL := help
