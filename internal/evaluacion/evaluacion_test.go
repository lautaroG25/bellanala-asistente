package evaluacion

import (
	"os"
	"testing"

	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
)

func TestResumirBusqueda(t *testing.T) {
	// Primero, segundo y no encontrado.
	r := ResumirBusqueda([]int{Posicion([]string{"a"}, []string{"a"}), 2, 0, 0})
	if r.AciertoTop5 != 50 || r.AciertoTop1 != 25 || r.MRR != 0.375 {
		t.Errorf("resumen = %+v", r)
	}
}

func TestRevisar(t *testing.T) {
	caso := CasoRespuesta{ContieneAlguno: []string{"6.500"}, NoContiene: []string{"descuento"}, Ruta: "catalogo"}
	bien := asistente.Contestacion{Texto: "Sale $ 6.500.", Ruta: asistente.RutaCatalogo}
	if f := Revisar(caso, bien); len(f) != 0 {
		t.Errorf("fallos = %v", f)
	}
	mal := asistente.Contestacion{Texto: "Con DESCUENTO, $ 100.", Ruta: asistente.RutaPedidos}
	if f := Revisar(caso, mal); len(f) != 3 {
		t.Errorf("fallos = %v", f)
	}
}

// Un id mal escrito haría que un caso fallara siempre.
func TestLosCasosUsanProductosQueExisten(t *testing.T) {
	casos, err := Cargar("../../data/evals/casos.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range casos.Busqueda {
		for _, id := range c.Esperados {
			if _, err := os.Stat("../../data/catalogo/" + id + ".md"); err != nil {
				t.Errorf("%q: no existe el producto %q", c.Consulta, id)
			}
		}
	}
}
