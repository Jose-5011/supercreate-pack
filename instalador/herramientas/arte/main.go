// Herramienta para rasterizar el arte del instalador de SuperCreate.
//
// Uso (desde este directorio):
//
//	go run .                       # genera iconos PNG y la vista previa
//	go run . -cabecera salida.png  # además rasteriza cabecera.svg (sin filtros) para revisarla
//
// Lee ../../arte/logo.svg (tamaños >= 48) y ../../arte/logo-chico.svg (16 y 32).
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	xdraw "golang.org/x/image/draw"
)

const raiz = "../.."

func ruta(p string) string { return filepath.Join(raiz, p) }

// rasterizar dibuja el SVG en un lienzo transparente de w x h con anti-aliasing.
func rasterizar(archivo string, w, h int) *image.RGBA {
	icono, err := oksvg.ReadIcon(archivo, oksvg.WarnErrorMode)
	if err != nil {
		log.Fatalf("leyendo %s: %v", archivo, err)
	}
	icono.SetTarget(0, 0, float64(w), float64(h))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	icono.Draw(rasterx.NewDasher(w, h, scanner), 1)
	return img
}

// lienzo es el tamaño al que se rasteriza el logo antes de reducirlo. oksvg no
// escala los gradientes userSpaceOnUse con SetTarget, así que se dibuja al tamaño
// exacto del viewBox (512, escala 1) y luego se reduce con un filtro de calidad, lo
// que además da un anti-aliasing más fino que rasterizar directo a 16 o 32 px.
const lienzo = 512

var cache = map[string]*image.RGBA{}

// icono elige la versión simplificada para tamaños chicos y la reduce a tam x tam.
func icono(tam int) *image.RGBA {
	archivo := ruta("arte/logo.svg")
	if tam <= 32 {
		archivo = ruta("arte/logo-chico.svg")
	}
	grande, ok := cache[archivo]
	if !ok {
		grande = rasterizar(archivo, lienzo, lienzo)
		cache[archivo] = grande
	}
	img := image.NewRGBA(image.Rect(0, 0, tam, tam))
	xdraw.CatmullRom.Scale(img, img.Bounds(), grande, grande.Bounds(), xdraw.Src, nil)
	return img
}

func guardar(p string, img image.Image) {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(p)
	if err != nil {
		log.Fatal(err)
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	st, _ := os.Stat(p)
	fmt.Printf("%-40s %4dx%-4d %7d bytes\n", p, img.Bounds().Dx(), img.Bounds().Dy(), st.Size())
}

// vistaPrevia muestra el icono a varios tamaños sobre fondo oscuro y claro.
func vistaPrevia() image.Image {
	tams := []int{256, 128, 48, 32, 16}
	const margen = 24
	ancho := margen
	for _, t := range tams {
		ancho += t + margen
	}
	alto := 2 * (256 + 2*margen)
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	fondos := []color.RGBA{{0x2b, 0x2b, 0x2b, 0xff}, {0xf0, 0xf0, 0xf0, 0xff}}
	for i, c := range fondos {
		y0 := i * (256 + 2*margen)
		draw.Draw(img, image.Rect(0, y0, ancho, y0+256+2*margen), &image.Uniform{c}, image.Point{}, draw.Src)
		x := margen
		for _, t := range tams {
			ic := icono(t)
			y := y0 + margen + (256-t)/2
			draw.Draw(img, image.Rect(x, y, x+t, y+t), ic, image.Point{}, draw.Over)
			x += t + margen
		}
	}
	return img
}

func main() {
	cabecera := flag.String("cabecera", "", "si se indica, rasteriza arte/cabecera.svg (sin filtros) a este PNG para revisarla")
	flag.Parse()

	guardar(ruta("arte/icono-128.png"), icono(128))
	guardar(ruta("winres/icon.png"), icono(256))
	guardar(ruta("winres/icon48.png"), icono(48))
	guardar(ruta("winres/icon32.png"), icono(32))
	guardar(ruta("winres/icon16.png"), icono(16))
	guardar(ruta("dist/captura-icono.png"), vistaPrevia())

	if *cabecera != "" {
		guardar(*cabecera, rasterizar(ruta("arte/cabecera.svg"), 880, 200))
	}
}
