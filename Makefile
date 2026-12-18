.PHONY: up down run build test migrate-up migrate-down

up:
	docker compose up -d

down:
	docker compose down

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -v ./...

migrate-up:
	migrate -path migrations -database "postgres://airbnb:airbnb@localhost:5432/airbnb?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://airbnb:airbnb@localhost:5432/airbnb?sslmode=disable" down 1
