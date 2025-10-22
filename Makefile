.PHONY: help install test test-coverage lint docker-up docker-down run-user-service run-order-service run-gateway clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

install: ## Install dependencies
	go mod download
	go mod tidy

test: ## Run all tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linter
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

docker-up: ## Start all infrastructure services
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 10
	@echo "Infrastructure services started!"

docker-down: ## Stop all infrastructure services
	docker-compose down

docker-clean: ## Stop and remove all containers, volumes
	docker-compose down -v

run-user-service: ## Run user service
	cd services/user-service && go run main.go

run-order-service: ## Run order service
	cd services/order-service && go run main.go

run-gateway: ## Run API gateway
	cd services/api-gateway && go run main.go

run-all: ## Run all services (requires multiple terminals)
	@echo "Start each service in a separate terminal:"
	@echo "  Terminal 1: make run-user-service"
	@echo "  Terminal 2: make run-order-service"
	@echo "  Terminal 3: make run-gateway"

build-user-service: ## Build user service binary
	cd services/user-service && go build -o ../../bin/user-service main.go

build-order-service: ## Build order service binary
	cd services/order-service && go build -o ../../bin/order-service main.go

build-gateway: ## Build API gateway binary
	cd services/api-gateway && go build -o ../../bin/api-gateway main.go

build-all: build-user-service build-order-service build-gateway ## Build all services

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html

setup: docker-up install ## Setup project (install dependencies and start infrastructure)
	@echo "Project setup complete!"
	@echo "Run 'make run-all' to start all services"
