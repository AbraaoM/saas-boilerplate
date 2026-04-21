.PHONY: up down run migrate-up migrate-down seed sqlc tidy

## Start all services with Podman Compose
up:
	podman compose up --build

## Stop all services
down:
	podman compose down

## Run the application locally (requires DB already running)
run:
	go run ./cmd/server

## Apply all migrations in order
migrate-up:
	@for f in migrations/*.up.sql; do \
		echo "Applying $$f..."; \
		psql "$$DATABASE_URL" -f $$f; \
	done

## Roll back all migrations (reverse order)
migrate-down:
	@for f in $$(ls -r migrations/*.down.sql); do \
		echo "Rolling back $$f..."; \
		psql "$$DATABASE_URL" -f $$f; \
	done

## Create the initial admin user (admin@example.com / changeme123)
## Override with: SEED_EMAIL=x SEED_PASSWORD=y make seed
seed:
	go run ./cmd/seed

## Download Go module dependencies
tidy:
	go mod tidy

## Generate Go code from SQL queries using sqlc
sqlc:
	sqlc generate
