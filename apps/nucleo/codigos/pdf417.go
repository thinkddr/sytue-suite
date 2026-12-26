// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codigos

import (
	"math/big"
	"slices"
	"strconv"
	"strings"
)

const (
	p417 = 929 // las palabras van de 0 a 928, y la corrección se cuenta en ese módulo
	// maxPalabras417 son las de datos y corrección que admite un código.
	maxPalabras417 = 928
	// altoDeFila417: la norma pide que una fila mida al menos tres módulos.
	altoDeFila417 = 3
)

// Lo que cambia de modo, o abre algo, entre las palabras.
const (
	aTexto417   = 900
	aBytes417   = 901
	unByte417   = 913
	aSextos417  = 924
	eci417      = 927
	mayusculas  = 0
	minusculas  = 1
	mixto       = 2
	puntuacion  = 3
	aPuntuacion = 29 // vale para una letra; al final de un par, de relleno
)

// letras417 son las de cada juego del modo texto, en su orden (tabla 5).
var letras417 = [4]string{
	"ABCDEFGHIJKLMNOPQRSTUVWXYZ ",
	"abcdefghijklmnopqrstuvwxyz ",
	"0123456789&\r\t,:#-.$/+%*=^",
	";<>@[\\]_`~!\r\t,:\n-.$/\"|*()?{}'",
}

// PDF417 es el código del texto con la forma que mejor llena un hueco `proporcion` veces más
// ancho que alto. El nivel de corrección va de 0 a 8.
func PDF417(texto string, nivel int, proporcion float64) (*Codigo, error) {
	datos := palabras417(texto)
	nivel = min(max(nivel, 0), 8)
	ecc := 2 << nivel
	minimo := 1 + len(datos) + ecc
	columnas, mejor := 0, 0.0
	for c := 1; c <= 30 && minimo <= maxPalabras417; c++ {
		filas := max((minimo+c-1)/c, 3)
		if filas > 90 || filas*c > maxPalabras417 {
			continue
		}
		modulo := min(proporcion/float64(17*(c+4)+1+2*margen417), 1/float64(filas*altoDeFila417+2*margen417))
		if modulo > mejor {
			columnas, mejor = c, modulo
		}
	}
	if columnas == 0 {
		return nil, ErrNoCabe
	}
	filas := max((minimo+columnas-1)/columnas, 3)
	palabras := append([]int{filas*columnas - ecc}, datos...)
	for len(palabras) < palabras[0] {
		palabras = append(palabras, aTexto417) // de relleno
	}
	return dibujar417(append(palabras, resto417(palabras, ecc)...), filas, columnas, nivel), nil
}

const margen417 = 2

// palabras417 parte el texto en trozos de letras del modo texto y trozos de bytes.
func palabras417(texto string) []int {
	var out []int
	if !esASCII(texto) {
		out = append(out, eci417, eciUTF8)
	}
	hayTexto := true // un código empieza en modo texto
	for texto != "" {
		n := strings.IndexFunc(texto, func(r rune) bool { return !esDeTexto417(r) })
		if n < 0 {
			n = len(texto)
		}
		// Cambiar de modo cuesta dos palabras: unas pocas letras sueltas van con los bytes.
		if n >= 5 || n == len(texto) && hayTexto {
			if !hayTexto {
				out = append(out, aTexto417)
			}
			out = append(out, enTexto417(texto[:n])...)
			texto, hayTexto = texto[n:], true
			continue
		}
		n = hastaTexto417(texto)
		out = append(out, enBytes417(texto[:n])...)
		texto, hayTexto = texto[n:], false
	}
	return out
}

func esDeTexto417(r rune) bool {
	return slices.ContainsFunc(letras417[:], func(juego string) bool { return strings.ContainsRune(juego, r) })
}

// hastaTexto417 es dónde empiezan cinco letras seguidas del modo texto, o el final.
func hastaTexto417(s string) int {
	seguidas := 0
	for i, r := range s {
		seguidas++
		if !esDeTexto417(r) {
			seguidas = 0
		}
		if seguidas == 5 {
			return i - 4 // las del modo texto ocupan un byte
		}
	}
	return len(s)
}

// enTexto417 son dos letras por palabra. Se cambia de juego para quedarse en él, salvo a la
// puntuación, que se usa letra a letra.
func enTexto417(s string) []int {
	var sueltas []int
	juego := mayusculas
	for _, r := range s {
		k := strings.IndexRune(letras417[juego], r)
		if k < 0 {
			nuevo := slices.IndexFunc(letras417[:puntuacion], func(j string) bool { return strings.ContainsRune(j, r) })
			if nuevo < 0 {
				sueltas = append(sueltas, aPuntuacion, strings.IndexRune(letras417[puntuacion], r))
				continue
			}
			sueltas = append(sueltas, cambios417[juego][nuevo]...)
			juego, k = nuevo, strings.IndexRune(letras417[nuevo], r)
		}
		if r == ' ' {
			k = 26
		}
		sueltas = append(sueltas, k)
	}
	if len(sueltas)%2 == 1 {
		sueltas = append(sueltas, aPuntuacion)
	}
	out := make([]int, 0, len(sueltas)/2)
	for i := 0; i < len(sueltas); i += 2 {
		out = append(out, sueltas[i]*30+sueltas[i+1])
	}
	return out
}

// cambios417 es lo que se escribe para pasar de un juego a otro.
var cambios417 = [3][3][]int{
	mayusculas: {minusculas: {27}, mixto: {28}},
	minusculas: {mayusculas: {28, 28}, mixto: {28}}, // no hay paso directo a mayúsculas
	mixto:      {mayusculas: {28}, minusculas: {27}},
}

// enBytes417 son cinco palabras por cada seis bytes, y una por cada uno de los que sobran.
func enBytes417(s string) []int {
	out := []int{aBytes417}
	if len(s)%6 == 0 {
		out[0] = aSextos417
	}
	for len(s) >= 6 {
		v := new(big.Int).SetBytes([]byte(s[:6])).Uint64()
		var cinco [5]int
		for i := 4; i >= 0; i-- {
			cinco[i], v = int(v%900), v/900
		}
		out, s = append(out, cinco[:]...), s[6:]
	}
	for i := range len(s) {
		out = append(out, int(s[i]))
	}
	return out
}

// resto417 es la corrección: el resto de dividir por ∏ (x − 3^i), cambiado de signo.
func resto417(palabras []int, grado int) []int {
	gen := []int{1}
	raiz := 1
	for range grado {
		raiz = raiz * 3 % p417
		next := make([]int, len(gen)+1)
		for j, g := range gen {
			next[j] = (next[j] + g) % p417
			next[j+1] = (next[j+1] + (p417-raiz)*g) % p417
		}
		gen = next
	}
	rem := make([]int, grado)
	for _, p := range palabras {
		factor := (p + rem[0]) % p417
		copy(rem, rem[1:])
		rem[grado-1] = 0
		for i := range rem {
			rem[i] = (rem[i] + (p417-factor)*gen[i+1]) % p417
		}
	}
	for i := range rem {
		rem[i] = (p417 - rem[i]) % p417
	}
	return rem
}

// dibujar417 pone en cada fila la marca de principio, una palabra que dice qué fila es, las
// suyas, otra que lo repite y la marca del final.
func dibujar417(palabras []int, filas, columnas, nivel int) *Codigo {
	c := nuevoCodigo(17*(columnas+4)+1, filas)
	c.AltoDeFila, c.Margen = altoDeFila417, margen417
	for f := range filas {
		x := 0
		pintar := func(modulos uint32, n int) {
			for i := n - 1; i >= 0; i-- {
				if modulos>>i&1 == 1 {
					c.pintar(x, f)
				}
				x++
			}
		}
		palabra := func(p int) {
			v, _ := strconv.ParseUint(dibujos417[f%3][4*p:4*p+4], 16, 16)
			pintar(1<<16|uint32(v)<<1, 17)
		}
		// Entre las dos de cada tres filas dicen cuántas filas y columnas hay y qué nivel.
		dicen := [3]int{(filas - 1) / 3, nivel*3 + (filas-1)%3, columnas - 1}
		pintar(0b11111111010101000, 17)
		palabra(30*(f/3) + dicen[f%3])
		for _, p := range palabras[f*columnas : (f+1)*columnas] {
			palabra(p)
		}
		palabra(30*(f/3) + dicen[(f+2)%3])
		pintar(0b111111101000101001, 18)
	}
	return c
}
