ifneq ($(wildcard .env),)
include .env
export
else
$(warning WARNING: .env file not found! Using .env.example)
include .env.example
export
endif

help:
	@echo Available commands:
	@echo   make compose-up       Build and start application stack
	@echo   make compose-down     Stop application stack
	@echo   make compose-logs     Follow container logs
	@echo   make compose-ps       Show container status
	@echo   make compose-up-deps  Start PostgreSQL and RabbitMQ
	@echo   make migrate-create   Create migration file
	@echo   make migrate-status   Show migration status
	@echo   make migrate-up       Apply pending migrations
	@echo   make migrate-down     Roll back latest migration
	@echo   make openapi          Generate OpenAPI documentation
	@echo   make deps             Tidy and verify dependencies
	@echo   make format           Format Go source files
	@echo   make build            Build application
	@echo   make run              Run application locally
.PHONY: help

compose-up:
	docker compose up --build -d --wait app
.PHONY: compose-up

compose-up-deps:
	docker compose up -d --wait db rabbitmq
.PHONY: compose-up-deps

compose-down:
	docker compose down --remove-orphans
.PHONY: compose-down

compose-logs:
	docker compose logs -f db rabbitmq migrate app
.PHONY: compose-logs

compose-ps:
	docker compose ps -a
.PHONY: compose-ps

migrate-create:
	go tool goose create $(name) sql
.PHONY: migrate-create

migrate-status:
	go tool goose status
.PHONY: migrate-status

migrate-up:
	go tool goose up
.PHONY: migrate-up

migrate-down:
	go tool goose down
.PHONY: migrate-down

openapi:
	go tool swag init -g router.go -d internal/controller/restapi,internal/entity --parseInternal --v3.1 --outputTypes json,yaml
.PHONY: openapi

deps:
	go mod tidy
	go mod verify
.PHONY: deps

format:
	go fmt ./...
.PHONY: format

build:
	go build -o concertic-order-service.exe ./cmd/app
.PHONY: build

run: deps openapi
	go run ./cmd/app
.PHONY: run