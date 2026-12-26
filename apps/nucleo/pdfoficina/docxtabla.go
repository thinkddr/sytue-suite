// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"math"
	"strconv"
	"strings"
)

// aireDeCelda es lo más que se deja entre el borde de una celda y su texto.
const aireDeCelda = 8.0

// tabla escribe una tabla de Word.
func (e *escritorDOCX) tabla(p *Pieza, columna [2]float64) {
	izq, der := p.aire()
	var pr strings.Builder
	pr.WriteString(`<w:tblW w:w="` + veinteavos(p.Caja.Ancho()) + `" w:type="dxa"/>`)
	if hueco, otro := p.Caja[0]-columna[0], columna[1]-p.Caja[2]; hueco > 4 && math.Abs(hueco-otro) <= 0.04*(columna[1]-columna[0]) {
		pr.WriteString(`<w:jc w:val="center"/>`)
	} else {
		pr.WriteString(`<w:tblInd w:w="` + veinteavos(hueco) + `" w:type="dxa"/>`)
	}
	e.unaTabla(p, pr.String(), izq, der)
}

// unaTabla escribe la tabla con esas propiedades de sitio y ese hueco a los lados del texto.
func (e *escritorDOCX) unaTabla(p *Pieza, sitio string, izq, der float64) {
	b := e.b
	b.WriteString(`<w:tbl><w:tblPr>` + sitio + `<w:tblLayout w:type="fixed"/><w:tblCellMar><w:left w:w="` + veinteavos(izq) +
		`" w:type="dxa"/><w:right w:w="` + veinteavos(der) + `" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
	for _, a := range p.Anchos {
		b.WriteString(`<w:gridCol w:w="` + veinteavos(a) + `"/>`)
	}
	b.WriteString(`</w:tblGrid>`)
	tapa := make([]tapada, len(p.Anchos))
	cabecera := true
	for i := range p.Filas {
		f := &p.Filas[i]
		b.WriteString(`<w:tr><w:trPr>`)
		if f.Alto > 0 {
			b.WriteString(`<w:trHeight w:val="` + veinteavos(f.Alto) + `" w:hRule="atLeast"/>`)
		}
		if cabecera = cabecera && f.Titulo; cabecera {
			b.WriteString(`<w:tblHeader/>`)
		}
		b.WriteString(`</w:trPr>`)
		e.celdas(p, f, tapa, izq, der)
		b.WriteString(`</w:tr>`)
	}
	b.WriteString(`</w:tbl>`)
}

// aire es lo que queda, como poco, a cada lado del texto de las celdas.
func (p *Pieza) aire() (izq, der float64) {
	izq, der = aireDeCelda, aireDeCelda
	for _, f := range p.Filas {
		for _, c := range f.Celdas {
			for _, x := range c.Piezas {
				izq, der = min(izq, max(0, x.Caja[0]-c.Caja[0])), min(der, max(0, c.Caja[2]-x.Caja[2]))
			}
		}
	}
	return izq, der
}

// tapada es una columna que ocupa una celda empezada más arriba.
type tapada struct {
	filas    int // las que quedan
	columnas int
	celda    *Celda
}

func (e *escritorDOCX) celdas(p *Pieza, f *Fila, tapa []tapada, izq, der float64) {
	n := 0
	for c := 0; c < len(p.Anchos); {
		if t := &tapa[c]; t.filas > 0 {
			t.filas--
			e.celda(p, t.celda, c, t.columnas, `<w:vMerge/>`, nil)
			c += t.columnas
			continue
		}
		if n >= len(f.Celdas) || f.Celdas[n].Columna > c { // un hueco
			e.celda(p, &Celda{}, c, 1, "", nil)
			c++
			continue
		}
		x := &f.Celdas[n]
		n++
		if x.Columna < c {
			continue
		}
		columnas := min(max(1, x.Columnas), len(p.Anchos)-c)
		une := ""
		if x.Filas > 1 {
			une = `<w:vMerge w:val="restart"/>`
			tapa[c] = tapada{filas: x.Filas - 1, columnas: columnas, celda: x}
		}
		e.celda(p, x, c, columnas, une, &[2]float64{x.Caja[0] + izq, x.Caja[2] - der})
		c += columnas
	}
}

// celda escribe una; sin sitio, vacía.
func (e *escritorDOCX) celda(p *Pieza, x *Celda, c, columnas int, une string, sitio *[2]float64) {
	b := e.b
	ancho := 0.0
	for _, a := range p.Anchos[c : c+columnas] {
		ancho += a
	}
	b.WriteString(`<w:tc><w:tcPr><w:tcW w:w="` + veinteavos(ancho) + `" w:type="dxa"/>`)
	if columnas > 1 {
		b.WriteString(`<w:gridSpan w:val="` + strconv.Itoa(columnas) + `"/>`)
	}
	b.WriteString(une)
	if x.Bordes != ([4]Borde{}) {
		b.WriteString(`<w:tcBorders>`)
		for _, l := range [4]struct {
			nombre string
			i      int
		}{{"top", 0}, {"left", 3}, {"bottom", 2}, {"right", 1}} {
			if y := x.Bordes[l.i]; y.Grosor > 0 {
				b.WriteString(`<w:` + l.nombre + ` w:val="single" w:sz="` + entero(min(max(8*y.Grosor, 2), 96)) + `" w:space="0" w:color="` + cual(y.Color, "auto") + `"/>`)
			}
		}
		b.WriteString(`</w:tcBorders>`)
	}
	if x.Fondo != "" {
		b.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="` + x.Fondo + `"/>`)
	}
	if v := map[Alineacion]string{Centro: "center", Derecha: "bottom"}[x.Vertical]; v != "" {
		b.WriteString(`<w:vAlign w:val="` + v + `"/>`)
	}
	b.WriteString(`</w:tcPr>`)
	ultima := Tabla // que una celda acabe en un párrafo
	if sitio != nil {
		var antes *puesta
		for _, y := range juntarParrafos(enSuRenglon(colocadas(x.Piezas))) {
			hueco := 0.0
			if antes != nil {
				hueco = y.trasLa(antes)
			}
			if y.Clase == Figura && y.Imagen == nil {
				continue
			}
			y.Relleno = distinto(y.Relleno, x.Fondo)
			e.pieza(y, *sitio, hueco, forma{})
			antes, ultima = y, y.Clase
		}
	}
	if ultima == Tabla {
		b.WriteString(`<w:p/>`)
	}
	b.WriteString(`</w:tc>`)
}

func distinto(color, de string) string {
	if color == de {
		return ""
	}
	return color
}

func colocadas(ps []Pieza) []*puesta {
	out := make([]*puesta, len(ps))
	for i, p := range ps {
		out[i] = colocada(p, 0)
	}
	return out
}

// trasLa es el hueco que queda entre dos piezas seguidas, además de lo que mide el renglón.
func (p *puesta) trasLa(antes *puesta) float64 {
	hueco := p.Caja[1] - antes.fin
	if p.esTexto() && antes.esTexto() && p.Base > 0 && antes.ultima > 0 {
		alto := p.Interlineado
		if alto == 0 {
			alto = altoNatural * p.letra().Tam
		}
		hueco = p.Base - antes.ultima - alto
	}
	if hueco < 0.5 {
		return 0
	}
	return hueco
}
