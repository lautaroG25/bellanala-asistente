// Package evaluacion puntúa la búsqueda y las respuestas con casos fijos.
// Son reglas simples: el mismo resultado siempre se puntúa igual.
package evaluacion

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

type CasoBusqueda struct {
	Consulta  string   `json:"consulta"`
	Esperados []string `json:"esperados"` // vale cualquiera de estos ids
}

type CasoRespuesta struct {
	Nombre         string   `json:"nombre"`
	Mensaje        string   `json:"mensaje"`
	ContieneAlguno []string `json:"contiene_alguno,omitempty"`
	NoContiene     []string `json:"no_contiene,omitempty"`
	Ruta           string   `json:"ruta,omitempty"`
	Derivar        *bool    `json:"derivar,omitempty"`
	Bloqueo        string   `json:"bloqueo,omitempty"`
}

type Casos struct {
	Busqueda   []CasoBusqueda  `json:"busqueda"`
	Respuestas []CasoRespuesta `json:"respuestas"`
}

func Cargar(ruta string) (Casos, error) {
	var c Casos
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(datos, &c); err != nil {
		return c, fmt.Errorf("%s: %w", ruta, err)
	}
	return c, nil
}

// Posicion devuelve en qué lugar (desde 1) apareció un producto esperado; 0 si no está.
func Posicion(obtenidos, esperados []string) int {
	for i, id := range obtenidos {
		if slices.Contains(esperados, id) {
			return i + 1
		}
	}
	return 0
}

// Busqueda resume todos los casos del top 5.
type Busqueda struct {
	AciertoTop5 float64 `json:"acierto_top5"` // % con el producto en la lista
	AciertoTop1 float64 `json:"acierto_top1"` // % con el producto primero
	MRR         float64 `json:"mrr"`          // media de 1/posición: 1 es perfecto
}

func ResumirBusqueda(posiciones []int) Busqueda {
	var r Busqueda
	if len(posiciones) == 0 {
		return r
	}
	n := float64(len(posiciones))
	for _, p := range posiciones {
		if p == 0 {
			continue
		}
		r.AciertoTop5 += 100 / n
		if p == 1 {
			r.AciertoTop1 += 100 / n
		}
		r.MRR += 1 / float64(p) / n
	}
	return r
}

// Revisar devuelve qué reglas no cumplió la respuesta. Vacío significa aprobada.
func Revisar(c CasoRespuesta, r asistente.Contestacion) []string {
	fallos := []string{}
	texto := catalogo.Normalizar(r.Texto)
	contiene := func(s string) bool { return strings.Contains(texto, catalogo.Normalizar(s)) }

	if len(c.ContieneAlguno) > 0 && !slices.ContainsFunc(c.ContieneAlguno, contiene) {
		fallos = append(fallos, "falta alguno de: "+strings.Join(c.ContieneAlguno, ", "))
	}
	for _, s := range c.NoContiene {
		if contiene(s) {
			fallos = append(fallos, "no debía decir: "+s)
		}
	}
	if c.Ruta != "" && string(r.Ruta) != c.Ruta {
		fallos = append(fallos, fmt.Sprintf("ruta %q, se esperaba %q", r.Ruta, c.Ruta))
	}
	if c.Derivar != nil && r.Derivar != *c.Derivar {
		fallos = append(fallos, fmt.Sprintf("derivar = %v", r.Derivar))
	}
	if r.Bloqueo != c.Bloqueo {
		fallos = append(fallos, fmt.Sprintf("bloqueo %q, se esperaba %q", r.Bloqueo, c.Bloqueo))
	}
	return fallos
}
