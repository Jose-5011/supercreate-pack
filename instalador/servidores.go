package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Dirección pública del servidor (túnel de playit.gg).
const (
	servidorNombre = "SuperCreate"
	servidorIP     = "traded-malcolm.tun.ply.gg"
)

// servers.dat es NBT sin comprimir: {servers: [{name, ip, ...}, ...]}.
// Este códec genérico lee y reescribe cualquier etiqueta tal cual, para no perder nada de la lista del jugador.
type etiqueta struct {
	tipo   byte
	nombre string
	valor  any // byte, int16, int32, int64, float32, float64, []byte, string, lista, []etiqueta, []int32, []int64
}

type lista struct {
	tipo  byte
	items []any
}

func leerCadena(r *bufio.Reader) (string, error) {
	var n uint16
	if err := binary.Read(r, binary.BigEndian, &n); err != nil {
		return "", err
	}
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return string(b), err
}

func leerLargo(r *bufio.Reader) (int, error) {
	var n int32
	if err := binary.Read(r, binary.BigEndian, &n); err != nil {
		return 0, err
	}
	if n < 0 || n > 1<<24 {
		return 0, errors.New("servers.dat: tamaño inválido")
	}
	return int(n), nil
}

func leerValor(r *bufio.Reader, tipo byte, prof int) (any, error) {
	if prof > 64 {
		return nil, errors.New("servers.dat: anidado demasiado profundo")
	}
	switch tipo {
	case 1:
		return r.ReadByte()
	case 2:
		var v int16
		return v, binary.Read(r, binary.BigEndian, &v)
	case 3:
		var v int32
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case 4:
		var v int64
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case 5:
		var v float32
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case 6:
		var v float64
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case 7:
		n, err := leerLargo(r)
		if err != nil {
			return nil, err
		}
		b := make([]byte, n)
		_, err = io.ReadFull(r, b)
		return b, err
	case 8:
		return leerCadena(r)
	case 9:
		t, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		n, err := leerLargo(r)
		if err != nil {
			return nil, err
		}
		l := lista{tipo: t}
		for i := 0; i < n; i++ {
			v, err := leerValor(r, t, prof+1)
			if err != nil {
				return nil, err
			}
			l.items = append(l.items, v)
		}
		return l, nil
	case 10:
		var hijos []etiqueta
		for {
			t, err := r.ReadByte()
			if err != nil {
				return nil, err
			}
			if t == 0 {
				return hijos, nil
			}
			nom, err := leerCadena(r)
			if err != nil {
				return nil, err
			}
			v, err := leerValor(r, t, prof+1)
			if err != nil {
				return nil, err
			}
			hijos = append(hijos, etiqueta{t, nom, v})
		}
	case 11:
		n, err := leerLargo(r)
		if err != nil {
			return nil, err
		}
		v := make([]int32, n)
		return v, binary.Read(r, binary.BigEndian, v)
	case 12:
		n, err := leerLargo(r)
		if err != nil {
			return nil, err
		}
		v := make([]int64, n)
		return v, binary.Read(r, binary.BigEndian, v)
	}
	return nil, fmt.Errorf("servers.dat: tipo NBT desconocido %d", tipo)
}

func escribirCadena(w *bytes.Buffer, s string) {
	binary.Write(w, binary.BigEndian, uint16(len(s)))
	w.WriteString(s)
}

func escribirValor(w *bytes.Buffer, tipo byte, v any) {
	switch tipo {
	case 7:
		b := v.([]byte)
		binary.Write(w, binary.BigEndian, int32(len(b)))
		w.Write(b)
	case 8:
		escribirCadena(w, v.(string))
	case 9:
		l := v.(lista)
		w.WriteByte(l.tipo)
		binary.Write(w, binary.BigEndian, int32(len(l.items)))
		for _, it := range l.items {
			escribirValor(w, l.tipo, it)
		}
	case 10:
		for _, h := range v.([]etiqueta) {
			w.WriteByte(h.tipo)
			escribirCadena(w, h.nombre)
			escribirValor(w, h.tipo, h.valor)
		}
		w.WriteByte(0)
	case 11:
		a := v.([]int32)
		binary.Write(w, binary.BigEndian, int32(len(a)))
		binary.Write(w, binary.BigEndian, a)
	case 12:
		a := v.([]int64)
		binary.Write(w, binary.BigEndian, int32(len(a)))
		binary.Write(w, binary.BigEndian, a)
	default: // 1-6: números de tamaño fijo
		binary.Write(w, binary.BigEndian, v)
	}
}

// Agrega SuperCreate al principio de la lista si no está ya (misma IP). Devuelve el archivo nuevo, o nil si no hay que cambiar nada.
func agregarServidor(dat []byte) ([]byte, error) {
	var raiz []etiqueta
	nombreRaiz := ""
	if len(dat) > 0 {
		r := bufio.NewReader(bytes.NewReader(dat))
		t, err := r.ReadByte()
		if err != nil || t != 10 {
			return nil, errors.New("servers.dat: no empieza con un compuesto")
		}
		if nombreRaiz, err = leerCadena(r); err != nil {
			return nil, err
		}
		v, err := leerValor(r, 10, 0)
		if err != nil {
			return nil, err
		}
		raiz = v.([]etiqueta)
	}
	nuevo := []etiqueta{{8, "name", servidorNombre}, {8, "ip", servidorIP}}
	i := -1
	for k, h := range raiz {
		if h.nombre == "servers" {
			i = k
		}
	}
	if i < 0 {
		raiz = append(raiz, etiqueta{9, "servers", lista{tipo: 10}})
		i = len(raiz) - 1
	}
	l, ok := raiz[i].valor.(lista)
	if raiz[i].tipo != 9 || !ok || (len(l.items) > 0 && l.tipo != 10) {
		return nil, errors.New("servers.dat: 'servers' no es una lista de servidores")
	}
	for _, it := range l.items {
		for _, h := range it.([]etiqueta) {
			if h.nombre == "ip" && h.tipo == 8 && strings.EqualFold(strings.TrimSpace(h.valor.(string)), servidorIP) {
				return nil, nil
			}
		}
	}
	l.tipo = 10
	l.items = append([]any{nuevo}, l.items...)
	raiz[i].valor = l
	var w bytes.Buffer
	w.WriteByte(10)
	escribirCadena(&w, nombreRaiz)
	escribirValor(&w, 10, raiz)
	return w.Bytes(), nil
}

// Pone el servidor en la lista de Multijugador de esa carpeta de juego, conservando los que el jugador ya tenga.
func ponerServidor(gameDir string) error {
	ruta := filepath.Join(gameDir, "servers.dat")
	dat, err := os.ReadFile(ruta)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	nuevo, err := agregarServidor(dat)
	if err != nil || nuevo == nil {
		return err
	}
	if len(dat) > 0 {
		if err := os.WriteFile(ruta+".bak-supercreate", dat, 0o644); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(gameDir, 0o755); err != nil {
		return err
	}
	return escribirAtomico(ruta, nuevo, 0o644)
}
