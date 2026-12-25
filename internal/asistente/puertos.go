// Package asistente es el núcleo: decide la ruta y conversa con el modelo.
// Solo define interfaces; no importa Claude, MCP ni HTTP.
package asistente

import (
	"context"
	"encoding/json"
	"time"
)

type Rol string

const (
	Usuario   Rol = "user"
	Asistente Rol = "assistant"
)

type Llamada struct {
	ID         string
	Nombre     string
	Argumentos json.RawMessage
}

type ResultadoHerramienta struct {
	ID        string
	Contenido string
	EsError   bool
}

type Mensaje struct {
	Rol        Rol
	Texto      string
	Resultados []ResultadoHerramienta
	// Crudo es el contenido original del proveedor. El núcleo lo devuelve sin mirarlo.
	Crudo json.RawMessage
}

type Herramienta struct {
	Nombre      string
	Descripcion string
	Esquema     any
}

type Respuesta struct {
	Texto    string
	Llamadas []Llamada
	Crudo    json.RawMessage
	Tokens   int
}

// LLM es el puerto del modelo. Cambiar de proveedor es escribir otro adaptador.
type LLM interface {
	Generar(ctx context.Context, sistema string, mensajes []Mensaje, herramientas []Herramienta) (Respuesta, error)
}

// Herramientas es el puerto de las acciones disponibles (hoy, un servidor MCP).
type Herramientas interface {
	Listar(ctx context.Context) ([]Herramienta, error)
	Llamar(ctx context.Context, nombre string, argumentos json.RawMessage) (string, error)
}

// Metricas es el puerto de medición. El núcleo avisa qué pasó y no sabe quién lo registra.
// Ningún método recibe el texto de los mensajes.
type Metricas interface {
	Bloqueo(motivo string)
	Consulta(ruta, resultado string) // resultado: respondida, derivada, pedido o error
	Retraso(duracion time.Duration)
	Tokens(cantidad int)
	Herramienta(nombre string)
	EnCurso(cambio int) // +1 al empezar y -1 al terminar
	Cache(acierto bool) // solo cuando se consultó la caché
}
