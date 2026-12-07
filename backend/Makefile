.PHONY: dev migrate migrate-status migrate-down

# Run the server with the variables from .env exported.
dev:
	set -a; . ./.env; exec go run .

# Apply all pending migrations.
migrate:
	set -a; . ./.env; goose -dir database/migrations postgres "$$DATABASE_URL" up

# Show which migrations have run.
migrate-status:
	set -a; . ./.env; goose -dir database/migrations postgres "$$DATABASE_URL" status

# Roll back the most recent migration.
migrate-down:
	set -a; . ./.env; goose -dir database/migrations postgres "$$DATABASE_URL" down
