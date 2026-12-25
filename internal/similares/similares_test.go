package similares

import (
	"context"
	"strings"
	"testing"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

type catalogoFalso []catalogo.Producto

func (c catalogoFalso) Buscar(context.Context, catalogo.Filtro) ([]catalogo.Producto, error) {
	return c, nil
}

// embedderFalso usa dos dimensiones inventadas: "mate" y "abrigo".
type embedderFalso struct{ llamadas int }

func (e *embedderFalso) Embeber(_ context.Context, textos []string) ([][]float64, error) {
	e.llamadas++
	res := make([][]float64, len(textos))
	for i, t := range textos {
		t = strings.ToLower(t)
		res[i] = []float64{float64(strings.Count(t, "mate")), float64(strings.Count(t, "manta"))}
	}
	return res, nil
}

func TestDevuelveLosMasParecidosPrimero(t *testing.T) {
	productos := catalogoFalso{{ID: "manta", Nombre: "Manta"}, {ID: "matero", Nombre: "Set Matero"}}
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		productos = append(productos, catalogo.Producto{ID: id, Nombre: id})
	}
	e := &embedderFalso{}
	s := NuevoServicio(productos, e)
	for range 2 {
		res, err := s.Buscar(context.Background(), "algo para el mate")
		if err != nil {
			t.Fatal(err)
		}
		if len(res) != Maximo || res[0].Producto.ID != "matero" {
			t.Fatalf("resultado = %+v", res)
		}
	}
	// El catálogo se indexa una vez; después solo se calcula la consulta.
	if e.llamadas != 3 {
		t.Errorf("llamadas al modelo = %d, quiero 3", e.llamadas)
	}
}
