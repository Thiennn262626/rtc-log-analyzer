.PHONY: test build run-api run-runner infra-up infra-down docker-up docker-down

test:
	go test -race -v ./...

build:
	go build -o bin/api ./cmd/api
	go build -o bin/runner ./cmd/runner

run-api:
	go run ./cmd/api

run-runner:
	go run ./cmd/runner

infra-up:
	docker compose up -d --wait minio mongodb clickhouse

infra-down:
	docker compose down

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down
