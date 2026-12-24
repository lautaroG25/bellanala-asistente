// Package web contiene el chat, incluido dentro del binario.
package web

import "embed"

//go:embed index.html app.js estilos.css
var Archivos embed.FS
