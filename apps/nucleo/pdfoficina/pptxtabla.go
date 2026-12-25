// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"cmp"
	"strconv"
	"strings"
)

// sinEstilo es el de PowerPoint que no pinta nada: ni bordes ni fondos que la hoja no tenía.
const sinEstilo = `<a:tableStyleId>{2D5ABB26-0587-4C30-8999-92F81FD0307C}</a:tableStyleId>`

// casilla es un sitio de la cuadrícula de una tabla: el de una celda, o uno de los que tapa.
type casilla struct {
	celda *Celda
	// fila y columna son cuál de los de su celda es, y filas y columnas, cuántos tiene.
	fila, columna, filas, columnas int
}

// tabla escribe una de verdad. Lo que una celda no puede llevar dentro va encima.
func (s *diapositiva) tabla(z Pieza) {
	if len(z.Anchos) == 0 || len(z.Filas) == 0 {
		return
	}
	var b strings.Builder
	cabecera := ""
	if z.Filas[0].Titulo {
		cabecera = ` firstRow="1"`
	}
	b.WriteString(`<a:tbl><a:tblPr` + cabecera + `>` + sinEstilo + `</a:tblPr><a:tblGrid>`)
	altos := make([]float64, len(z.Filas))
	for i, f := range z.Filas {
		altos[i] = f.Alto
	}
	x, y := z.Caja[0], z.Caja[1]
	for _, c := range z.Filas[0].Celdas {
		y = c.Caja[1]
		if c.Columna == 0 {
			x = c.Caja[0]
		}
	}
	xs, ys := limites(x, z.Caja[2], z.Anchos), limites(y, z.Caja[3], altos)
	if z.sinCerrar() {
		xs[len(xs)-1] += 0.1 * z.Anchos[len(z.Anchos)-1]
	}
	for i := range z.Anchos {
		b.WriteString(`<a:gridCol w="` + emu((xs[i+1]-xs[i])*s.k) + `"/>`)
	}
	b.WriteString(`</a:tblGrid>`)
	var encima []Pieza
	cuadricula := z.cuadricula(xs, ys)
	for i, casillas := range cuadricula {
		alto := ys[i+1] - ys[i]
		b.WriteString(`<a:tr h="` + emu(alto*s.k) + `">`)
		for j, c := range casillas {
			var textos []Pieza
			if c.celda != nil && c.fila+c.columna == 0 {
				var mas []Pieza
				textos, mas = c.celda.repartir()
				encima = append(encima, mas...)
			}
			s.casilla(&b, c, textos, bordesDe(cuadricula, i, j), min(z.tamDeTabla(), 0.7*alto))
		}
		b.WriteString(`</a:tr>`)
	}
	b.WriteString(`</a:tbl>`)
	s.b.WriteString(`<p:graphicFrame><p:nvGraphicFramePr>` + s.nombre("Table", z.Alt, "") +
		`<p:cNvGraphicFramePr><a:graphicFrameLocks noGrp="1"/></p:cNvGraphicFramePr><p:nvPr/></p:nvGraphicFramePr><p:xfrm>` +
		sitioDML(s.x(xs[0]), s.y(ys[0]), (xs[len(xs)-1]-xs[0])*s.k, (ys[len(ys)-1]-ys[0])*s.k) +
		`</p:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table">` + b.String() + `</a:graphicData></a:graphic></p:graphicFrame>`)
	for _, x := range encima {
		s.pieza(x, false)
	}
}

// sinCerrar dice si nada se ve a su derecha: la última columna acaba entonces donde el texto más
// largo, y uno que cabe justo saltaría de renglón.
func (z Pieza) sinCerrar() bool {
	for _, f := range z.Filas {
		for _, c := range f.Celdas {
			if c.Columna+max(c.Columnas, 1) >= len(z.Anchos) && (c.Bordes[1].Grosor > 0 || c.Fondo != "") {
				return false
			}
		}
	}
	return true
}

// limites es dónde empieza cada una de esas medidas, y dónde acaba la última. Las que no se saben
// se reparten lo que falta hasta el final.
func limites(desde, hasta float64, medidas []float64) []float64 {
	falta, sin := hasta-desde, 0
	for _, x := range medidas {
		falta -= x
		if x <= 0 {
			sin++
		}
	}
	out := make([]float64, 1, 1+len(medidas))
	out[0] = desde
	for _, x := range medidas {
		if x <= 0 {
			x = max(falta, 0) / float64(sin)
		}
		desde += x
		out = append(out, desde)
	}
	return out
}

// cuadricula es la tabla con todas sus casillas, también las que tapa una celda combinada. Una
// que se saldría se queda en el borde. La caja de cada celda pasa a ser la de sus casillas.
func (z Pieza) cuadricula(xs, ys []float64) [][]casilla {
	out := make([][]casilla, len(z.Filas))
	for i := range out {
		out[i] = make([]casilla, len(z.Anchos))
	}
	for i, f := range z.Filas {
		for _, c := range f.Celdas {
			if c.Columna < 0 || c.Columna >= len(z.Anchos) {
				continue
			}
			filas, columnas := min(max(c.Filas, 1), len(out)-i), min(max(c.Columnas, 1), len(z.Anchos)-c.Columna)
			c.Caja = Caja{xs[c.Columna], ys[i], xs[c.Columna+columnas], ys[i+filas]}
			for y := range filas {
				for x := range columnas {
					if out[i+y][c.Columna+x].celda == nil {
						out[i+y][c.Columna+x] = casilla{&c, y, x, filas, columnas}
					}
				}
			}
		}
	}
	return out
}

// repartir separa el texto que cabe en la celda como estaba de lo que va encima: las imágenes, lo
// girado y, si unos textos caen al lado de otros o no caben, todos.
func (c *Celda) repartir() (dentro, encima []Pieza) {
	ocupa, suelto := 0.0, false
	for _, z := range c.Piezas {
		if !z.esTexto() || z.Giro != 0 {
			encima = append(encima, z)
			continue
		}
		if strings.TrimSpace(z.Texto()) == "" {
			continue
		}
		renglon := z.interlineado()
		if n := len(dentro); n > 0 && z.arriba() < dentro[n-1].abajo()-0.5*renglon {
			suelto = true
		}
		if z.Caja[0] < c.Caja[0]-renglon || z.Caja[2] > c.Caja[2]+renglon {
			suelto = true
		}
		ocupa += z.renglones() * renglon
		dentro = append(dentro, z)
	}
	if suelto || ocupa > 1.3*c.Caja.Alto() {
		return nil, c.Piezas
	}
	return dentro, encima
}

// tamDeTabla es el de su letra, que es con la que se escribirá en una celda vacía.
func (z Pieza) tamDeTabla() float64 {
	for _, f := range z.Filas {
		for _, c := range f.Celdas {
			for _, x := range c.Piezas {
				if x.esTexto() {
					return x.tam()
				}
			}
		}
	}
	return 10
}

// bordesDe son los de una casilla. El que hay entre dos lo llevan las dos: PowerPoint pinta el de
// una y LibreOffice, el de la otra. Por dentro de una celda combinada no hay.
func bordesDe(t [][]casilla, i, j int) (out [4]Borde) {
	for lado, d := range [4][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}} {
		x := t[i][j]
		if x.celda != nil && x.fila+d[0] >= 0 && x.fila+d[0] < x.filas && x.columna+d[1] >= 0 && x.columna+d[1] < x.columnas {
			continue
		}
		if x.celda != nil {
			out[lado] = x.celda.Bordes[lado]
		}
		y, k := i+d[0], j+d[1]
		if out[lado].Grosor == 0 && y >= 0 && y < len(t) && k >= 0 && k < len(t[y]) && t[y][k].celda != nil {
			out[lado] = t[y][k].celda.Bordes[(lado+2)%4]
		}
	}
	return out
}

func (s *diapositiva) casilla(b *strings.Builder, x casilla, textos []Pieza, bordes [4]Borde, tam float64) {
	c := cmp.Or(x.celda, &Celda{})
	b.WriteString(`<a:tc`)
	if x.fila == 0 && x.filas > 1 {
		b.WriteString(` rowSpan="` + strconv.Itoa(x.filas) + `"`)
	}
	if x.columna == 0 && x.columnas > 1 {
		b.WriteString(` gridSpan="` + strconv.Itoa(x.columnas) + `"`)
	}
	if x.columna > 0 {
		b.WriteString(` hMerge="1"`)
	}
	if x.fila > 0 {
		b.WriteString(` vMerge="1"`)
	}
	dentro, margenes := `<a:p><a:endParaRPr sz="`+entero(max(tam*s.k*100, 100))+`"/></a:p>`, ` marL="0" marR="0" marT="0" marB="0"`
	if len(textos) > 0 {
		dentro, margenes = s.dentroDeCelda(c, textos)
	}
	b.WriteString(`><a:txBody><a:bodyPr/><a:lstStyle/>` + dentro + `</a:txBody><a:tcPr` + margenes + `>`)
	for _, l := range []struct {
		lado string
		x    Borde
	}{{"lnL", bordes[3]}, {"lnR", bordes[1]}, {"lnT", bordes[0]}, {"lnB", bordes[2]}} {
		pinta := `<a:noFill/>`
		if l.x.Grosor > 0 {
			pinta = rellenoDML(l.x.Color)
		}
		b.WriteString(`<a:` + l.lado + ` w="` + emu(l.x.Grosor*s.k) + `">` + pinta + `</a:` + l.lado + `>`)
	}
	if c.Fondo != "" {
		b.WriteString(rellenoDML(c.Fondo))
	}
	b.WriteString(`</a:tcPr></a:tc>`)
}

// dentroDeCelda es su texto y sus márgenes, que lo dejan donde estaba. Una fila crece si no le
// cabe lo que lleva y mueve la tabla entera: si hace falta, se aprietan los renglones.
func (s *diapositiva) dentroDeCelda(c *Celda, textos []Pieza) (string, string) {
	izquierda, derecha, ocupa := c.Caja.Ancho(), c.Caja.Ancho(), 0.0
	for _, z := range textos {
		izquierda, derecha = min(izquierda, z.Caja[0]-c.Caja[0]), min(derecha, c.Caja[2]-z.Caja[2])
		ocupa += z.renglones() * z.interlineado()
	}
	izquierda, derecha = max(izquierda, 0), max(derecha, 0)
	primero, ultimo := textos[0], textos[len(textos)-1]
	encima, debajo, ancla := 0.0, 0.0, "t"
	libre := max(c.Caja.Alto()-ocupa, 0)
	switch c.Vertical {
	case Centro:
		ancla = "ctr"
		baja := (primero.arriba() - c.Caja[1]) - (c.Caja[3] - ultimo.abajo())
		encima, debajo = min(max(baja, 0), libre), min(max(-baja, 0), libre)
	case Derecha:
		ancla, debajo = "b", min(max(c.Caja[3]-ultimo.abajo(), 0), libre)
	default:
		encima = min(max(primero.arriba()-c.Caja[1], 0), libre)
	}
	libre -= encima + debajo
	aprieta := 1.0
	if h := c.Caja.Alto(); h > 0 {
		aprieta = min(1, h/ocupa)
	}
	var b strings.Builder
	for i, z := range textos {
		h := hueco{interlineado: z.interlineado() * aprieta, izquierda: z.Caja[0] - c.Caja[0] - izquierda, tope: c.Caja.Ancho() - izquierda - derecha}
		if i > 0 {
			h.antes = min(max(z.arriba()-textos[i-1].abajo(), 0), libre)
			libre -= h.antes
		}
		if z.Alinear != Izquierda && z.Alinear != Justificado {
			h.izquierda = 0
		}
		b.WriteString(s.parrafo(z, h))
	}
	// Con otra letra saltaría un renglón que cabe justo: el sitio que no usa es suyo y, si es poco,
	// se corre.
	holgura := 0.06*(c.Caja.Ancho()-izquierda-derecha) + 1
	switch primero.Alinear {
	case Justificado:
	case Izquierda:
		izquierda, derecha = izquierda-max(holgura-derecha, 0), 0
	case Centro:
		m := min(izquierda, derecha)
		falta := m + max(holgura-2*m, 0)
		izquierda, derecha = izquierda-falta, derecha-falta
	case Derecha:
		izquierda, derecha = 0, derecha-max(holgura-izquierda, 0)
	}
	izquierda, derecha = max(izquierda, 0), max(derecha, 0)
	margen := func(que string, pt float64) string { return ` ` + que + `="` + emu(pt*s.k) + `"` }
	return b.String(), margen("marL", izquierda) + margen("marR", derecha) + margen("marT", encima) + margen("marB", debajo) + ` anchor="` + ancla + `"`
}

// abajo es dónde acaba su último renglón.
func (z Pieza) abajo() float64 { return z.arriba() + z.renglones()*z.interlineado() }
