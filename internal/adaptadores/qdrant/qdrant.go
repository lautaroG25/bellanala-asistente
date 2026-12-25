// Package qdrant implementa similares.Almacen con la base vectorial Qdrant.
package qdrant

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/lautaroG25/bellanala-asistente/internal/similares"
)

const prefijo = "productos_"

type Cliente struct {
	url  string
	http *http.Client
}

// Nuevo recibe la URL base, por ejemplo http://localhost:6333
func Nuevo(url string) *Cliente {
	return &Cliente{url: strings.TrimRight(url, "/"), http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Cliente) Cargado(ctx context.Context, version string, cantidad int) (bool, error) {
	var r struct {
		Result struct {
			Puntos int `json:"points_count"`
		} `json:"result"`
	}
	estado, err := c.pedir(ctx, http.MethodGet, "/collections/"+prefijo+version, nil, &r)
	if estado == http.StatusNotFound {
		return false, nil
	}
	return err == nil && r.Result.Puntos == cantidad, err
}

func (c *Cliente) Cargar(ctx context.Context, version string, ids []string, vectores [][]float64) error {
	if len(ids) == 0 || len(ids) != len(vectores) {
		return fmt.Errorf("qdrant: %d ids y %d vectores", len(ids), len(vectores))
	}
	ruta := "/collections/" + prefijo + version
	// Si quedó a medias de una carga anterior, se empieza de nuevo.
	if estado, err := c.pedir(ctx, http.MethodDelete, ruta, nil, nil); err != nil && estado != http.StatusNotFound {
		return err
	}
	coleccion := map[string]any{"vectors": map[string]any{"size": len(vectores[0]), "distance": "Cosine"}}
	if _, err := c.pedir(ctx, http.MethodPut, ruta, coleccion, nil); err != nil {
		return err
	}
	puntos := make([]map[string]any, len(ids))
	for i, id := range ids {
		// Qdrant pide ids numéricos o UUID: el id del producto va en el payload.
		puntos[i] = map[string]any{"id": i + 1, "vector": vectores[i], "payload": map[string]string{"producto_id": id}}
	}
	if _, err := c.pedir(ctx, http.MethodPut, ruta+"/points?wait=true", map[string]any{"points": puntos}, nil); err != nil {
		return err
	}
	return c.borrarViejas(ctx, prefijo+version)
}

func (c *Cliente) Buscar(ctx context.Context, version string, vector []float64, limite int) ([]similares.Coincidencia, error) {
	var r struct {
		Result struct {
			Points []struct {
				Score   float64 `json:"score"`
				Payload struct {
					ProductoID string `json:"producto_id"`
				} `json:"payload"`
			} `json:"points"`
		} `json:"result"`
	}
	consulta := map[string]any{"query": vector, "limit": limite, "with_payload": true}
	if _, err := c.pedir(ctx, http.MethodPost, "/collections/"+prefijo+version+"/points/query", consulta, &r); err != nil {
		return nil, err
	}
	res := make([]similares.Coincidencia, len(r.Result.Points))
	for i, p := range r.Result.Points {
		res[i] = similares.Coincidencia{ID: p.Payload.ProductoID, Similitud: p.Score}
	}
	return res, nil
}

// borrarViejas quita las colecciones de versiones anteriores del catálogo.
func (c *Cliente) borrarViejas(ctx context.Context, actual string) error {
	var r struct {
		Result struct {
			Collections []struct {
				Name string `json:"name"`
			} `json:"collections"`
		} `json:"result"`
	}
	if _, err := c.pedir(ctx, http.MethodGet, "/collections", nil, &r); err != nil {
		return err
	}
	for _, col := range r.Result.Collections {
		if col.Name != actual && strings.HasPrefix(col.Name, prefijo) {
			if _, err := c.pedir(ctx, http.MethodDelete, "/collections/"+col.Name, nil, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Cliente) pedir(ctx context.Context, metodo, ruta string, cuerpo, salida any) (int, error) {
	var lector io.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, err
		}
		lector = bytes.NewReader(datos)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, c.url+ruta, lector)
	if err != nil {
		return 0, err
	}
	req.Header.Set("content-type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("qdrant (¿está encendido?): %w", err)
	}
	defer res.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return res.StatusCode, err
	}
	if res.StatusCode != http.StatusOK {
		return res.StatusCode, fmt.Errorf("qdrant respondió %d: %.300s", res.StatusCode, datos)
	}
	if salida != nil {
		return res.StatusCode, json.Unmarshal(datos, salida)
	}
	return res.StatusCode, nil
}
