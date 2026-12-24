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
