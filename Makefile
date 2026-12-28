COMPOSE := docker compose -f deploy/docker-compose.yml

# Local development default; override by exporting DATABASE_URL.
export DATABASE_URL ?= postgres://workflow:workflow@localhost:5432/workflow?sslmode=disable

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: db-up db-down run test

db-up:
	$(COMPOSE) up -d --wait

db-down:
	$(COMPOSE) down

run:
	go run -ldflags "-X main.version=$(VERSION)" ./cmd/server

test:
	go test ./...
