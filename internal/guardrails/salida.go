package guardrails

import (
	"regexp"
	"strings"
)

// dominioTienda es el único sitio que una respuesta puede nombrar.
const dominioTienda = "bellanala.vercel.app"

var (
	correo  = regexp.MustCompile(`[\w.+-]+@[\w-]+(?:\.[\w-]+)+`)
	esquema = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://|\b(?:mailto|javascript|data):\S`)
	dominio = regexp.MustCompile(`(?i)\b(?:[a-z0-9-]+\.)+(?:com|net|org|ar|app|io|ly|me|co|ai|info|xyz|link|shop|site|online|dev|gl|ru|cn|tk)\b`)
	// Sin puntos como separador: así los precios ($ 49.000) no parecen teléfonos.
	numeroLargo = regexp.MustCompile(`\+?\d(?:[ -]?\(?\d\)?){7,}`)
	fecha       = regexp.MustCompile(`^(?:\d{4}-\d{1,2}-\d{1,2}|\d{1,2}-\d{1,2}-\d{4})$`)
)

// SalidaSegura indica si un texto escrito por el modelo se le puede mostrar al
// cliente: sin correos, enlaces ajenos a la tienda ni teléfonos.
func SalidaSegura(s string) bool {
	if correo.MatchString(s) {
		return false
	}
	for _, d := range dominio.FindAllString(s, -1) {
		if !strings.EqualFold(d, dominioTienda) {
			return false
		}
	}
	// Con "://" solo se acepta https hacia la tienda.
	sinTienda := strings.ReplaceAll(strings.ToLower(s), "https://"+dominioTienda, "")
	if esquema.MatchString(sinTienda) {
		return false
	}
	for _, n := range numeroLargo.FindAllString(s, -1) {
		if !fecha.MatchString(n) {
			return false
		}
	}
	return true
}
