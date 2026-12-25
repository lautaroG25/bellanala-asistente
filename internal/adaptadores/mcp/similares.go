package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lautaroG25/bellanala-asistente/internal/similares"
)

type SimilaresEntrada struct {
	Consulta string `json:"consulta" jsonschema:"lo que busca el cliente, con sus palabras"`
}

type Parecidos struct {
	Productos []similares.Parecido `json:"productos"`
}

// AgregarSimilares suma la herramienta solo si hay un modelo de embeddings configurado.
func AgregarSimilares(s *sdk.Server, sim *similares.Servicio) {
	sdk.AddTool(s, &sdk.Tool{Name: "productos_similares", Description: "Top 5 de productos parecidos por significado. Usala cuando el cliente describe lo que busca, una ocasión o un uso, en vez de nombrar un producto. Si la similitud es baja, puede que no haya nada adecuado."},
		func(ctx context.Context, _ *sdk.CallToolRequest, in SimilaresEntrada) (*sdk.CallToolResult, Parecidos, error) {
			productos, err := sim.Buscar(ctx, in.Consulta)
			return nil, Parecidos{Productos: productos}, err
		})
}
