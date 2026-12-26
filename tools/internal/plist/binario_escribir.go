// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package plist

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"
	"unicode/utf16"
)

// EscribirBinario es plistlib.dumps(v, fmt=FMT_BINARY) con los mismos bytes que
// _BinaryPlistWriter: los objetos en el orden en que los aplana (cada contenedor,
// luego sus claves y luego sus valores), los escalares iguales (mismo tipo y valor)
// una sola vez y los contenedores siempre aparte. Un map[string]any sale con las
// claves ordenadas (sort_keys=True) y un Ordenado en su orden (sort_keys=False).
func EscribirBinario(v any) ([]byte, error) {
	e := &escritorBinario{escalares: map[claveEscalar]int{}}
	raiz, err := e.aplanar(v)
	if err != nil {
		return nil, err
	}
	tamRef := tamanoPara(uint64(len(e.objetos)))
	var b bytes.Buffer
	b.WriteString("bplist00")
	desplaz := make([]uint64, len(e.objetos))
	for i, o := range e.objetos {
		desplaz[i] = uint64(b.Len()) //nolint:gosec // G115: una longitud no es negativa.
		if err := o.escribir(&b, tamRef); err != nil {
			return nil, err
		}
	}
	tabla := uint64(b.Len()) //nolint:gosec // G115: ídem.
	tamDesplaz := tamanoPara(tabla)
	for _, d := range desplaz {
		escribirAncho(&b, d, tamDesplaz)
	}
	// La cola: cinco ceros, sort_version (0), los dos anchos y tres enteros de 8 bytes.
	b.Write(make([]byte, 6))
	b.WriteByte(byte(tamDesplaz))                                             //nolint:gosec // G115: 1, 2, 4 u 8.
	b.WriteByte(byte(tamRef))                                                 //nolint:gosec // G115: ídem.
	for _, n := range []uint64{uint64(len(e.objetos)), uint64(raiz), tabla} { //nolint:gosec // G115: índices, no negativos.
		escribirAncho(&b, n, 8)
	}
	return b.Bytes(), nil
}

// claveEscalar es la `(type(value), value)` con que plistlib comparte escalares.
type claveEscalar struct {
	tipo byte
	s    string
	i    int64
	f    float64
}

// objetoBinario es un objeto de la lista aplanada: un escalar o un contenedor con
// las referencias de sus elementos (en un dict, primero las claves).
type objetoBinario struct {
	escalar any
	marca   byte // 0xA0 (array) o 0xD0 (dict); 0 en un escalar
	refs    []int
}

type escritorBinario struct {
	objetos   []objetoBinario
	escalares map[claveEscalar]int
}

// aplanar es _flatten: devuelve la referencia de v.
func (e *escritorBinario) aplanar(v any) (int, error) {
	switch x := v.(type) {
	case Ordenado:
		return e.contenedor(0xD0, len(x), func(i int) any { return x[i].Clave }, func(i int) any { return x[i].Valor })
	case map[string]any:
		o := ordenar(x)
		return e.contenedor(0xD0, len(o), func(i int) any { return o[i].Clave }, func(i int) any { return o[i].Valor })
	case []any:
		return e.contenedor(0xA0, len(x), func(i int) any { return x[i] }, nil)
	case []string:
		return e.contenedor(0xA0, len(x), func(i int) any { return x[i] }, nil)
	case int:
		v = int64(x)
	}
	clave, err := claveDe(v)
	if err != nil {
		return 0, err
	}
	if ref, ok := e.escalares[clave]; ok {
		return ref, nil
	}
	ref := len(e.objetos)
	e.objetos = append(e.objetos, objetoBinario{escalar: v})
	e.escalares[clave] = ref
	return ref, nil
}

// contenedor añade el array o el dict y después, en orden, sus claves y sus valores.
func (e *escritorBinario) contenedor(marca byte, n int, primero, segundo func(int) any) (int, error) {
	ref := len(e.objetos)
	e.objetos = append(e.objetos, objetoBinario{marca: marca})
	refs := make([]int, 0, 2*n)
	for _, f := range []func(int) any{primero, segundo} {
		if f == nil {
			continue
		}
		for i := range n {
			r, err := e.aplanar(f(i))
			if err != nil {
				return 0, err
			}
			refs = append(refs, r)
		}
	}
	e.objetos[ref].refs = refs
	return ref, nil
}

func claveDe(v any) (claveEscalar, error) {
	switch x := v.(type) {
	case nil:
		return claveEscalar{tipo: 'n'}, nil // None es uno solo, como su id
	case bool:
		if x {
			return claveEscalar{tipo: 'b', i: 1}, nil
		}
		return claveEscalar{tipo: 'b'}, nil
	case int64:
		return claveEscalar{tipo: 'i', i: x}, nil
	case float64:
		return claveEscalar{tipo: 'f', f: x}, nil
	case string:
		return claveEscalar{tipo: 's', s: x}, nil
	case []byte:
		return claveEscalar{tipo: 'd', s: string(x)}, nil
	case time.Time:
		return claveEscalar{tipo: 't', i: microsDesde2001(x)}, nil
	}
	return claveEscalar{}, fmt.Errorf("plist: tipo no admitido %T", v)
}

// microsDesde2001 es la fecha en microsegundos desde 2001-01-01, la resolución de un
// datetime de Python.
func microsDesde2001(t time.Time) int64 {
	return t.Sub(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)).Round(time.Microsecond).Microseconds()
}

func (o objetoBinario) escribir(b *bytes.Buffer, tamRef int) error {
	if o.marca != 0 {
		n := len(o.refs)
		if o.marca == 0xD0 {
			n /= 2
		}
		escribirTamano(b, o.marca, uint64(n))
		for _, r := range o.refs {
			escribirAncho(b, uint64(r), tamRef) //nolint:gosec // G115: un índice de objeto.
		}
		return nil
	}
	switch x := o.escalar.(type) {
	case nil:
		b.WriteByte(0x00)
	case bool:
		if x {
			b.WriteByte(0x09)
		} else {
			b.WriteByte(0x08)
		}
	case int64:
		escribirEntero(b, x)
	case float64:
		b.WriteByte(0x23)
		escribirAncho(b, math.Float64bits(x), 8)
	case time.Time:
		b.WriteByte(0x33)
		escribirAncho(b, math.Float64bits(float64(microsDesde2001(x))/1e6), 8)
	case []byte:
		escribirTamano(b, 0x40, uint64(len(x)))
		b.Write(x)
	case string:
		escribirCadena(b, x)
	default:
		return errors.New("plist: escalar binario desconocido")
	}
	return nil
}

func escribirEntero(b *bytes.Buffer, n int64) {
	switch {
	case n < 0:
		b.WriteByte(0x13)
		escribirAncho(b, uint64(n), 8) //nolint:gosec // G115: el negativo va en complemento a dos, como '>q'.
	case n < 1<<8:
		b.WriteByte(0x10)
		escribirAncho(b, uint64(n), 1)
	case n < 1<<16:
		b.WriteByte(0x11)
		escribirAncho(b, uint64(n), 2)
	case n < 1<<32:
		b.WriteByte(0x12)
		escribirAncho(b, uint64(n), 4)
	default:
		b.WriteByte(0x13)
		escribirAncho(b, uint64(n), 8)
	}
}

// escribirCadena: ASCII con la marca 0x5 y, si no, UTF-16BE con la 0x6, contando
// unidades de 16 bits.
func escribirCadena(b *bytes.Buffer, s string) {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		escribirTamano(b, 0x50, uint64(len(s)))
		b.WriteString(s)
		return
	}
	unidades := utf16.Encode([]rune(s))
	escribirTamano(b, 0x60, uint64(len(unidades)))
	for _, u := range unidades {
		escribirAncho(b, uint64(u), 2)
	}
}

// escribirTamano es _write_size: el tamaño en la marca si cabe y, si no, un entero detrás.
func escribirTamano(b *bytes.Buffer, marca byte, n uint64) {
	switch {
	case n < 15:
		b.WriteByte(marca | byte(n))
	case n < 1<<8:
		b.Write([]byte{marca | 0x0F, 0x10})
		escribirAncho(b, n, 1)
	case n < 1<<16:
		b.Write([]byte{marca | 0x0F, 0x11})
		escribirAncho(b, n, 2)
	case n < 1<<32:
		b.Write([]byte{marca | 0x0F, 0x12})
		escribirAncho(b, n, 4)
	default:
		b.Write([]byte{marca | 0x0F, 0x13})
		escribirAncho(b, n, 8)
	}
}

// tamanoPara es _count_to_size.
func tamanoPara(n uint64) int {
	switch {
	case n < 1<<8:
		return 1
	case n < 1<<16:
		return 2
	case n < 1<<32:
		return 4
	}
	return 8
}

func escribirAncho(b *bytes.Buffer, n uint64, ancho int) {
	var t [8]byte
	binary.BigEndian.PutUint64(t[:], n)
	b.Write(t[8-ancho:])
}
