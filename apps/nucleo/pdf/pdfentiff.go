// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"math"
)

// Un TIFF (6.0, y el suplemento de Photoshop para el Flate) con una página por hoja. El blanco y
// negro va en fax G4, que es lo que piden un archivo o un registro, y lo demás en Flate.

// filasDeTiraTIFF son las que se comprimen juntas.
const filasDeTiraTIFF = 256

// campoTIFF es una entrada del directorio: 3 es un SHORT; 4, un LONG; 5, un RATIONAL.
type campoTIFF struct {
	etiqueta, tipo uint16
	valores        []uint32
}

func (c campoTIFF) bytes() []byte {
	var b []byte
	for _, v := range c.valores {
		if c.tipo == 3 {
			b = binary.LittleEndian.AppendUint16(b, uint16(v)) //nolint:gosec // G115: los SHORT son códigos y muestras de pocos bits.
		} else {
			b = binary.LittleEndian.AppendUint32(b, v)
		}
	}
	return b
}

// tiff escribe todas las imágenes. Con [pdfoficina.Opciones.Desde], lo que va detrás de esos bytes,
// sin cabecera; y si Sigue, la última página señala a la que vendrá.
func (s *salidaDeImagenes) tiff() ([]byte, error) {
	var out []byte
	desde := int(s.op.Desde)
	if desde == 0 {
		out = []byte{'I', 'I', 42, 0, 8, 0, 0, 0}
	}
	for i, t := range s.tiras {
		pagina, err := t.paginaTIFF(desde+len(out), i < len(s.tiras)-1 || s.op.Sigue)
		if err != nil {
			return nil, err
		}
		out = append(out, pagina...)
		if len(out) > maxBytesDeImagenes || desde+len(out) > math.MaxUint32 {
			return nil, ErrImagenesDeMas
		}
	}
	return out, nil
}

// paginaTIFF es el directorio de la página, lo que no cabe en él y sus tiras, para dejarlo en esa
// posición del fichero.
func (t *tira) paginaTIFF(posicion int, sigue bool) ([]byte, error) {
	muestras, bits, compresion, tono, prediccion := 1, 8, 8, 1, 2
	switch t.color {
	case tiraEnColor:
		muestras, tono = 3, 2
	case tiraEnTinta:
		bits, compresion, tono, prediccion = 1, 4, 0, 1
	case tiraEnGrises:
	}
	var tiras []byte
	var donde, cuanto []uint32 // de cada tira
	for y := 0; y < t.alto; y += filasDeTiraTIFF {
		datos, err := t.tiraTIFF(y, min(y+filasDeTiraTIFF, t.alto))
		if err != nil {
			return nil, err
		}
		donde, cuanto = append(donde, u32(len(tiras))), append(cuanto, u32(len(datos)))
		if tiras = append(tiras, datos...); len(tiras)%2 == 1 {
			tiras = append(tiras, 0)
		}
		if len(tiras) > maxBytesDeImagenes {
			return nil, ErrImagenesDeMas
		}
	}
	if t.err != nil {
		return nil, t.err
	}
	deBits := make([]uint32, muestras)
	for i := range deBits {
		deBits[i] = u32(bits)
	}
	ppp := []uint32{u32(int(math.Round(t.ppp * 100))), 100}
	campos := []campoTIFF{
		{254, 4, []uint32{2}}, // una página de varias
		{256, 4, []uint32{u32(t.ancho)}},
		{257, 4, []uint32{u32(t.alto)}},
		{258, 3, deBits},
		{259, 3, []uint32{u32(compresion)}},
		{262, 3, []uint32{u32(tono)}},
		{273, 4, donde},
		{277, 3, []uint32{u32(muestras)}},
		{278, 4, []uint32{filasDeTiraTIFF}},
		{279, 4, cuanto},
		{282, 5, ppp},
		{283, 5, ppp},
		{296, 3, []uint32{2}}, // por pulgada
		{317, 3, []uint32{u32(prediccion)}},
	}
	directorio := 2 + 12*len(campos) + 4
	aparte := directorio // dónde acaba lo que no cabe en su entrada
	for _, c := range campos {
		if n := len(c.bytes()); n > 4 {
			aparte += n + n%2
		}
	}
	for i := range donde {
		donde[i] += u32(posicion + aparte)
	}
	out := binary.LittleEndian.AppendUint16(make([]byte, 0, aparte+len(tiras)), uint16(len(campos))) //nolint:gosec // G115: son catorce.
	var fuera []byte
	for _, c := range campos {
		out = binary.LittleEndian.AppendUint16(out, c.etiqueta)
		out = binary.LittleEndian.AppendUint16(out, c.tipo)
		n := len(c.valores)
		if c.tipo == 5 {
			n /= 2
		}
		out = binary.LittleEndian.AppendUint32(out, u32(n))
		b := c.bytes()
		if len(b) > 4 {
			out = binary.LittleEndian.AppendUint32(out, u32(posicion+directorio+len(fuera)))
			fuera = append(fuera, b...)
			continue
		}
		out = append(out, b...)
		out = append(out, make([]byte, 4-len(b))...)
	}
	siguiente := 0
	if sigue {
		siguiente = posicion + aparte + len(tiras)
	}
	out = binary.LittleEndian.AppendUint32(out, u32(siguiente))
	return append(append(out, fuera...), tiras...), nil
}

// u32 es ese número, que cabe: [salidaDeImagenes.tiff] no pasa de los 4 GiB.
func u32(n int) uint32 { return uint32(n) } //nolint:gosec // G115: lo dice el comentario.

// tiraTIFF comprime esas filas.
func (t *tira) tiraTIFF(desde, hasta int) ([]byte, error) {
	if t.color == tiraEnTinta {
		largo := (t.ancho + 7) / 8
		pix := make([]byte, (hasta-desde)*largo)
		for y := desde; y < hasta; y++ {
			fila := pix[(y-desde)*largo:]
			for x, v := range t.fila(y) {
				fila[x/8] |= v & (0x80 >> (x % 8))
			}
		}
		return comprimirCCITT(pix, t.ancho, hasta-desde), nil
	}
	var b bytes.Buffer
	z, err := zlib.NewWriterLevel(&b, zlib.BestSpeed)
	if err != nil {
		return nil, err
	}
	n := min(t.muestras(), 3)
	fila := make([]byte, t.ancho*n)
	for y := desde; y < hasta; y++ {
		pix, paso := t.fila(y), t.muestras()
		for x := range t.ancho {
			copy(fila[x*n:][:n], pix[x*paso:])
		}
		for i := len(fila) - 1; i >= n; i-- { // cada píxel, lo que cambia del de antes
			fila[i] -= fila[i-n]
		}
		if _, err := z.Write(fila); err != nil {
			return nil, err
		}
	}
	err = z.Close()
	return b.Bytes(), err
}
