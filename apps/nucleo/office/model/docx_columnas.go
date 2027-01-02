// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Las columnas de Docus son un `<div class="sytue-cols">` con unos cuantos bloques; las de
// Word, una sección continua (§17.6.4), y las de ODF, un text:section con style:columns. En el
// modelo, un xblock con `cols` cierra la sección de esas columnas: lo de delante, hasta el cierre
// anterior, va en ellas.

// maxColumnas son las que sabe el editor.
const maxColumnas = 3

// columnasDe es cuántas columnas tiene un `div.sytue-cols` del cuerpo; 0 si no las tiene. Dentro
// de una tabla Word no admite secciones: ahí va seguido.
func columnasDe(n *html.Node) int {
	if n.DataAtom != atom.Div || !strings.Contains(" "+attr(n, "class")+" ", " sytue-cols ") || !envuelveBloques(n) {
		return 0
	}
	if cols := atoiDefault(attr(n, "data-cols"), 1); cols > 1 {
		return min(maxColumnas, cols)
	}
	return 0
}

// ultimaSeccion separa el último cierre, que en Word no va en un párrafo sino al final del
// cuerpo, y dice cuántas columnas tiene.
func ultimaSeccion(blocks []xblock) ([]xblock, int) {
	for i := len(blocks) - 1; i >= 0 && (blocks[i].finSeccion || blocks[i].cols > 0); i-- {
		if n := blocks[i].cols; n > 0 {
			return slices.Delete(slices.Clone(blocks), i, i+1), n
		}
	}
	return blocks, 1
}

// abreColumnas es el principio del envoltorio de unas columnas importadas.
const abreColumnas = `<div class="sytue-cols"`

// cerrarColumnas no es `</div>` a secas: juntarMarcos lo tomaría por el de un marco.
var cerrarColumnas = xblock{raw: "</div>\n"}

// abrirSeccion y cerrarSeccion ponen el envoltorio de columnas de la sección en curso.
func (d *docxDec) abrirSeccion(blocks []xblock) []xblock {
	if n := d.columnas(); n > 1 {
		blocks = append(blocks, abrirColumnas(n))
	}
	return blocks
}

// abrirColumnas es el principio del envoltorio de n columnas, el que escribe el editor.
func abrirColumnas(n int) xblock {
	c := strconv.Itoa(n)
	return xblock{raw: abreColumnas + ` data-cols="` + c + `" style="column-count: ` + c + `; column-gap: 2em;">`}
}

func (d *docxDec) cerrarSeccion(blocks []xblock) []xblock {
	if d.columnas() > 1 {
		blocks = append(blocks, cerrarColumnas)
	}
	d.enSeccion++
	return blocks
}

func (d *docxDec) columnas() int {
	if d.enSeccion < len(d.secciones) {
		return d.secciones[d.enSeccion].columnas
	}
	return 1
}
