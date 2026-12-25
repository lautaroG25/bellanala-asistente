// Package embeddings implementa similares.Embedder contra una API compatible con OpenAI,
// como la de LM Studio.
package embeddings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Cliente struct {
	url, modelo string
	http        *http.Client
}

// Nuevo recibe la URL base, por ejemplo http://localhost:1234/v1
func Nuevo(url, modelo string) *Cliente {
	return &Cliente{
		url:    strings.TrimRight(url, "/") + "/embeddings",
		modelo: modelo,
		http:   &http.Client{Timeout: 2 * time.Minute},
	}
}

func (c *Cliente) Embeber(ctx context.Context, textos []string) ([][]float64, error) {
	cuerpo, err := json.Marshal(map[string]any{"model": c.modelo, "input": textos})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(cuerpo))
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("modelo de embeddings (¿está encendido el servidor?): %w", err)
	}
	defer res.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("el modelo de embeddings respondió %d: %.500s", res.StatusCode, datos)
	}
	var r struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(datos, &r); err != nil || len(r.Data) != len(textos) {
		return nil, fmt.Errorf("respuesta de embeddings ilegible: %.500s", datos)
	}
	vectores := make([][]float64, len(textos))
	for _, d := range r.Data {
		if d.Index < 0 || d.Index >= len(textos) || len(d.Embedding) == 0 || vectores[d.Index] != nil {
			return nil, fmt.Errorf("respuesta de embeddings incompleta")
		}
		vectores[d.Index] = d.Embedding
	}
	return vectores, nil
}
