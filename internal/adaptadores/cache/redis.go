// Package cache implementa asistente.Cache con Redis.
package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	cliente  *redis.Client
	duracion time.Duration
}

// Nuevo recibe una URL como redis://localhost:6379 y cuánto vive cada respuesta.
func Nuevo(url string, duracion time.Duration) (*Redis, error) {
	opciones, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("CACHE_URL: %w", err)
	}
	// Si Redis no contesta rápido, conviene preguntarle al modelo.
	opciones.DialTimeout, opciones.ReadTimeout, opciones.WriteTimeout = time.Second, time.Second, time.Second
	return &Redis{cliente: redis.NewClient(opciones), duracion: duracion}, nil
}

func (r *Redis) Leer(ctx context.Context, clave string) (string, bool) {
	valor, err := r.cliente.Get(ctx, clave).Result()
	if errors.Is(err, redis.Nil) {
		return "", false
	}
	if err != nil {
		slog.Warn("caché no disponible", "error", err)
		return "", false
	}
	return valor, true
}

func (r *Redis) Guardar(ctx context.Context, clave, valor string) {
	if err := r.cliente.Set(ctx, clave, valor, r.duracion).Err(); err != nil {
		slog.Warn("no se guardó en la caché", "error", err)
	}
}

func (r *Redis) Cerrar() error { return r.cliente.Close() }
