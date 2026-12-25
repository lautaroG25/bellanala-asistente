package asistente_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
)

type ragFalso struct {
	texto string
	err   error
}

func (r ragFalso) Contexto(context.Context, string) (string, error) { return r.texto, r.err }

// llmEspia anota el prompt que recibe.
type llmEspia struct{ sistema string }

func (l *llmEspia) Generar(_ context.Context, sistema string, _ []asistente.Mensaje, _ []asistente.Herramienta) (asistente.Respuesta, error) {
	l.sistema = sistema
	return asistente.Respuesta{Texto: "Hola.", Tokens: 1}, nil
}

func TestElContextoLlegaAlPrompt(t *testing.T) {
	for _, caso := range []struct {
		rag      ragFalso
		incluido bool
	}{
		{ragFalso{texto: "{\"id\":\"manta\"}\n"}, true},
		{ragFalso{err: errors.New("caído")}, false}, // sin RAG igual responde
	} {
		llm := &llmEspia{}
		res, err := nuevoServicio(t, llm, 1000).ConRAG(caso.rag).Responder(context.Background(), asistente.Consulta{Mensaje: "algo abrigado"})
		if err != nil || res.Texto != "Hola." {
			t.Fatalf("respuesta = %+v, %v", res, err)
		}
		if strings.Contains(llm.sistema, `"id":"manta"`) != caso.incluido {
			t.Errorf("contexto en el prompt = %v, quiero %v", !caso.incluido, caso.incluido)
		}
	}
}
