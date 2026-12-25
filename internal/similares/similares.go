// Package similares busca productos por significado, comparando embeddings.
// No sabe qué modelo los calcula.
package similares

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

// Maximo es cuántos productos se devuelven.
const Maximo = 5

// Embedder es el puerto: convierte cada texto en un vector.
type Embedder interface {
	Embeber(ctx context.Context, textos []string) ([][]float64, error)
}

type Catalogo interface {
	Buscar(ctx context.Context, f catalogo.Filtro) ([]catalogo.Producto, error)
}

type Parecido struct {
	Producto  catalogo.Producto `json:"producto"`
	Similitud float64           `json:"similitud"`
}

type Servicio struct {
	catalogo Catalogo
	embedder Embedder

	// El índice vive en memoria y se rehace solo si cambia el catálogo.
	mu       sync.Mutex
	huella   [32]byte
	vectores [][]float64
}

func NuevoServicio(c Catalogo, e Embedder) *Servicio {
	return &Servicio{catalogo: c, embedder: e}
}

// Buscar devuelve los productos más parecidos a la consulta, de mayor a menor.
func (s *Servicio) Buscar(ctx context.Context, consulta string) ([]Parecido, error) {
	consulta = strings.TrimSpace(consulta)
	if consulta == "" {
		return nil, errors.New("la consulta está vacía")
	}
	productos, err := s.catalogo.Buscar(ctx, catalogo.Filtro{})
	if err != nil {
		return nil, err
	}
	if len(productos) == 0 {
		return []Parecido{}, nil
	}
	vectores, err := s.indice(ctx, productos)
	if err != nil {
		return nil, err
	}
	q, err := s.embedder.Embeber(ctx, []string{consulta})
	if err != nil {
		return nil, err
	}
	if len(q) != 1 {
		return nil, errors.New("el modelo no devolvió el vector de la consulta")
	}
	res := make([]Parecido, len(productos))
	for i, p := range productos {
		p.Descripcion = "" // menos tokens para el modelo de chat
		res[i] = Parecido{Producto: p, Similitud: coseno(q[0], vectores[i])}
	}
	slices.SortStableFunc(res, func(a, b Parecido) int { return cmp.Compare(b.Similitud, a.Similitud) })
	return res[:min(Maximo, len(res))], nil
}

func (s *Servicio) indice(ctx context.Context, productos []catalogo.Producto) ([][]float64, error) {
	textos := make([]string, len(productos))
	for i, p := range productos {
		textos[i] = texto(p)
	}
	huella := sha256.Sum256([]byte(strings.Join(textos, "\x00")))

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.vectores != nil && s.huella == huella {
		return s.vectores, nil
	}
	vectores, err := s.embedder.Embeber(ctx, textos)
	if err != nil {
		return nil, err
	}
	if len(vectores) != len(textos) {
		return nil, fmt.Errorf("se pidieron %d vectores y llegaron %d", len(textos), len(vectores))
	}
	s.huella, s.vectores = huella, vectores
	return vectores, nil
}

// texto es lo que "lee" el modelo de cada producto.
func texto(p catalogo.Producto) string {
	return fmt.Sprintf("%s. Categoría: %s. %s %s", p.Nombre, p.Categoria, p.Resumen, p.Descripcion)
}

// coseno mide cuánto apuntan dos vectores en la misma dirección: 1 es igual.
func coseno(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var punto, na, nb float64
	for i := range a {
		punto += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return punto / (math.Sqrt(na) * math.Sqrt(nb))
}
