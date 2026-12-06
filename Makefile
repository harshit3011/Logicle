# Logicle dev tasks. Requires GNU make (Windows: `scoop install make` or `choco install make`).

# Local defaults; override on the command line or in the environment.
APP_ENV           ?= dev
DATABASE_URL      ?= postgres://logicle:logicle@localhost:5433/logicle?sslmode=disable
TEST_DATABASE_URL ?= postgres://logicle:logicle@localhost:5433/logicle_test?sslmode=disable
APP_URL           ?= http://localhost:5173
LAUNCH_DATE       ?= 2026-12-05
VERSION           ?= $(shell git rev-parse --short HEAD)
export APP_ENV DATABASE_URL APP_URL LAUNCH_DATE

.PHONY: dev db down serve migrate seed release runway validate test test-db test-web web web-build build image

dev: ## The production image (web app + API) on :8080 against local Postgres; migrates + seeds first
	docker compose up --build

db: ## Postgres only, in the background
	docker compose up -d db

down:
	docker compose down

serve: ## API on :8080 with `go run` (no embedded web app: use `make web` for the frontend)
	go run ./cmd/logicle serve

migrate: ## Apply migrations to DATABASE_URL
	go run ./cmd/logicle migrate

seed: ## Validate content + config from disk and upsert into DATABASE_URL (idempotent)
	go run ./cmd/logicle seed -config config -content content

release: ## migrate + seed, exactly what a deploy runs
	go run ./cmd/logicle release -config config -content content

runway: ## Upcoming dailies and days until the first repeat (read-only)
	go run ./cmd/logicle runway -warn-days 14

validate: ## Validate content + config without a database
	go run ./cmd/logicle validate -config config -content content

test: ## Unit tests (DB integration tests skip unless TEST_DATABASE_URL is set)
	go test ./...

test-db: export TEST_DATABASE_URL := $(TEST_DATABASE_URL)
test-db: ## All tests, including integration tests against the logicle_test database
	go test -count=1 -p 1 ./...  # -p 1: packages share the test DB

web: ## Frontend dev server on :5173 (proxies /api and /og to :8080)
	cd web && npm install && npm run dev

test-web: ## Frontend unit tests + type-check
	cd web && npm test && npm run typecheck

web-build: ## Build the frontend into internal/webui/dist
	cd web && npm ci && npm run build

build: web-build ## Single binary with the web app embedded: bin/logicle
	go build -tags embedweb -ldflags "-X main.version=$(VERSION)" -o bin/logicle ./cmd/logicle

image: ## Production Docker image
	docker build --build-arg VERSION=$(VERSION) -t logicle:local .
