# Development diary

**English** | [Español](diario.md)

## 2026-12-24: the catalog moves into a database

**Disclaimer:** this step is for **learning purposes** only. With 21 products, reading the Markdown files directly from Go would be enough. Adding a notebook, PostgreSQL and Liquibase is deliberate over-engineering, to practice and show:

- Data cleaning and validation with pandas.
- Schema versioning with Liquibase (changelog, changesets and rollback).

**Decisions**

- The Markdown files remain the source of truth for the data.
- Liquibase only manages the schema; the notebook loads the data.
- Each load replaces everything in a single transaction.
- Liquibase 4.33 is used, a version under the Apache 2.0 license.

## 2026-12-24: first version of the assistant

**Decisions**

- Modular monolith with ports and adapters: the core does not know Claude, MCP, PostgreSQL or HTTP.
- The tools are a real MCP server. Inside the app it is connected in memory; `asistente mcp` exposes it over stdio.
- The router uses simple rules instead of a model: no tokens and easy to test.
- Code calculates order prices; the model only chooses products and quantities.
- The customer name is added in the browser and never reaches the server or the model.
- Claude is called with the standard HTTP library, without an SDK.

**Known limits**

- Prompt injection patterns are a first barrier and can be bypassed.
- The daily token limit lives in memory and resets on restart.
- Names and addresses written in the chat are not detected.
- There is no per-user rate limit, so the app only listens on localhost.

**Local models**

- A second adapter talks to any OpenAI-compatible server (LM Studio), selected with `LLM_PROVEEDOR`. The core did not change.
- Local models have no daily token limit.

## 2026-12-24: metrics

- The core measures through an interface; tests use fake metrics.
- No metric carries message text or customer data.
- Counters start at 0 so the alert does not miss the first events.
- Langfuse comes later: it needs more resources and stores conversations.

## 2026-12-25: output guardrail

- Where the idea came from: [Hidden in the Weights: Backdoors Against Tool-Using LLM Agents](https://www.uber.com/us/en/blog/hidden-llm-backdoors/), from the Uber engineering blog.
- Why: the assistant accepts any model, and one of them could carry a backdoor nobody has detected.
- The check lives in code: it blocks emails, phone numbers and links outside the store.
- Limit: it misses disguised addresses ("scam dot com") and phones separated by dots.

## 2026-12-25: search with embeddings

- With about 20 products, a tag system read by the LLM would be enough and simpler.
- Embeddings are a deliberate choice: this is a learning project about AI and I want to learn the technique.

| | Tags | Embeddings |
|---|---|---|
| Complexity | Low | Medium |
| Changes | A `tags` field in the Markdown files, the loader and the database, plus a tool | A second model, an `Embedder` port, an adapter and a vector index |
| Upkeep | Tag every new product | Recompute vectors when products or model change |
| Testing | Easy, exact results | Quality has to be tuned and evaluated |
| Weak point | Only finds what was tagged | Hard to explain why something was recommended |

- Vectors are kept in memory; a catalog this size does not need a vector database.
- Two-tower is ruled out for now: there is no interaction history to train it.

## 2026-12-25: response cache

- A local model takes over a minute; a repeated question should not wait again.
- Only catalog questions are stored: no previous conversation, no personal data and no tool errors.
- Exact match (ignores case, accents and punctuation). A semantic cache could confuse similar products.
- Each reply expires after an hour, so a price change takes that long at most to show.

### Why the cache only works without previous conversation

Inside a chat, the same sentence can mean something else: "and the big one?" depends on whether we were talking about the blanket or the mate set. So it is only used for the first question (after reloading the page).

| Option | Pro | Con |
|---|---|---|
| Keep it as is (chosen) | Safe and simple | Few hits within a chat |
| Add the history to the key | Safe | Almost never matches |
| Cache questions that name a product | Hits within a chat | They must be detected and answered without history |

## 2026-12-25: evaluations

- Fixed cases in `data/evals/casos.json` tell whether a model or prompt change helps or hurts.
- Top 5: hit in the list, hit in first place and MRR (mean of 1/position).
- Replies: simple rules (expected or forbidden text, route, handoff and block). They skip the cache.
- No model acts as judge: rules are free and repeatable, but they do not measure tone or catch every made-up fact.
- It does not run in CI because it needs the local models.
- The cache is disabled for these evaluations
