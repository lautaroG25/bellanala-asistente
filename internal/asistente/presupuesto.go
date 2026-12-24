package asistente

import (
	"sync"
	"time"
)

// Presupuesto corta las llamadas al modelo al superar el límite diario de tokens.
// Vive en memoria: se reinicia con la aplicación (más adelante irá en Redis).
type Presupuesto struct {
	mu     sync.Mutex
	limite int
	usado  int
	dia    string
	ahora  func() time.Time
}

func NuevoPresupuesto(limite int) *Presupuesto {
	return &Presupuesto{limite: limite, ahora: time.Now}
}

func (p *Presupuesto) renovar() {
	if hoy := p.ahora().UTC().Format(time.DateOnly); hoy != p.dia {
		p.dia, p.usado = hoy, 0
	}
}

func (p *Presupuesto) Disponible() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.renovar()
	return p.usado < p.limite
}

func (p *Presupuesto) Sumar(tokens int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.renovar()
	p.usado += tokens
}
