// Package mcp expone el catálogo y los pedidos con el Model Context Protocol.
package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
	"github.com/lautaroG25/bellanala-asistente/internal/pedidos"
)

type BuscarEntrada struct {
	Texto        string `json:"texto,omitempty" jsonschema:"palabras a buscar; vacío devuelve todo el catálogo"`
	Categoria    string `json:"categoria,omitempty" jsonschema:"categoría exacta"`
	PrecioMaximo int    `json:"precio_maximo,omitempty" jsonschema:"precio máximo en pesos"`
}

type VerEntrada struct {
	ID string `json:"id" jsonschema:"id del producto"`
}

// Lista es la salida de buscar_productos (sin descripción, para gastar menos tokens).
type Lista struct {
	Productos []catalogo.Producto `json:"productos"`
}

type Categorias struct {
	Categorias []string `json:"categorias"`
}

func NuevoServidor(c *catalogo.Servicio, p *pedidos.Servicio) *sdk.Server {
	s := sdk.NewServer(&sdk.Implementation{Name: "bellanala-catalogo", Version: "0.1.0"}, nil)

	sdk.AddTool(s, &sdk.Tool{Name: "buscar_productos", Description: "Busca productos de Bellanala con sus precios y variantes. precio null y sin variantes significa 'a consultar'."},
		func(ctx context.Context, _ *sdk.CallToolRequest, in BuscarEntrada) (*sdk.CallToolResult, Lista, error) {
			productos, err := c.Buscar(ctx, catalogo.Filtro{Texto: in.Texto, Categoria: in.Categoria, PrecioMaximo: in.PrecioMaximo})
			for i := range productos {
				productos[i].Descripcion = ""
			}
			return nil, Lista{Productos: productos}, err
		})

	sdk.AddTool(s, &sdk.Tool{Name: "ver_producto", Description: "Detalle completo de un producto."},
		func(ctx context.Context, _ *sdk.CallToolRequest, in VerEntrada) (*sdk.CallToolResult, catalogo.Producto, error) {
			producto, err := c.Ver(ctx, in.ID)
			return nil, producto, err
		})

	sdk.AddTool(s, &sdk.Tool{Name: "listar_categorias", Description: "Categorías del catálogo."},
		func(ctx context.Context, _ *sdk.CallToolRequest, _ struct{}) (*sdk.CallToolResult, Categorias, error) {
			productos, err := c.Buscar(ctx, catalogo.Filtro{})
			vistas, res := map[string]bool{}, Categorias{Categorias: []string{}}
			for _, pr := range productos {
				if !vistas[pr.Categoria] {
					vistas[pr.Categoria] = true
					res.Categorias = append(res.Categorias, pr.Categoria)
				}
			}
			return nil, res, err
		})

	sdk.AddTool(s, &sdk.Tool{Name: "preparar_pedido", Description: "Arma el resumen de un pedido con precios calculados. No envía nada."},
		func(ctx context.Context, _ *sdk.CallToolRequest, in pedidos.Solicitud) (*sdk.CallToolResult, pedidos.Resumen, error) {
			resumen, err := p.Preparar(ctx, in)
			return nil, resumen, err
		})

	return s
}
