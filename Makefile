# Logicle dev tasks. Requires GNU make (Windows: `scoop install make` or `choco install make`).

DATABASE_URL      ?= postgres://logicle:logicle@localhost:5433/logicle?sslmode=disable
TEST_DATABASE_URL ?= postgres://logicle:logicle@localhost:5433/logicle_test?sslmode=disable
export DATABASE_URL

.PHONY: dev db down migrate seed validate test test-db build

dev: ## Postgres + API in Docker (API auto-migrates). Then run `make seed` once.
	docker compose up --build

db: ## Postgres only, in the background (for running the API with `go run`)
	docker compose up -d db

down:
	docker compose down

migrate: ## Apply migrations to DATABASE_URL
	go run ./cmd/logicle migrate

seed: ## Validate content + config and upsert into DATABASE_URL (idempotent)
	go run ./cmd/logicle seed

validate: ## Validate content + config without a database
	go run ./cmd/logicle validate

test: ## Unit tests (DB integration tests skip unless TEST_DATABASE_URL is set)
	go test ./...

test-db: export TEST_DATABASE_URL := $(TEST_DATABASE_URL)
test-db: ## All tests, including integration tests against the logicle_test database
	go test -count=1 -p 1 ./...  # -p 1: packages share the test DB

build:
	go build -o bin/logicle ./cmd/logicle
