package claude

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
)

func TestGenerar(t *testing.T) {
	var recibido string
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		recibido = string(cuerpo)
		if r.Header.Get("x-api-key") != "clave-de-prueba" || r.Header.Get("anthropic-version") == "" {
			t.Error("faltan cabeceras")
		}
		_, _ = w.Write([]byte(`{"stop_reason":"tool_use","usage":{"input_tokens":10,"output_tokens":5},
			"content":[{"type":"thinking","thinking":"","signature":"abc"},
			{"type":"tool_use","id":"t1","name":"ver_producto","input":{"id":"manta"}}]}`))
	}))
	defer servidor.Close()

	r, err := Nuevo("clave-de-prueba", "modelo", servidor.URL).Generar(context.Background(), "sistema",
		[]asistente.Mensaje{{Rol: asistente.Usuario, Texto: "hola"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Tokens != 15 || len(r.Llamadas) != 1 || r.Llamadas[0].Nombre != "ver_producto" {
		t.Errorf("respuesta inesperada: %+v", r)
	}
	// El razonamiento y su firma deben conservarse para el turno siguiente.
	if !strings.Contains(string(r.Crudo), `"signature":"abc"`) {
		t.Error("se perdió el contenido original")
	}
	if !json.Valid([]byte(recibido)) || !strings.Contains(recibido, `"effort":"low"`) {
		t.Errorf("petición inesperada: %s", recibido)
	}
}
