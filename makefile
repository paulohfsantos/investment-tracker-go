.PHONY: help dev build test lint migrate-up migrate-down docker-up docker-down

help: ## Mostra este help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

dev: ## Roda com hot reload
	air --build.cmd "go build -o tmp/main cmd/api/main.go" \
	    --build.bin "tmp/main" \
	    --build.exclude_dir "tmp,vendor,bin"

build: ## Build da aplicação
	go build -o bin/api cmd/api/main.go

test: ## Roda testes
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint: ## Roda linter
	golangci-lint run

migrate-up: ## Aplica migrations
	goose -dir migrations postgres "user=postgres password=postgres dbname=investment_tracker sslmode=disable" up

migrate-down: ## Reverte última migration
	goose -dir migrations postgres "user=postgres password=postgres dbname=investment_tracker sslmode=disable" down

docker-up: ## Sobe containers (postgres + redis)
	docker-compose up -d

docker-down: ## Para containers
	docker-compose down

clean: ## Limpa builds
	rm -rf bin/ tmp/ coverage.out coverage.html