# Architecture

**English** | [Español](arquitectura.md)

This document describes what already exists and is updated at every stage. Code names are in Spanish.

It is a modular monolith with a hexagonal architecture: the core defines interfaces (ports) and everything external implements them (adapters). It is wired in one place, `cmd/asistente/main.go`.

```mermaid
flowchart TB
    nav["Web chat (browser)"] -->|"POST /api/chat"| http[adaptadores/web]
    http --> srv["asistente: service"]
    srv --> g[guardrails]
    srv --> r[router]
    srv -->|LLM port| claude[adaptadores/claude] --> api[Claude API]
    srv -->|LLM port| loc[adaptadores/local] --> lms[LM Studio]
    srv -->|Tools port| cli["adaptadores/mcp: client"]
    cli -->|in-memory MCP| mcp["adaptadores/mcp: server"]
    mcp --> cat[catalogo]
    mcp --> ped[pedidos]
    ped --> cat
    srv -->|Cache port| rds[(Redis)]
    mcp --> sim[similares]
    srv -->|optional RAG| sim
    sim -->|Embedder port| lms
    sim -->|Store port| qd[(Qdrant)]
    cat -->|Repository port| pg[adaptadores/postgres] --> db[(PostgreSQL)]
    md[Markdown] --> nb[Notebook pandas] --> db
    lb[Liquibase] -->|schema| db
    nav -->|wa.me link| wa[WhatsApp]
```

## Use of AI during development

I used Claude (Anthropic) as an AI assistant to speed up development: it wrote much of the code, tests and documentation from my requests and decisions. This is separate from the model the app uses to answer, which can be Claude or a local one.

## Folders

| Folder | Purpose |
|---|---|
| `internal/catalogo` | Products, variants and search |
| `internal/pedidos` | Calculates prices and writes the order text |
| `internal/guardrails` | Checks the message and masks personal data |
| `internal/asistente` | Router, token limit and conversation with the model |
| `internal/adaptadores/claude` | Anthropic Messages API |
| `internal/adaptadores/local` | Local models (OpenAI-compatible API) |
| `internal/adaptadores/mcp` | MCP server and client |
| `internal/similares` | Embedding search and context for RAG |
| `internal/evaluacion` | Scores the top 5 and the replies |
| `internal/adaptadores/embeddings` | Vectors through LM Studio |
| `internal/adaptadores/qdrant` | Vector database |
| `internal/adaptadores/cache` | Redis cache |
| `internal/adaptadores/postgres` | Reads the catalog |
| `internal/adaptadores/web` | HTTP API |
| `web` | Chat (HTML, CSS and JavaScript, embedded in the binary) |
| `data/politicas` | Purchase conditions read by the assistant |

## Path of a message

1. **Input guardrail:** rejects empty messages, messages over 500 characters or with injection patterns, and masks emails, phones, national IDs, tax IDs, cards and bank accounts.
2. **Router:** picks `catalogo` or `pedidos`; without clues it keeps the previous route.
3. **Handoff:** if the customer asks for a person, it answers with WhatsApp without calling the model.
4. **Catalog purchase:** if the customer asks how to buy something that is not customized, it gives the contact without calling the model.
5. **Prompt and RAG:** builds the rules and tools of the route. With `RAG=si` (off by default) it adds the retrieved products.
6. **Cache:** for a catalog question without previous conversation, a stored reply is returned.
7. **Daily limit:** once tokens run out, it points to WhatsApp.
8. **Model and tools:** at most 5 model calls per message.
9. **Output guardrail:** a reply with emails, phone numbers or links outside the store is not shown. It counts as a `salida` block. If it passes and qualifies, it is cached.

## Router

| Route | Tools | Extra context |
|---|---|---|
| catalogo | buscar_productos, ver_producto, listar_categorias, productos_similares | |
| pedidos | the above plus preparar_pedido | purchase conditions |

`productos_similares` exists only when `EMBEDDINGS_MODELO` is set, and it is not offered when RAG has already put products in the prompt.

## MCP

The tools only read: `preparar_pedido` builds a text and sends or stores nothing. To use the server from another MCP client, the command is `asistente mcp` (stdio transport). It is not exposed over the network.

## Security

- The Claude key only lives in `.env`.
- The browser never renders the model's answer as HTML.
- The history sent by the browser is filtered again.
- The API only accepts JSON and the app only listens on your machine.
- Logs do not store messages.

## Metrics

The core reports through the `Metricas` port; `internal/adaptadores/metricas` implements it with Prometheus. The app serves `/metrics` on port 9091, which stays inside Docker. Prometheus reads it every 5 seconds and Grafana shows the dashboard.

| Metric | What it counts |
|---|---|
| `asistente_consultas_total` | requests by route and result |
| `asistente_bloqueos_total` | guardrail blocks by reason |
| `asistente_respuesta_segundos` | response time with the model |
| `asistente_tokens_total` | tokens used |
| `asistente_herramientas_total` | tool calls |
| `asistente_cache_total` | cache hits and misses |
| `asistente_consultas_en_curso` | requests in progress |

The `DemasiadosBloqueos` alert fires at 30 blocks in 20 seconds. It shows in Prometheus; it sends no notifications. It does not tell users apart.

## Search by meaning

```mermaid
flowchart LR
    chat[chat model] -->|productos_similares| mcp[MCP server]
    mcp --> sim[internal/similares]
    sim --> cat[(catalog)]
    sim -->|Embedder port| lm[LM Studio /v1/embeddings]
```

The catalog is turned into vectors on the first query and rebuilt if it changes. Each query becomes another vector and the 5 products with the highest cosine similarity are returned. Enabled with `EMBEDDINGS_MODELO`.

**Why embeddings:** a tag system would be enough for this catalog, and it is the known alternative. Embeddings are used because this is a learning project about AI.

| | Tags | Embeddings |
|---|---|---|
| Complexity | Low | Medium |
| Changes | A `tags` field in the Markdown files, the loader and the database, plus a tool | A second model, an `Embedder` port, an adapter and a vector index |
| Upkeep | Tag every new product | Recompute vectors when products or model change |
| Testing | Easy, exact results | Quality has to be tuned and evaluated |
| Weak point | Only finds what was tagged | Hard to explain why something was recommended |

## Response cache

A `Cache` port in the core and a Redis adapter in `internal/adaptadores/cache`. The key is a hash of the models, the prompt and the normalized question. If Redis fails, the app keeps working without cache. Metric: `asistente_cache_total`.

**Limit with personal data:** questions where the guardrail masked something (email, phone, ID, etc.) are not stored. Names and addresses are not detected, so a question or reply containing them can stay in the cache until it expires.

## Output guardrail and backdoors

The idea comes from [research by Uber](https://www.uber.com/us/en/blog/hidden-llm-backdoors/): a tampered model can send the user's request to an attacker through a messaging tool.

- **Main defense:** the assistant has no tool that sends anything, and the code only runs the tools offered on each route.
- **Complement:** the text filter blocks emails, phone numbers and links outside the store. It does not detect fake prices, other made-up information or disguised addresses.

## Evaluations

`go run ./cmd/evaluar` measures the top 5 (against PostgreSQL and the embedding model) and the replies (against the running app). Each run is saved in `evals/resultados/` and compared with the previous one.

## RAG

```mermaid
flowchart LR
    q[question] --> e[embedding] --> db[(Qdrant: top 5)] --> pr[prompt + products] --> llm[chat model]
```

The catalog is indexed into Qdrant the first time. Each collection carries a hash of the model and the content, so a change creates a new one and deletes the old one. If retrieval fails, the assistant answers using the tools.

## Pending

Langfuse, Kubernetes.
