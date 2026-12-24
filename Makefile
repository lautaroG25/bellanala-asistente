COMPOSE = docker compose --env-file .env -f deploy/compose/compose.yaml

.PHONY: db-up migrate app logs test down

db-up:
	$(COMPOSE) up -d --wait postgres

migrate:
	$(COMPOSE) run --rm liquibase

down:
	$(COMPOSE) --profile tools down

app:
	$(COMPOSE) up -d --build app

logs:
	$(COMPOSE) logs -f app

test:
	go vet ./...
	go test ./...
