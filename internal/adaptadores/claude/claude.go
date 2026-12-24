// Package claude implementa asistente.LLM con la Messages API de Anthropic.
package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
)

const URL = "https://api.anthropic.com/v1/messages"

type Cliente struct {
	clave, modelo, url string
	http               *http.Client
}

func Nuevo(clave, modelo, url string) *Cliente {
	return &Cliente{clave: clave, modelo: modelo, url: url, http: &http.Client{Timeout: 60 * time.Second}}
}

type mensaje struct {
	Role    asistente.Rol `json:"role"`
	Content any           `json:"content"`
}

type herramienta struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema any    `json:"input_schema"`
}

type peticion struct {
	Model        string            `json:"model"`
	MaxTokens    int               `json:"max_tokens"`
	System       string            `json:"system"`
	Messages     []mensaje         `json:"messages"`
	Tools        []herramienta     `json:"tools,omitempty"`
	OutputConfig map[string]string `json:"output_config"`
}

type bloque struct {
	Type  string          `json:"type"`
	Text  string          `json:"text"`
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

type respuesta struct {
	Content    json.RawMessage `json:"content"`
	StopReason string          `json:"stop_reason"`
	Usage      struct {
		Input         int `json:"input_tokens"`
		Output        int `json:"output_tokens"`
		CacheCreation int `json:"cache_creation_input_tokens"`
		CacheRead     int `json:"cache_read_input_tokens"`
	} `json:"usage"`
}

func (c *Cliente) Generar(ctx context.Context, sistema string, mensajes []asistente.Mensaje, herramientas []asistente.Herramienta) (asistente.Respuesta, error) {
	p := peticion{
		Model: c.modelo, MaxTokens: 2048, System: sistema,
		// Poco esfuerzo: son consultas simples y así se gastan menos tokens.
		OutputConfig: map[string]string{"effort": "low"},
	}
	for _, m := range mensajes {
		p.Messages = append(p.Messages, convertir(m))
	}
	for _, h := range herramientas {
		p.Tools = append(p.Tools, herramienta{Name: h.Nombre, Description: h.Descripcion, InputSchema: h.Esquema})
	}

	cuerpo, err := json.Marshal(p)
	if err != nil {
		return asistente.Respuesta{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(cuerpo))
	if err != nil {
		return asistente.Respuesta{}, err
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("x-api-key", c.clave)
	req.Header.Set("anthropic-version", "2023-06-01")

	res, err := c.http.Do(req)
	if err != nil {
		return asistente.Respuesta{}, err
	}
	defer res.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return asistente.Respuesta{}, err
	}
	if res.StatusCode != http.StatusOK {
		return asistente.Respuesta{}, fmt.Errorf("Claude respondió %d: %.500s", res.StatusCode, datos)
	}
	var r respuesta
	if err := json.Unmarshal(datos, &r); err != nil {
		return asistente.Respuesta{}, fmt.Errorf("respuesta de Claude ilegible: %w", err)
	}
	var bloques []bloque
	if err := json.Unmarshal(r.Content, &bloques); err != nil {
		return asistente.Respuesta{}, fmt.Errorf("contenido de Claude ilegible: %w", err)
	}

	salida := asistente.Respuesta{
		// Crudo conserva todo (incluido el razonamiento), que la API exige devolver tal cual.
		Crudo:  r.Content,
		Tokens: r.Usage.Input + r.Usage.Output + r.Usage.CacheCreation + r.Usage.CacheRead,
	}
	var texto strings.Builder
	for _, b := range bloques {
		switch b.Type {
		case "text":
			texto.WriteString(b.Text)
		case "tool_use":
			// Una llamada cortada por max_tokens no se ejecuta.
			if r.StopReason == "tool_use" {
				salida.Llamadas = append(salida.Llamadas, asistente.Llamada{ID: b.ID, Nombre: b.Name, Argumentos: b.Input})
			}
		}
	}
	salida.Texto = texto.String()
	return salida, nil
}

func convertir(m asistente.Mensaje) mensaje {
	switch {
	case m.Crudo != nil:
		return mensaje{Role: m.Rol, Content: m.Crudo}
	case len(m.Resultados) > 0:
		bloques := []map[string]any{}
		for _, r := range m.Resultados {
			bloques = append(bloques, map[string]any{
				"type": "tool_result", "tool_use_id": r.ID, "content": r.Contenido, "is_error": r.EsError,
			})
		}
		return mensaje{Role: m.Rol, Content: bloques}
	default:
		return mensaje{Role: m.Rol, Content: m.Texto}
	}
}
