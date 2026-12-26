// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math/big"
)

// alineacion comprueba que cada PT_LOAD de la .so esté alineado a `minimo` bytes o más.
func alineacion(salida io.Writer, ruta string, minimo *big.Int) error {
	datos, err := leer(ruta)
	if err != nil {
		return err
	}
	if len(datos) < 4 || !bytes.Equal(datos[:4], []byte("\x7fELF")) {
		return fallo("%s no es un ELF de 64 bits", ruta)
	}
	if len(datos) < 5 {
		return fallo("index out of range")
	}
	if datos[4] != 2 {
		return fallo("%s no es un ELF de 64 bits", ruta)
	}
	var cargas int
	err = protegido(func() error {
		phoff := u64(datos, 0x20)
		phtam, phnum := u16(datos, 0x36), u16(datos, 0x38)
		for i := range phnum {
			p := desplazar(phoff, uint64(i*phtam)) //nolint:gosec // G115: producto de dos uint16, no negativo.
			if u32(datos, p) != 1 {                // PT_LOAD
				continue
			}
			cargas++
			alin := u64(datos, p+48)
			if new(big.Int).SetUint64(alin).Cmp(minimo) < 0 {
				return fallo("%s: PT_LOAD alineado a %d y Play exige %d", ruta, alin, minimo)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if cargas == 0 {
		return fallo("%s no tiene ningún PT_LOAD", ruta)
	}
	_, err = fmt.Fprintf(salida, "%d PT_LOAD alineados a >= %d\n", cargas, minimo)
	return err
}

func u64(d []byte, off int) uint64 {
	comprobar(d, off, 8)
	return binary.LittleEndian.Uint64(d[off:])
}

// desplazar es base+extra como posición en el fichero; lo que se pase de un int (o de
// la suma en 64 bits) queda fuera del fichero, como en Python, donde no hay tope.
func desplazar(base, extra uint64) int {
	p := base + extra
	if p < base || p > uint64(maxInt) {
		return maxInt
	}
	return int(p)
}

const maxInt = int(^uint(0) >> 1)
