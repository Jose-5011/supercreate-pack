//go:build windows

package main

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

var k32 = syscall.NewLazyDLL("kernel32.dll")

// Activa los colores ANSI de la consola; si falla, se imprime sin color.
func activarColor() bool {
	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return false
	}
	var m uint32
	if r, _, _ := k32.NewProc("GetConsoleMode").Call(uintptr(h), uintptr(unsafe.Pointer(&m))); r == 0 {
		return false
	}
	r, _, _ := k32.NewProc("SetConsoleMode").Call(uintptr(h), uintptr(m|0x0004))
	return r != 0
}

// El .exe es de subsistema GUI (sin ventana negra detrás). Para --consola: si la salida ya va a un archivo o tubería se
// respeta; si no, se abre una consola propia como la del instalador anterior.
func prepararConsola() {
	if h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE); err == nil && h != 0 && h != syscall.InvalidHandle {
		if t, _ := syscall.GetFileType(h); t != 0 {
			return
		}
	}
	if r, _, _ := k32.NewProc("AllocConsole").Call(); r == 0 {
		return
	}
	k32.NewProc("SetConsoleOutputCP").Call(65001)
	k32.NewProc("SetConsoleCP").Call(65001)
	abrir := func(std int, nombre string) *os.File {
		h, _ := syscall.GetStdHandle(std)
		return os.NewFile(uintptr(h), nombre)
	}
	os.Stdin = abrir(syscall.STD_INPUT_HANDLE, "/dev/stdin")
	os.Stdout = abrir(syscall.STD_OUTPUT_HANDLE, "/dev/stdout")
	os.Stderr = abrir(syscall.STD_ERROR_HANDLE, "/dev/stderr")
}

// Programas externos (java, tasklist) sin abrir ventanas de consola encima del instalador.
func comando(nombre string, args ...string) *exec.Cmd {
	c := exec.Command(nombre, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return c
}

// Ruta 8.3 (sin espacios); "" si no se pudo.
func rutaCorta(p string) string {
	u, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		return ""
	}
	buf := make([]uint16, 1024)
	n, _, _ := k32.NewProc("GetShortPathNameW").Call(uintptr(unsafe.Pointer(u)), uintptr(unsafe.Pointer(&buf[0])), 1024)
	if n == 0 || n > 1024 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func ramGB() int {
	type memStatus struct {
		Len, Load                                                   uint32
		Total, Avail, TotalPage, AvailPage, TotalVirt, AvailVirt, X uint64
	}
	m := memStatus{Len: uint32(unsafe.Sizeof(memStatus{}))}
	if r, _, _ := k32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return 0
	}
	return int((m.Total + 1<<29) >> 30) // redondeo: un equipo de "8 GB" reporta ~7.9
}

// En Windows siempre hay consola o ventana propia.
func sinTerminal() {}
