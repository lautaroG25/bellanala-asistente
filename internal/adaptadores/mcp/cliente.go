package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
)

// Cliente implementa asistente.Herramientas hablando MCP con el servidor.
type Cliente struct{ sesion *sdk.ClientSession }

// Conectar une cliente y servidor en memoria: es un monolito, no hace falta red.
func Conectar(ctx context.Context, servidor *sdk.Server) (*Cliente, error) {
	ladoServidor, ladoCliente := sdk.NewInMemoryTransports()
	if _, err := servidor.Connect(ctx, ladoServidor, nil); err != nil {
		return nil, fmt.Errorf("servidor MCP: %w", err)
	}
	cliente := sdk.NewClient(&sdk.Implementation{Name: "bellanala-asistente", Version: "0.1.0"}, nil)
	sesion, err := cliente.Connect(ctx, ladoCliente, nil)
	if err != nil {
		return nil, fmt.Errorf("cliente MCP: %w", err)
	}
	return &Cliente{sesion: sesion}, nil
}

func (c *Cliente) Listar(ctx context.Context) ([]asistente.Herramienta, error) {
	res, err := c.sesion.ListTools(ctx, nil)
	if err != nil {
		return nil, err
	}
	herramientas := make([]asistente.Herramienta, 0, len(res.Tools))
	for _, t := range res.Tools {
		herramientas = append(herramientas, asistente.Herramienta{Nombre: t.Name, Descripcion: t.Description, Esquema: t.InputSchema})
	}
	return herramientas, nil
}

func (c *Cliente) Llamar(ctx context.Context, nombre string, argumentos json.RawMessage) (string, error) {
	res, err := c.sesion.CallTool(ctx, &sdk.CallToolParams{Name: nombre, Arguments: argumentos})
	if err != nil {
		return "", err
	}
	var texto strings.Builder
	for _, contenido := range res.Content {
		if t, ok := contenido.(*sdk.TextContent); ok {
			texto.WriteString(t.Text)
		}
	}
	if res.IsError {
		return "", errors.New(texto.String())
	}
	return texto.String(), nil
}
