# bellanala-asistente

**English** | [Español](README.es.md)

AI shopping assistant for Bellanala, a small store: answers prices, explains how to buy and prepares WhatsApp orders. Go, hexagonal architecture, Claude, MCP, RAG, guardrails, Docker and Kubernetes. Work in progress.

## Status

Working today: loading the product catalog (Markdown) into PostgreSQL with pandas and Liquibase. The assistant itself is still to be built.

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
