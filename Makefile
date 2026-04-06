.PHONY: run dev build seed migrate swag tidy

BINARY=./tmp/main
MAIN=cmd/api/main.go

## Install all tools
setup:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/air-verse/air@latest
	go mod tidy

## Generate swagger docs
swag:
	swag init -g $(MAIN) --output docs

## Build binary
build: swag
	go build -o $(BINARY) $(MAIN)

## Run server once (no live reload)
run:
	go run $(MAIN)

## Run with live reload (auto swag + rebuild on every change)
dev:
	air

## Run DB migrations
migrate:
	psql "$$DATABASE_URL" -f migrations/001_init.sql

## Seed admin user, tenant, and roles
seed:
	go run cmd/seed/main.go

## Tidy dependencies
tidy:
	go mod tidy