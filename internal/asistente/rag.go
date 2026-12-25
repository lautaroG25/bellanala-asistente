package asistente

import (
	"context"
	"log/slog"
)

// Recuperador es el puerto del RAG: trae la información relacionada con la
// consulta para ponerla en el prompt antes de llamar al modelo.
type Recuperador interface {
	Contexto(ctx context.Context, consulta string) (string, error)
}

// ConRAG activa la recuperación previa.
func (s *Servicio) ConRAG(r Recuperador) *Servicio {
	s.rag = r
	return s
}

// recuperar devuelve el bloque a agregar al prompt, o "" si no hay.
// Si falla, el modelo sigue teniendo las herramientas.
func (s *Servicio) recuperar(ctx context.Context, mensaje string, anteriores []Turno) string {
	if s.rag == nil {
		return ""
	}
	// "¿y la grande?" solo se entiende junto con la pregunta anterior.
	consulta := mensaje
	previos := historial(anteriores)
	for i := len(previos) - 1; i >= 0; i-- {
		if previos[i].Rol == Usuario {
			consulta = previos[i].Texto + "\n" + mensaje
			break
		}
	}
	texto, err := s.rag.Contexto(ctx, consulta)
	if err != nil {
		slog.Warn("sin contexto del RAG", "error", err)
		return ""
	}
	if texto == "" {
		return ""
	}
	return "\n\nEstos son los productos más relacionados con la consulta. Puede que no sirvan todos. Si alguno responde la consulta, contestá directamente sin usar herramientas; si ninguno sirve, usá buscar_productos con palabras en español.\n<productos_relacionados>\n" + texto + "</productos_relacionados>"
}
