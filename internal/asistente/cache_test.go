package asistente_test

import (
	"context"
	"testing"

	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
)

type cacheFalsa map[string]string

func (c cacheFalsa) Leer(_ context.Context, k string) (string, bool) { v, ok := c[k]; return v, ok }
func (c cacheFalsa) Guardar(_ context.Context, k, v string)          { c[k] = v }

func TestLaPreguntaRepetidaNoLlamaAlModelo(t *testing.T) {
	llm := &llmFalso{respuestas: []asistente.Respuesta{{Texto: "Sale $ 6.500.", Tokens: 10}}}
	servicio := nuevoServicio(t, llm, 1000).ConCache(cacheFalsa{}, "v1")

	for _, pregunta := range []string{"¿Precio del set matero?", "precio del  SET matero"} {
		res, err := servicio.Responder(context.Background(), asistente.Consulta{Mensaje: pregunta})
		if err != nil {
			t.Fatal(err)
		}
		if res.Texto != "Sale $ 6.500." {
			t.Errorf("texto = %q", res.Texto)
		}
	}
	if len(llm.mensajes) != 1 {
		t.Errorf("llamadas al modelo = %d, quiero 1", len(llm.mensajes))
	}
}

func TestConHistorialNoSeUsaLaCache(t *testing.T) {
	llm := &llmFalso{respuestas: []asistente.Respuesta{{Texto: "Sí.", Tokens: 10}}}
	cache := cacheFalsa{}
	_, err := nuevoServicio(t, llm, 1000).ConCache(cache, "v1").Responder(context.Background(), asistente.Consulta{
		Mensaje:   "y el precio?",
		Historial: []asistente.Turno{{Rol: asistente.Usuario, Texto: "hola"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cache) != 0 {
		t.Errorf("guardó %d respuestas que dependen de la conversación", len(cache))
	}
}
