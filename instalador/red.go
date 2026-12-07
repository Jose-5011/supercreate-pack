package main

// Descargas, extracción y búsqueda de Java.

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var http1 = &http.Client{Timeout: 30 * time.Minute}

func bajar(url, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	r, err := http1.Get(url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s respondió %s", url, r.Status)
	}
	f, err := os.Create(dest + ".part")
	if err != nil {
		return err
	}
	var hecho, ultimo int64
	buf := make([]byte, 64<<10)
	for {
		n, e := r.Body.Read(buf)
		f.Write(buf[:n])
		hecho += int64(n)
		if r.ContentLength > 0 && (hecho-ultimo)*20 >= r.ContentLength {
			ultimo = hecho
			fmt.Printf("\r  %d%%  ", hecho*100/r.ContentLength)
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			f.Close()
			return e
		}
	}
	fmt.Print("\r      \r")
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(dest+".part", dest)
}

func sha256de(ruta string) string {
	f, err := os.Open(ruta)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}

func copiar(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o755)
}

// Evita rutas que se salen de destino (zip-slip).
func dentro(dest, nombre string) (string, error) {
	p := filepath.Join(dest, nombre)
	if p != filepath.Clean(dest) && !strings.HasPrefix(p, filepath.Clean(dest)+string(filepath.Separator)) {
		return "", fmt.Errorf("ruta sospechosa en el archivo: %s", nombre)
	}
	return p, nil
}

func extraer(arch, dest string) error {
	if strings.HasSuffix(arch, ".zip") {
		z, err := zip.OpenReader(arch)
		if err != nil {
			return err
		}
		defer z.Close()
		for _, e := range z.File {
			p, err := dentro(dest, e.Name)
			if err != nil {
				return err
			}
			if e.FileInfo().IsDir() {
				os.MkdirAll(p, 0o755)
				continue
			}
			os.MkdirAll(filepath.Dir(p), 0o755)
			rc, err := e.Open()
			if err != nil {
				return err
			}
			f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err == nil {
				_, err = io.Copy(f, rc)
				f.Close()
			}
			rc.Close()
			if err != nil {
				return err
			}
		}
		return nil
	}
	f, err := os.Open(arch)
	if err != nil {
		return err
	}
	defer f.Close()
	g, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	t := tar.NewReader(g)
	for {
		h, err := t.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		p, err := dentro(dest, h.Name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(p, 0o755)
		case tar.TypeSymlink:
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.Symlink(h.Linkname, p)
		case tar.TypeReg:
			os.MkdirAll(filepath.Dir(p), 0o755)
			o, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(h.Mode)|0o700)
			if err != nil {
				return err
			}
			_, err = io.Copy(o, t)
			o.Close()
			if err != nil {
				return err
			}
		}
	}
}

var reVersion = regexp.MustCompile(`version "(\d+)(?:\.(\d+))?`)

// Versión mayor de un ejecutable java (0 si no corre).
func majorJava(java string) int {
	b, _ := exec.Command(java, "-version").CombinedOutput()
	m := reVersion.FindStringSubmatch(string(b))
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	if n == 1 && m[2] != "" { // "1.8.0" -> 8
		n, _ = strconv.Atoi(m[2])
	}
	return n
}

func exeJava() string {
	if runtime.GOOS == "windows" {
		return "java.exe"
	}
	return "java"
}

// Primer Java >= 21 de: runtimes del launcher, JAVA_HOME, PATH, nuestro JRE descargado.
func buscarJava(mc, dirJava string) string {
	e := exeJava()
	var pats []string
	rt := func(base string) {
		pats = append(pats,
			filepath.Join(base, "runtime", "*", "*", "*", "bin", e),
			filepath.Join(base, "runtime", "*", "*", "*", "jre.bundle", "Contents", "Home", "bin", e))
	}
	if mc != "" {
		rt(mc)
	}
	if runtime.GOOS == "windows" {
		rt(filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", "Microsoft.4297127D64EC6_8wekyb3d8bbwe", "LocalCache", "Local"))
		pf := os.Getenv("ProgramFiles(x86)")
		if pf == "" {
			pf = `C:\Program Files (x86)`
		}
		rt(filepath.Join(pf, "Minecraft Launcher"))
	}
	pats = append(pats, filepath.Join(dirJava, "*", "bin", e), filepath.Join(dirJava, "*", "Contents", "Home", "bin", e))
	var cand []string
	for _, p := range pats {
		m, _ := filepath.Glob(p)
		cand = append(cand, m...)
	}
	if h := os.Getenv("JAVA_HOME"); h != "" {
		cand = append(cand, filepath.Join(h, "bin", e))
	}
	if p, err := exec.LookPath("java"); err == nil {
		cand = append(cand, p)
	}
	for _, c := range cand {
		if majorJava(c) >= 21 {
			return c
		}
	}
	return ""
}

// Baja un JRE 21 portátil de Adoptium a dirJava y devuelve su java.
func bajarJRE(dirJava string) (string, error) {
	so := map[string]string{"windows": "windows", "darwin": "mac", "linux": "linux"}[runtime.GOOS]
	arq := "x64"
	if runtime.GOARCH == "arm64" {
		arq = "aarch64"
	}
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	url := "https://api.adoptium.net/v3/binary/latest/21/ga/" + so + "/" + arq + "/jre/hotspot/normal/eclipse"
	arch := filepath.Join(dirJava, "jre21"+ext)
	if err := bajar(url, arch); err != nil {
		return "", err
	}
	defer os.Remove(arch)
	if err := extraer(arch, dirJava); err != nil {
		return "", err
	}
	if j := buscarJava("", dirJava); j != "" {
		return j, nil
	}
	return "", fmt.Errorf("se descargó el JRE pero no encuentro java dentro de %s", dirJava)
}

// repararVanilla revisa versions/<v>/<v>.jar contra el sha1 que publica Mojang y lo vuelve a bajar si falta o está dañado.
// El instalador de NeoForge reutiliza ese jar sin verificarlo: uno cortado hace fallar sus procesadores ("zip END header not found")
// y deja NeoForge a medias (FML arranca sin encontrar minecraft ni neoforge).
func repararVanilla(mc, ver string) error {
	var man struct {
		Versions []struct{ ID, URL string } `json:"versions"`
	}
	if err := bajarJSONa("https://piston-meta.mojang.com/mc/game/version_manifest_v2.json", &man); err != nil {
		return err
	}
	url := ""
	for _, v := range man.Versions {
		if v.ID == ver {
			url = v.URL
		}
	}
	if url == "" {
		return fmt.Errorf("Mojang no lista la versión %s", ver)
	}
	var vj struct {
		Downloads struct {
			Client struct{ SHA1, URL string } `json:"client"`
		} `json:"downloads"`
	}
	if err := bajarJSONa(url, &vj); err != nil {
		return err
	}
	jar := filepath.Join(mc, "versions", ver, ver+".jar")
	if sha1de(jar) == vj.Downloads.Client.SHA1 {
		return nil
	}
	if existe(jar) {
		aviso("El Minecraft " + ver + " de tu launcher está dañado; lo vuelvo a bajar.")
	}
	if err := bajar(vj.Downloads.Client.URL, jar); err != nil {
		return err
	}
	if sha1de(jar) != vj.Downloads.Client.SHA1 {
		return fmt.Errorf("el Minecraft %s bajado no coincide con el de Mojang; revisa tu conexión y reintenta", ver)
	}
	return nil
}

func bajarJSONa(url string, v any) error {
	r, err := http1.Get(url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s respondió %s", url, r.Status)
	}
	return json.NewDecoder(r.Body).Decode(v)
}

func sha1de(ruta string) string {
	f, err := os.Open(ruta)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha1.New()
	io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}
