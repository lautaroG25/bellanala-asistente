package guardrails

import "testing"

func TestAnonimizar(t *testing.T) {
	casos := map[string]string{
		"mail cliente@example.com":      "mail [EMAIL]",
		"cbu 0170099220000067797370":    "cbu [CBU]",
		"tarjeta 4111 1111 1111 1111":   "tarjeta [TARJETA]",
		"cuit 20-12345678-9":            "cuit [CUIT]",
		"llamame al 11 5555-1234":       "llamame al [TELEFONO]",
		"+54 9 11 5555-1234":            "[TELEFONO]",
		"+5491155551234":                "[TELEFONO]",
		"dni 30.123.456":                "dni [DNI]",
		"sale $ 48.000 o $8.500":        "sale $ 48.000 o $8.500",
		"200 bolsas para el 15/01/2027": "200 bolsas para el 15/01/2027",
	}
	for entrada, esperado := range casos {
		if got := Anonimizar(entrada); got != esperado {
			t.Errorf("Anonimizar(%q) = %q, quiero %q", entrada, got, esperado)
		}
	}
}
