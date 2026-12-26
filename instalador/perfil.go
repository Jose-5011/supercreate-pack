package main

// Funciones puras de edición de archivos de launchers (fáciles de probar).

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const jarNombre = "supercreate-actualizador.jar"

//go:embed arte/icono-128.png
var iconoPNG []byte

// Icono del perfil en el launcher oficial (acepta un PNG en data URI, como hace el propio instalador de NeoForge).
var iconoPerfil = "data:image/png;base64," + base64.StdEncoding.EncodeToString(iconoPNG)

// RAM total (GB) -> memoria para el juego: mínimo 4 GB (el pack con Create/Sable no cabe en menos), 6 con 12 GB o más,
// 8 con 16 GB (desde 15: Windows no cuenta la RAM reservada para la gráfica integrada).
func memoriaGB(ram int) int {
	if ram >= 15 {
		return 8
	}
	if ram >= 12 {
		return 6
	}
	return 4
}

// Rutas "seguras" para -javaagent: el launcher oficial parte los args por espacios sin respetar comillas, y una ruta con
// acentos puede llegar mal codificada a la JVM (si no resuelve, la JVM muere al arrancar sin dejar log).
func rutaSegura(p string) bool {
	if p == "" {
		return false
	}
	for _, r := range p {
		if r > 126 || r <= ' ' { // no ASCII imprimible, espacios o controles
			return false
		}
	}
	return true
}

// Todo lo que argAgente toca del sistema, inyectable para probar cada rama en cualquier SO.
type entornoAgente struct {
	goos        string
	programData string              // %ProgramData% (solo Windows)
	casa        string              // carpeta personal
	corta       func(string) string // ruta 8.3 (solo Windows)
	copiar      func(src, dst string) error
}

func entornoReal() entornoAgente {
	return entornoAgente{goos: runtime.GOOS, programData: os.Getenv("ProgramData"), casa: casa(), corta: rutaCorta, copiar: copiarSiCambia}
}

func copiarSiCambia(src, dst string) error {
	if h := sha256de(src); h != "" && h == sha256de(dst) {
		return nil // ya está igual (y quizá abierta por un juego en marcha: no se puede reescribir en Windows)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return escribirAtomico(dst, b, 0o755)
}

// Ruta que va tras "-javaagent:". En orden: la del jar si es segura; 8.3 (Windows); copia en una ruta segura; relativa con aviso.
// En Windows siempre con "/" (Java la acepta y evita escapes en el ini de Prism).
func rutaAgente(jar string, e entornoAgente) (ruta, aviso string) {
	win := e.goos == "windows"
	barras := func(p string) string {
		if win {
			return strings.ReplaceAll(p, `\`, "/")
		}
		return p
	}
	if rutaSegura(jar) {
		return barras(jar), ""
	}
	if win && e.corta != nil {
		if c := e.corta(jar); rutaSegura(c) {
			return barras(c), "La ruta tiene espacios o acentos; uso su forma corta (8.3)."
		}
	}
	var dst string
	if win {
		if rutaSegura(e.programData) {
			dst = barras(strings.TrimRight(e.programData, `\/`)) + "/SuperCreate/" + jarNombre
		}
	} else if e.casa != "" {
		dst = e.casa + "/.supercreate-agente/" + jarNombre
	}
	if rutaSegura(dst) {
		if err := e.copiar(jar, dst); err == nil {
			return dst, "La ruta tiene espacios o acentos y no hay forma corta; copié la lanzadera a " + dst + " (se actualiza al volver a correr el instalador)."
		}
	}
	return jarNombre, "La ruta tiene espacios o acentos y no pude copiar la lanzadera a otra parte; uso ruta relativa (" + jarNombre + "), que funciona solo si el launcher corre dentro de esa carpeta."
}

func argAgente(jar string) (arg, aviso string) {
	r, av := rutaAgente(jar, entornoReal())
	return "-javaagent:" + r, av
}

// Escritura atómica: un corte a medias no deja el archivo del launcher truncado.
func escribirAtomico(ruta string, b []byte, perm os.FileMode) error {
	tmp := ruta + ".tmp-supercreate"
	if err := os.WriteFile(tmp, b, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, ruta); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// Marca la carpeta de juego como creada por este instalador: el actualizador solo aparta mods ajenos donde existe.
func marcarPerfil(gameDir string) error {
	d := filepath.Join(gameDir, ".supercreate")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d, "perfil-supercreate"), []byte("perfil creado por el instalador de SuperCreate\n"), 0o644)
}

func leerJSON(ruta string) (map[string]any, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")) // BOM
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber() // no reescribir enteros grandes como 1e+06
	var m map[string]any
	if err := d.Decode(&m); err != nil {
		return nil, fmt.Errorf("%s no es un JSON válido: %w", ruta, err)
	}
	return m, nil
}

func guardarJSON(ruta string, m map[string]any) error {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	if err := e.Encode(m); err != nil {
		return err
	}
	return escribirAtomico(ruta, b.Bytes(), 0o644)
}

func respaldar(ruta string, ahora time.Time) (string, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return "", err
	}
	dst := ruta + ".bak-supercreate-" + ahora.Format("20060102-150405")
	return dst, os.WriteFile(dst, b, 0o644)
}

func mapa(m map[string]any, k string) map[string]any {
	if v, ok := m[k].(map[string]any); ok {
		return v
	}
	v := map[string]any{}
	m[k] = v
	return v
}

// Agrega/actualiza el perfil "supercreate" sin tocar nada más.
func aplicarPerfil(raiz map[string]any, gameDir, neoforge, jvm string, ahora time.Time) {
	perfiles := mapa(raiz, "profiles")
	_, existe := perfiles["supercreate"].(map[string]any)
	p := mapa(perfiles, "supercreate")
	iso := ahora.UTC().Format("2006-01-02T15:04:05.000Z")
	if !existe {
		p["created"] = iso
	}
	p["name"] = "SuperCreate"
	p["type"] = "custom"
	p["lastVersionId"] = "neoforge-" + neoforge
	p["gameDir"] = gameDir
	p["icon"] = iconoPerfil
	p["javaArgs"] = jvm
	p["lastUsed"] = iso
}

// Claves que deja el instalador de NeoForge (name, type, lastVersionId, icon) más las que el launcher agrega solo al abrirse.
var clavesPerfilNeoForge = map[string]bool{"name": true, "type": true, "lastVersionId": true, "icon": true, "created": true, "lastUsed": true}

// quitarPerfilNeoForge borra el perfil "NeoForge" que agrega el instalador de NeoForge, para que en el launcher solo se vea
// SuperCreate. Solo lo borra si está tal cual lo deja ese instalador (clave y nombre "NeoForge", tipo custom, versión
// neoforge-<ver>, sin carpeta, argumentos ni nada propio); si el jugador lo personalizó, lo deja y devuelve un aviso.
// Los perfiles del jugador (claves aleatorias que crea el launcher) nunca se tocan.
func quitarPerfilNeoForge(raiz map[string]any, ver string) (quitado bool, aviso string) {
	perfiles, _ := raiz["profiles"].(map[string]any)
	for k, v := range perfiles {
		if !strings.EqualFold(k, "neoforge") {
			continue
		}
		p, _ := v.(map[string]any)
		if p == nil || p["lastVersionId"] != "neoforge-"+ver {
			continue // otra versión de NeoForge: no es el que acaba de dejar el instalador
		}
		intacto := k == "NeoForge" && p["name"] == "NeoForge" && p["type"] == "custom"
		for c := range p {
			intacto = intacto && clavesPerfilNeoForge[c]
		}
		if !intacto {
			return false, "Dejé tu perfil \"" + k + "\" del launcher porque tiene cambios tuyos (carpeta, argumentos o nombre); puedes borrarlo a mano si no lo usas."
		}
		delete(perfiles, k)
		return true, ""
	}
	return false, ""
}

func argsJVM(gb int, agente string) string {
	return fmt.Sprintf("-Xmx%dG -XX:+UseG1GC -XX:+ParallelRefProcEnabled -XX:MaxGCPauseMillis=200 %s", gb, agente)
}

// Pone claves en la sección [General] de un .cfg tipo ini; conserva lo demás. Tolera BOM, líneas vacías al inicio y falta de [General].
func ponerIni(texto string, kv [][2]string) string {
	texto = strings.TrimPrefix(texto, "\ufeff")
	lineas := strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n")
	for len(lineas) > 0 && strings.TrimSpace(lineas[0]) == "" {
		lineas = lineas[1:]
	}
	gen := -1
	for i, l := range lineas {
		if strings.EqualFold(strings.TrimSpace(l), "[General]") {
			gen = i
			break
		}
	}
	if gen < 0 {
		lineas = append([]string{"[General]"}, lineas...)
		gen = 0
	}
	fin := len(lineas) // la sección termina en el siguiente "[...]"
	for i := gen + 1; i < len(lineas); i++ {
		if t := strings.TrimSpace(lineas[i]); strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			fin = i
			break
		}
	}
	for _, par := range kv {
		hecho := false
		for i := gen + 1; i < fin; i++ {
			if strings.HasPrefix(lineas[i], par[0]+"=") {
				lineas[i], hecho = par[0]+"="+par[1], true
			}
		}
		if !hecho {
			lineas = append(lineas[:gen+1], append([]string{par[0] + "=" + par[1]}, lineas[gen+1:]...)...)
			fin++
		}
	}
	return strings.TrimRight(strings.Join(lineas, "\n"), "\n") + "\n"
}

func prismMMC(mc, neoforge string) string {
	return fmt.Sprintf(`{
  "components": [
    {"important": true, "uid": "net.minecraft", "version": %q},
    {"uid": "net.neoforged", "version": %q}
  ],
  "formatVersion": 1
}
`, mc, neoforge)
}

// Crea o actualiza la instancia de Prism. cwd del juego = <inst>/minecraft.
func instanciaPrism(inst string, gb int, agente, mc, neoforge string) error {
	if err := os.MkdirAll(filepath.Join(inst, "minecraft"), 0o755); err != nil {
		return err
	}
	cfg := filepath.Join(inst, "instance.cfg")
	b, _ := os.ReadFile(cfg)
	txt := ponerIni(string(b), [][2]string{
		{"InstanceType", "OneSix"}, {"name", "SuperCreate"},
		{"OverrideJavaArgs", "true"}, {"JvmArgs", agente},
		{"OverrideMemory", "true"}, {"MaxMemAlloc", fmt.Sprint(gb * 1024)}, {"MinMemAlloc", "1024"},
	})
	if err := escribirAtomico(cfg, []byte(txt), 0o644); err != nil {
		return err
	}
	pack := filepath.Join(inst, "mmc-pack.json")
	if _, err := os.Stat(pack); err == nil {
		return nil // ya existe: no pisar componentes del jugador
	}
	return escribirAtomico(pack, []byte(prismMMC(mc, neoforge)), 0o644)
}

// Zip importable en CurseForge, con la lanzadera en overrides/.
func zipCurseForge(destino, jar, mc, neoforge, version string) error {
	f, err := os.Create(destino)
	if err != nil {
		return err
	}
	defer f.Close()
	z := zip.NewWriter(f)
	m := map[string]any{
		"minecraft":       map[string]any{"version": mc, "modLoaders": []any{map[string]any{"id": "neoforge-" + neoforge, "primary": true}}},
		"manifestType":    "minecraftModpack",
		"manifestVersion": 1,
		"name":            "SuperCreate",
		"version":         version,
		"author":          "SuperCreate",
		"files":           []any{},
		"overrides":       "overrides",
	}
	w, _ := z.Create("manifest.json")
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	if err := e.Encode(m); err != nil {
		return err
	}
	w, _ = z.Create("overrides/.supercreate/perfil-supercreate") // marcador: ver marcarPerfil
	w.Write([]byte("perfil creado por el instalador de SuperCreate\n"))
	w, _ = z.Create("overrides/" + jarNombre)
	b, err := os.ReadFile(jar)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, bytes.NewReader(b)); err != nil {
		return err
	}
	return z.Close()
}

// Pone javaArgsOverride en minecraftinstance.json (campo de CurseForge App). Devuelve si la clave ya existía: si no, no está
// verificado que esta versión de CurseForge la lea.
func parcharCF(ruta, agente string, ahora time.Time) (clavePresente bool, err error) {
	m, err := leerJSON(ruta)
	if err != nil {
		return false, err
	}
	if _, err := respaldar(ruta, ahora); err != nil {
		return false, err
	}
	_, clavePresente = m["javaArgsOverride"]
	m["javaArgsOverride"] = agente
	return clavePresente, guardarJSON(ruta, m)
}

// Carpeta donde dejar el zip: Escritorio normal, en español, o redirigido a OneDrive; si no, la carpeta personal.
func escritorio(casa string) string {
	for _, d := range []string{"Desktop", "Escritorio", filepath.Join("OneDrive", "Desktop"), filepath.Join("OneDrive", "Escritorio")} {
		if p := filepath.Join(casa, d); existe(p) {
			return p
		}
	}
	return casa
}
