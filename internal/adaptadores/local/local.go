// Package local implementa asistente.LLM contra un servidor compatible con la API de OpenAI,
// como LM Studio u Ollama. El modelo corre en tu equipo y no gasta créditos.
package local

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

type Cliente struct {
	url, modelo string
	http        *http.Client
}

// Nuevo recibe la URL base, por ejemplo http://localhost:1234/v1
func Nuevo(url, modelo string) *Cliente {
	return &Cliente{
		url:    strings.TrimRight(url, "/") + "/chat/completions",
		modelo: modelo,
		// Un modelo local puede tardar mucho más que una API.
		http: &http.Client{Timeout: 5 * time.Minute},
	}
}

type funcion struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
	Arguments   string `json:"arguments,omitempty"`
}

type llamada struct {
	ID       string  `json:"id"`
	Type     string  `json:"type"`
	Function funcion `json:"function"`
}

type mensaje struct {
	Role       string    `json:"role"`
	Content    string    `json:"content"`
	ToolCalls  []llamada `json:"tool_calls,omitempty"`
	ToolCallID string    `json:"tool_call_id,omitempty"`
}

type herramienta struct {
	Type     string  `json:"type"`
	Function funcion `json:"function"`
}

type peticion struct {
	Model       string        `json:"model"`
	Messages    []any         `json:"messages"`
	Tools       []herramienta `json:"tools,omitempty"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
}

func (c *Cliente) Generar(ctx context.Context, sistema string, mensajes []asistente.Mensaje, herramientas []asistente.Herramienta) (asistente.Respuesta, error) {
	p := peticion{Model: c.modelo, MaxTokens: 2048, Temperature: 0.2}
	p.Messages = append(p.Messages, mensaje{Role: "system", Content: sistema})
	for _, m := range mensajes {
		switch {
		case m.Crudo != nil:
			p.Messages = append(p.Messages, m.Crudo)
		case len(m.Resultados) > 0:
			// En este formato cada resultado es un mensaje aparte.
			for _, r := range m.Resultados {
				p.Messages = append(p.Messages, mensaje{Role: "tool", ToolCallID: r.ID, Content: r.Contenido})
			}
		default:
			p.Messages = append(p.Messages, mensaje{Role: string(m.Rol), Content: m.Texto})
		}
	}
	for _, h := range herramientas {
		p.Tools = append(p.Tools, herramienta{Type: "function",
			Function: funcion{Name: h.Nombre, Description: h.Descripcion, Parameters: conPropiedades(h.Esquema)}})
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
	res, err := c.http.Do(req)
	if err != nil {
		return asistente.Respuesta{}, fmt.Errorf("modelo local (¿está encendido el servidor?): %w", err)
	}
	defer res.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return asistente.Respuesta{}, err
	}
	if res.StatusCode != http.StatusOK {
		return asistente.Respuesta{}, fmt.Errorf("el modelo local respondió %d: %.500s", res.StatusCode, datos)
	}
	var r struct {
		Choices []struct {
			Message mensaje `json:"message"`
			Finish  string  `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			Total int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(datos, &r); err != nil || len(r.Choices) == 0 {
		return asistente.Respuesta{}, fmt.Errorf("respuesta del modelo local ilegible: %.500s", datos)
	}

	m := r.Choices[0].Message
	salida := asistente.Respuesta{Texto: m.Content, Tokens: r.Usage.Total}
	// Una llamada cortada por falta de espacio no se ejecuta.
	if r.Choices[0].Finish == "length" {
		return salida, nil
	}
	for i, ll := range m.ToolCalls {
		if ll.ID == "" {
			m.ToolCalls[i].ID = fmt.Sprintf("llamada-%d", i)
		}
		m.ToolCalls[i].Type = "function"
		args := strings.TrimSpace(ll.Function.Arguments)
		if args == "" {
			args = "{}"
		}
		salida.Llamadas = append(salida.Llamadas, asistente.Llamada{
			ID: m.ToolCalls[i].ID, Nombre: ll.Function.Name, Argumentos: json.RawMessage(args)})
	}
	if len(salida.Llamadas) > 0 {
		m.Role = "assistant"
		if salida.Crudo, err = json.Marshal(m); err != nil {
			return asistente.Respuesta{}, err
		}
	}
	return salida, nil
}

// conPropiedades completa el esquema de las herramientas sin parámetros:
// LM Studio rechaza un objeto que no traiga "properties".
func conPropiedades(esquema any) any {
	datos, err := json.Marshal(esquema)
	if err != nil {
		return esquema
	}
	var objeto map[string]any
	if err := json.Unmarshal(datos, &objeto); err != nil || objeto == nil {
		return esquema
	}
	if objeto["properties"] == nil {
		objeto["properties"] = map[string]any{}
	}
	return objeto
}
