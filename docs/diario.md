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

## 2026-12-24: primera versión del asistente

**Decisiones**

- Monolito modular con puertos y adaptadores: el núcleo no conoce Claude, MCP, PostgreSQL ni HTTP.
- Las herramientas son un servidor MCP real. Dentro de la aplicación se conecta en memoria; `asistente mcp` lo expone por stdio.
- El router usa reglas simples en vez de un modelo: no gasta tokens y es fácil de testear.
- Los precios de un pedido los calcula el código; el modelo solo elige productos y cantidades.
- El nombre del cliente se agrega en el navegador y nunca llega al servidor ni al modelo.
- Claude se llama con la librería HTTP estándar, sin SDK.

**Límites conocidos**

- Los patrones contra prompt injection son una primera barrera y se pueden esquivar.
- El límite diario de tokens vive en memoria y se reinicia con la aplicación.
- No se detectan nombres ni direcciones escritos en el chat.
- No hay límite de consultas por usuario, por eso la aplicación solo escucha en localhost.

**Modelos locales**

- Un segundo adaptador habla con cualquier servidor compatible con OpenAI (LM Studio) y se elige con `LLM_PROVEEDOR`. El núcleo no cambió.
- El modelo local no tiene límite diario de tokens.

## 2026-12-24: métricas

- El núcleo mide a través de una interfaz; los tests usan métricas falsas.
- Ninguna métrica lleva el texto de los mensajes ni datos del cliente.
- Los contadores empiezan en 0 para que la alerta no pierda los primeros eventos.
- Langfuse queda para más adelante: usa más recursos y guarda conversaciones.

## 2026-12-25: guardrail de salida

- Origen de la idea: [Hidden in the Weights: Backdoors Against Tool-Using LLM Agents](https://www.uber.com/us/en/blog/hidden-llm-backdoors/), del blog de ingeniería de Uber.
- Por qué: el asistente permite usar cualquier modelo, y alguno podría traer una puerta trasera que no se haya detectado.
- El control está en el código: bloquea correos, teléfonos y enlaces ajenos a la tienda.
- Límite: no detecta direcciones disfrazadas ("estafa punto com") ni teléfonos separados por puntos.

## 2026-12-25: búsqueda por embeddings

- Con unos 20 productos, un sistema de etiquetas leído por el LLM alcanzaría y sería más simple.
- Se eligen embeddings a propósito: es un proyecto didáctico de IA y quiero aprender la técnica.

| | Etiquetas | Embeddings |
|---|---|---|
| Complejidad | Baja | Media |
| Cambios | Campo `etiquetas` en los Markdown, la carga y la base, más una herramienta | Segundo modelo, puerto `Embedder`, adaptador e índice de vectores |
| Mantenimiento | Etiquetar cada producto nuevo | Recalcular vectores al cambiar productos o modelo |
| Pruebas | Fáciles, resultado exacto | Hay que ajustar y evaluar la calidad |
| Punto débil | Solo encuentra lo etiquetado | Cuesta explicar por qué recomendó algo |

- Los vectores se guardan en memoria; con este catálogo no hace falta una base vectorial.
- Las dos torres quedan descartadas por ahora: no hay historial de interacciones para entrenarlas.

## 2026-12-25: caché de respuestas

- Un modelo local tarda más de un minuto; una pregunta repetida no debería esperar de nuevo.
- Solo se guardan consultas de catálogo sin conversación previa, sin datos personales ocultados por el guardrail (nombres y direcciones no se detectan) y sin errores de herramientas.
- Coincidencia exacta (ignora mayúsculas, tildes y signos). Una caché semántica podría confundir productos parecidos.
- Cada respuesta vence a la hora, así que un cambio de precio tarda como mucho eso en verse.

### Por qué la caché solo actúa sin conversación previa

En un mismo chat, una frase idéntica puede significar otra cosa: "¿y la grande?" depende de si antes se habló de la manta o del matero. Por eso solo se usa en la primera pregunta (al recargar la página).

| Opción | A favor | En contra |
|---|---|---|
| Dejarlo así (elegida) | Seguro y simple | Pocos aciertos dentro de un chat |
| Incluir el historial en la clave | Seguro | Casi nunca coincide |
| Usar la caché en preguntas que nombran un producto | Acierta dentro del chat | Hay que detectarlas y responderlas sin historial |

## 2026-12-25: evaluaciones

- Para saber si un cambio de modelo o de prompt mejora o empeora, hay casos fijos en `data/evals/casos.json`.
- Top 5: acierto en la lista, acierto en el primer puesto y MRR (media de 1/posición).
- Respuestas: reglas simples (texto esperado o prohibido, ruta, derivación y bloqueo). Se saltan la caché.
- No usa un modelo como juez: las reglas son gratis y repetibles, pero no miden el tono ni detectan todo dato inventado.
- No corre en el CI porque necesita los modelos locales.
- El caché está deshabilitado para estas evaluaciones

## 2026-12-25: RAG con Qdrant

- Antes el modelo tenía que pedir los productos con una herramienta. Ahora el código los recupera y los pone en el prompt, así se ahorra una vuelta al modelo.
- Los vectores se guardan en Qdrant. Con 20 productos alcanzaba la memoria; se usa para aprender una base vectorial.
- Las condiciones de compra van completas en el prompt: son pocas líneas y recortarlas podría ocultar una condición.
- `RAG=no` permite comparar con las evaluaciones.

### Primera medición del RAG

Respuestas aprobadas: de 90 % a 100 %. Segundos por respuesta: de 18 a 33. El modelo seguía llamando a `productos_similares` aunque ya tenía los productos, así que se redujo el contexto a 3 fichas cortas y se quita esa herramienta cuando hay contexto.

### Resultados y conclusión sobre el RAG

Modelo de chat `google/gemma-4-12b-qat`, embeddings `text-embedding-bge-m3`, 10 casos de respuestas, en local.

| Corrida | Respuestas aprobadas | Segundos por respuesta |
|---|---|---|
| Antes del RAG | 90 % | 18 |
| RAG, 5 productos | 100 % | 33 |
| RAG, 3 fichas | 90 % | 32 |
| ~~`RAG=no` en `.env`, sin recrear el contenedor~~ (inválida: el cambio no se había aplicado) | ~~90 %~~ | ~~33~~ |
| `RAG=no`, contenedor recreado | 100 % | 20 |

El top 5 no cambió (90 % en la lista, 80 % en el puesto 1, MRR 0,82).

**Conclusión:** en este equipo el RAG suma unos 12 s por respuesta sin una mejora clara; el caso en italiano pasa a veces con y sin RAG. Queda desactivado por defecto (`RAG=no`). Qdrant sigue guardando los vectores de `productos_similares`. Son pocas corridas, así que conviene repetir la medición con otro modelo o equipo.

Lección: un cambio en `.env` no se aplica hasta recrear el contenedor.
