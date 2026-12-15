# gamekey-market — common commands.
# Run `make help` to see the list of targets.

-include .env
export

DATABASE_URL ?= postgres://gamekey:gamekey@localhost:5433/gamekey?sslmode=disable
PORT ?= 8080

.PHONY: help dev db-up db-down api web install migrate seed test lint

help:
	@echo dev       - start Postgres, API and frontend (separate windows)
	@echo db-up     - start local Postgres in Docker
	@echo db-down   - stop local Postgres
	@echo api       - run the Go API
	@echo web       - run the Vite dev server
	@echo install   - install frontend dependencies
	@echo migrate   - apply database migrations
	@echo seed      - load seed data
	@echo test      - run backend tests
	@echo lint      - run go vet/gofmt, eslint and tsc

dev:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev.ps1

db-up:
	docker compose up -d db

db-down:
	docker compose down

api:
	cd backend && go run ./cmd/api

web:
	cd frontend && npm run dev

install:
	cd frontend && npm install

migrate:
	cd backend && go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 -dir migrations postgres "$(DATABASE_URL)" up

seed:
	cd backend && go run ./cmd/seed

test:
	cd backend && go test ./...

lint:
	cd backend && go vet ./...
	cd backend && gofmt -l .
	cd frontend && npm run lint
	cd frontend && npm run typecheck
