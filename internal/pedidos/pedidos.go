// Package pedidos arma el resumen de un pedido. Los precios los calcula el código, nunca el modelo.
package pedidos

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

// MinimoMayorista: unidades de un mismo producto a partir de las cuales es por mayor.
const MinimoMayorista = 3

type Item struct {
	ProductoID string `json:"producto_id" jsonschema:"id del producto, tal como lo devuelve buscar_productos"`
	Variante   string `json:"variante,omitempty" jsonschema:"etiqueta exacta de la variante, si el producto tiene variantes"`
	Cantidad   int    `json:"cantidad" jsonschema:"cantidad pedida"`
}

type Solicitud struct {
	Items      []Item `json:"items"`
	ParaCuando string `json:"para_cuando,omitempty" jsonschema:"fecha o plazo que pidió el cliente"`
	Detalle    string `json:"detalle,omitempty" jsonschema:"personalización: diseño, nombres, colores"`
}

type Resumen struct {
	Mensaje       string `json:"mensaje" jsonschema:"texto del pedido para WhatsApp"`
	Total         int    `json:"total" jsonschema:"total estimado de lo que tiene precio"`
	HayAConfirmar bool   `json:"hay_a_confirmar" jsonschema:"true si algún precio se confirma por WhatsApp"`
}

var ErrPedidoInvalido = errors.New("pedido inválido")

type Catalogo interface {
	Ver(ctx context.Context, id string) (catalogo.Producto, error)
}

type Servicio struct{ catalogo Catalogo }

func NuevoServicio(c Catalogo) *Servicio { return &Servicio{catalogo: c} }

func (s *Servicio) Preparar(ctx context.Context, sol Solicitud) (Resumen, error) {
	if len(sol.Items) == 0 || len(sol.Items) > 20 {
		return Resumen{}, fmt.Errorf("%w: debe tener entre 1 y 20 productos", ErrPedidoInvalido)
	}
	var b strings.Builder
	res := Resumen{}
	b.WriteString("Qué necesito:\n")
	for _, it := range sol.Items {
		if it.Cantidad < 1 || it.Cantidad > 1000 {
			return Resumen{}, fmt.Errorf("%w: cantidad fuera de rango", ErrPedidoInvalido)
		}
		p, err := s.catalogo.Ver(ctx, it.ProductoID)
		if err != nil {
			return Resumen{}, err
		}
		nombre, precio, hay, err := precioDe(p, it.Variante)
		if err != nil {
			return Resumen{}, err
		}
		fmt.Fprintf(&b, "- %d x %s", it.Cantidad, nombre)
		if hay {
			fmt.Fprintf(&b, " (%s c/u)", Pesos(precio))
			res.Total += precio * it.Cantidad
		} else {
			b.WriteString(" (precio a consultar)")
			res.HayAConfirmar = true
		}
		if it.Cantidad >= MinimoMayorista {
			b.WriteString(" [consultar precio por mayor]")
			res.HayAConfirmar = true
		}
		b.WriteString("\n")
	}
	if res.Total > 0 {
		fmt.Fprintf(&b, "Total estimado: %s\n", Pesos(res.Total))
	}
	if t := recortar(sol.ParaCuando, 100); t != "" {
		fmt.Fprintf(&b, "Para cuándo: %s\n", t)
	}
	if t := recortar(sol.Detalle, 300); t != "" {
		fmt.Fprintf(&b, "Detalle: %s\n", t)
	}
	res.Mensaje = strings.TrimSpace(b.String())
	return res, nil
}

func precioDe(p catalogo.Producto, variante string) (string, int, bool, error) {
	if len(p.Variantes) == 0 {
		precio, hay := p.PrecioDesde()
		return p.Nombre, precio, hay, nil
	}
	opciones := []string{}
	for _, v := range p.Variantes {
		if catalogo.Normalizar(v.Etiqueta) == catalogo.Normalizar(variante) {
			return p.Nombre + " - " + v.Etiqueta, v.Precio, true, nil
		}
		opciones = append(opciones, v.Etiqueta)
	}
	return "", 0, false, fmt.Errorf("%w: %s necesita una variante: %s", ErrPedidoInvalido, p.Nombre, strings.Join(opciones, "; "))
}

// Pesos formatea un importe como en la web: $ 48.000
func Pesos(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return "$ " + s
}

func recortar(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > max {
		r = r[:max]
	}
	return string(r)
}
