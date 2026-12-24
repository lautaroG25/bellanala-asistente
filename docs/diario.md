# Diario de desarrollo

[English](diary.md) | **Español**

## 2026-12-24: el catálogo pasa a una base de datos

**Aclaración:** este paso tiene un fin **didáctico**. Con 21 productos, leer los Markdown directamente desde Go sería suficiente. Agregar un notebook, PostgreSQL y Liquibase es sobreingeniería a propósito, para practicar y mostrar:

- Limpieza y validación de datos con pandas.
- Esquema versionado con Liquibase (changelog, changesets y rollback).

**Decisiones**

- Los Markdown siguen siendo la fuente de los datos.
- Liquibase solo maneja el esquema; los datos los carga el notebook.
- La carga reemplaza todo en una transacción.
- Se usa Liquibase 4.33, una versión con licencia Apache 2.0.
