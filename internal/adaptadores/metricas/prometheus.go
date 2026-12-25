// Package metricas implementa asistente.Metricas con Prometheus.
package metricas

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Prometheus struct {
	bloqueos     *prometheus.CounterVec
	consultas    *prometheus.CounterVec
	retraso      prometheus.Histogram
	tokens       prometheus.Counter
	herramientas *prometheus.CounterVec
	enCurso      prometheus.Gauge
	cache        *prometheus.CounterVec
}

// Nuevo crea y registra las métricas. Se llama una sola vez, al arrancar.
// proveedor permite comparar Claude con un modelo local.
func Nuevo(proveedor string) *Prometheus {
	comunes := prometheus.Labels{"proveedor": proveedor}
	contador := func(nombre, ayuda string, etiquetas ...string) *prometheus.CounterVec {
		return prometheus.NewCounterVec(prometheus.CounterOpts{Name: nombre, Help: ayuda, ConstLabels: comunes}, etiquetas)
	}
	p := &Prometheus{
		bloqueos:  contador("asistente_bloqueos_total", "Mensajes bloqueados", "motivo"),
		consultas: contador("asistente_consultas_total", "Consultas atendidas", "ruta", "resultado"),
		retraso: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name: "asistente_respuesta_segundos", Help: "Tiempo en responder un mensaje con el modelo", ConstLabels: comunes,
			// Rangos amplios: un modelo local puede tardar minutos.
			Buckets: []float64{1, 5, 15, 30, 60, 120, 300},
		}),
		tokens: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "asistente_tokens_total", Help: "Tokens usados", ConstLabels: comunes}),
		herramientas: contador("asistente_herramientas_total", "Llamadas a herramientas", "herramienta"),
		enCurso: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "asistente_consultas_en_curso", Help: "Consultas procesándose ahora", ConstLabels: comunes}),
		cache: contador("asistente_cache_total", "Búsquedas en la caché", "resultado"),
	}
	prometheus.MustRegister(p.bloqueos, p.consultas, p.retraso, p.tokens, p.herramientas, p.enCurso, p.cache)
	p.cache.WithLabelValues("acierto")
	p.cache.WithLabelValues("fallo")

	// Las series empiezan en 0: si nacieran con el primer evento, increase() no lo contaría.
	for _, motivo := range []string{"vacio", "muy_largo", "inyeccion"} {
		p.bloqueos.WithLabelValues(motivo)
	}
	for _, ruta := range []string{"catalogo", "pedidos"} {
		for _, resultado := range []string{"respondida", "derivada", "pedido", "error"} {
			p.consultas.WithLabelValues(ruta, resultado)
		}
	}
	return p
}

// Handler publica las métricas para que Prometheus las lea.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.Handler())
	return mux
}

func (p *Prometheus) Bloqueo(motivo string) { p.bloqueos.WithLabelValues(motivo).Inc() }

func (p *Prometheus) Consulta(ruta, resultado string) {
	p.consultas.WithLabelValues(ruta, resultado).Inc()
}

func (p *Prometheus) Retraso(duracion time.Duration) { p.retraso.Observe(duracion.Seconds()) }

func (p *Prometheus) Tokens(cantidad int) { p.tokens.Add(float64(max(cantidad, 0))) }

func (p *Prometheus) Herramienta(nombre string) { p.herramientas.WithLabelValues(nombre).Inc() }

func (p *Prometheus) EnCurso(cambio int) { p.enCurso.Add(float64(cambio)) }

func (p *Prometheus) Cache(acierto bool) {
	resultado := "fallo"
	if acierto {
		resultado = "acierto"
	}
	p.cache.WithLabelValues(resultado).Inc()
}
