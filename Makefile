COMPOSE = docker compose --env-file .env -f deploy/compose/compose.yaml

.PHONY: db-up migrate down

db-up:
	$(COMPOSE) up -d --wait postgres

migrate:
	$(COMPOSE) run --rm liquibase

down:
	$(COMPOSE) --profile tools down
