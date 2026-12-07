package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestMemoria(t *testing.T) {
	for ram, want := range map[int]int{32: 6, 12: 6, 11: 4, 8: 4, 7: 3, 4: 3, 0: 3} {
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
		if err := parcharCF(f, "-javaagent:/j.jar", t0); err != nil {
			t.Fatal(err)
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
	if !nombres["manifest.json"] || !nombres["overrides/"+jarNombre] {
		t.Error(nombres)
	}
}

func TestRutaConEspacios(t *testing.T) {
	if a, av := argAgente("/a/b/" + jarNombre); a != "-javaagent:/a/b/"+jarNombre || av != "" {
		t.Error(a, av)
	}
	if a, av := argAgente("/a b/" + jarNombre); a != "-javaagent:"+jarNombre || av == "" {
		t.Error(a, av)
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
