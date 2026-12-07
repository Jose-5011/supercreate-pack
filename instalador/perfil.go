package main

// Funciones puras de edición de archivos de launchers (fáciles de probar).

import (
	"archive/zip"
	"bytes"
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

// RAM total (GB) -> memoria para el juego.
func memoriaGB(ram int) int {
	switch {
	case ram >= 12:
		return 6
	case ram >= 8:
		return 4
	}
	return 3
}

// El launcher oficial parte los args por espacios y no respeta comillas:
// con espacios usamos ruta corta 8.3 (Windows) o relativa (el cwd es el gameDir).
func argAgente(jar string) (arg, aviso string) {
	if !strings.Contains(jar, " ") {
		return "-javaagent:" + jar, ""
	}
	if runtime.GOOS == "windows" {
		if c := rutaCorta(jar); c != "" && !strings.Contains(c, " ") {
			return "-javaagent:" + c, ""
		}
	}
	return "-javaagent:" + filepath.Base(jar), "La ruta tiene espacios; uso ruta relativa (" + jarNombre + "), que funciona porque el launcher corre dentro de esa carpeta."
}

func leerJSON(ruta string) (map[string]any, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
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
	return os.WriteFile(ruta, b.Bytes(), 0o644)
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
	p["icon"] = "Furnace"
	p["javaArgs"] = jvm
	p["lastUsed"] = iso
}

func argsJVM(gb int, agente string) string {
	return fmt.Sprintf("-Xmx%dG -XX:+UseG1GC -XX:+ParallelRefProcEnabled -XX:MaxGCPauseMillis=200 %s", gb, agente)
}

// Pone claves en un .cfg tipo ini (sección [General]); conserva lo demás.
func ponerIni(texto string, kv [][2]string) string {
	lineas := strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n")
	if strings.TrimSpace(texto) == "" {
		lineas = []string{"[General]"}
	}
	for _, par := range kv {
		hecho := false
		for i, l := range lineas {
			if strings.HasPrefix(l, par[0]+"=") {
				lineas[i], hecho = par[0]+"="+par[1], true
			}
		}
		if !hecho {
			lineas = append(lineas[:1], append([]string{par[0] + "=" + par[1]}, lineas[1:]...)...)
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
	if err := os.WriteFile(cfg, []byte(txt), 0o644); err != nil {
		return err
	}
	pack := filepath.Join(inst, "mmc-pack.json")
	if _, err := os.Stat(pack); err == nil {
		return nil // ya existe: no pisar componentes del jugador
	}
	return os.WriteFile(pack, []byte(prismMMC(mc, neoforge)), 0o644)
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

// Pone javaArgsOverride en minecraftinstance.json (campo de CurseForge App; sin verificar en vivo).
func parcharCF(ruta, agente string, ahora time.Time) error {
	m, err := leerJSON(ruta)
	if err != nil {
		return err
	}
	if _, err := respaldar(ruta, ahora); err != nil {
		return err
	}
	m["javaArgsOverride"] = agente
	return guardarJSON(ruta, m)
}
