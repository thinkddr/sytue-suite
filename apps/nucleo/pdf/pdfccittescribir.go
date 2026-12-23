// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "math/bits"

// comprimirCCITT escribe una imagen de un bit en fax G4 (T.6), que es /K -1 en /DecodeParms:
// sin pérdida, y la mitad o menos que Flate en una página de letra. Las filas van a byte entero
// y la tinta es el 0, como en el filtro cuando no se dice /BlackIs1.
func comprimirCCITT(pix []byte, w, h int) []byte {
	var e escritorDeFax
	arriba, esta := []int{w, w}, []int(nil)
	fila := (w + 7) / 8
	for y := range h {
		esta = cambiosDeFila(esta[:0], pix[y*fila:(y+1)*fila], w)
		e.fila2D(esta, arriba, w)
		arriba, esta = esta, arriba
	}
	e.poner("000000000001000000000001") // fin de bloque
	return e.datos
}

// cambiosDeFila son los píxeles donde cambia el color, desde el blanco, y dos veces el final.
func cambiosDeFila(cambios []int, fila []byte, w int) []int {
	anterior := byte(1) // el último bit del byte de antes
	for i, b := range fila {
		for d := b ^ (b>>1 | anterior<<7); d != 0; {
			n := bits.LeadingZeros8(d)
			d &^= 0x80 >> n
			if x := 8*i + n; x < w {
				cambios = append(cambios, x)
			}
		}
		anterior = b & 1
	}
	return append(cambios, w, w)
}

// escritorDeFax junta los códigos, de mayor a menor bit.
type escritorDeFax struct {
	datos []byte
	libre int // bits sin usar del último byte
}

func (e *escritorDeFax) poner(codigo string) {
	for _, c := range []byte(codigo) {
		if e.libre == 0 {
			e.datos, e.libre = append(e.datos, 0), 8
		}
		e.libre--
		e.datos[len(e.datos)-1] |= (c - '0') << e.libre
	}
}

// Los códigos de T.6, tabla 1. Los verticales van de tres a la izquierda a tres a la derecha.
const codigoPaso, codigoHorizontal = "0001", "001"

var codigosVerticales = [7]string{"0000010", "000010", "010", "1", "011", "000011", "0000011"}

// fila2D escribe una fila por lo que cambia respecto a la de arriba. Los nombres son los de
// T.6: ver decodificarFila2D.
func (e *escritorDeFax) fila2D(esta, arriba []int, w int) {
	a0, negro := -1, 0 // 1 si lo que se escribe es negro
	i, j := 0, 0       // por dónde va cada fila
	for a0 < w {
		for esta[i] < w && esta[i] <= a0 {
			i++
		}
		a1 := esta[i]
		// b1 es el primer cambio de arriba, pasado a0, hacia el color que no es este: los
		// pares van a negro.
		for j > 0 && arriba[j-1] > a0 {
			j--
		}
		for arriba[j] < w && (arriba[j] <= a0 || j%2 != negro) {
			j++
		}
		b1, b2 := arriba[j], w
		if b1 < w {
			b2 = arriba[j+1]
		}
		switch d := a1 - b1; {
		case b2 < a1:
			e.poner(codigoPaso)
			a0 = b2
		case d >= -3 && d <= 3:
			e.poner(codigosVerticales[d+3])
			a0, negro = a1, 1-negro
		default:
			a2 := w
			if a1 < w {
				a2 = esta[i+1]
			}
			e.poner(codigoHorizontal)
			e.racha(a1-max(a0, 0), negro)
			e.racha(a2-a1, 1-negro)
			a0 = a2
		}
	}
}

// racha escribe `n` píxeles seguidos de un color, blanco 0 y negro 1.
func (e *escritorDeFax) racha(n, color int) {
	for ; n >= 2560+64; n -= 2560 {
		e.poner(codigosDeRacha[color][2560])
	}
	if n >= 64 {
		e.poner(codigosDeRacha[color][n/64*64])
		n %= 64
	}
	e.poner(codigosDeRacha[color][n])
}

// codigosDeRacha son las tablas de leer, del revés.
var codigosDeRacha = func() (out [2]map[int]string) {
	for color, tabla := range [][][2]any{tablaBlanco, tablaNegro} {
		out[color] = map[int]string{}
		for _, filas := range [][][2]any{tabla, tablaComun} {
			for _, f := range filas {
				codigo, _ := f[0].(string)
				n, _ := f[1].(int)
				out[color][n] = codigo
			}
		}
	}
	return out
}()
