# bellanala-asistente

[English](README.md) | **Español**

Asistente de compras con IA para Bellanala, una tienda pequeña: responde precios, explica cómo comprar y prepara pedidos para WhatsApp. Go, arquitectura hexagonal, Claude, MCP, RAG, guardrails, Docker y Kubernetes. En desarrollo.

## Estado

Primera versión del asistente:

- Chat web que responde precios, explica cómo comprar y prepara el pedido para WhatsApp.
- Servidor MCP con herramientas de solo lectura sobre el catálogo.
- Búsqueda de productos parecidos con embeddings (opcional, con LM Studio).
- Caché de respuestas con Redis.
- Evaluaciones del top 5 y de las respuestas: `go run ./cmd/evaluar`.
- RAG opcional (`RAG=si`): recupera productos en Qdrant antes de llamar al modelo.
- Router con dos rutas: catálogo y pedidos.
- Guardrail de entrada: límite de tamaño, patrones de prompt injection y ocultado de datos personales.
- Guardrail de salida: si la respuesta trae correos, teléfonos o enlaces que no son de la tienda, no se muestra.
- Claude o un modelo local (LM Studio), elegido en `.env`.

Todavía no: Kubernetes. Ver la [arquitectura](docs/arquitectura.md).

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

## Levantar el asistente

Con el catálogo ya cargado, pon `ANTHROPIC_API_KEY` en `.env` (nunca lo subas) y ejecuta:

```powershell
make app
```

Abre http://localhost:8080. Usa `make logs` para ver errores, `make test` para los tests de Go (usan un modelo falso, no gastan tokens) y `make down` para apagar.

## Usar un modelo local (sin costo)

1. En LM Studio, carga un modelo que soporte herramientas y enciende el servidor (pestaña Developer, puerto 1234).
2. Abre http://localhost:1234/v1/models y copia el `id` del modelo.
3. En `.env` pon `LLM_PROVEEDOR=local` y `LLM_MODEL_LOCAL=<id>`.
4. Ejecuta `make app`.

## Métricas

```powershell
docker compose --env-file .env -f deploy/compose/compose.yaml up -d --build app prometheus grafana
```

- Grafana: http://localhost:3000 (usuario `admin`, contraseña `GRAFANA_PASSWORD`), panel "Asistente Bellanala".
- Prometheus: http://localhost:9090, con la alerta `DemasiadosBloqueos` en la pestaña Alerts.

No se guarda el texto de los mensajes.

## Bibliografía

- Uber Engineering, [Hidden in the Weights: Backdoors Against Tool-Using LLM Agents](https://www.uber.com/us/en/blog/hidden-llm-backdoors/) (2026): origen del guardrail de salida.
