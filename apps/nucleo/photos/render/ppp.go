// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"math"
)

// ConPPP escribe en un JPEG o un PNG a cuántos puntos por pulgada se imprime, que es lo que leen los
// programas que lo abren. Los píxeles no cambian. Con otra cosa, o sin saber cuántos, se queda igual.
func ConPPP(fichero []byte, ppp float64) []byte {
	if !(ppp > 0) {
		return fichero
	}
	switch {
	case bytes.HasPrefix(fichero, []byte{0xff, 0xd8, 0xff}):
		return jpegConPPP(fichero, uint16(min(math.MaxUint16, max(1, math.Round(ppp)))))
	case bytes.HasPrefix(fichero, firmaPNG):
		return pngConPPP(fichero, uint32(max(1, math.Round(ppp/0.0254))))
	}
	return fichero
}

const largoJFIF = 16

// jpegConPPP cambia la densidad de la cabecera JFIF, o la pone si no la hay.
func jpegConPPP(f []byte, ppp uint16) []byte {
	if len(f) >= 6+largoJFIF-2 && f[3] == 0xe0 && bytes.Equal(f[6:11], []byte("JFIF\x00")) {
		f = bytes.Clone(f)
		f[13] = 1
		binary.BigEndian.PutUint16(f[14:], ppp)
		binary.BigEndian.PutUint16(f[16:], ppp)
		return f
	}
	app0 := append([]byte{0xff, 0xd8, 0xff, 0xe0, 0, largoJFIF}, "JFIF\x00\x01\x02\x01"...)
	app0 = binary.BigEndian.AppendUint16(app0, ppp)
	app0 = binary.BigEndian.AppendUint16(app0, ppp)
	return append(append(app0, 0, 0), f[2:]...)
}

var firmaPNG = []byte("\x89PNG\r\n\x1a\n")

// pngConPPP pone el trozo pHYs, que va en puntos por metro, detrás de la cabecera; si había otro, fuera.
func pngConPPP(f []byte, porMetro uint32) []byte {
	const cabecera = 8 + 12 + 13
	if len(f) < cabecera {
		return f
	}
	phys := binary.BigEndian.AppendUint32(nil, 9)
	phys = append(phys, "pHYs"...)
	phys = binary.BigEndian.AppendUint32(phys, porMetro)
	phys = binary.BigEndian.AppendUint32(phys, porMetro)
	phys = append(phys, 1)
	phys = binary.BigEndian.AppendUint32(phys, crc32.ChecksumIEEE(phys[4:]))
	sale := append(bytes.Clone(f[:cabecera]), phys...)
	resto := f[cabecera:]
	for len(resto) >= 12 {
		n := int(binary.BigEndian.Uint32(resto)) + 12
		if n > len(resto) || string(resto[4:8]) == "IDAT" {
			break
		}
		if string(resto[4:8]) != "pHYs" {
			sale = append(sale, resto[:n]...)
		}
		resto = resto[n:]
	}
	return append(sale, resto...)
}
