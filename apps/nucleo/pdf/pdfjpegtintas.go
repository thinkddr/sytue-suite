// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "math"

/*
ESCRIBIR UN JPEG DE CUATRO TINTAS. La biblioteca de Go solo escribe grises y color de pantalla, y
una foto de imprenta va en CMYK. Pasarla a RGB para comprimirla cambiaría sus tintas, y dejarla
como está deja sin comprimir justo los documentos que más pesan.

Es un JPEG secuencial con las cuatro componentes a tamaño completo, la misma tabla para todas
—en CMYK ninguna es la luminosidad— y las tablas de Huffman del anexo K. Guarda las muestras tal
cual, sin invertir: qué significan lo dicen el espacio y el /Decode de la imagen.
*/

// cuantoJPEG es la tabla K.1 de la norma, en el orden de las filas.
var cuantoJPEG = [64]int{
	16, 11, 10, 16, 24, 40, 51, 61, 12, 12, 14, 19, 26, 58, 60, 55,
	14, 13, 16, 24, 40, 57, 69, 56, 14, 17, 22, 29, 51, 87, 80, 62,
	18, 22, 37, 56, 68, 109, 103, 77, 24, 35, 55, 64, 81, 104, 113, 92,
	49, 64, 78, 87, 103, 121, 120, 101, 72, 92, 95, 98, 112, 100, 103, 99,
}

// Las tablas K.3 y K.5: cuántos códigos hay de cada longitud y qué dicen.
var (
	cuentasContinua = [16]byte{0, 1, 5, 1, 1, 1, 1, 1, 1}
	valoresContinua = []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	cuentasAlterna  = [16]byte{0, 2, 1, 3, 3, 2, 4, 3, 5, 5, 4, 4, 0, 0, 1, 0x7D}
	valoresAlterna  = []byte{
		0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12, 0x21, 0x31, 0x41, 0x06, 0x13, 0x51, 0x61, 0x07,
		0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xA1, 0x08, 0x23, 0x42, 0xB1, 0xC1, 0x15, 0x52, 0xD1, 0xF0,
		0x24, 0x33, 0x62, 0x72, 0x82, 0x09, 0x0A, 0x16, 0x17, 0x18, 0x19, 0x1A, 0x25, 0x26, 0x27, 0x28,
		0x29, 0x2A, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3A, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49,
		0x4A, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x5A, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69,
		0x6A, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7A, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89,
		0x8A, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9A, 0xA2, 0xA3, 0xA4, 0xA5, 0xA6, 0xA7,
		0xA8, 0xA9, 0xAA, 0xB2, 0xB3, 0xB4, 0xB5, 0xB6, 0xB7, 0xB8, 0xB9, 0xBA, 0xC2, 0xC3, 0xC4, 0xC5,
		0xC6, 0xC7, 0xC8, 0xC9, 0xCA, 0xD2, 0xD3, 0xD4, 0xD5, 0xD6, 0xD7, 0xD8, 0xD9, 0xDA, 0xE1, 0xE2,
		0xE3, 0xE4, 0xE5, 0xE6, 0xE7, 0xE8, 0xE9, 0xEA, 0xF1, 0xF2, 0xF3, 0xF4, 0xF5, 0xF6, 0xF7, 0xF8,
		0xF9, 0xFA,
	}
)

// codigoHuff es un código: sus bits y cuántos son.
type codigoHuff struct {
	bits  uint32
	largo int
}

// codigosHuff numera los códigos de una tabla (anexo C).
func codigosHuff(cuentas [16]byte, valores []byte) (out [256]codigoHuff) {
	codigo, k := uint32(0), 0
	for i, n := range cuentas {
		for range n {
			out[valores[k]] = codigoHuff{bits: codigo, largo: i + 1}
			codigo++
			k++
		}
		codigo <<= 1
	}
	return out
}

var codigosContinua, codigosAlterna = codigosHuff(cuentasContinua, valoresContinua), codigosHuff(cuentasAlterna, valoresAlterna)

// tintasEnJPEG va juntando el fichero.
type tintasEnJPEG struct {
	out     []byte
	acumula uint32
	hay     int
	cuanto  [64]float64 // en el orden de las filas
	previa  [4]int
}

func (j *tintasEnJPEG) segmento(marca byte, cuerpo ...byte) {
	largo := len(cuerpo) + 2
	j.out = append(j.out, 0xFF, marca, byte(largo>>8&0xFF), byte(largo&0xFF))
	j.out = append(j.out, cuerpo...)
}

func (j *tintasEnJPEG) poner(bits uint32, largo int) {
	j.acumula = j.acumula<<largo | bits
	for j.hay += largo; j.hay >= 8; j.hay -= 8 {
		b := byte(j.acumula >> (j.hay - 8) & 0xFF)
		if j.out = append(j.out, b); b == 0xFF {
			j.out = append(j.out, 0)
		}
	}
}

// valor escribe un coeficiente: su código, con los ceros que lleva delante, y sus bits.
func (j *tintasEnJPEG) valor(tabla *[256]codigoHuff, ceros, v int) {
	talla, bits := 0, v
	for a := max(v, -v); a > 0; a >>= 1 {
		talla++
	}
	if v < 0 {
		bits += 1<<talla - 1
	}
	c := tabla[ceros<<4|talla]
	j.poner(c.bits, c.largo)
	j.poner(uint32(bits&(1<<talla-1)), talla) //nolint:gosec // G115: son los `talla` bits bajos.
}

// codificarTintas comprime muestras de cuatro componentes entrelazadas, de 8 bits.
func codificarTintas(pix []byte, ancho, alto, calidad int) []byte {
	j := &tintasEnJPEG{out: []byte{0xFF, 0xD8}}
	j.segmento(0xEE, 'A', 'd', 'o', 'b', 'e', 0, 100, 0, 0, 0, 0, 0) // sin transformar: son tintas
	escala := 200 - 2*calidad
	if calidad < 50 {
		escala = 5000 / max(calidad, 1)
	}
	tabla := make([]byte, 1, 65)
	for _, donde := range naturalJPEG[:64] {
		q := min(max((cuantoJPEG[donde]*escala+50)/100, 1), 255)
		tabla = append(tabla, byte(q))
		j.cuanto[donde] = float64(q)
	}
	j.segmento(0xDB, tabla...)
	j.segmento(0xC0, 8, byte(alto>>8&0xFF), byte(alto&0xFF), byte(ancho>>8&0xFF), byte(ancho&0xFF), 4,
		1, 0x11, 0, 2, 0x11, 0, 3, 0x11, 0, 4, 0x11, 0)
	j.segmento(0xC4, append(append([]byte{0}, cuentasContinua[:]...), valoresContinua...)...)
	j.segmento(0xC4, append(append([]byte{0x10}, cuentasAlterna[:]...), valoresAlterna...)...)
	j.segmento(0xDA, 4, 1, 0, 2, 0, 3, 0, 4, 0, 0, 63, 0)
	for y := 0; y < alto; y += 8 {
		for x := 0; x < ancho; x += 8 {
			for c := range 4 {
				j.bloque(c, pix, x, y, ancho, alto)
			}
		}
	}
	j.poner(0x7F, 7)
	return append(j.out, 0xFF, 0xD9)
}

// bloque transforma y escribe uno. Los del borde repiten la última fila y columna.
func (j *tintasEnJPEG) bloque(c int, pix []byte, x0, y0, ancho, alto int) {
	var f, t [64]float64
	for y := range 8 {
		fila := pix[min(y0+y, alto-1)*ancho*4:]
		for u := range 8 {
			s := 0.0
			for x := range 8 {
				s += (float64(fila[4*min(x0+x, ancho-1)+c]) - 128) * cosIDCT[x][u]
			}
			t[y*8+u] = s
		}
	}
	for v := range 8 {
		for u := range 8 {
			s := 0.0
			for y := range 8 {
				s += t[y*8+u] * cosIDCT[y][v]
			}
			f[v*8+u] = s
		}
	}
	continua := int(math.Round(f[0] / j.cuanto[0]))
	j.valor(&codigosContinua, 0, continua-j.previa[c])
	j.previa[c] = continua
	ceros := 0
	for _, donde := range naturalJPEG[1:64] {
		v := int(math.Round(f[donde] / j.cuanto[donde]))
		if v == 0 {
			ceros++
			continue
		}
		for ; ceros > 15; ceros -= 16 {
			j.valor(&codigosAlterna, 15, 0)
		}
		j.valor(&codigosAlterna, ceros, v)
		ceros = 0
	}
	if ceros > 0 {
		j.valor(&codigosAlterna, 0, 0)
	}
}
