//go:build windows

package main

// Ventana gráfica con WebView2 (el motor de Edge que trae Windows 10/11). Toda la lógica es la misma de la consola:
// aquí solo hay un reportero que manda eventos a la página y las funciones que la página puede llamar.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

// WebView2 y las ventanas de Win32 exigen que todo ocurra en el hilo principal (el que inicializó COM).
func init() { runtime.LockOSThread() }

var (
	u32 = syscall.NewLazyDLL("user32.dll")
	s32 = syscall.NewLazyDLL("shell32.dll")
	o32 = syscall.NewLazyDLL("ole32.dll")
)

type gui struct {
	w        webview2.WebView
	mu       sync.Mutex
	c        *cliente
	ocupado  bool
	resp     chan bool
	ultimoPr time.Time
	ultimoDt time.Time
}

func (g *gui) emitir(tipo string, datos any) {
	b, _ := json.Marshal(datos)
	js := "window.evento && evento(" + jsonStr(tipo) + "," + string(b) + ")"
	g.w.Dispatch(func() { g.w.Eval(js) })
}

func jsonStr(s string) string { b, _ := json.Marshal(s); return string(b) }

// --- reportero ---

func (g *gui) linea(tipo, s string) {
	g.emitir("linea", map[string]string{"tipo": tipo, "texto": strings.TrimSpace(s)})
}
func (g *gui) plan(p ...string) { g.emitir("plan", p) }
func (g *gui) etapa(p string)   { g.emitir("etapa", p) }
func (g *gui) progreso(h, t int64) {
	if t > 0 && time.Since(g.ultimoPr) < 80*time.Millisecond && h < t {
		return
	}
	g.ultimoPr = time.Now()
	g.emitir("progreso", map[string]int64{"hecho": h, "total": t})
}
func (g *gui) detalle(s string) {
	if s != "" && time.Since(g.ultimoDt) < 120*time.Millisecond {
		return
	}
	g.ultimoDt = time.Now()
	g.emitir("detalle", s)
}
func (g *gui) confirmar(msg string) bool {
	g.emitir("confirmar", msg)
	r := <-g.resp
	if r {
		time.Sleep(700 * time.Millisecond) // el launcher tarda un poco en desaparecer de la lista de procesos
	}
	return r
}
func (g *gui) carpeta(string) string { return "" } // la ventana manda la carpeta antes de empezar

// --- funciones que llama la página ---

type datosInicio struct {
	RAM       int      `json:"ram"`
	Sugerida  int      `json:"sugerida"`
	Maxima    int      `json:"maxima"`
	Launchers []opcion `json:"launchers"`
	Abribles  []string `json:"abribles"`
}

func (g *gui) inicio() datosInicio {
	ram := ramGB()
	max := ram - 2
	if max > 16 {
		max = 16
	}
	if max < 4 {
		max = 4
	}
	d := datosInicio{RAM: ram, Sugerida: memoriaGB(ram), Maxima: max, Launchers: detectar()}
	for _, o := range d.Launchers {
		if exeLauncher(o.Clave) != nil {
			d.Abribles = append(d.Abribles, o.Clave)
		}
	}
	go g.cargar()
	return d
}

func (g *gui) cargar() {
	c, err := cargarCliente()
	if err != nil {
		g.emitir("cliente", map[string]string{"error": err.Error()})
		return
	}
	g.mu.Lock()
	g.c = c
	g.mu.Unlock()
	g.emitir("cliente", map[string]string{"version": c.Version, "minecraft": c.Minecraft, "neoforge": c.Neoforge})
}

func (g *gui) reintentarCliente() { go g.cargar() }

// Corre una tarea larga fuera del hilo de la ventana y avisa al terminar.
func (g *gui) tarea(f func() error) bool {
	g.mu.Lock()
	if g.ocupado {
		g.mu.Unlock()
		return false
	}
	g.ocupado = true
	g.mu.Unlock()
	go func() {
		err := f()
		res.Log = guardarLog()
		r := map[string]any{"resultado": res}
		if err != nil {
			r["error"] = err.Error()
			r["cancelado"] = err == errCancelado
			decir("error", "ERROR: "+err.Error())
			res.Log = guardarLog()
			r["resultado"] = res
		}
		g.mu.Lock()
		g.ocupado = false
		g.mu.Unlock()
		g.emitir("terminado", r)
	}()
	return true
}

func (g *gui) instalar(launcher string, ram int, carpeta string) bool {
	g.mu.Lock()
	c := g.c
	g.mu.Unlock()
	if c == nil {
		return false
	}
	*fRAM, *fCarpeta = ram, carpeta
	return g.tarea(func() error {
		logTxt.Reset()
		titulo("SuperCreate · Instalador (ventana)")
		ok(fmt.Sprintf("Pack %s · Minecraft %s · NeoForge %s · launcher %s · %d GB", c.Version, c.Minecraft, c.Neoforge, launcher, ram))
		return instalar(c, launcher)
	})
}

func (g *gui) desinstalar() bool {
	return g.tarea(func() error {
		logTxt.Reset()
		res = resultado{Clave: "desinstalar"}
		logDir = os.TempDir()
		return desinstalar()
	})
}

func (g *gui) responder(si bool) {
	select {
	case g.resp <- si:
	default:
	}
}

// Ruta del ejecutable (o comando) para abrir cada launcher; nil si no se encontró.
func exeLauncher(clave string) []string {
	local := os.Getenv("LOCALAPPDATA")
	var cand []string
	switch clave {
	case "oficial":
		for _, pf := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
			if pf != "" {
				cand = append(cand, filepath.Join(pf, "Minecraft Launcher", "MinecraftLauncher.exe"))
			}
		}
		for _, c := range cand {
			if existe(c) {
				return []string{c}
			}
		}
		// Launcher de la Microsoft Store / app Xbox.
		if existe(filepath.Join(local, "Packages", "Microsoft.4297127D64EC6_8wekyb3d8bbwe")) {
			return []string{"explorer.exe", `shell:AppsFolder\Microsoft.4297127D64EC6_8wekyb3d8bbwe!Minecraft`}
		}
		return nil
	case "prism":
		cand = []string{filepath.Join(local, "Programs", "PrismLauncher", "prismlauncher.exe")}
	case "curseforge":
		cand = []string{filepath.Join(local, "Programs", "CurseForge Windows", "CurseForge.exe")}
	}
	for _, c := range cand {
		if existe(c) {
			return []string{c}
		}
	}
	return nil
}

func (g *gui) abrirLauncher(clave string) bool {
	e := exeLauncher(clave)
	if e == nil {
		return false
	}
	return exec.Command(e[0], e[1:]...).Start() == nil
}

func (g *gui) abrirCarpeta(ruta string) {
	if st, err := os.Stat(ruta); err == nil && !st.IsDir() {
		ruta = filepath.Dir(ruta)
	}
	exec.Command("explorer.exe", ruta).Start()
}

// Diálogo nativo para elegir carpeta (SHBrowseForFolder).
func (g *gui) examinar() string {
	o32.NewProc("CoInitializeEx").Call(0, 2)
	type browseInfo struct {
		Owner       uintptr
		Root        uintptr
		DisplayName *uint16
		Title       *uint16
		Flags       uint32
		Fn          uintptr
		LParam      uintptr
		Image       int32
	}
	nombre := make([]uint16, 260)
	t, _ := syscall.UTF16PtrFromString("Elige la carpeta de la instancia (donde está o irá la carpeta mods)")
	bi := browseInfo{Owner: uintptr(g.w.Window()), DisplayName: &nombre[0], Title: t, Flags: 0x0001 | 0x0040} // solo carpetas, diálogo nuevo
	pidl, _, _ := s32.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer o32.NewProc("CoTaskMemFree").Call(pidl)
	buf := make([]uint16, 1024)
	if r, _, _ := s32.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func mensaje(texto, tituloV string, flags uintptr) int {
	t, _ := syscall.UTF16PtrFromString(texto)
	c, _ := syscall.UTF16PtrFromString(tituloV)
	r, _, _ := u32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), flags)
	return int(r)
}

// Escala de pantalla (100% = 96 ppp); el manifiesto declara DPI por monitor, así que el tamaño se ajusta a mano.
func escala(px int) int {
	p := u32.NewProc("GetDpiForSystem")
	if p.Find() != nil {
		return px
	}
	dpi, _, _ := p.Call()
	if dpi == 0 {
		return px
	}
	return px * int(dpi) / 96
}

// Abre la ventana. Devuelve false si no se pudo (sin WebView2) y el jugador eligió seguir en modo texto.
func ventana() bool {
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		const msg = "Para mostrar la ventana del instalador hace falta \"Microsoft Edge WebView2\", que viene con Windows 10 y 11 actualizados, y este equipo no lo tiene.\n\n" +
			"Sí: seguir con el instalador en modo texto (hace lo mismo).\n" +
			"No: abrir la página de Microsoft para descargar WebView2 (gratis) y salir."
		switch mensaje(msg, "SuperCreate · Instalador", 0x00000004|0x00000040) { // MB_YESNO | MB_ICONINFORMATION
		case 7: // No
			exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", "https://developer.microsoft.com/microsoft-edge/webview2/").Start()
			os.Exit(0)
		}
		return false
	}
	ancho, alto := escala(920), escala(660)
	datos := filepath.Join(os.Getenv("LOCALAPPDATA"), "SuperCreate", "WebView2")
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  datos,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "SuperCreate · Instalador",
			Width:  uint(ancho),
			Height: uint(alto),
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		mensaje("No pude abrir la ventana del instalador (WebView2 no respondió). Sigo en modo texto.", "SuperCreate · Instalador", 0x40)
		return false
	}
	defer w.Destroy()
	w.SetSize(escala(904), escala(620), webview2.HintFixed)
	g := &gui{w: w, resp: make(chan bool)}
	rep = g
	w.Bind("sc_inicio", g.inicio)
	w.Bind("sc_reintentar", g.reintentarCliente)
	w.Bind("sc_instalar", g.instalar)
	w.Bind("sc_desinstalar", g.desinstalar)
	w.Bind("sc_responder", g.responder)
	w.Bind("sc_examinar", g.examinar)
	w.Bind("sc_abrir", g.abrirLauncher)
	w.Bind("sc_carpeta", g.abrirCarpeta)
	w.Bind("sc_cerrar", func() { w.Terminate() })
	w.SetHtml(htmlVentana())
	w.Run()
	return true
}
