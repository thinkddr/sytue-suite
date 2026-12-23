// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # El pegado especial (`sheets/pegado.ts`)
//
// Solo los valores, solo las fórmulas o solo el formato, sumando, restando, multiplicando o
// dividiendo lo que ya hay, y cambiando filas por columnas. Aquí va lo que no toca el
// portapapeles ni la hoja.

// QuePegar y OperacionesPegado son QUE_PEGAR y OPERACIONES, en su orden.
var (
	QuePegar          = []string{"all", "values", "formulas", "formats"}
	OperacionesPegado = []string{"add", "sub", "mul", "div"}
)

// ordenPegado es `OrdenPegado`.
type ordenPegado struct {
	Que        string `json:"what"`
	Op         string `json:"op,omitempty"`
	Transponer bool   `json:"transpose,omitempty"`
}

func saneaPegado(texto string) (ordenPegado, bool) {
	var c struct {
		Que        any `json:"what"`
		Op         any `json:"op"`
		Transponer any `json:"transpose"`
	}
	if json.Unmarshal([]byte(texto), &c) != nil {
		return ordenPegado{}, false
	}
	que, _ := c.Que.(string)
	if !contiene(QuePegar, que) {
		return ordenPegado{}, false
	}
	o := ordenPegado{Que: que, Transponer: c.Transponer == true}
	// El formato no se suma.
	if op, _ := c.Op.(string); que != "formats" && contiene(OperacionesPegado, op) {
		o.Op = op
	}
	return o, true
}

// transponer cambia filas por columnas. Una fila más corta deja el hueco.
func transponer[T any](filas [][]T, hueco T) [][]T {
	ancho := 0
	for _, f := range filas {
		ancho = max(ancho, len(f))
	}
	out := make([][]T, ancho)
	for c := range out {
		out[c] = make([]T, len(filas))
		for i, f := range filas {
			out[c][i] = hueco
			if c < len(f) {
				out[c][i] = f[c]
			}
		}
	}
	return out
}

// operandoPegado es lo que hay en una celda: su texto crudo («=…» si es fórmula) y su
// número, si lo tiene.
type operandoPegado struct {
	Texto string   `json:"texto"`
	Num   *float64 `json:"num"`
}

var signoOperacion = map[string]string{"add": "+", "sub": "-", "mul": "*", "div": "/"}

// operarCelda es lo que queda al operar lo copiado sobre lo que hay: false si la celda no
// se toca (se copió un hueco o un texto, o lo que hay es un texto). Una vacía cuenta como
// cero. Si hay alguna fórmula, el resultado es otra fórmula, y así sigue viva; dividir por
// cero también la deja escrita, para que se vea el error y no un número inventado.
func operarCelda(hay, copiado operandoPegado, op string) (string, bool) {
	vacia := hay.Texto == ""
	fHay, fCop := strings.HasPrefix(hay.Texto, "="), strings.HasPrefix(copiado.Texto, "=")
	if !fCop && copiado.Num == nil || !fHay && !vacia && hay.Num == nil {
		return "", false
	}
	a, b := 0.0, 0.0
	if !vacia && hay.Num != nil {
		a = *hay.Num
	}
	if copiado.Num != nil {
		b = *copiado.Num
	}
	if !fHay && !fCop && (op != "div" || b != 0) {
		var r float64
		switch op {
		case "add":
			r = a + b
		case "sub":
			r = a - b
		case "mul":
			r = a * b
		default:
			r = a / b
		}
		return formula.FormatNumber(r), true
	}
	escrito := func(o operandoPegado, esF bool, n float64) string {
		switch {
		case esF:
			return "(" + o.Texto[1:] + ")"
		case n < 0:
			return "(" + formula.FormatNumber(n) + ")"
		}
		return formula.FormatNumber(n)
	}
	return "=" + escrito(hay, fHay, a) + signoOperacion[op] + escrito(copiado, fCop, b), true
}
