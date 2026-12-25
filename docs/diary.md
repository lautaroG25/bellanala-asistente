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
