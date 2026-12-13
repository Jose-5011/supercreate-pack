package main

// Presentación separada de la lógica: el flujo de instalación solo habla con un "reportero"; la consola y la ventana
// gráfica (Windows) son dos implementaciones del mismo.

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type reportero interface {
	linea(tipo, s string)        // tipo: titulo | ok | aviso | info
	plan(pasos ...string)        // pasos que se van a ver (barra de progreso y lista con ✓)
	etapa(paso string)           // empieza un paso del plan (los anteriores quedan hechos)
	progreso(hecho, total int64) // avance de una descarga del paso actual; total 0 = terminó
	detalle(s string)            // salida en vivo (instalador de NeoForge); no se registra en el log
	confirmar(msg string) bool   // pide al jugador que haga algo (cerrar el launcher); false = canceló
	carpeta(msg string) string   // pide una carpeta; "" = canceló
}

var rep reportero = consola{}

// Lo que se le muestra al jugador al terminar.
type resultado struct {
	Launcher  string   `json:"launcher"`
	Clave     string   `json:"clave"`
	Argumento string   `json:"argumento,omitempty"` // "otra": argumento de Java a pegar
	Pasos     []string `json:"pasos"`
	Avisos    []string `json:"avisos"`
	Log       string   `json:"log"`
}

var res resultado

var errCancelado = errors.New("instalación cancelada")

func decir(tipo, s string) {
	logTxt.WriteString(time.Now().Format("15:04:05 ") + s + "\n")
	rep.linea(tipo, s)
}
func titulo(s string) { decir("titulo", s) }
func ok(s string)     { decir("ok", s) }
func info(s string)   { decir("info", s) }
func aviso(s string) {
	res.Avisos = append(res.Avisos, s)
	decir("aviso", s)
}

// Paleta compartida con el actualizador.
const (
	laton  = "\x1b[38;2;200;150;62m"
	toxico = "\x1b[38;2;155;225;93m"
	cobre  = "\x1b[38;2;184;115;51m"
)

type consola struct{}

func (consola) linea(tipo, s string) {
	color := ""
	switch tipo {
	case "titulo":
		color = laton
	case "ok":
		color, s = toxico, "  [OK] "+s
	case "aviso":
		color, s = cobre, "  [!] "+s
	case "error":
		color = cobre
	case "destacado":
		color = toxico
	default:
		s = "  " + s
	}
	if colorOn && color != "" {
		s = color + s + "\x1b[0m"
	}
	fmt.Println(s)
}
func (consola) plan(...string) {}
func (consola) etapa(string)   {}
func (consola) detalle(string) {}
func (consola) progreso(hecho, total int64) {
	if total <= 0 {
		fmt.Print("\r      \r")
		return
	}
	fmt.Printf("\r  %d%%  ", hecho*100/total)
}
func (consola) confirmar(msg string) bool {
	consola{}.linea("aviso", msg)
	if *fSi {
		return true
	}
	preguntar("  Presiona Enter cuando esté listo... ")
	return true
}
func (consola) carpeta(msg string) string {
	return strings.Trim(strings.TrimSpace(preguntar("  "+msg+" ")), `"'`)
}
