// Package web expone el asistente por HTTP y sirve el chat.
package web

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"

	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
)

type Asistente interface {
	Responder(ctx context.Context, c asistente.Consulta) (asistente.Contestacion, error)
}

func Nuevo(a Asistente, estaticos fs.FS, whatsapp string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(estaticos))
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, _ *http.Request) { responder(w, 200, map[string]string{"estado": "ok"}) })
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, _ *http.Request) {
		responder(w, 200, map[string]string{"whatsapp": whatsapp})
	})
	mux.HandleFunc("POST /api/chat", func(w http.ResponseWriter, r *http.Request) {
		// Exigir JSON impide que un formulario de otra web gaste tus tokens.
		if tipo, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); tipo != "application/json" {
			responder(w, http.StatusUnsupportedMediaType, map[string]string{"error": "se espera JSON"})
			return
		}
		var consulta asistente.Consulta
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&consulta); err != nil {
			responder(w, http.StatusBadRequest, map[string]string{"error": "petición inválida"})
			return
		}
		res, err := a.Responder(r.Context(), consulta)
		if err != nil {
			// No se registra el mensaje del cliente, solo el error.
			slog.Error("no se pudo responder", "error", err)
			responder(w, http.StatusBadGateway, map[string]string{"error": "No pude responder ahora. Escribinos por WhatsApp."})
			return
		}
		slog.Info("consulta", "ruta", res.Ruta, "bloqueo", res.Bloqueo, "pedido", res.Pedido != nil)
		responder(w, 200, res)
	})
	return cabeceras(mux)
}

func cabeceras(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		siguiente.ServeHTTP(w, r)
	})
}

func responder(w http.ResponseWriter, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		slog.Error("no se pudo escribir la respuesta", "error", err)
	}
}
