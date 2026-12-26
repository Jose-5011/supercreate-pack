package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestMemoria(t *testing.T) {
	for ram, want := range map[int]int{32: 8, 16: 8, 15: 8, 14: 6, 12: 6, 11: 4, 8: 4, 7: 4, 4: 4, 0: 4} {
		if got := memoriaGB(ram); got != want {
			t.Errorf("ram %d: %d, quería %d", ram, got, want)
		}
	}
}

func TestRutasRedirigidas(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("XDG_DATA_HOME", "")
	if got := carpetaOficial(); got != filepath.Join(h, ".minecraft") {
		t.Error(got)
	}
	if got := gameDirPropio(); got != filepath.Join(h, ".supercreate") {
		t.Error(got)
	}
	// InstanceDir de prismlauncher.cfg
	os.MkdirAll(dirPrism(), 0o755)
	os.WriteFile(filepath.Join(dirPrism(), "prismlauncher.cfg"), []byte("[General]\nInstanceDir=/x/inst\n"), 0o644)
	if got := dirInstanciasPrism(); got != "/x/inst" {
		t.Error(got)
	}
}

func TestPerfilConservaYEsIdempotente(t *testing.T) {
	d := t.TempDir()
	ruta := filepath.Join(d, "launcher_profiles.json")
	os.WriteFile(ruta, []byte(`{"profiles":{"otro":{"name":"x","extra":[1,2]}},"settings":{"crashAssistance":true,"big":1000000},"version":3,"raro":{"a":null}}`), 0o644)
	aplicar := func() string {
		m, err := leerJSON(ruta)
		if err != nil {
			t.Fatal(err)
		}
		aplicarPerfil(m, "/gd", "21.1.268", "-Xmx4G -javaagent:/j.jar", t0)
		if err := guardarJSON(ruta, m); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(ruta)
		return string(b)
	}
	a, b := aplicar(), aplicar()
	if a != b {
		t.Error("no es idempotente")
	}
	var m map[string]any
	json.Unmarshal([]byte(a), &m)
	p := m["profiles"].(map[string]any)
	if !reflect.DeepEqual(p["otro"], map[string]any{"name": "x", "extra": []any{1.0, 2.0}}) {
		t.Error("perdió el perfil ajeno")
	}
	if m["raro"] == nil || m["version"] != 3.0 || !strings.Contains(a, "1000000") {
		t.Error("perdió claves ajenas o cambió números")
	}
	sc := p["supercreate"].(map[string]any)
	if sc["lastVersionId"] != "neoforge-21.1.268" || sc["gameDir"] != "/gd" || sc["type"] != "custom" || sc["javaArgs"] != "-Xmx4G -javaagent:/j.jar" {
		t.Errorf("perfil mal: %v", sc)
	}
	if bak, err := respaldar(ruta, t0); err != nil || !strings.Contains(bak, ".bak-supercreate-20260102-030405") {
		t.Error("respaldo", bak, err)
	}
}

func TestPrism(t *testing.T) {
	inst := filepath.Join(t.TempDir(), "instances", "SuperCreate")
	for i := 0; i < 2; i++ {
		if err := instanciaPrism(inst, 4, "-javaagent:/j.jar", "1.21.1", "21.1.268"); err != nil {
			t.Fatal(err)
		}
	}
	cfg, _ := os.ReadFile(filepath.Join(inst, "instance.cfg"))
	for _, k := range []string{"[General]", "InstanceType=OneSix", "name=SuperCreate", "OverrideJavaArgs=true", "JvmArgs=-javaagent:/j.jar", "OverrideMemory=true", "MaxMemAlloc=4096", "MinMemAlloc=1024"} {
		if strings.Count(string(cfg), k) != 1 {
			t.Errorf("falta o repetido %q en:\n%s", k, cfg)
		}
	}
	var pk struct {
		Components []map[string]any
		FormatVer  int `json:"formatVersion"`
	}
	b, _ := os.ReadFile(filepath.Join(inst, "mmc-pack.json"))
	if err := json.Unmarshal(b, &pk); err != nil || len(pk.Components) != 2 || pk.Components[1]["version"] != "21.1.268" || pk.FormatVer != 1 {
		t.Errorf("mmc-pack mal: %s %v", b, err)
	}
	// Una instancia previa conserva sus otras claves.
	os.WriteFile(filepath.Join(inst, "instance.cfg"), []byte("[General]\nJvmArgs=viejo\nlastLaunchTime=5\n"), 0o644)
	instanciaPrism(inst, 3, "-javaagent:/n.jar", "1.21.1", "21.1.268")
	cfg, _ = os.ReadFile(filepath.Join(inst, "instance.cfg"))
	if !strings.Contains(string(cfg), "lastLaunchTime=5") || !strings.Contains(string(cfg), "JvmArgs=-javaagent:/n.jar") || strings.Contains(string(cfg), "viejo") {
		t.Errorf("actualización mal:\n%s", cfg)
	}
}

func TestParcheCurseForge(t *testing.T) {
	f := filepath.Join(t.TempDir(), "minecraftinstance.json")
	os.WriteFile(f, []byte(`{"name":"SuperCreate","javaArgsOverride":null,"otro":{"x":1}}`), 0o644)
	for i := 0; i < 2; i++ {
		pres, err := parcharCF(f, "-javaagent:/j.jar", t0)
		if err != nil || !pres {
			t.Fatal(pres, err)
		}
	}
	m, _ := leerJSON(f)
	if m["javaArgsOverride"] != "-javaagent:/j.jar" || m["name"] != "SuperCreate" || m["otro"] == nil {
		t.Errorf("%v", m)
	}
	if mm, _ := filepath.Glob(f + ".bak-supercreate-*"); len(mm) != 1 {
		t.Error("respaldo", mm)
	}
}

func TestZipCurseForge(t *testing.T) {
	d := t.TempDir()
	jar := filepath.Join(d, "a.jar")
	os.WriteFile(jar, []byte("JAR"), 0o644)
	z := filepath.Join(d, "x.zip")
	if err := zipCurseForge(z, jar, "1.21.1", "21.1.268", "1.5.1"); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(z)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	nombres := map[string]bool{}
	for _, f := range r.File {
		nombres[f.Name] = true
		if f.Name == "manifest.json" {
			rc, _ := f.Open()
			var m map[string]any
			json.NewDecoder(rc).Decode(&m)
			ml := m["minecraft"].(map[string]any)["modLoaders"].([]any)[0].(map[string]any)
			if ml["id"] != "neoforge-21.1.268" || ml["primary"] != true || m["overrides"] != "overrides" {
				t.Errorf("manifest mal: %v", m)
			}
		}
	}
	if !nombres["manifest.json"] || !nombres["overrides/"+jarNombre] || !nombres["overrides/.supercreate/perfil-supercreate"] {
		t.Error(nombres)
	}
}

func TestExtraerNoSaleDelDestino(t *testing.T) {
	d := t.TempDir()
	z := filepath.Join(d, "m.zip")
	f, _ := os.Create(z)
	w := zip.NewWriter(f)
	w.Create("../fuera.txt")
	w.Close()
	f.Close()
	if err := extraer(z, filepath.Join(d, "dst")); err == nil {
		t.Error("debió rechazar ../")
	}
}

func TestRutaSegura(t *testing.T) {
	for p, want := range map[string]bool{"/a/b.jar": true, "C:/ProgramData/x.jar": true, "/a b/x.jar": false, "C:/Users/José/x.jar": false, "": false, "/a\tb": false} {
		if got := rutaSegura(p); got != want {
			t.Errorf("%q: %v", p, got)
		}
	}
}

// Una rama por caso, con el SO y el sistema de archivos inyectados.
func TestRutaAgenteRamas(t *testing.T) {
	copias := map[string]string{}
	copiaOK := func(src, dst string) error { copias[dst] = src; return nil }
	copiaMal := func(string, string) error { return os.ErrPermission }
	corta := func(r string) func(string) string { return func(string) string { return r } }
	wjar := `C:\Users\José Luis\AppData\Roaming\.supercreate\` + jarNombre
	casos := []struct {
		nombre, jar string
		e           entornoAgente
		ruta        string
		avisa       bool
	}{
		{"linux segura", "/home/u/" + jarNombre, entornoAgente{goos: "linux"}, "/home/u/" + jarNombre, false},
		{"windows segura, barras", `C:\Users\ana\.supercreate\` + jarNombre, entornoAgente{goos: "windows"}, "C:/Users/ana/.supercreate/" + jarNombre, false},
		{"windows espacios -> 8.3", wjar, entornoAgente{goos: "windows", corta: corta(`C:\Users\JOSLUI~1\AppData\Roaming\.supercreate\` + jarNombre)}, "C:/Users/JOSLUI~1/AppData/Roaming/.supercreate/" + jarNombre, true},
		{"windows 8.3 con espacios se rechaza -> ProgramData", wjar, entornoAgente{goos: "windows", corta: corta(`C:\Mi carpeta\x.jar`), programData: `C:\ProgramData`, copiar: copiaOK}, "C:/ProgramData/SuperCreate/" + jarNombre, true},
		{"windows sin 8.3 -> ProgramData", wjar, entornoAgente{goos: "windows", corta: corta(""), programData: `C:\ProgramData\`, copiar: copiaOK}, "C:/ProgramData/SuperCreate/" + jarNombre, true},
		{"windows 8.3 no ASCII -> ProgramData", wjar, entornoAgente{goos: "windows", corta: corta(`C:\Usuarios\José\x.jar`), programData: `C:\ProgramData`, copiar: copiaOK}, "C:/ProgramData/SuperCreate/" + jarNombre, true},
		{"windows ProgramData con espacio -> relativa", wjar, entornoAgente{goos: "windows", corta: corta(""), programData: `D:\Datos Programa`, copiar: copiaOK}, jarNombre, true},
		{"windows ProgramData vacío -> relativa", wjar, entornoAgente{goos: "windows", corta: corta(""), copiar: copiaOK}, jarNombre, true},
		{"windows no se puede escribir -> relativa", wjar, entornoAgente{goos: "windows", corta: corta(""), programData: `C:\ProgramData`, copiar: copiaMal}, jarNombre, true},
		{"windows solo no ASCII (sin espacios)", `C:\Users\José\x\` + jarNombre, entornoAgente{goos: "windows", corta: corta(""), programData: `C:\ProgramData`, copiar: copiaOK}, "C:/ProgramData/SuperCreate/" + jarNombre, true},
		{"linux espacios -> ~/.supercreate-agente", "/home/u v/" + jarNombre, entornoAgente{goos: "linux", casa: "/home/ana", copiar: copiaOK}, "/home/ana/.supercreate-agente/" + jarNombre, true},
		{"mac no ASCII -> copia", "/Users/ana/Música/" + jarNombre, entornoAgente{goos: "darwin", casa: "/Users/ana", copiar: copiaOK}, "/Users/ana/.supercreate-agente/" + jarNombre, true},
		{"linux casa con espacios -> relativa", "/home/u v/" + jarNombre, entornoAgente{goos: "linux", casa: "/home/ana maría", copiar: copiaOK}, jarNombre, true},
		{"linux casa no ASCII -> relativa", "/home/u v/" + jarNombre, entornoAgente{goos: "linux", casa: "/home/maría", copiar: copiaOK}, jarNombre, true},
		{"linux copia falla -> relativa", "/home/u v/" + jarNombre, entornoAgente{goos: "linux", casa: "/home/ana", copiar: copiaMal}, jarNombre, true},
	}
	for _, c := range casos {
		ruta, av := rutaAgente(c.jar, c.e)
		if ruta != c.ruta || (av != "") != c.avisa {
			t.Errorf("%s: ruta %q aviso %q", c.nombre, ruta, av)
		}
	}
	if len(copias) == 0 {
		t.Error("nunca copió")
	}
}

func TestCopiarSiCambia(t *testing.T) {
	d := t.TempDir()
	src, dst := filepath.Join(d, "o.jar"), filepath.Join(d, "x", "y", "d.jar")
	os.WriteFile(src, []byte("uno"), 0o644)
	if err := copiarSiCambia(src, dst); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(src, []byte("dos"), 0o644)
	if err := copiarSiCambia(src, dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "dos" {
		t.Error(string(b))
	}
	if m, _ := filepath.Glob(dst + ".tmp*"); len(m) != 0 {
		t.Error("quedó un tmp", m)
	}
}

func TestMarcador(t *testing.T) {
	d := t.TempDir()
	if err := marcarPerfil(filepath.Join(d, "gd")); err != nil || !existe(filepath.Join(d, "gd", ".supercreate", "perfil-supercreate")) {
		t.Error("sin marcador", err)
	}
}

func TestJSONConBOMYAtomico(t *testing.T) {
	f := filepath.Join(t.TempDir(), "launcher_profiles.json")
	os.WriteFile(f, []byte("\xef\xbb\xbf{\"profiles\":{}}"), 0o644)
	m, err := leerJSON(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := guardarJSON(f, m); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f); strings.HasPrefix(string(b), "\xef\xbb\xbf") {
		t.Error("conservó el BOM")
	}
	if m, _ := filepath.Glob(f + ".tmp*"); len(m) != 0 {
		t.Error("quedó un tmp", m)
	}
}

func TestPonerIniRobusto(t *testing.T) {
	kv := [][2]string{{"JvmArgs", "-javaagent:/j.jar"}, {"name", "SuperCreate"}}
	casos := map[string]string{
		"vacío":               "",
		"BOM y líneas vacías": "\ufeff\n\n[General]\nJvmArgs=viejo\nlastLaunchTime=5\n",
		"sin [General]":       "lastLaunchTime=5\n[Otra]\nJvmArgs=ajeno\n",
		"CRLF":                "[General]\r\nJvmArgs=viejo\r\nname=x\r\n",
	}
	for n, in := range casos {
		out := ponerIni(in, kv)
		if !strings.HasPrefix(out, "[General]\n") || strings.Count(out, "[General]") != 1 || strings.Count(out, "JvmArgs=-javaagent:/j.jar") != 1 || strings.Count(out, "name=SuperCreate") != 1 || strings.Contains(out, "\r") || strings.Contains(out, "\ufeff") {
			t.Errorf("%s:\n%s", n, out)
		}
		if ponerIni(out, kv) != out {
			t.Errorf("%s: no es idempotente", n)
		}
	}
	if o := ponerIni("lastLaunchTime=5\n[Otra]\nJvmArgs=ajeno\n", kv); !strings.Contains(o, "JvmArgs=ajeno") || !strings.Contains(o, "lastLaunchTime=5") {
		t.Error("tocó otra sección o perdió claves:\n" + o)
	}
}

func TestParcheCFClaveAusente(t *testing.T) {
	f := filepath.Join(t.TempDir(), "minecraftinstance.json")
	os.WriteFile(f, []byte(`{"name":"SuperCreate"}`), 0o644)
	if pres, err := parcharCF(f, "-javaagent:/j.jar", t0); err != nil || pres {
		t.Error(pres, err)
	}
	if m, _ := leerJSON(f); m["javaArgsOverride"] != "-javaagent:/j.jar" {
		t.Error(m)
	}
}

func TestEscritorio(t *testing.T) {
	h := t.TempDir()
	if escritorio(h) != h {
		t.Error("sin carpetas debe caer a la personal")
	}
	os.MkdirAll(filepath.Join(h, "OneDrive", "Escritorio"), 0o755)
	if got := escritorio(h); got != filepath.Join(h, "OneDrive", "Escritorio") {
		t.Error(got)
	}
	os.MkdirAll(filepath.Join(h, "Desktop"), 0o755)
	if got := escritorio(h); got != filepath.Join(h, "Desktop") {
		t.Error(got)
	}
}

func TestNeoforgeInstalado(t *testing.T) {
	mc := t.TempDir()
	v := "21.1.268"
	if neoforgeInstalado(mc, v) {
		t.Error("vacío")
	}
	j := filepath.Join(mc, "versions", "neoforge-"+v, "neoforge-"+v+".json")
	os.MkdirAll(filepath.Dir(j), 0o755)
	os.WriteFile(j, []byte(`{"arguments":{"game":["--fml.mcVersion","1.21.1","--fml.neoFormVersion","20240808.144430"]}}`), 0o644)
	if neoforgeInstalado(mc, v) {
		t.Error("solo el json (instalación a medias) no cuenta")
	}
	poner := func(f string) {
		os.MkdirAll(filepath.Dir(f), 0o755)
		os.WriteFile(f, []byte("x"), 0o644)
	}
	poner(filepath.Join(mc, "libraries", "net", "neoforged", "neoforge", v, "neoforge-"+v+"-client.jar"))
	cl := filepath.Join(mc, "libraries", "net", "minecraft", "client", "1.21.1-20240808.144430")
	poner(filepath.Join(cl, "client-1.21.1-20240808.144430-srg.jar"))
	if neoforgeInstalado(mc, v) {
		t.Error("sin client-extra (el caso del crash: FML no encuentra minecraft) no cuenta")
	}
	poner(filepath.Join(cl, "client-1.21.1-20240808.144430-extra.jar"))
	if !neoforgeInstalado(mc, v) {
		t.Error("completa")
	}
}

func TestHTMLVentana(t *testing.T) {
	h := htmlVentana()
	if strings.Contains(h, "{{") || !strings.Contains(h, "data:image/svg+xml;base64,") || !strings.Contains(h, "data:image/png;base64,") {
		t.Error("faltan recursos en la página")
	}
	for _, f := range []string{"sc_inicio", "sc_instalar", "sc_responder", "sc_desinstalar", "evento("} {
		if !strings.Contains(h, f) {
			t.Error("falta", f)
		}
	}
	if out := os.Getenv("SC_HTML_OUT"); out != "" { // para capturas: SC_HTML_OUT=/ruta/x.html go test -run HTML
		os.WriteFile(out, []byte(h), 0o644)
	}
}

// Perfil tal como lo deja el instalador de NeoForge 21.1.x (claves verificadas en su ClientInstall).
const perfilNF = `{"name":"NeoForge","type":"custom","lastVersionId":"neoforge-21.1.268","icon":"data:image/png;base64,AAAB"}`

func TestQuitarPerfilNeoForge(t *testing.T) {
	casos := []struct {
		nombre, perfiles string
		quitado, avisa   bool
		quedan           []string
	}{
		{"recién creado", `{"NeoForge":` + perfilNF + `,"abc123":{"name":"Mi survival","type":"custom","lastVersionId":"1.21.1"}}`, true, false, []string{"abc123"}},
		{"con fechas que agrega el launcher", `{"NeoForge":{"name":"NeoForge","type":"custom","lastVersionId":"neoforge-21.1.268","created":"x","lastUsed":"y"}}`, true, false, nil},
		{"con carpeta propia: se deja", `{"NeoForge":{"name":"NeoForge","type":"custom","lastVersionId":"neoforge-21.1.268","gameDir":"C:/mods"}}`, false, true, []string{"NeoForge"}},
		{"con argumentos: se deja", `{"NeoForge":{"name":"NeoForge","type":"custom","lastVersionId":"neoforge-21.1.268","javaArgs":"-Xmx8G"}}`, false, true, []string{"NeoForge"}},
		{"renombrado: se deja", `{"NeoForge":{"name":"Mi NeoForge","type":"custom","lastVersionId":"neoforge-21.1.268"}}`, false, true, []string{"NeoForge"}},
		{"otra versión de NeoForge: no es el nuestro", `{"NeoForge":{"name":"NeoForge","type":"custom","lastVersionId":"neoforge-21.1.100"}}`, false, false, []string{"NeoForge"}},
		{"perfil del jugador llamado NeoForge (clave aleatoria)", `{"f00d":{"name":"NeoForge","type":"custom","lastVersionId":"neoforge-21.1.268"}}`, false, false, []string{"f00d"}},
		{"el de SuperCreate nunca", `{"supercreate":{"name":"SuperCreate","type":"custom","lastVersionId":"neoforge-21.1.268"}}`, false, false, []string{"supercreate"}},
		{"sin perfiles", `{}`, false, false, nil},
	}
	for _, c := range casos {
		var m map[string]any
		if err := json.Unmarshal([]byte(`{"profiles":`+c.perfiles+`}`), &m); err != nil {
			t.Fatal(c.nombre, err)
		}
		q, av := quitarPerfilNeoForge(m, "21.1.268")
		if q != c.quitado || (av != "") != c.avisa {
			t.Errorf("%s: quitado=%v aviso=%q", c.nombre, q, av)
		}
		var quedan []string
		for k := range m["profiles"].(map[string]any) {
			quedan = append(quedan, k)
		}
		if !reflect.DeepEqual(quedan, c.quedan) {
			t.Errorf("%s: quedan %v, quería %v", c.nombre, quedan, c.quedan)
		}
	}
}

func TestIconoPerfil(t *testing.T) {
	m := map[string]any{}
	aplicarPerfil(m, "/gd", "21.1.268", "-Xmx4G", t0)
	ic, _ := m["profiles"].(map[string]any)["supercreate"].(map[string]any)["icon"].(string)
	b64, ok := strings.CutPrefix(ic, "data:image/png;base64,")
	if !ok {
		t.Fatalf("icono: %.40q", ic)
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Dx() != 128 || img.Bounds().Dy() != 128 {
		t.Errorf("el icono debe ser un PNG de 128x128: %v %v", err, img.Bounds())
	}
}

// Flujo completo del launcher oficial con NeoForge ya instalado (sin red): un solo perfil, con icono, en los dos archivos.
func TestOficialUnSoloPerfil(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("XDG_DATA_HOME", "")
	mc := carpetaOficial()
	v := "21.1.268"
	poner := func(f, s string) {
		os.MkdirAll(filepath.Dir(f), 0o755)
		os.WriteFile(f, []byte(s), 0o644)
	}
	poner(filepath.Join(mc, "versions", "neoforge-"+v, "neoforge-"+v+".json"), `{"arguments":{"game":["--fml.mcVersion","1.21.1","--fml.neoFormVersion","20240808.144430"]}}`)
	cl := filepath.Join(mc, "libraries", "net", "minecraft", "client", "1.21.1-20240808.144430")
	poner(filepath.Join(mc, "libraries", "net", "neoforged", "neoforge", v, "neoforge-"+v+"-client.jar"), "x")
	poner(filepath.Join(cl, "client-1.21.1-20240808.144430-srg.jar"), "x")
	poner(filepath.Join(cl, "client-1.21.1-20240808.144430-extra.jar"), "x")
	ajeno := `"abc":{"name":"Mi survival","type":"custom","lastVersionId":"1.21.1","gameDir":"/x"}`
	poner(filepath.Join(mc, "launcher_profiles.json"), `{"profiles":{"NeoForge":`+perfilNF+`,`+ajeno+`},"version":3}`)
	poner(filepath.Join(mc, "launcher_profiles_microsoft_store.json"), `{"profiles":{"NeoForge":`+perfilNF+`}}`)
	jar := filepath.Join(h, "lanzadera.jar")
	poner(jar, "JAR")
	*fLanzadera, *fRAM, *fSi = jar, 5, true
	defer func() { *fLanzadera, *fRAM, *fSi = "", 0, false }()
	rep = silencio{}
	defer func() { rep = consola{} }()

	if err := instalar(&cliente{Version: "1.7.0", Minecraft: "1.21.1", Neoforge: v}, "oficial"); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"launcher_profiles.json", "launcher_profiles_microsoft_store.json"} {
		m, err := leerJSON(filepath.Join(mc, f))
		if err != nil {
			t.Fatal(err)
		}
		p := m["profiles"].(map[string]any)
		if p["NeoForge"] != nil {
			t.Errorf("%s: quedó el perfil NeoForge", f)
		}
		sc, _ := p["supercreate"].(map[string]any)
		if sc == nil || sc["icon"] != iconoPerfil || !strings.Contains(sc["javaArgs"].(string), "-Xmx5G") {
			t.Errorf("%s: perfil SuperCreate mal: %v", f, sc)
		}
		if bak, _ := filepath.Glob(filepath.Join(mc, f+".bak-supercreate-*")); len(bak) != 1 {
			t.Errorf("%s: respaldo %v", f, bak)
		}
	}
	m, _ := leerJSON(filepath.Join(mc, "launcher_profiles.json"))
	if p := m["profiles"].(map[string]any); p["abc"] == nil || len(p) != 2 {
		t.Errorf("perfiles finales: %v", p)
	}
	if res.Launcher == "" || len(res.Pasos) == 0 {
		t.Errorf("resultado vacío: %+v", res)
	}
}

type silencio struct{}

func (silencio) linea(string, string)  {}
func (silencio) plan(...string)        {}
func (silencio) etapa(string)          {}
func (silencio) progreso(int64, int64) {}
func (silencio) detalle(string)        {}
func (silencio) confirmar(string) bool { return true }
func (silencio) carpeta(string) string { return "" }

func TestServidorEnLista(t *testing.T) {
	// Lista previa del jugador con etiquetas extra (icono, texturas) que deben sobrevivir.
	previo := []etiqueta{{9, "servers", lista{10, []any{
		[]etiqueta{{8, "name", "Otro"}, {8, "ip", "mc.ejemplo.com"}, {8, "icon", "AAAA"}, {1, "acceptTextures", byte(1)}},
	}}}}
	var w bytes.Buffer
	w.WriteByte(10)
	escribirCadena(&w, "")
	escribirValor(&w, 10, previo)

	nuevo, err := agregarServidor(w.Bytes())
	if err != nil || nuevo == nil {
		t.Fatalf("agregar: %v", err)
	}
	if !bytes.Contains(nuevo, []byte(servidorIP)) || !bytes.Contains(nuevo, []byte("mc.ejemplo.com")) || !bytes.Contains(nuevo, []byte("acceptTextures")) {
		t.Fatal("perdió entradas o no agregó la nueva")
	}
	if otra, err := agregarServidor(nuevo); err != nil || otra != nil {
		t.Fatalf("no es idempotente: %v", err)
	}
	if _, err := agregarServidor([]byte{1, 2, 3}); err == nil {
		t.Fatal("aceptó un archivo corrupto")
	}

	d := t.TempDir()
	if err := ponerServidor(d); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(d, "servers.dat"))
	if !bytes.Contains(b, []byte(servidorIP)) {
		t.Fatal("no creó servers.dat")
	}
	if err := ponerServidor(d); err != nil || existe(filepath.Join(d, "servers.dat.bak-supercreate")) {
		t.Fatal("segunda vez no debería tocar nada")
	}
}
