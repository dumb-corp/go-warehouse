.PHONY: run up down test build

run:
	@set -a; . ./.env; set +a; go run ./warehouse/server

up:
	docker compose up -d

down:
	docker compose down -v

test:
	go test ./...

build:
	go build -o bin/server ./warehouse/server

run-build:
	@set -a; . ./dev.env; set +a; ./bin/server
