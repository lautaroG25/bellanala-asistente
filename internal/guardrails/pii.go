package guardrails

import "regexp"

type regla struct {
	re    *regexp.Regexp
	marca string
}

// El orden importa: de lo mas especifico a lo mas general.
var reglas = []regla{
	{regexp.MustCompile(`[\w.+-]+@[\w-]+(?:\.[\w-]+)+`), "[EMAIL]"},
	{regexp.MustCompile(`\+54(?:[ -]?9)?[ -]?(?:11|[23]\d{2,3})[ -]?\d{3,4}[ -]?\d{4}\b`), "[TELEFONO]"},
	{regexp.MustCompile(`\b\d{22}\b`), "[CBU]"},
	{regexp.MustCompile(`\b\d(?:[ -]?\d){12,18}\b`), "[TARJETA]"},
	{regexp.MustCompile(`\b(?:20|23|24|27|30|33|34)-?\d{8}-?\d\b`), "[CUIT]"},
	{regexp.MustCompile(`(?:11|[23]\d{2,3})[ -]?\d{3,4}[ -]?\d{4}\b`), "[TELEFONO]"},
	{regexp.MustCompile(`\b\d{1,2}\.?\d{3}\.?\d{3}\b`), "[DNI]"},
}

func Anonimizar(s string) string {
	for _, r := range reglas {
		s = r.re.ReplaceAllString(s, r.marca)
	}
	return s
}
