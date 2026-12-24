package guardrails

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

const LargoMaximo = 500

type Motivo string

const (
	Permitido Motivo = ""
	Vacio     Motivo = "vacio"
	MuyLargo  Motivo = "muy_largo"
	Inyeccion Motivo = "inyeccion"
)

type Resultado struct {
	Texto  string // texto limpio y sin datos personales, el único que puede salir del guardrail
	Motivo Motivo // Permitido si se puede continuar
}

// Patrones sobre texto en minúsculas y sin tildes. Es una primera barrera, no una garantía:
// la defensa principal es que las herramientas solo pueden leer el catálogo y armar un texto.
var patronesInyeccion = []*regexp.Regexp{
	regexp.MustCompile(`\b(ignora|olvida|omite|salta|descarta)\w*\b.{0,40}\b(instruccion|regla|indicacion|todo lo anterior|prompt)`),
	regexp.MustCompile(`\b(ignore|disregard|forget)\b.{0,40}\b(instructions?|rules|previous|above|prompt)`),
	regexp.MustCompile(`\b(system prompt|prompt del sistema|developer mode|modo desarrollador|jailbreak)\b`),
	regexp.MustCompile(`\b(muestra|mostra|revela|repeti|repite|decime|dime)\w*\b.{0,30}\b(tus instrucciones|tus reglas|tu prompt)`),
	regexp.MustCompile(`\b(ahora sos|ahora eres|a partir de ahora sos|a partir de ahora eres|you are now)\b`),
	regexp.MustCompile(`</?(system|assistant|instructions?)>|\[/?inst\]|<\|`),
}

// Entrada revisa el mensaje del cliente antes de que lo vea el modelo, los logs o la caché.
func Entrada(mensaje string) Resultado {
	// Se quitan caracteres invisibles y de control, que sirven para esconder instrucciones.
	limpio := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(mensaje, "")))

	switch {
	case limpio == "":
		return Resultado{Motivo: Vacio}
	case utf8.RuneCountInString(limpio) > LargoMaximo:
		return Resultado{Motivo: MuyLargo}
	}
	comparable := strings.Join(strings.Fields(catalogo.Normalizar(limpio)), " ")
	for _, p := range patronesInyeccion {
		if p.MatchString(comparable) {
			return Resultado{Motivo: Inyeccion}
		}
	}
	return Resultado{Texto: Anonimizar(limpio)}
}
