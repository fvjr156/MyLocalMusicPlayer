.PHONY: build run clean deps test

# Build the application
build:
	go build -o build/media-service cmd/server/main.go

run: deps docker-up
	go run cmd/server/main.go

dev:
	go install github.com/cosmtrek/air@latest
	air

deps:
	go mod download
	go mod tidy

clean:
	rm -rf build/
	go clean

test:
	go test -v ./...

docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

help:
	@echo "Available commands:"
	@echo "  make build       - Build the application"
	@echo "  make run         - Run the application"
	@echo "  make dev         - Run with hot reload"
	@echo "  make deps        - Install dependencies"
	@echo "  make clean       - Clean build artifacts"
	@echo "  make test        - Run tests"
	@echo "  make docker-build- Build Docker image"
	@echo "  make docker-up   - Start Docker container"
	@echo "  make docker-down - Stop Docker container"