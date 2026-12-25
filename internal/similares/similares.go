// Package similares busca productos por significado, comparando embeddings.
// No sabe qué modelo los calcula.
package similares

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

// Maximo es cuántos productos se devuelven.
const Maximo = 5

// enContexto son menos que el top 5: cada producto del prompt cuesta tiempo.
const enContexto = 3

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
	almacen  Almacen
	modelo   string

	mu sync.Mutex // para no cargar el índice dos veces a la vez
}

// NuevoServicio guarda los vectores en memoria.
func NuevoServicio(c Catalogo, e Embedder) *Servicio {
	return &Servicio{catalogo: c, embedder: e, almacen: &memoria{}}
}

// UsarAlmacen cambia dónde se guardan los vectores. modelo forma parte de la
// versión: los vectores de dos modelos distintos no se pueden comparar.
func (s *Servicio) UsarAlmacen(a Almacen, modelo string) *Servicio {
	s.almacen, s.modelo = a, modelo
	return s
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
	version, err := s.indexar(ctx, productos)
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
	coincidencias, err := s.almacen.Buscar(ctx, version, q[0], Maximo)
	if err != nil {
		return nil, err
	}
	porID := map[string]catalogo.Producto{}
	for _, p := range productos {
		p.Descripcion = "" // menos tokens para el modelo de chat
		porID[p.ID] = p
	}
	res := []Parecido{}
	for _, c := range coincidencias {
		if p, ok := porID[c.ID]; ok {
			res = append(res, Parecido{Producto: p, Similitud: c.Similitud})
		}
	}
	return res, nil
}

// ficha es lo mínimo que necesita el modelo para contestar.
type ficha struct {
	ID        string              `json:"id"`
	Nombre    string              `json:"nombre"`
	Resumen   string              `json:"resumen"`
	Precio    *int                `json:"precio"`
	Variantes []catalogo.Variante `json:"variantes,omitempty"`
}

// Contexto es la parte de "recuperación" del RAG: los productos cercanos a la
// consulta, listos para ponerlos en el prompt.
func (s *Servicio) Contexto(ctx context.Context, consulta string) (string, error) {
	parecidos, err := s.Buscar(ctx, consulta)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, p := range parecidos[:min(enContexto, len(parecidos))] {
		linea, err := json.Marshal(ficha{p.Producto.ID, p.Producto.Nombre, p.Producto.Resumen, p.Producto.Precio, p.Producto.Variantes})
		if err != nil {
			return "", err
		}
		b.Write(linea)
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// indexar carga los vectores del catálogo si el almacén no los tiene.
func (s *Servicio) indexar(ctx context.Context, productos []catalogo.Producto) (string, error) {
	ids, textos := make([]string, len(productos)), make([]string, len(productos))
	for i, p := range productos {
		ids[i], textos[i] = p.ID, texto(p)
	}
	suma := sha256.Sum256([]byte(s.modelo + "\x00" + strings.Join(ids, "\x00") + "\x00" + strings.Join(textos, "\x00")))
	version := hex.EncodeToString(suma[:8])

	s.mu.Lock()
	defer s.mu.Unlock()
	listo, err := s.almacen.Cargado(ctx, version, len(ids))
	if err != nil || listo {
		return version, err
	}
	vectores, err := s.embedder.Embeber(ctx, textos)
	if err != nil {
		return "", err
	}
	if len(vectores) != len(textos) {
		return "", fmt.Errorf("se pidieron %d vectores y llegaron %d", len(textos), len(vectores))
	}
	return version, s.almacen.Cargar(ctx, version, ids, vectores)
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
