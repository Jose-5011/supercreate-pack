//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func activarColor() bool { return true }

func rutaCorta(string) string { return "" }

func ramGB() int {
	if runtime.GOOS == "darwin" {
		b, err := exec.Command("sysctl", "-n", "hw.memsize").Output()
		n, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
		if err != nil {
			return 0
		}
		return int((n + 1<<29) >> 30)
	}
	b, _ := os.ReadFile("/proc/meminfo")
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemTotal:" {
			kb, _ := strconv.ParseInt(f[1], 10, 64)
			return int((kb*1024 + 1<<29) >> 30)
		}
	}
	return 0
}

func comando(nombre string, args ...string) *exec.Cmd { return exec.Command(nombre, args...) }

// Con doble clic en Linux/Mac no hay terminal: el instalador se vuelve a abrir dentro de una.
func prepararConsola() {
	if hayTerminal() || os.Getenv("SC_EN_TERMINAL") != "" || *fSi || *fLauncher != "" || *fDesinstala {
		return
	}
	yo, err := os.Executable()
	if err != nil {
		return
	}
	args := append([]string{yo}, os.Args[1:]...)
	if runtime.GOOS == "darwin" {
		if exec.Command("open", "-a", "Terminal", yo).Start() == nil {
			os.Exit(0)
		}
		return
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	for _, t := range terminales {
		ruta, err := exec.LookPath(t[0])
		if err != nil {
			continue
		}
		c := exec.Command(ruta, append(t[1:], args...)...)
		c.Env = append(os.Environ(), "SC_EN_TERMINAL=1")
		if c.Start() != nil {
			continue
		}
		fin := make(chan error, 1)
		go func() { fin <- c.Wait() }()
		select {
		case err := <-fin: // algunas (gnome-terminal) delegan y salen con 0; si falló, probar la siguiente
			if err == nil {
				os.Exit(0)
			}
		case <-time.After(2 * time.Second): // sigue abierta: el instalador ya corre ahí
			os.Exit(0)
		}
	}
}

// Terminal y el argumento tras el cual va el comando a ejecutar.
var terminales = [][]string{
	{"x-terminal-emulator", "-e"}, {"gnome-terminal", "--"}, {"konsole", "-e"}, {"xfce4-terminal", "-x"},
	{"kgx", "--"}, {"ptyxis", "--"}, {"mate-terminal", "-x"}, {"lxterminal", "-e"}, {"tilix", "-e"},
	{"kitty"}, {"alacritty", "-e"}, {"wezterm", "start", "--"}, {"foot"}, {"xterm", "-e"},
}

func hayTerminal() bool {
	st, err := os.Stdin.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull) // con doble clic la entrada suele ser /dev/null, que también es "de caracteres"
	return err != nil || !os.SameFile(st, null)
}

// Aviso gráfico si no hubo forma de abrir una terminal.
func sinTerminal() {
	m := "No encontré una terminal. Abre una y ejecuta el instalador desde ahí."
	if exec.Command("zenity", "--error", "--title=SuperCreate", "--text="+m).Run() == nil {
		return
	}
	if exec.Command("kdialog", "--error", m).Run() == nil {
		return
	}
	exec.Command("notify-send", "SuperCreate", m).Run()
}

func ventana() bool { return false }
