// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// ShiftRefs es `shiftRefs` de `packages/office/src/editor/sheets/format.ts`: desplaza las
// referencias RELATIVAS de una fórmula `dc` columnas y `dr` filas —las ancladas con
// «$» no se mueven—. Es lo que hacen copiar y pegar y el autorelleno: «=A1+1» copiada
// una fila más abajo es «=A2+1».
//
// Solo cambia el texto de cada referencia: lo demás —espacios, paréntesis, separadores—
// queda como lo escribió quien la hizo, y un «A1» de dentro de una cadena no es una
// referencia. La que se sale por arriba o por la izquierda pasa a `#REF!` en su sitio, como
// en Excel: la fórmula sigue ahí y se puede arreglar.
func ShiftRefs(formula string, dc, dr int) string {
	return desplazarRefs(formula, dc, dr, func(CellRef) bool { return false })
}

// desplazarRefs es ShiftRefs sin tocar las referencias que `quieta` señala.
func desplazarRefs(formula string, dc, dr int, quieta func(CellRef) bool) string {
	return moverRefs(formula, func(r *CellRef, col, fila bool) {
		if quieta(*r) {
			return
		}
		if col && !r.ColAbs {
			r.Col += dc
		}
		if fila && !r.RowAbs {
			r.Row += dr
		}
	})
}

// TransposeRefs es `transposeRefs`: la fórmula de la celda (dc, df) tal como queda al
// pegarla TRANSPUESTA en (ac, af). Lo que estaba dos filas más abajo pasa a estar dos
// columnas a la derecha. Lo anclado con «$» no se mueve, y en una referencia mixta la parte
// suelta conserva su propia distancia. Una columna o una fila entera se desplaza sin
// girar: girada diría otra cosa.
func TransposeRefs(formula string, dc, df, ac, af int) string {
	return moverRefs(formula, func(r *CellRef, col, fila bool) {
		c, f := r.Col-dc, r.Row-df
		if col && fila && !r.ColAbs && !r.RowAbs {
			c, f = f, c
		}
		if col && !r.ColAbs {
			r.Col = ac + c
		}
		if fila && !r.RowAbs {
			r.Row = af + f
		}
	})
}

// moverRefs reescribe las referencias de una fórmula: `mover` cambia cada extremo en su
// sitio, solo en los ejes que manda. Un rango de eje entero mueve SOLO su eje: una columna
// entera no baja al arrastrar en vertical.
func moverRefs(formula string, mover func(r *CellRef, col, fila bool)) string {
	out := formula
	// De derecha a izquierda, para que las posiciones sigan valiendo mientras se sustituye.
	for _, r := range slices.Backward(ExtractRefs(formula)) {
		corte := strings.LastIndexByte(r.Texto, '!') + 1
		extremos := strings.Split(r.Texto[corte:], ":")
		nueva := ""
		for i, t := range extremos {
			e, _ := parseRefEnd(t)
			ref, col, fila := e.ref(r.Hoja), e.clase != extremoFila, e.clase != extremoCol
			mover(&ref, col, fila)
			if (col && ref.Col < 0) || (fila && ref.Row < 0) {
				nueva = RefRota
				break
			}
			extremos[i] = ""
			if col {
				extremos[i] = anclaje(ref.ColAbs) + NumToCol(ref.Col)
			}
			if fila {
				extremos[i] += anclaje(ref.RowAbs) + strconv.Itoa(ref.Row+1)
			}
		}
		if nueva == "" {
			nueva = r.Texto[:corte] + strings.Join(extremos, ":")
		}
		out = out[:r.Inicio] + nueva + out[r.Fin:]
	}
	return out
}

func anclaje(abs bool) string {
	if abs {
		return "$"
	}
	return ""
}

var hojaSimple = expresion.Perezosa(`^[A-Za-z_][A-Za-z0-9_.$]*$`)

// PrefijoHoja es «Hoja1!» o «'Mi hoja'!»; nada si la referencia no lleva hoja. Con acentos
// también lleva comillas: es como lo escriben Excel y LibreOffice.
func PrefijoHoja(hoja string) string {
	if hoja == "" {
		return ""
	}
	if hojaSimple.MatchString(hoja) {
		return hoja + "!"
	}
	return "'" + strings.ReplaceAll(hoja, "'", "''") + "'!"
}
