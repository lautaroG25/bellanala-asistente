# bellanala-asistente

**English** | [Español](README.es.md)

AI shopping assistant for Bellanala, a small store: answers prices, explains how to buy and prepares WhatsApp orders. Go, hexagonal architecture, Claude, MCP, RAG, guardrails, Docker and Kubernetes. Work in progress.

## Status

First version of the assistant:

- Web chat that answers prices, explains how to buy and prepares a WhatsApp order.
- MCP server with read-only tools over the catalog.
- Similar product search with embeddings (optional, through LM Studio).
- Response cache with Redis.
- Evaluations for the top 5 and the replies: `go run ./cmd/evaluar`.
- Optional RAG (`RAG=si`): retrieves products from Qdrant before calling the model.
- Router with two routes: catalog and orders.
- Input guardrail: size limit, prompt injection patterns and personal data masking.
- Output guardrail: a reply with emails, phone numbers or links outside the store is not shown.
- Claude or a local model (LM Studio), chosen in `.env`.

Not yet: Kubernetes. See the [architecture](docs/architecture.md).

## Load the catalog (PowerShell)

Requirements: Docker Desktop, Python 3 and make. The catalog is in `data/catalogo`, in Spanish.

Why this step exists is explained in the [development diary](docs/diary.md).

```powershell
Copy-Item .env.example .env
py -m venv .venv
.\.venv\Scripts\python -m pip install -r requirements.txt
make db-up
make migrate
.\.venv\Scripts\jupyter lab notebooks/01_catalogo_etl.ipynb
```

Then choose **Run → Run All Cells** in Jupyter.

## Run the assistant

After loading the catalog, set `ANTHROPIC_API_KEY` in `.env` (never commit it) and run:

```powershell
make app
```

Open http://localhost:8080. Use `make logs` to see errors, `make test` to run the Go tests (they use a fake model and spend no tokens) and `make down` to stop.

## Use a local model (no cost)

1. In LM Studio, load a model with tool support and start the server (Developer tab, port 1234).
2. Open http://localhost:1234/v1/models and copy the model `id`.
3. In `.env` set `LLM_PROVEEDOR=local` and `LLM_MODEL_LOCAL=<id>`.
4. Run `make app`.

## Metrics

```powershell
docker compose --env-file .env -f deploy/compose/compose.yaml up -d --build app prometheus grafana
```

- Grafana: http://localhost:3000 (user `admin`, password `GRAFANA_PASSWORD`), dashboard "Asistente Bellanala".
- Prometheus: http://localhost:9090, with the `DemasiadosBloqueos` alert in the Alerts tab.

Message text is never stored.

## References

- Uber Engineering, [Hidden in the Weights: Backdoors Against Tool-Using LLM Agents](https://www.uber.com/us/en/blog/hidden-llm-backdoors/) (2026): the idea behind the output guardrail.
