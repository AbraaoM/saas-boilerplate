.PHONY: up down run migrate-up migrate-up sqlc

## Start all services with Podman Compose
up:
	podman compose up --build

## Stop all services
down:
	podman compose down

## Run the application locally (without container)
run:
	go run ./cmd/server

## Apply all pending migrations
migrate-up:
	@for f in migrations/*.up.sql; do \
		echo "Applying $$f..."; \
		psql "$$DATABASE_URL" -f $$f; \
	done

## Roll back all migrations
migrate-down:
	@for f in $$(ls -r migrations/*.down.sql); do \
		echo "Rolling back $$f..."; \
		psql "$$DATABASE_URL" -f $$f; \
	done

## Generate Go code from SQL queries using sqlc
sqlc:
	sqlc generate
