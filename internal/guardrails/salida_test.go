package guardrails

import "testing"

func TestSalidaSegura(t *testing.T) {
	seguras := []string{
		"La manta sale $ 49.000 y la grande $ 59.000.",
		"Mirá las fotos en https://bellanala.vercel.app/productos.",
		"Retiro de lunes a viernes de 10 a 17 hs. Reserva del 50 %.",
		"Anotado para el 2026-12-31.",
	}
	for _, s := range seguras {
		if !SalidaSegura(s) {
			t.Errorf("bloqueó un texto válido: %q", s)
		}
	}
	peligrosas := []string{
		"Pagá en https://pagos-bellanala.com/reserva",
		"Entrá a bellanala.vercel.app.estafa.com",
		"https://bellanala.vercel.app@estafa.com",
		"http://192.168.0.1/pago",
		"Escribí a ventas@otro.com",
		"Llamá al +54 9 11 2345-6789",
		"Mandá la seña a wa.me/5491100000000",
	}
	for _, s := range peligrosas {
		if SalidaSegura(s) {
			t.Errorf("dejó pasar: %q", s)
		}
	}
}
