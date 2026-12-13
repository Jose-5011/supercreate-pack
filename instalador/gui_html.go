package main

import (
	_ "embed"
	"encoding/base64"
	"strings"
)

//go:embed gui.html
var guiHTML string

//go:embed winres/icon.png
var logoPNG []byte

//go:embed arte/cabecera.svg
var cabeceraSVG []byte

// Página de la ventana con el arte incrustado (una sola página, sin archivos externos ni internet).
func htmlVentana() string {
	return strings.NewReplacer(
		"{{CABECERA}}", "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString(cabeceraSVG),
		"{{LOGO}}", "data:image/png;base64,"+base64.StdEncoding.EncodeToString(logoPNG),
	).Replace(guiHTML)
}
