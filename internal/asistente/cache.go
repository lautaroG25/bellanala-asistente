package asistente

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

// Cache es el puerto para guardar respuestas ya calculadas. Si falla, se
// comporta como si no tuviera nada: la aplicación sigue funcionando.
type Cache interface {
	Leer(ctx context.Context, clave string) (string, bool)
	Guardar(ctx context.Context, clave, valor string)
}

// ConCache activa la caché. version identifica los modelos usados: al cambiar
// de modelo no se reutilizan respuestas del anterior.
func (s *Servicio) ConCache(c Cache, version string) *Servicio {
	s.cache, s.version = c, version
	return s
}

// cacheable: solo consultas de catálogo, sin conversación previa y sin datos
// personales (los ocultados quedan como "[EMAIL]", "[TELEFONO]", etc.).
func cacheable(ruta Ruta, historial []Turno, texto string) bool {
	return ruta == RutaCatalogo && len(historial) == 0 && !strings.Contains(texto, "[")
}

// clave incluye el prompt: si cambian las reglas, cambian las claves.
// Mayúsculas, tildes, espacios y signos de los extremos no cuentan.
func clave(version, sistema, texto string) string {
	pregunta := strings.Join(strings.Fields(catalogo.Normalizar(texto)), " ")
	pregunta = strings.Trim(pregunta, " ¿?¡!.,")
	suma := sha256.Sum256([]byte(version + "\x00" + sistema + "\x00" + pregunta))
	return "respuesta:" + hex.EncodeToString(suma[:])
}
