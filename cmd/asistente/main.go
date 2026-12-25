// Command asistente arma las piezas: aquí se elige cada adaptador.
//
//	asistente      chat web
//	asistente mcp  solo el servidor MCP por stdio
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/cache"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/claude"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/embeddings"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/local"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/mcp"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/metricas"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/postgres"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/qdrant"
	servidorweb "github.com/lautaroG25/bellanala-asistente/internal/adaptadores/web"
	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
	"github.com/lautaroG25/bellanala-asistente/internal/pedidos"
	"github.com/lautaroG25/bellanala-asistente/internal/similares"
	"github.com/lautaroG25/bellanala-asistente/web"
)

func main() {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	if err := ejecutar(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("el asistente se detuvo", "error", err)
		os.Exit(1)
	}
}

func ejecutar(ctx context.Context) error {
	base := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort(entorno("POSTGRES_HOST", "127.0.0.1"), entorno("POSTGRES_PORT", "5433")),
		Path:   os.Getenv("POSTGRES_DB"),
	}
	pool, err := pgxpool.New(ctx, base.String())
	if err != nil {
		return fmt.Errorf("base de datos: %w", err)
	}
	defer pool.Close()

	catalogoSvc := catalogo.NuevoServicio(postgres.Nuevo(pool))
	servidorMCP := mcp.NuevoServidor(catalogoSvc, pedidos.NuevoServicio(catalogoSvc))
	var buscador *similares.Servicio
	// Sin EMBEDDINGS_MODELO el asistente funciona igual, sin la búsqueda por significado.
	if nombre := os.Getenv("EMBEDDINGS_MODELO"); nombre != "" {
		embedder := embeddings.Nuevo(entorno("EMBEDDINGS_URL", "http://localhost:1234/v1"), nombre)
		buscador = similares.NuevoServicio(catalogoSvc, embedder)
		// Sin QDRANT_URL los vectores quedan en memoria.
		if direccion := os.Getenv("QDRANT_URL"); direccion != "" {
			buscador.UsarAlmacen(qdrant.Nuevo(direccion), nombre)
		}
		mcp.AgregarSimilares(servidorMCP, buscador)
	}
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		return servidorMCP.Run(ctx, &sdk.StdioTransport{})
	}

	limite, err := strconv.Atoi(entorno("LLM_LIMITE_DIARIO_TOKENS", "100000"))
	if err != nil {
		return fmt.Errorf("LLM_LIMITE_DIARIO_TOKENS: %w", err)
	}
	modelo, limite, err := elegirModelo(limite)
	if err != nil {
		return err
	}
	politicas, err := os.ReadFile(entorno("POLITICAS", "data/politicas/compra.md"))
	if err != nil {
		return fmt.Errorf("condiciones de compra: %w", err)
	}
	herramientas, err := mcp.Conectar(ctx, servidorMCP)
	if err != nil {
		return err
	}

	medidas := metricas.Nuevo(entorno("LLM_PROVEEDOR", "claude"))
	servicio := asistente.NuevoServicio(
		modelo, herramientas, asistente.NuevoPresupuesto(limite), string(politicas), medidas)

	if buscador != nil && entorno("RAG", "no") == "si" {
		servicio.ConRAG(buscador)
	}

	// Sin CACHE_URL no hay caché.
	if direccion := os.Getenv("CACHE_URL"); direccion != "" {
		duracion, err := time.ParseDuration(entorno("CACHE_DURACION", "1h"))
		if err != nil {
			return fmt.Errorf("CACHE_DURACION: %w", err)
		}
		redis, err := cache.Nuevo(direccion, duracion)
		if err != nil {
			return err
		}
		defer redis.Cerrar()
		version := strings.Join([]string{os.Getenv("LLM_PROVEEDOR"), os.Getenv("LLM_MODEL"),
			os.Getenv("LLM_MODEL_LOCAL"), os.Getenv("EMBEDDINGS_MODELO")}, "|")
		servicio.ConCache(redis, version)
	}

	servidor := &http.Server{
		Addr:              entorno("DIRECCION", "127.0.0.1:8080"),
		Handler:           servidorweb.Nuevo(servicio, web.Archivos, entorno("WHATSAPP_NUMERO", "5491141596560")),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Minute, // los modelos locales son lentos
	}
	// Las métricas van en otro puerto, que no se publica fuera de Docker.
	servidorMetricas := &http.Server{
		Addr:              entorno("METRICAS_DIRECCION", "127.0.0.1:9091"),
		Handler:           metricas.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		if err := servidorMetricas.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("no se publican las métricas", "error", err)
		}
	}()
	go func() {
		<-ctx.Done()
		_ = servidorMetricas.Close()
		limiteCierre, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()
		_ = servidor.Shutdown(limiteCierre)
	}()
	slog.Info("asistente escuchando", "direccion", servidor.Addr)
	if err := servidor.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// elegirModelo es el único lugar que sabe qué proveedores existen.
func elegirModelo(limite int) (asistente.LLM, int, error) {
	switch proveedor := entorno("LLM_PROVEEDOR", "claude"); proveedor {
	case "claude":
		clave := os.Getenv("ANTHROPIC_API_KEY")
		if clave == "" {
			return nil, 0, errors.New("falta ANTHROPIC_API_KEY en el archivo .env")
		}
		return claude.Nuevo(clave, entorno("LLM_MODEL", "claude-haiku-5-5"), claude.URL), limite, nil
	case "local":
		nombre := os.Getenv("LLM_MODEL_LOCAL")
		if nombre == "" {
			return nil, 0, errors.New("falta LLM_MODEL_LOCAL en el archivo .env")
		}
		// El modelo local es gratis: no tiene límite diario.
		return local.Nuevo(entorno("LLM_URL", "http://localhost:1234/v1"), nombre), math.MaxInt, nil
	default:
		return nil, 0, fmt.Errorf("LLM_PROVEEDOR desconocido: %q (usa claude o local)", proveedor)
	}
}

func entorno(nombre, porDefecto string) string {
	if v := os.Getenv(nombre); v != "" {
		return v
	}
	return porDefecto
}
