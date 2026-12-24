# bellanala-asistente

[English](README.md) | **Español**

Asistente de compras con IA para Bellanala, una tienda pequeña: responde precios, explica cómo comprar y prepara pedidos para WhatsApp. Go, arquitectura hexagonal, Claude, MCP, RAG, guardrails, Docker y Kubernetes. En desarrollo.

## Estado

Hoy funciona la carga del catálogo (Markdown) a PostgreSQL con pandas y Liquibase. El asistente todavía está por construir.

## Cargar el catálogo (PowerShell)

Requisitos: Docker Desktop, Python 3 y make. El catálogo está en `data/catalogo`.

El motivo de este paso está en el [diario de desarrollo](docs/diario.md).

```powershell
Copy-Item .env.example .env
py -m venv .venv
.\.venv\Scripts\python -m pip install -r requirements.txt
make db-up
make migrate
.\.venv\Scripts\jupyter lab notebooks/01_catalogo_etl.ipynb
```

Después elige **Run → Run All Cells** en Jupyter.
