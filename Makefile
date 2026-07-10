DB_URL=mysql://taskuser:taskpass@tcp(127.0.0.1:3306)/taskservice

.PHONY: run up down migrate-up migrate-down test test-integration cover

run:
	go run ./cmd/api

up:
	docker compose up -d

down:
	docker compose down

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

test:
	go test ./... -count=1

test-integration:
	go test ./... -count=1 -tags=integration

cover:
	go test ./internal/... -count=1 -tags=integration -covermode=atomic -coverprofile=cover.out
	go tool cover -func=cover.out | tail -1
	go tool cover -html=cover.out -o cover.html
