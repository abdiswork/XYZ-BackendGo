.PHONY: tidy run build test cover docker-up docker-down

tidy:
	go mod tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -count=1

cover:
	go test ./... -count=1 -cover

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v
