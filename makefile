.PHONY: help dev build test lint migrate-up migrate-down docker-up docker-down

# Variáveis
BINARY_NAME=api
MAIN_PATH=./cmd/api/main.go
BIN_DIR=./bin

# Database connection string (sem aspas aqui, vamos adicionar nos comandos)
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=investment_tracker
DB_SSLMODE=disable

help: ## Shows this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

dev: ## Runs with hot reload
	air --build.cmd "go build -o tmp/main cmd/api/main.go" \
	    --build.bin "tmp/main" \
	    --build.exclude_dir "tmp,vendor,bin"

run: build ## ▶️  Compiles and runs
	@echo "▶️  Running..."
	$(BIN_DIR)/$(BINARY_NAME)

fmt:
	@echo "🎨 Formatting code..."
	gofmt -s -w .
	goimports -w .
	@echo "✅ Code formatted"

build: ## Builds the application
	go build -o bin/api cmd/api/main.go

test: ## Runs tests
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint: ## Runs linter
	@echo "🔍 analyzing code..."
	golangci-lint run --timeout 5m
	@echo "✅ everything is Ok!"

migrate-create: ## 📝 Creates new migration (usage: make migrate-create NAME=create_users_table)
	@if [ -z "$(NAME)" ]; then \
		echo "❌ Error: specify NAME=migration_name"; \
		exit 1; \
	fi
	goose -dir migrations create $(NAME) sql
	@echo "✅ Migration created in migrations/"
migrate-up:
	@echo "🚀 Applying migrations..."
	goose -dir migrations postgres "host=$(DB_HOST) port=$(DB_PORT) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=$(DB_SSLMODE)" up
	@echo "✅ Migrations applied"

migrate-down:
	@echo "⬇️  Reverting migration..."
	goose -dir migrations postgres "host=$(DB_HOST) port=$(DB_PORT) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=$(DB_SSLMODE)" down
	@echo "✅ Migration reverted"

migrate-status:
	goose -dir migrations postgres "host=$(DB_HOST) port=$(DB_PORT) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=$(DB_SSLMODE)" status
migrate-reset:
	@echo "🔄 Resetting migrations..."
	goose -dir migrations postgres "host=$(DB_HOST) port=$(DB_PORT) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=$(DB_SSLMODE)" reset
	@echo "✅ Migrations reset completed"

docker-up:
	@echo "🐳 Starting containers..."
	docker-compose up -d
	@echo "⏳ Waiting for services to be ready..."
	sleep 10
	@echo "✅ Containers are up"
	@echo ""
	@echo "📍 PostgreSQL: localhost:5432"
	@echo "📍 pgAdmin: http://localhost:5050"
	@echo "   - Email: admin@investment-tracker.local"
	@echo "   - Password: admin"
	@echo "📍 Redis: localhost:6379"
	@echo ""
	@docker-compose ps

	@echo "🔑 getting docker postgres IP:"
	@docker inspect -f '{{range.NetworkSettings.Networks}}{{.IPAddress}}{{end}}' investment_tracker_db


docker-down:
	@echo "🐳 Stopping containers..."
	docker-compose down
	@echo "✅ Containers are down"

docker-clean:
	@echo "🧹 Cleaning containers and volumes..."
	docker-compose down -v
	@echo "✅ Cleaning completed"

docker-logs:
	docker-compose logs -f

docker-logs-db:
	docker-compose logs -f postgres

docker-logs-redis:
	docker-compose logs -f redis

docker-restart: docker-down docker-up

db-shell: ## 💻 Open PostgreSQL shell (psql)
	docker exec -it investment_tracker_db psql -U postgres -d investment_tracker

redis-cli: ## 💻 Open Redis CLI
	docker exec -it investment_tracker_redis redis-cli

clean: ## Cleans build artifacts
	@echo "🧹 Cleaning up..."
	rm -rf bin/ tmp/ coverage.out coverage.html
	@echo "✅ Cleaned up"