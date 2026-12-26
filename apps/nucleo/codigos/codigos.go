// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package codigos dibuja códigos de dos dimensiones: QR (ISO/IEC 18004), PDF417 (ISO/IEC
// 15438) y Data Matrix ECC 200 (ISO/IEC 16022). Escrito desde las normas y sin dependencias.
//
// Da la rejilla de módulos; pintarla —en un PNG, en un PDF— es cosa de quien llama. Un texto
// con algo que no es ASCII va en UTF-8 y lo dice (ECI 26): sin eso, un lector lo toma por
// Latin-1.
package codigos

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// ErrNoCabe es un texto más largo de lo que admite el código.
var ErrNoCabe = errors.New("codigos: el texto no cabe en el código")

// eciUTF8 es el número con el que los tres dicen que el texto va en UTF-8.
const eciUTF8 = 26

// Codigo es la rejilla. Margen son los módulos en claro que hay que dejar alrededor, y
// AltoDeFila, cuántas veces es más alta que ancha una celda: las filas de PDF417 lo son.
type Codigo struct {
	Ancho, Alto, AltoDeFila, Margen int
	oscuro                          []bool
}

func nuevoCodigo(ancho, alto int) *Codigo {
	return &Codigo{Ancho: ancho, Alto: alto, AltoDeFila: 1, oscuro: make([]bool, ancho*alto)}
}

// Oscuro dice si se pinta la celda; (0, 0) es la de arriba a la izquierda.
func (c *Codigo) Oscuro(x, y int) bool { return c.oscuro[y*c.Ancho+x] }

func (c *Codigo) pintar(x, y int) { c.oscuro[y*c.Ancho+x] = true }

func esASCII(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r >= utf8.RuneSelf })
}

// --- Reed-Solomon en GF(256) --------------------------------------------------

// campoGF son los exponentes y los logaritmos de un campo de 256 elementos.
type campoGF struct {
	exp [512]byte
	log [256]byte
}

// Cada norma tiene su polinomio primitivo.
var (
	campoQR         = nuevoCampoGF(0x11d) // x^8+x^4+x^3+x^2+1
	campoDataMatrix = nuevoCampoGF(0x12d) // x^8+x^5+x^3+x^2+1
)

func nuevoCampoGF(polinomio int) *campoGF {
	g := &campoGF{}
	x := 1
	for i := range 255 {
		// Dos vueltas, para sumar exponentes sin módulo.
		g.exp[i], g.exp[i+255], g.log[x] = byte(x), byte(x), byte(i)
		if x <<= 1; x > 0xff {
			x ^= polinomio
		}
	}
	return g
}

func (g *campoGF) por(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return g.exp[int(g.log[a])+int(g.log[b])]
}

// generador es ∏ (x − α^i) para `grado` raíces seguidas desde `primera`; mónico.
func (g *campoGF) generador(grado, primera int) []byte {
	gen := []byte{1}
	for i := range grado {
		next := make([]byte, len(gen)+1)
		for j := range gen {
			next[j] ^= gen[j]
			next[j+1] ^= g.por(gen[j], g.exp[i+primera])
		}
		gen = next
	}
	return gen
}

// resto son las `grado` palabras de corrección de unos datos: el de dividirlos por el
// generador.
func (g *campoGF) resto(data []byte, grado, primera int) []byte {
	gen := g.generador(grado, primera)
	rem := make([]byte, grado)
	for _, b := range data {
		factor := b ^ rem[0]
		copy(rem, rem[1:])
		rem[grado-1] = 0
		for i := range grado {
			rem[i] ^= g.por(gen[i+1], factor)
		}
	}
	return rem
}
