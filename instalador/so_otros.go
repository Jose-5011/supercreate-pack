//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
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

func prepararConsola() {}

func ventana() bool { return false }
