//go:build windows

package main

import (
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
