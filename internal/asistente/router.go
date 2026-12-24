package asistente

import (
	"regexp"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

type Ruta string

const (
	RutaCatalogo Ruta = "catalogo"
	RutaPedidos  Ruta = "pedidos"
)

var (
	soloConsulta = regexp.MustCompile(`\b(quiero|quisiera) (saber|ver|consultar)\b`)
	comoSeCompra = regexp.MustCompile(`\b(como|donde)\b.{0,30}\b(compr\w+|pido|pedir\w*|pedido|encarg\w+)`)
	// Lo que no es un producto del catálogo tal cual está: necesita las condiciones de compra.
	esPersonalizado  = regexp.MustCompile(`personaliz|a medida|diseno|\blogo|bordad|sublim|estamp|\bnombres?\b|por mayor|mayorista|evento|souvenir`)
	quiereHumano     = regexp.MustCompile(`\b(hablar|contactar|comunicar\w*)\b.{0,25}\b(humano|persona|alguien|vendedor\w*|duena)\b|\batencion humana\b`)
	palabrasPedido   = regexp.MustCompile(`\b(pedido|pedir|quiero|quisiera|compr\w+|pido|lo llevo|encarg\w+|reserv\w+|cotiz\w+|presupuesto|envio\w*|retir\w+|pago\w*|pagar|sena|cambios?|devol\w+|personaliz\w+|por mayor|mayorista)\b`)
	palabrasCatalogo = regexp.MustCompile(`\b(precios?|cuanto|sale|salen|cuesta\w*|valen?|catalogo|tienen|hay|productos?|mostra\w*|busco)\b`)
)

// Elegir es el router: reglas simples, gratis y fáciles de testear.
// Si el mensaje no da pistas, se mantiene la ruta anterior.
func Elegir(texto string, anterior Ruta) Ruta {
	// "quiero saber el precio" es una consulta, no un pedido.
	t := soloConsulta.ReplaceAllString(catalogo.Normalizar(texto), "")
	switch {
	case palabrasPedido.MatchString(t):
		return RutaPedidos
	case palabrasCatalogo.MatchString(t):
		return RutaCatalogo
	case anterior == RutaPedidos:
		return RutaPedidos
	default:
		return RutaCatalogo
	}
}

// PideHumano indica que hay que derivar a WhatsApp sin gastar tokens.
func PideHumano(texto string) bool { return quiereHumano.MatchString(catalogo.Normalizar(texto)) }

// CompraDeCatalogo indica que preguntan cómo comprar un producto tal como está en el catálogo.
// Mira también los mensajes anteriores del cliente, por si venían hablando de algo personalizado.
func CompraDeCatalogo(texto string, anteriores []Turno) bool {
	if !comoSeCompra.MatchString(catalogo.Normalizar(texto)) {
		return false
	}
	for _, t := range append(anteriores, Turno{Rol: Usuario, Texto: texto}) {
		if t.Rol == Usuario && esPersonalizado.MatchString(catalogo.Normalizar(t.Texto)) {
			return false
		}
	}
	return true
}
