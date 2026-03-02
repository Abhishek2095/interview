.PHONY: build run migrate-up migrate-down migrate-status migrate-create tidy test lint lint-fix

BIN_DIR := ./bin

build:
	go build -o $(BIN_DIR)/api ./cmd/api
	go build -o $(BIN_DIR)/migration ./cmd/migration

run: build
	$(BIN_DIR)/api

migrate-up: build
	$(BIN_DIR)/migration up

migrate-down: build
	$(BIN_DIR)/migration down

migrate-status: build
	$(BIN_DIR)/migration status

migrate-create:
	@if [ -z "$(NAME)" ]; then echo "usage: make migrate-create NAME=create_users"; exit 1; fi
	goose -dir ./migrations create $(NAME) sql

tidy:
	go mod tidy

test:
	go test ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "Installing golangci-lint via brew..."; brew install golangci-lint; }
	golangci-lint run ./...

lint-fix:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "Installing golangci-lint via brew..."; brew install golangci-lint; }
	golangci-lint run --fix ./...
