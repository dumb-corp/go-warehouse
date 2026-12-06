.PHONY: run up down test build run-build smoke

run:
	@set -a; . ./.env; set +a; go run ./cmd/server

up:
	docker compose up -d

down:
	docker compose down -v

test:
	go test ./...

build:
	go build -o bin/server ./cmd/server

run-build:
	@set -a; . ./dev.env; set +a; ./bin/server

smoke:
	bash ./smoke.sh
