// Command evaluar mide la calidad del asistente con los casos de data/evals.
//
//	go run ./cmd/evaluar                    todo
//	go run ./cmd/evaluar -solo busqueda     solo el top 5 (rápido)
//	go run ./cmd/evaluar -solo respuestas   solo el chat (necesita la app levantada)
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/embeddings"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/postgres"
	"github.com/lautaroG25/bellanala-asistente/internal/adaptadores/qdrant"
	"github.com/lautaroG25/bellanala-asistente/internal/asistente"
	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
	"github.com/lautaroG25/bellanala-asistente/internal/evaluacion"
	"github.com/lautaroG25/bellanala-asistente/internal/similares"
)

const carpeta = "evals/resultados"

// Informe es lo que se guarda para comparar una corrida con la siguiente.
type Informe struct {
	Fecha      time.Time            `json:"fecha"`
	Modelo     string               `json:"modelo"`
	Embeddings string               `json:"embeddings"`
	Busqueda   *evaluacion.Busqueda `json:"busqueda,omitempty"`
	Respuestas *Respuestas          `json:"respuestas,omitempty"`
}

type Respuestas struct {
	Aprobadas float64  `json:"aprobadas"` // %
	Segundos  float64  `json:"segundos"`  // promedio por pregunta
	Fallidas  []string `json:"fallidas"`
}

func main() {
	rutaCasos := flag.String("casos", "data/evals/casos.json", "archivo de casos")
	app := flag.String("url", "http://localhost:8080", "dirección de la aplicación")
	solo := flag.String("solo", "", "busqueda o respuestas; vacío corre todo")
	flag.Parse()
	if err := ejecutar(context.Background(), *rutaCasos, *app, *solo); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func ejecutar(ctx context.Context, rutaCasos, app, solo string) error {
	if solo != "" && solo != "busqueda" && solo != "respuestas" {
		return fmt.Errorf("-solo debe ser busqueda o respuestas")
	}
	cargarEnv(".env")
	casos, err := evaluacion.Cargar(rutaCasos)
	if err != nil {
		return err
	}
	informe := Informe{Fecha: time.Now(), Modelo: os.Getenv("LLM_MODEL"), Embeddings: os.Getenv("EMBEDDINGS_MODELO")}
	if os.Getenv("LLM_PROVEEDOR") == "local" {
		informe.Modelo = os.Getenv("LLM_MODEL_LOCAL")
	}

	if solo != "respuestas" {
		if informe.Busqueda, err = evaluarBusqueda(ctx, casos.Busqueda); err != nil {
			return err
		}
	}
	if solo != "busqueda" {
		informe.Respuestas = evaluarRespuestas(ctx, app, casos.Respuestas)
	}
	return guardarYComparar(informe)
}

func evaluarBusqueda(ctx context.Context, casos []evaluacion.CasoBusqueda) (*evaluacion.Busqueda, error) {
	modelo := os.Getenv("EMBEDDINGS_MODELO")
	if modelo == "" {
		return nil, errors.New("falta EMBEDDINGS_MODELO en .env")
	}
	base := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort("127.0.0.1", entorno("POSTGRES_PORT", "5433")),
		Path:   os.Getenv("POSTGRES_DB"),
	}
	pool, err := pgxpool.New(ctx, base.String())
	if err != nil {
		return nil, fmt.Errorf("base de datos: %w", err)
	}
	defer pool.Close()

	// Fuera de Docker, la máquina es localhost.
	direccion := strings.Replace(entorno("EMBEDDINGS_URL", "http://localhost:1234/v1"), "host.docker.internal", "localhost", 1)
	buscador := similares.NuevoServicio(catalogo.NuevoServicio(postgres.Nuevo(pool)), embeddings.Nuevo(direccion, modelo))

	// Se mide con la misma base vectorial que la aplicación.
	if direccion := entorno("QDRANT_URL", "http://localhost:6333"); direccion != "memoria" {
		buscador.UsarAlmacen(qdrant.Nuevo(strings.Replace(direccion, "//qdrant:", "//localhost:", 1)), modelo)
	}

	fmt.Println("Top 5")
	posiciones := []int{}
	for _, c := range casos {
		parecidos, err := buscador.Buscar(ctx, c.Consulta)
		if err != nil {
			return nil, err
		}
		ids := []string{}
		for _, p := range parecidos {
			ids = append(ids, p.Producto.ID)
		}
		pos := evaluacion.Posicion(ids, c.Esperados)
		posiciones = append(posiciones, pos)
		if pos == 0 {
			fmt.Printf("  FALLA  %s -> %s\n", c.Consulta, strings.Join(ids, ", "))
		} else {
			fmt.Printf("  puesto %d  %s\n", pos, c.Consulta)
		}
	}
	r := evaluacion.ResumirBusqueda(posiciones)
	return &r, nil
}

func evaluarRespuestas(ctx context.Context, app string, casos []evaluacion.CasoRespuesta) *Respuestas {
	cliente := &http.Client{Timeout: 10 * time.Minute}
	res := &Respuestas{Fallidas: []string{}}
	fmt.Println("Respuestas")
	for _, c := range casos {
		inicio := time.Now()
		contestacion, err := preguntar(ctx, cliente, app, c.Mensaje)
		segundos := time.Since(inicio).Seconds()
		res.Segundos += segundos / float64(len(casos))

		fallos := []string{}
		if err != nil {
			fallos = append(fallos, err.Error())
		} else {
			fallos = evaluacion.Revisar(c, contestacion)
		}
		if len(fallos) == 0 {
			res.Aprobadas += 100 / float64(len(casos))
			fmt.Printf("  OK     %s (%.0f s)\n", c.Nombre, segundos)
			continue
		}
		res.Fallidas = append(res.Fallidas, c.Nombre)
		fmt.Printf("  FALLA  %s (%.0f s): %s\n", c.Nombre, segundos, strings.Join(fallos, "; "))
		fmt.Printf("         respondió: %.200q\n", contestacion.Texto)
	}
	return res
}

func preguntar(ctx context.Context, cliente *http.Client, app, mensaje string) (asistente.Contestacion, error) {
	var contestacion asistente.Contestacion
	// Sin caché: se quiere medir al modelo, no una respuesta guardada.
	cuerpo, err := json.Marshal(asistente.Consulta{Mensaje: mensaje, SinCache: true})
	if err != nil {
		return contestacion, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, app+"/api/chat", bytes.NewReader(cuerpo))
	if err != nil {
		return contestacion, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := cliente.Do(req)
	if err != nil {
		return contestacion, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return contestacion, fmt.Errorf("la aplicación respondió %d", res.StatusCode)
	}
	return contestacion, json.NewDecoder(res.Body).Decode(&contestacion)
}

func guardarYComparar(informe Informe) error {
	if err := os.MkdirAll(carpeta, 0o755); err != nil {
		return err
	}
	anteriores, err := filepath.Glob(carpeta + "/*.json")
	if err != nil {
		return err
	}
	slices.Sort(anteriores)
	// Cada métrica se compara con la última corrida que la midió.
	var busqueda *evaluacion.Busqueda
	var respuestas *Respuestas
	for _, ruta := range anteriores {
		var previo Informe
		datos, err := os.ReadFile(ruta)
		if err != nil || json.Unmarshal(datos, &previo) != nil {
			continue
		}
		if previo.Busqueda != nil {
			busqueda = previo.Busqueda
		}
		if previo.Respuestas != nil {
			respuestas = previo.Respuestas
		}
	}

	fmt.Printf("\nModelo: %s | Embeddings: %s\n", informe.Modelo, informe.Embeddings)
	if b := informe.Busqueda; b != nil {
		a := evaluacion.Busqueda{}
		if busqueda != nil {
			a = *busqueda
		}
		linea("Acierto en top 5 (%)", b.AciertoTop5, a.AciertoTop5, busqueda != nil)
		linea("Acierto en el puesto 1 (%)", b.AciertoTop1, a.AciertoTop1, busqueda != nil)
		linea("MRR (0 a 1)", b.MRR, a.MRR, busqueda != nil)
	}
	if r := informe.Respuestas; r != nil {
		a := Respuestas{}
		if respuestas != nil {
			a = *respuestas
		}
		linea("Respuestas aprobadas (%)", r.Aprobadas, a.Aprobadas, respuestas != nil)
		linea("Segundos por respuesta", r.Segundos, a.Segundos, respuestas != nil)
	}

	datos, err := json.MarshalIndent(informe, "", "  ")
	if err != nil {
		return err
	}
	ruta := filepath.Join(carpeta, informe.Fecha.Format("20060102-150405")+".json")
	fmt.Println("Guardado en", ruta)
	return os.WriteFile(ruta, datos, 0o644)
}

func linea(nombre string, valor, anterior float64, hayAnterior bool) {
	cambio := ""
	if hayAnterior {
		cambio = fmt.Sprintf("  (%+.2f)", valor-anterior)
	}
	fmt.Printf("  %-28s %6.2f%s\n", nombre, valor, cambio)
}

// cargarEnv lee el .env sin pisar lo que ya esté definido.
func cargarEnv(ruta string) {
	archivo, err := os.Open(ruta)
	if err != nil {
		return
	}
	defer archivo.Close()
	for lineas := bufio.NewScanner(archivo); lineas.Scan(); {
		nombre, valor, ok := strings.Cut(strings.TrimSpace(lineas.Text()), "=")
		if ok && !strings.HasPrefix(nombre, "#") && os.Getenv(nombre) == "" {
			os.Setenv(nombre, strings.Trim(valor, `"'`))
		}
	}
}

func entorno(nombre, porDefecto string) string {
	if v := os.Getenv(nombre); v != "" {
		return v
	}
	return porDefecto
}
