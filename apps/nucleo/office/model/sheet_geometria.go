// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"math"
	"sort"
	"strconv"
)

// Dónde cae un objeto de una hoja. El editor guarda la posición de un gráfico, de una figura o
// de una segmentación en px desde la esquina del lienzo, con los encabezados y los carriles del
// esquema dentro; Excel y Calc la dicen por la celda en la que empieza y lo que se aparta de
// ella. Aquí se pasa de una a otra con los anchos y los altos de verdad de la hoja.

const (
	// Los encabezados de fila y de columna (`HEAD_W` y `CELL_H` de SheetCanvas.tsx) y el carril
	// de un esquema (`OUTLINE_STEP` y `OUTLINE_PAD`).
	anchoCabeceraPx = 40
	pasoEsquemaPx   = 14
	aireEsquemaPx   = 5
	// posicionMaxPx es `CHART_POS_MAX`: lo más lejos que se pone un objeto.
	posicionMaxPx = 100_000
)

// ejeHoja son los bordes de las columnas (o de las filas) de una hoja; lo oculto no ocupa.
type ejeHoja struct {
	bordes []float64 // bordes[i] es donde empieza la unidad i; crece según se pide
	limite int
	mide   func(i int) float64
}

// borde es donde empieza la unidad i, en px. Más allá de lo que se puede colocar no se cuenta.
func (e *ejeHoja) borde(i int) float64 {
	for n := len(e.bordes); n <= i && n <= e.limite && e.bordes[n-1] <= 2*posicionMaxPx; n++ {
		e.bordes = append(e.bordes, e.bordes[n-1]+e.mide(n-1))
	}
	return e.bordes[min(max(i, 0), len(e.bordes)-1)]
}

// unidad es la que hay en `px` y lo que `px` se aparta de su borde.
func (e *ejeHoja) unidad(px float64) (int, float64) {
	px = acotar(px, e.bordes[0], posicionMaxPx)
	for len(e.bordes) <= e.limite && e.bordes[len(e.bordes)-1] <= px {
		e.borde(len(e.bordes))
	}
	i := min(sort.Search(len(e.bordes), func(k int) bool { return e.bordes[k] > px }), e.limite) - 1
	return i, px - e.bordes[i]
}

// geometriaHoja es la geometría de una hoja.
type geometriaHoja struct{ cols, filas ejeHoja }

func carrilEsquema(gs []sheetGroup) float64 {
	if n := nivelMaximo(gs); n > 0 {
		return float64(n*pasoEsquemaPx + aireEsquemaPx)
	}
	return 0
}

// geometriaDe es la geometría con la que el editor pinta la hoja.
func geometriaDe(sd sheetData) *geometriaHoja {
	r := geometriaCon(sd, anchoSeriePx, altoSeriePx)
	x, y := carrilEsquema(sd.RowGroups), carrilEsquema(sd.ColGroups)
	if !sd.HideHeadings {
		x, y = x+anchoCabeceraPx, y+altoCeldaPx
	}
	r.cols.bordes[0], r.filas.bordes[0] = x, y
	return r
}

// geometriaCon es la geometría de las celdas de la hoja si las que no dicen su tamaño midieran
// ancho × alto, contada desde A1.
func geometriaCon(sd sheetData, ancho, alto float64) *geometriaHoja {
	mide := func(m map[string]float64, serie, tope float64, oculta func(int) bool) func(int) float64 {
		return func(i int) float64 {
			if oculta(i) {
				return 0
			}
			if v, ok := medidaValida(m[strconv.Itoa(i)], tope); ok {
				return v
			}
			return serie
		}
	}
	return &geometriaHoja{
		cols: ejeHoja{bordes: []float64{0}, limite: maxColumnasHoja, mide: mide(sd.ColWidths, ancho, maxAnchoPx, func(c int) bool {
			return ocultaUnidad(sd.ColGroups, sd.HiddenCols, c)
		})},
		filas: ejeHoja{bordes: []float64{0}, limite: maxFilasHoja, mide: mide(sd.RowHeights, alto, maxAltoPx, func(f int) bool {
			return ocultaUnidad(sd.RowGroups, sd.HiddenRows, f) || sd.filtro != nil && sd.filtro.ocultas[f+1]
		})},
	}
}

// px es la posición de lo que está a (dx, dy) de la esquina de una celda (0-based).
func (r *geometriaHoja) px(col, fila int, dx, dy float64) (x, y float64) {
	return r.cols.borde(col) + dx, r.filas.borde(fila) + dy
}

// celda es la celda (0-based) en la que cae (x, y) y lo que se aparta de su esquina.
func (r *geometriaHoja) celda(x, y float64) (col, fila int, dx, dy float64) {
	col, dx = r.cols.unidad(x)
	fila, dy = r.filas.unidad(y)
	return col, fila, dx, dy
}

// anclaXlsx es un ancla de DrawingML: una celda con su desfase (y otra, o un tamaño).
type anclaXlsx struct {
	Col    int   `xml:"col"`
	ColOff int64 `xml:"colOff"`
	Row    int   `xml:"row"`
	RowOff int64 `xml:"rowOff"`
}

func (a anclaXlsx) en(r *geometriaHoja) (x, y float64) {
	return r.px(a.Col, a.Row, emuAPx(a.ColOff), emuAPx(a.RowOff))
}

// anclaDibujo es dónde está y cuánto mide un objeto de un dibujo de Excel, en las tres formas en
// que lo dice: una celda y un tamaño, dos celdas, o una posición de la hoja y un tamaño.
type anclaDibujo struct {
	From anclaXlsx  `xml:"from"`
	To   *anclaXlsx `xml:"to"`
	Pos  *puntoXlsx `xml:"pos"`
	Ext  *struct {
		Cx int64 `xml:"cx,attr"`
		Cy int64 `xml:"cy,attr"`
	} `xml:"ext"`
}

type puntoXlsx struct {
	X int64 `xml:"x,attr"`
	Y int64 `xml:"y,attr"`
}

// sitio es la esquina del objeto en el lienzo del editor.
func (a anclaDibujo) sitio(r *geometriaHoja) (x, y float64) {
	if a.Pos != nil {
		return r.px(0, 0, emuAPx(a.Pos.X), emuAPx(a.Pos.Y))
	}
	return a.From.en(r)
}

// tamano es lo que mide el objeto; 0 si no lo dice. Entre dos celdas se cuenta con lo que miden
// en EXCEL las que no dicen su tamaño, no con las del editor: el objeto no se estira.
func (a anclaDibujo) tamano(sd sheetData) (w, h float64) {
	if a.Ext != nil {
		return emuAPx(a.Ext.Cx), emuAPx(a.Ext.Cy)
	}
	if a.To == nil {
		return 0, 0
	}
	r := geometriaCon(sd, anchoCeldaExcelPx, altoCeldaExcelPx)
	x1, y1 := a.From.en(r)
	x2, y2 := a.To.en(r)
	return math.Max(x2-x1, 0), math.Max(y2-y1, 0)
}

// anclaDeUnaCelda es el `xdr:oneCellAnchor` de un objeto de w × h px con la esquina en (x, y),
// abierto; lo cierra quien escribe la pieza.
func (r *geometriaHoja) anclaDeUnaCelda(x, y, w, h float64) string {
	col, fila, dx, dy := r.celda(x, y)
	emu := func(px float64) string { return strconv.FormatInt(pxAEmu(px), 10) }
	return `<xdr:oneCellAnchor><xdr:from><xdr:col>` + strconv.Itoa(col) + `</xdr:col><xdr:colOff>` + emu(dx) +
		`</xdr:colOff><xdr:row>` + strconv.Itoa(fila) + `</xdr:row><xdr:rowOff>` + emu(dy) + `</xdr:rowOff></xdr:from>` +
		`<xdr:ext cx="` + emu(w) + `" cy="` + emu(h) + `"/>`
}
