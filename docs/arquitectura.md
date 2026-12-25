# Arquitectura

[English](architecture.md) | **Español**

Este documento describe lo que ya existe y se actualiza en cada etapa.

Es un monolito modular con arquitectura hexagonal: el núcleo define interfaces (puertos) y todo lo externo las implementa (adaptadores). Se arma en un solo lugar, `cmd/asistente/main.go`.

```mermaid
flowchart TB
    nav["Chat web (navegador)"] -->|"POST /api/chat"| http[adaptadores/web]
    http --> srv["asistente: servicio"]
    srv --> g[guardrails]
    srv --> r[router]
    srv -->|puerto LLM| claude[adaptadores/claude] --> api[API de Claude]
    srv -->|puerto LLM| loc[adaptadores/local] --> lms[LM Studio]
    srv -->|puerto Herramientas| cli["adaptadores/mcp: cliente"]
    cli -->|MCP en memoria| mcp["adaptadores/mcp: servidor"]
    mcp --> cat[catalogo]
    mcp --> ped[pedidos]
    ped --> cat
    cat -->|puerto Repositorio| pg[adaptadores/postgres] --> db[(PostgreSQL)]
    md[Markdown] --> nb[Notebook pandas] --> db
    lb[Liquibase] -->|esquema| db
    nav -->|enlace wa.me| wa[WhatsApp]
```

## Carpetas

| Carpeta | Qué hace |
|---|---|
| `internal/catalogo` | Productos, variantes y búsqueda |
| `internal/pedidos` | Calcula precios y arma el texto del pedido |
| `internal/guardrails` | Revisa el mensaje y oculta datos personales |
| `internal/asistente` | Router, límite de tokens y conversación con el modelo |
| `internal/adaptadores/claude` | Messages API de Anthropic |
| `internal/adaptadores/local` | Modelos locales (API compatible con OpenAI) |
| `internal/adaptadores/mcp` | Servidor y cliente MCP |
| `internal/adaptadores/postgres` | Lectura del catálogo |
| `internal/adaptadores/web` | API HTTP |
| `web` | Chat (HTML, CSS y JavaScript, incluido en el binario) |
| `data/politicas` | Condiciones de compra que lee el asistente |

## Recorrido de un mensaje

1. **Guardrail de entrada:** rechaza mensajes vacíos, de más de 500 caracteres o con patrones de inyección, y reemplaza mails, teléfonos, DNI, CUIT, tarjetas y CBU.
2. **Derivación:** si piden una persona, responde con WhatsApp sin llamar al modelo.
3. **Compra de catálogo:** si preguntan cómo comprar algo que no es personalizado, da el contacto sin llamar al modelo.
4. **Límite diario:** al agotar los tokens, deriva a WhatsApp.
5. **Router:** elige `catalogo` o `pedidos`; sin pistas, mantiene la ruta anterior.
6. **Modelo y herramientas:** como máximo 5 llamadas por mensaje.
7. **Guardrail de salida:** si la respuesta trae correos, teléfonos o enlaces que no son de la tienda, no se muestra. Cuenta como bloqueo `salida`.

## Router

| Ruta | Herramientas | Contexto extra |
|---|---|---|
| catalogo | buscar_productos, ver_producto, listar_categorias | |
| pedidos | las anteriores y preparar_pedido | condiciones de compra |

## MCP

Las herramientas solo leen: `preparar_pedido` arma un texto y no envía ni guarda nada. Para usar el servidor desde otro cliente MCP, el comando es `asistente mcp` (transporte stdio). No se publica por red.

## Seguridad

- La clave de Claude solo está en `.env`.
- El navegador nunca interpreta como HTML lo que responde el modelo.
- El historial que manda el navegador se vuelve a filtrar.
- La API solo acepta JSON y la aplicación escucha solo en tu equipo.
- Los logs no guardan los mensajes.

## Métricas

El núcleo avisa por el puerto `Metricas`; `internal/adaptadores/metricas` lo implementa con Prometheus. La app publica `/metrics` en el puerto 9091, que no sale de Docker. Prometheus lo lee cada 5 segundos y Grafana muestra el panel.

| Métrica | Qué cuenta |
|---|---|
| `asistente_consultas_total` | consultas por ruta y resultado |
| `asistente_bloqueos_total` | bloqueos del guardrail por motivo |
| `asistente_respuesta_segundos` | tiempo de respuesta con el modelo |
| `asistente_tokens_total` | tokens usados |
| `asistente_herramientas_total` | llamadas a herramientas |
| `asistente_consultas_en_curso` | consultas procesándose |

La alerta `DemasiadosBloqueos` salta con 30 bloqueos en 20 segundos. Se ve en Prometheus; no envía avisos. No distingue usuarios.

## Pendiente

Langfuse y Kubernetes.


## Búsqueda por significado

```mermaid
flowchart LR
    chat[modelo de chat] -->|productos_similares| mcp[servidor MCP]
    mcp --> sim[internal/similares]
    sim --> cat[(catálogo)]
    sim -->|puerto Embedder| lm[LM Studio /v1/embeddings]
```

El catálogo se convierte en vectores en la primera consulta y se rehace si cambia. Cada consulta se convierte en otro vector y se devuelven los 5 productos con mayor similitud coseno. Se activa con `EMBEDDINGS_MODELO`.

**Por qué embeddings:** con este catálogo bastaría un sistema de etiquetas, que es la alternativa conocida. Se usan embeddings porque es un proyecto didáctico de IA.

| | Etiquetas | Embeddings |
|---|---|---|
| Complejidad | Baja | Media |
| Cambios | Campo `etiquetas` en los Markdown, la carga y la base, más una herramienta | Segundo modelo, puerto `Embedder`, adaptador e índice de vectores |
| Mantenimiento | Etiquetar cada producto nuevo | Recalcular vectores al cambiar productos o modelo |
| Pruebas | Fáciles, resultado exacto | Hay que ajustar y evaluar la calidad |
| Punto débil | Solo encuentra lo etiquetado | Cuesta explicar por qué recomendó algo |


## Caché de respuestas

Puerto `Cache` en el núcleo y adaptador Redis en `internal/adaptadores/cache`. La clave es un hash de los modelos, el prompt y la pregunta normalizada. Si Redis falla, la aplicación sigue sin caché. Métrica: `asistente_cache_total`.


## Evaluaciones

`go run ./cmd/evaluar` mide el top 5 (contra PostgreSQL y el modelo de embeddings) y las respuestas (contra la aplicación levantada). Guarda cada corrida en `evals/resultados/` y la compara con la anterior.


## RAG

```mermaid
flowchart LR
    q[pregunta] --> e[embedding] --> db[(Qdrant: top 5)] --> pr[prompt + productos] --> llm[modelo de chat]
```

El catálogo se indexa en Qdrant la primera vez. Cada colección lleva un hash del modelo y del contenido, así que un cambio crea una nueva y borra la anterior. Si la recuperación falla, el asistente responde usando las herramientas.
