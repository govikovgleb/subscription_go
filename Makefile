.PHONY: up down seed test build fmt vet swagger

up:
	docker compose up --build -d

down:
	docker compose down

seed:
	docker compose exec app go run ./cmd/seed

test:
	docker compose run --rm --no-deps app go test ./...

build:
	docker compose run --rm --no-deps app go build -o bin/api ./cmd/api

swagger:
	docker compose run --rm --no-deps app go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/api/main.go -o docs
