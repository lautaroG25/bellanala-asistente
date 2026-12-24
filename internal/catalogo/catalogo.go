// Package catalogo es el dominio de los productos. No sabe nada de bases de datos ni de IA.
package catalogo

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Variante es una opción con precio propio: tamaño, pack o modelo.
type Variante struct {
	Etiqueta string `json:"etiqueta"`
	Precio   int    `json:"precio"`
}

type Producto struct {
	ID          string     `json:"id"`
	Nombre      string     `json:"nombre"`
	Categoria   string     `json:"categoria"`
	Resumen     string     `json:"resumen"`
	Descripcion string     `json:"descripcion,omitempty"`
	Precio      *int       `json:"precio"` // nil = depende de la variante o es a consultar
	Variantes   []Variante `json:"variantes,omitempty"`
}

// PrecioDesde devuelve el precio más bajo. El segundo valor es false si es "a consultar".
func (p Producto) PrecioDesde() (int, bool) {
	if p.Precio != nil {
		return *p.Precio, true
	}
	min, hay := 0, false
	for _, v := range p.Variantes {
		if !hay || v.Precio < min {
			min, hay = v.Precio, true
		}
	}
	return min, hay
}

// Repositorio es el puerto de salida: cualquier almacenamiento que liste productos.
type Repositorio interface {
	Productos(ctx context.Context) ([]Producto, error)
}

type Filtro struct {
	Texto        string
	Categoria    string
	PrecioMaximo int
}

var ErrNoEncontrado = errors.New("producto no encontrado")

type Servicio struct{ repo Repositorio }

func NuevoServicio(r Repositorio) *Servicio { return &Servicio{repo: r} }

// Buscar filtra el catálogo. Con el filtro vacío devuelve todo.
func (s *Servicio) Buscar(ctx context.Context, f Filtro) ([]Producto, error) {
	todos, err := s.repo.Productos(ctx)
	if err != nil {
		return nil, err
	}
	palabras := strings.Fields(Normalizar(f.Texto))
	res := []Producto{}
	for _, p := range todos {
		if f.Categoria != "" && Normalizar(p.Categoria) != Normalizar(f.Categoria) {
			continue
		}
		if f.PrecioMaximo > 0 {
			desde, hay := p.PrecioDesde()
			if !hay || desde > f.PrecioMaximo {
				continue
			}
		}
		if contieneAlguna(Normalizar(p.Nombre+" "+p.Categoria+" "+p.Resumen+" "+p.Descripcion), palabras) {
			res = append(res, p)
		}
	}
	return res, nil
}

func (s *Servicio) Ver(ctx context.Context, id string) (Producto, error) {
	todos, err := s.repo.Productos(ctx)
	if err != nil {
		return Producto{}, err
	}
	for _, p := range todos {
		if p.ID == id {
			return p, nil
		}
	}
	return Producto{}, fmt.Errorf("%w: %q", ErrNoEncontrado, id)
}

func contieneAlguna(texto string, palabras []string) bool {
	if len(palabras) == 0 {
		return true
	}
	for _, p := range palabras {
		// Se quita la "s" final para que "bolsas" encuentre "bolsa".
		if len(p) > 3 {
			p = strings.TrimSuffix(p, "s")
		}
		if len(p) > 2 && strings.Contains(texto, p) {
			return true
		}
	}
	return false
}

var sinTildes = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")

// Normalizar pasa a minúsculas y quita tildes para comparar textos.
func Normalizar(s string) string { return sinTildes.Replace(strings.ToLower(strings.TrimSpace(s))) }
