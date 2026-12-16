// Instalador de SuperCreate: instala NeoForge, crea el perfil y coloca la
// lanzadera (-javaagent) que baja los mods en el primer "Jugar".
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const clienteURL = "https://raw.githubusercontent.com/Jose-5011/supercreate-pack/main/cliente.json"

type cliente struct {
	Version   string `json:"version"`
	Minecraft string `json:"minecraft"`
	Neoforge  string `json:"neoforge"`
	Lanzadera *struct {
		Version string `json:"version"`
		URL     string `json:"url"`
		SHA256  string `json:"sha256"`
	} `json:"lanzadera"`
}

var (
	fLauncher   = flag.String("launcher", "", "oficial | prism | curseforge | otra (salta el menú)")
	fSi         = flag.Bool("si", false, "no preguntar nada (automatización/pruebas)")
	fLanzadera  = flag.String("lanzadera", "", "archivo local de la lanzadera (pruebas)")
	fCarpeta    = flag.String("carpeta", "", "carpeta del perfil para 'otra'")
	fCliente    = flag.String("cliente", "", "cliente.json local en vez del de GitHub (pruebas)")
	fDesinstala = flag.Bool("desinstalar", false, "quita el perfil SuperCreate del launcher oficial")
	fConsola    = flag.Bool("consola", false, "usar la versión de texto en vez de la ventana (Windows)")
	fRAM        = flag.Int("ram", 0, "GB de memoria para el juego (0 = automático)")

	colorOn bool
	entrada *bufio.Reader
	logTxt  strings.Builder
	logDir  = os.TempDir()
)

func preguntar(p string) string {
	fmt.Print(p)
	if entrada == nil {
		entrada = bufio.NewReader(os.Stdin)
	}
	l, err := entrada.ReadString('\n')
	if err != nil && l == "" { // sin teclado (p. ej. abierto con doble clic sin terminal): no repetir la pregunta para siempre
		fmt.Println("\nNo hay terminal para contestar. Abre el instalador desde una terminal: ./" + filepath.Base(os.Args[0]))
		sinTerminal()
		os.Exit(2)
	}
	return strings.TrimSpace(l)
}

// Rutas base: todo sale de variables de entorno para poder redirigirlo en pruebas.
func casa() string { h, _ := os.UserHomeDir(); return h }

func datosApp() string { // %APPDATA% / Application Support / ~/.local/share
	switch runtime.GOOS {
	case "windows":
		if a := os.Getenv("APPDATA"); a != "" {
			return a
		}
		return filepath.Join(casa(), "AppData", "Roaming")
	case "darwin":
		return filepath.Join(casa(), "Library", "Application Support")
	}
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return x
	}
	return filepath.Join(casa(), ".local", "share")
}

func carpetaOficial() string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(datosApp(), ".minecraft")
	case "darwin":
		return filepath.Join(datosApp(), "minecraft")
	}
	return filepath.Join(casa(), ".minecraft")
}

func gameDirPropio() string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(datosApp(), ".supercreate")
	case "darwin":
		return filepath.Join(datosApp(), "supercreate")
	}
	return filepath.Join(casa(), ".supercreate")
}

func dirPrism() string { return filepath.Join(datosApp(), "PrismLauncher") }

func dirInstanciasPrism() string {
	base := dirPrism()
	if b, err := os.ReadFile(filepath.Join(base, "prismlauncher.cfg")); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if v, ok := strings.CutPrefix(strings.TrimSpace(l), "InstanceDir="); ok && v != "" {
				if filepath.IsAbs(v) {
					return v
				}
				return filepath.Join(base, v)
			}
		}
	}
	return filepath.Join(base, "instances")
}

func dirCurseForge() string { return filepath.Join(casa(), "curseforge", "minecraft", "Instances") }

func existe(p string) bool { _, err := os.Stat(p); return err == nil }

func cargarCliente() (*cliente, error) {
	var b []byte
	var err error
	if *fCliente != "" {
		b, err = os.ReadFile(*fCliente)
	} else {
		resp, e := http1.Get(clienteURL)
		if e != nil {
			return nil, fmt.Errorf("no pude bajar cliente.json (¿hay internet?): %w", e)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("cliente.json respondió %s", resp.Status)
		}
		b, err = io.ReadAll(resp.Body)
	}
	if err != nil {
		return nil, err
	}
	c := &cliente{}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("cliente.json inválido: %w", err)
	}
	if c.Minecraft == "" || c.Neoforge == "" {
		return nil, errors.New("cliente.json no trae minecraft/neoforge")
	}
	if *fLanzadera == "" && (c.Lanzadera == nil || c.Lanzadera.URL == "") {
		return nil, errors.New("cliente.json todavía no trae la lanzadera; avísale a José Luis")
	}
	return c, nil
}

// Deja la lanzadera en dir (verificando sha256) y devuelve su ruta.
func colocarLanzadera(dir string, c *cliente) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	rep.etapa(pasoLanzadera)
	jar := filepath.Join(dir, jarNombre)
	if *fLanzadera != "" {
		return jar, copiar(*fLanzadera, jar)
	}
	l := c.Lanzadera
	if !strings.EqualFold(sha256de(jar), l.SHA256) {
		info("Bajando la lanzadera " + l.Version + "...")
		if err := bajar(l.URL, jar); err != nil {
			return "", err
		}
		if got := sha256de(jar); !strings.EqualFold(got, l.SHA256) {
			os.Remove(jar)
			return "", fmt.Errorf("la lanzadera bajada no coincide con el sha256 esperado (%s)", got)
		}
	}
	ok("Lanzadera lista: " + jar)
	return jar, nil
}

// ¿Hay alguno de estos procesos corriendo? (solo Windows, con tasklist)
func procesoAbierto(procs ...string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	for _, p := range procs {
		out, _ := comando("tasklist", "/FI", "IMAGENAME eq "+p, "/NH").Output()
		if strings.Contains(strings.ToLower(string(out)), strings.ToLower(p)) {
			return true
		}
	}
	return false
}

func esperarCerrado(nombre string, procs ...string) error {
	for procesoAbierto(procs...) {
		if !rep.confirmar(nombre + " está abierto y reescribiría su configuración. Ciérralo por completo (también desde la bandeja junto al reloj).") {
			return errCancelado
		}
		if *fSi {
			return nil
		}
	}
	return nil
}

func esperarLauncherCerrado() error {
	return esperarCerrado("El launcher de Minecraft", "MinecraftLauncher.exe", "Minecraft.exe")
}

// Memoria para el juego: la elegida (--ram o el control de la ventana) o la sugerida, avisando si el equipo es justo.
func memoria() int {
	if *fRAM > 0 {
		return *fRAM
	}
	ram := ramGB()
	if ram > 0 && ram < 8 {
		aviso(fmt.Sprintf("Este equipo tiene ~%d GB de RAM; SuperCreate pide 8 GB o más y puede ir lento.", ram))
	}
	return memoriaGB(ram)
}

// NeoForge está instalado solo si están su json de versión y el cliente parcheado que genera el instalador en libraries/.
// NeoForge solo está completo si existen el json de la versión y los tres jars que generan los procesadores del instalador
// (Minecraft parchado srg/extra y neoforge-client). Si falta uno, FML arranca sin encontrar "minecraft" ni "neoforge".
func neoforgeInstalado(mc, ver string) bool {
	j := filepath.Join(mc, "versions", "neoforge-"+ver, "neoforge-"+ver+".json")
	b, err := os.ReadFile(j)
	if err != nil {
		return false
	}
	var v struct {
		Arguments struct{ Game []any } `json:"arguments"`
	}
	if json.Unmarshal(b, &v) != nil {
		return false
	}
	arg := func(k string) string {
		for i, a := range v.Arguments.Game {
			if a == k && i+1 < len(v.Arguments.Game) {
				s, _ := v.Arguments.Game[i+1].(string)
				return s
			}
		}
		return ""
	}
	mcv, nf := arg("--fml.mcVersion"), arg("--fml.neoFormVersion")
	if mcv == "" || nf == "" {
		return false
	}
	cl := mcv + "-" + nf
	for _, f := range []string{
		filepath.Join(mc, "libraries", "net", "neoforged", "neoforge", ver, "neoforge-"+ver+"-client.jar"),
		filepath.Join(mc, "libraries", "net", "minecraft", "client", cl, "client-"+cl+"-srg.jar"),
		filepath.Join(mc, "libraries", "net", "minecraft", "client", cl, "client-"+cl+"-extra.jar"),
	} {
		if st, err := os.Stat(f); err != nil || st.Size() == 0 {
			return false
		}
	}
	return true
}

// Pasos que ve el jugador (barra de progreso y lista con ✓).
const (
	pasoJava      = "Java 21"
	pasoMinecraft = "Minecraft base"
	pasoNeoForge  = "NeoForge"
	pasoLanzadera = "Lanzadera de SuperCreate"
	pasoPerfil    = "Perfil en el launcher"
	pasoInstancia = "Instancia"
)

// Corre el instalador de NeoForge pasando su salida en vivo al reportero; devuelve toda la salida.
func correrNeoForge(java, inst, mc string) (string, error) {
	cmd := comando(java, "-jar", inst, "--install-client", mc)
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	var todo strings.Builder
	listo := make(chan struct{})
	go func() {
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		n := int64(0)
		for sc.Scan() {
			todo.WriteString(sc.Text() + "\n")
			rep.detalle(sc.Text())
			// Avance aproximado: una instalación completa escribe ~9500 líneas.
			if n++; n%25 == 0 {
				rep.progreso(n, max(9500, n+n/10))
			}
		}
		rep.progreso(0, 0)
		io.Copy(io.Discard, pr)
		close(listo)
	}()
	err := cmd.Run()
	pw.Close()
	<-listo
	rep.detalle("")
	return todo.String(), err
}

// Archivos de perfiles del launcher oficial: el clásico y, si existe, el de la app de Microsoft Store/Xbox (el
// instalador de NeoForge escribe en los dos).
func archivosPerfiles(mc string) []string {
	l := []string{filepath.Join(mc, "launcher_profiles.json")}
	if ms := filepath.Join(mc, "launcher_profiles_microsoft_store.json"); existe(ms) {
		l = append(l, ms)
	}
	return l
}

func oficial(c *cliente) error {
	mc := carpetaOficial()
	perfiles := filepath.Join(mc, "launcher_profiles.json")
	if !existe(perfiles) {
		return fmt.Errorf("no encuentro %s. Abre el launcher oficial de Minecraft una vez, ciérralo y vuelve a correr este instalador", perfiles)
	}
	gd := gameDirPropio()
	logDir = gd
	os.MkdirAll(gd, 0o755)
	nfListo := neoforgeInstalado(mc, c.Neoforge)
	if nfListo {
		rep.plan(pasoNeoForge, pasoLanzadera, pasoPerfil)
	} else {
		rep.plan(pasoJava, pasoMinecraft, pasoNeoForge, pasoLanzadera, pasoPerfil)
	}
	if err := esperarLauncherCerrado(); err != nil {
		return err
	}
	// Respaldo antes de todo: el instalador de NeoForge también escribe en estos archivos.
	ahora := time.Now()
	for _, f := range archivosPerfiles(mc) {
		b, err := respaldar(f, ahora)
		if err != nil {
			return err
		}
		info("Respaldo: " + b)
	}

	if nfListo {
		rep.etapa(pasoNeoForge)
		ok("NeoForge " + c.Neoforge + " ya estaba instalado")
	} else {
		rep.etapa(pasoJava)
		java := buscarJava(mc, filepath.Join(gd, "java"))
		if java == "" {
			info("No encontré Java 21; bajando uno portátil (~50 MB)...")
			var err error
			if java, err = bajarJRE(filepath.Join(gd, "java")); err != nil {
				return fmt.Errorf("no pude conseguir Java: %w", err)
			}
		}
		info("Java: " + java)
		inst := filepath.Join(gd, "neoforge-installer.jar")
		rep.etapa(pasoMinecraft)
		info("Revisando el Minecraft " + c.Minecraft + " del launcher...")
		if err := repararVanilla(mc, c.Minecraft); err != nil {
			return fmt.Errorf("no pude preparar Minecraft %s: %w", c.Minecraft, err)
		}
		rep.etapa(pasoNeoForge)
		info("Bajando el instalador de NeoForge...")
		if err := bajar("https://maven.neoforged.net/releases/net/neoforged/neoforge/"+c.Neoforge+"/neoforge-"+c.Neoforge+"-installer.jar", inst); err != nil {
			return err
		}
		info("Instalando NeoForge (puede tardar unos minutos, no cierres la ventana)...")
		out, err := correrNeoForge(java, inst, mc)
		logTxt.WriteString(tail(out, 40) + "\n")
		if err != nil || !neoforgeInstalado(mc, c.Neoforge) {
			return fmt.Errorf("falló el instalador de NeoForge: %v\n%s", err, tail(out, 15))
		}
		os.Remove(inst)
		ok("NeoForge instalado")
	}

	jar, err := colocarLanzadera(gd, c)
	if err != nil {
		return err
	}
	agente, av := argAgente(jar)
	if av != "" {
		aviso(av)
	}
	rep.etapa(pasoPerfil)
	jvm := argsJVM(memoria(), agente)
	for _, f := range archivosPerfiles(mc) {
		m, err := leerJSON(f)
		if err != nil {
			return err
		}
		// Un solo perfil en el launcher: fuera el "NeoForge" que deja su instalador (solo si está intacto).
		if quitado, av := quitarPerfilNeoForge(m, c.Neoforge); quitado {
			info("Quité el perfil \"NeoForge\" que agrega su instalador (" + filepath.Base(f) + ")")
		} else if av != "" {
			aviso(av)
		}
		aplicarPerfil(m, gd, c.Neoforge, jvm, ahora)
		if err := guardarJSON(f, m); err != nil {
			return err
		}
	}
	marcar(gd)
	ok("Perfil SuperCreate creado en el launcher oficial")
	info("Argumento Java puesto en el perfil (para soporte): " + agente)
	return fin("el launcher oficial de Minecraft", "Abre el launcher oficial de Minecraft.", "Arriba a la izquierda del botón JUGAR elige el perfil SuperCreate (el del engranaje).", "Dale Jugar.")
}

func prism(c *cliente) error {
	rep.plan(pasoLanzadera, pasoInstancia)
	inst := filepath.Join(dirInstanciasPrism(), "SuperCreate")
	logDir = inst
	jar, err := colocarLanzadera(filepath.Join(inst, "minecraft"), c)
	if err != nil {
		return err
	}
	agente, av := argAgente(jar)
	if av != "" {
		aviso(av)
	}
	rep.etapa(pasoInstancia)
	if err := instanciaPrism(inst, memoria(), agente, c.Minecraft, c.Neoforge); err != nil {
		return err
	}
	marcar(filepath.Join(inst, "minecraft"))
	ok("Instancia SuperCreate lista en " + inst)
	return fin("Prism Launcher (Prism descargará NeoForge solo)", "Abre Prism Launcher (si estaba abierto, ciérralo y ábrelo de nuevo).", "Elige la instancia SuperCreate.", "Dale Iniciar: Prism baja NeoForge solo.")
}

func curseforge(c *cliente) error {
	var insts []string
	ents, _ := os.ReadDir(dirCurseForge())
	for _, e := range ents {
		if e.IsDir() && strings.Contains(strings.ToLower(e.Name()), "supercreate") && existe(filepath.Join(dirCurseForge(), e.Name(), "minecraftinstance.json")) {
			insts = append(insts, filepath.Join(dirCurseForge(), e.Name()))
		}
	}
	if len(insts) == 0 {
		rep.plan(pasoLanzadera, "Paquete para importar")
		jar, err := colocarLanzadera(filepath.Join(os.TempDir(), "supercreate-cf"), c)
		if err != nil {
			return err
		}
		rep.etapa("Paquete para importar")
		z := filepath.Join(escritorio(casa()), "SuperCreate-CurseForge.zip")
		if err := zipCurseForge(z, jar, c.Minecraft, c.Neoforge, c.Version); err != nil {
			return err
		}
		ok("Creé " + z)
		info("Impórtalo en CurseForge (Mis modpacks > Importar) y vuelve a abrir este instalador.")
		res.Launcher = "CurseForge"
		res.Pasos = []string{"En CurseForge ve a Minecraft > Mis modpacks > Crear perfil personalizado > Importar.", "Elige " + z + ".", "Cuando termine de importar, vuelve a abrir este instalador para terminar."}
		return nil
	}
	rep.plan(pasoLanzadera, pasoInstancia)
	if err := esperarCerrado("CurseForge", "CurseForge.exe", "Overwolf.exe"); err != nil {
		return err
	}
	for _, d := range insts {
		jar, err := colocarLanzadera(d, c)
		if err != nil {
			return err
		}
		agente, av := argAgente(jar)
		if av != "" {
			aviso(av)
		}
		rep.etapa(pasoInstancia)
		presente, err := parcharCF(filepath.Join(d, "minecraftinstance.json"), agente, time.Now())
		if err != nil {
			return err
		}
		if !presente {
			aviso("Este minecraftinstance.json no traía la clave javaArgsOverride: la escribí, pero NO está verificado que tu CurseForge la lea.")
			aviso("Si el juego no carga la lanzadera, abre la instancia > Opciones del perfil > Java y pega en argumentos: " + agente)
		}
		ok("Instancia parchada: " + d)
	}
	return fin("CurseForge (abre la instancia SuperCreate)", "Abre CurseForge.", "Ve a Minecraft > Mis modpacks y abre SuperCreate.", "Dale Jugar.")
}

func otra(c *cliente) error {
	rep.plan(pasoLanzadera)
	dir := *fCarpeta
	if dir == "" {
		dir = rep.carpeta("Arrastra aquí la carpeta del perfil (o escribe la ruta) y presiona Enter:")
	}
	dir = strings.Trim(strings.TrimSpace(dir), `"'`)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return fmt.Errorf("no existe la carpeta %q", dir)
	}
	logDir = dir
	jar, err := colocarLanzadera(dir, c)
	if err != nil {
		return err
	}
	agente, av := argAgente(jar)
	if av != "" {
		aviso(av)
	}
	res.Argumento = agente
	fmt.Println()
	titulo("  Pega esto en \"Argumentos de Java\" de tu launcher:")
	fmt.Println()
	decir("destacado", "      "+agente)
	fmt.Println()
	info("Prism: instancia > Configuración > Java > Argumentos de Java")
	info("Modrinth App: instancia > Configuración > Java y memoria > Argumentos")
	info("ATLauncher: instancia > Ajustes > Argumentos Java")
	info("Además la instancia debe ser Minecraft " + c.Minecraft + " con NeoForge " + c.Neoforge + ".")
	return fin("tu launcher",
		"Copia el argumento de arriba y pégalo en \"Argumentos de Java\" de tu instancia (Prism: Configuración > Java; Modrinth App: Configuración > Java y memoria; ATLauncher: Ajustes > Argumentos Java).",
		"La instancia debe ser Minecraft "+c.Minecraft+" con NeoForge "+c.Neoforge+".",
		"Dale Jugar.")
}

// El marcador es opcional: sin él el actualizador solo deja de apartar mods ajenos, así que un fallo no detiene nada.
func marcar(gameDir string) {
	if err := marcarPerfil(gameDir); err != nil {
		aviso("No pude crear el marcador del perfil: " + err.Error())
	}
	if err := ponerServidor(gameDir); err != nil {
		aviso("No pude agregar SuperCreate a la lista de servidores (agrégalo a mano: " + servidorIP + "): " + err.Error())
	}
}

func fin(launcher string, pasos ...string) error {
	res.Launcher = launcher
	res.Pasos = append(pasos, "La primera vez baja ~330 MB (los mods); las siguientes solo lo que cambie.")
	fmt.Println()
	titulo("Listo. Abre " + launcher + ", elige el perfil SuperCreate y dale Jugar.")
	info("La primera vez baja ~330 MB (los mods); las siguientes solo lo que cambie.")
	return nil
}

func desinstalar() error {
	mc := carpetaOficial()
	if err := esperarLauncherCerrado(); err != nil {
		return err
	}
	hubo := false
	for _, perfiles := range archivosPerfiles(mc) {
		m, err := leerJSON(perfiles)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if p, _ := m["profiles"].(map[string]any); p != nil && p["supercreate"] != nil {
			if _, err := respaldar(perfiles, time.Now()); err != nil {
				return err
			}
			delete(p, "supercreate")
			if err := guardarJSON(perfiles, m); err != nil {
				return err
			}
			hubo = true
		}
	}
	if hubo {
		ok("Perfil SuperCreate quitado del launcher oficial")
	} else {
		info("No había perfil SuperCreate en el launcher oficial.")
	}
	info("No borré nada más. Si quieres liberar espacio, puedes borrar a mano:")
	info("  " + gameDirPropio() + "  (mods, lanzadera y Java descargado)")
	info("  " + filepath.Join(mc, "versions") + "  (la carpeta neoforge-*, si ya no la usas)")
	info("  " + filepath.Join(dirInstanciasPrism(), "SuperCreate") + "  (si usaste Prism)")
	return nil
}

func tail(s string, n int) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	if len(l) > n {
		l = l[len(l)-n:]
	}
	return strings.Join(l, "\n")
}

type opcion struct {
	Clave     string `json:"clave"`
	Nombre    string `json:"nombre"`
	Detalle   string `json:"detalle"`
	Detectado bool   `json:"detectado"`
}

// Launchers conocidos y si están instalados.
func detectar() []opcion {
	return []opcion{
		{"oficial", "Launcher oficial", "Minecraft Launcher de Mojang/Microsoft", existe(filepath.Join(carpetaOficial(), "launcher_profiles.json"))},
		{"prism", "Prism Launcher", "Crea una instancia SuperCreate", existe(dirPrism())},
		{"curseforge", "CurseForge", "App de CurseForge", existe(dirCurseForge())},
		{"otra", "Otra carpeta", "Modrinth App, ATLauncher, SKLauncher...", true},
	}
}

// Menú: lanzadores detectados + "otra carpeta".
func elegir() string {
	if *fLauncher != "" {
		return *fLauncher
	}
	var ops []opcion
	for _, o := range detectar() {
		if o.Detectado {
			ops = append(ops, o)
		}
	}
	for {
		titulo("¿Con qué launcher vas a jugar?")
		for i, o := range ops {
			fmt.Printf("  %d) %s (%s)\n", i+1, o.Nombre, o.Detalle)
		}
		var n int
		fmt.Sscan(preguntar("  Escribe el número y presiona Enter: "), &n)
		if n >= 1 && n <= len(ops) {
			return ops[n-1].Clave
		}
		aviso("Opción no válida.")
	}
}

// Flujo común a consola y ventana.
func instalar(c *cliente, launcher string) error {
	res = resultado{Clave: launcher}
	switch launcher {
	case "oficial":
		return oficial(c)
	case "prism":
		return prism(c)
	case "curseforge":
		return curseforge(c)
	case "otra":
		return otra(c)
	}
	return fmt.Errorf("launcher desconocido: %s", launcher)
}

func correr() error {
	titulo("==============================")
	titulo("  SuperCreate · Instalador")
	titulo("==============================")
	if *fDesinstala {
		return desinstalar()
	}
	info("Este programa deja listo SuperCreate en tu launcher. No baja los mods: eso lo hace el juego al darle Jugar.")
	c, err := cargarCliente()
	if err != nil {
		return err
	}
	ok(fmt.Sprintf("Pack %s · Minecraft %s · NeoForge %s", c.Version, c.Minecraft, c.Neoforge))
	return instalar(c, elegir())
}

// Guarda el registro junto a lo instalado y devuelve su ruta ("" si no se pudo).
func guardarLog() string {
	os.MkdirAll(logDir, 0o755)
	f := filepath.Join(logDir, "supercreate-instalador.log")
	if os.WriteFile(f, []byte(logTxt.String()), 0o644) != nil {
		return ""
	}
	return f
}

func main() {
	flag.Parse()
	// En Windows se abre la ventana salvo que se pida la consola o se use un flag de prueba/soporte.
	if runtime.GOOS == "windows" && !*fConsola && *fLauncher == "" && !*fDesinstala && !*fSi {
		if ventana() {
			return
		}
	}
	prepararConsola()
	colorOn = activarColor()
	code := 0
	if err := correr(); err != nil {
		decir("error", "ERROR: "+err.Error())
		code = 1
	}
	if f := guardarLog(); f != "" {
		info("Registro: " + f)
	}
	if !*fSi {
		preguntar("\nPresiona Enter para cerrar...")
	}
	os.Exit(code)
}
