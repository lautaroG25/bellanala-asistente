package asistente

import "testing"

func TestElegir(t *testing.T) {
	casos := []struct {
		texto    string
		anterior Ruta
		quiero   Ruta
	}{
		{"¿Cuánto sale el set matero?", RutaCatalogo, RutaCatalogo},
		{"Quiero encargar 3 bolsas", RutaCatalogo, RutaPedidos},
		{"¿Cómo comprar por mayor?", RutaCatalogo, RutaPedidos},
		{"¿Hacen envíos?", RutaCatalogo, RutaPedidos},
		{"con el nombre Lola, para marzo", RutaPedidos, RutaPedidos},
		{"¿y el precio de la manta?", RutaPedidos, RutaCatalogo},
		{"hola", "", RutaCatalogo},
		{"Como lo compro", RutaCatalogo, RutaPedidos},
		{"¿Cómo puedo comprarlo?", RutaCatalogo, RutaPedidos},
		{"¿Dónde compro?", RutaCatalogo, RutaPedidos},
		{"Lo llevo", RutaCatalogo, RutaPedidos},
		{"Te pido dos gorros", RutaCatalogo, RutaPedidos},
		{"Quisiera una manta", RutaCatalogo, RutaPedidos},
		{"Necesito un presupuesto para un evento", RutaCatalogo, RutaPedidos},
		{"Quiero reservar una bolsa", "", RutaPedidos},
		{"¿Se puede personalizar con un nombre?", RutaCatalogo, RutaPedidos},
		{"¿Cómo pago?", RutaCatalogo, RutaPedidos},
		{"Quiero saber el precio de la manta", RutaCatalogo, RutaCatalogo},
	}
	for _, c := range casos {
		if got := Elegir(c.texto, c.anterior); got != c.quiero {
			t.Errorf("Elegir(%q, %q) = %q, quiero %q", c.texto, c.anterior, got, c.quiero)
		}
	}
}

func TestPideHumano(t *testing.T) {
	if !PideHumano("Quiero hablar con una persona") {
		t.Error("debería derivar")
	}
	if PideHumano("es un regalo para una persona especial") {
		t.Error("no debería derivar")
	}
}

func TestCompraDeCatalogo(t *testing.T) {
	for _, texto := range []string{"Como lo compro", "¿Cómo puedo comprar la manta?", "¿Cómo hago un pedido?"} {
		if !CompraDeCatalogo(texto, nil) {
			t.Errorf("%q debería dar el contacto", texto)
		}
	}
	for _, texto := range []string{"¿Cómo compro algo personalizado?", "¿Cómo compro por mayor?", "¿Cuánto sale la manta?"} {
		if CompraDeCatalogo(texto, nil) {
			t.Errorf("%q debe responderlo el modelo", texto)
		}
	}
	antes := []Turno{{Rol: Usuario, Texto: "quiero una bolsa con mi logo"}}
	if CompraDeCatalogo("¿cómo la compro?", antes) {
		t.Error("venía hablando de algo personalizado")
	}
}
