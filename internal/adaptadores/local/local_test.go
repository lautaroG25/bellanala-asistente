package local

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

func TestGenerarConHerramienta(t *testing.T) {
	var recibido []string
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		recibido = append(recibido, string(cuerpo))
		_, _ = w.Write([]byte(`{"usage":{"total_tokens":7},"choices":[{"finish_reason":"tool_calls",
			"message":{"role":"assistant","content":null,"tool_calls":[
			{"id":"t1","type":"function","function":{"name":"ver_producto","arguments":"{\"id\":\"manta\"}"}}]}}]}`))
	}))
	defer servidor.Close()
	cliente := Nuevo(servidor.URL+"/v1", "modelo")
	mensajes := []asistente.Mensaje{{Rol: asistente.Usuario, Texto: "hola"}}

	r, err := cliente.Generar(context.Background(), "sistema", mensajes, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Tokens != 7 || len(r.Llamadas) != 1 || !json.Valid(r.Llamadas[0].Argumentos) {
		t.Fatalf("respuesta inesperada: %+v", r)
	}

	// En el turno siguiente se devuelven la llamada y su resultado.
	mensajes = append(mensajes, asistente.Mensaje{Rol: asistente.Asistente, Crudo: r.Crudo},
		asistente.Mensaje{Rol: asistente.Usuario, Resultados: []asistente.ResultadoHerramienta{{ID: "t1", Contenido: "{}"}}})
	if _, err := cliente.Generar(context.Background(), "sistema", mensajes, nil); err != nil {
		t.Fatal(err)
	}
	for _, quiero := range []string{`"tool_calls"`, `"role":"tool"`, `"tool_call_id":"t1"`} {
		if !strings.Contains(recibido[1], quiero) {
			t.Errorf("falta %s en %s", quiero, recibido[1])
		}
	}
}

func TestHerramientaSinParametrosLlevaProperties(t *testing.T) {
	datos, err := json.Marshal(conPropiedades(map[string]any{"type": "object"}))
	if err != nil || !strings.Contains(string(datos), `"properties":{}`) {
		t.Errorf("esquema inesperado: %s %v", datos, err)
	}
}
