.PHONY: help env deps db wait test test-integration test-unit test-all clean dev dev-down

help: ## show available commands
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

dev: ## start dev environment
	docker-compose up --build

dev-down: ## stop dev environment
	docker-compose down

env: ## create .env from example
	cp -n .env.example .env || echo ".env already exists"

deps: ## install dependencies
	go mod tidy

test: ## run all tests
	go test ./...

test-integration: ## run integration tests
	go test ./tests/integration/... -count=1

test-unit: ## run unit tests
	go test ./tests/auth/... ./tests/middleware/...

test-all: ## run all test suites
	go test ./... -count=1

clean: ## stop test environment
	go clean -testcache