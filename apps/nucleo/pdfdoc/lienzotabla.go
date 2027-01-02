// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// TablaCuadro es una tabla dentro de un cuadro de texto, con el ancho de sus columnas dicho y sus
// bordes fundidos, como una de CSS con `table-layout: fixed` y `border-collapse: collapse`.
type TablaCuadro struct {
	Columnas []float64 // en partes de su suma
	Filas    [][]CeldaCuadro
}

// CeldaCuadro es una celda. Una Cubierta es una posición que ocupa la combinación de otra.
type CeldaCuadro struct {
	Bloques          []BloqueCuadro
	Encabezado       bool
	ColSpan, RowSpan int
	Cubierta         bool
	Fondo            string // «RRGGBB»
	Vertical         Alineacion
	Margen           [4]float64 // arriba, derecha, abajo, izquierda
	Bordes           [4]Borde   // en el mismo orden
	Alto             float64    // el mínimo que pide
}

// celdaColocada es una celda maquetada, con su sitio en la rejilla.
type celdaColocada struct {
	*CeldaCuadro
	i, j, rs, cs int
	x, ancho     float64
	arriba       float64 // el margen y el medio borde de encima
	dentro       colocado
	alto         float64 // lo que necesita
}

func (d *Doc) colocarTabla(padre *Elem, t *TablaCuadro, x, ancho float64) colocado {
	n := len(t.Columnas)
	xs := make([]float64, n+1)
	xs[0] = x
	for j, c := range t.Columnas {
		xs[j+1] = xs[j] + ancho*c/sumar(t.Columnas)
	}
	p := d.tablaPuesta(d.celdasDe(d.nuevo("Table", padre, true), t, xs), len(t.Filas), xs)
	if d.altoImagen > 0 {
		p.sueltas(d.altoImagen / 2)
	}
	var c colocado
	for i, fin := 0, 0; i < len(t.Filas); i = fin {
		fin = p.hasta(i + 1)
		alto := sumar(p.alturas[i:fin])
		if d.altoImagen > 0 && alto > d.altoImagen/2 && fin == i+1 {
			c.poner(p.tiras(d, i))
		} else {
			q := paso{alto: alto, nuevo: true, pinta: func(arriba float64) { p.pintar(d, i, fin, arriba) }}
			for _, o := range p.celdas {
				if o.i >= i && o.i < fin {
					q.notas = append(q.notas, llamadasDe(o.dentro.pasos)...)
				}
			}
			c.poner(colocado{alto: alto, pasos: []paso{q}})
		}
	}
	return c
}

func llamadasDe(ps []paso) (out []llamada) {
	for _, p := range ps {
		out = append(out, p.notas...)
	}
	return out
}

// tablaPuesta es una tabla maquetada: sus celdas por orden de fila, lo que mide cada fila y sus bordes.
type tablaPuesta struct {
	celdas  []celdaColocada
	alturas []float64
	xs      []float64 // las rayas entre columnas
	bordes  map[ladoTabla]Borde
	fin     float64 // donde acabó lo último que se pintó
}

// suelta dice si lo que se pinta desde ahí no va pegado a lo último: entonces lleva su borde de arriba.
func (t *tablaPuesta) suelta(arriba float64) bool { return math.Abs(arriba-t.fin) > 0.01 }

func (d *Doc) tablaPuesta(celdas []celdaColocada, filas int, xs []float64) *tablaPuesta {
	alturas := make([]float64, filas)
	for _, c := range celdas {
		if c.rs == 1 {
			alturas[c.i] = max(alturas[c.i], c.alto)
		}
	}
	for _, c := range celdas { // la que ocupa varias filas estira la última de ellas
		alturas[c.i+c.rs-1] += max(c.alto-sumar(alturas[c.i:c.i+c.rs]), 0)
	}
	return &tablaPuesta{celdas: celdas, alturas: alturas, xs: xs, bordes: bordesFundidos(celdas), fin: math.Inf(1)}
}

// renglon es lo que ocupa uno en su fila.
type renglon struct{ y, y2 float64 }

// celdaEnTiras es una celda de una fila partida: lo que hay de la fila a lo que lleva, y dónde empieza
// cada paso.
type celdaEnTiras struct {
	*celdaColocada
	baja float64
	ys   []float64
}

// tiras parte entre sus renglones una fila que puede no caber en una página. Como en un navegador, el
// marco no se cierra por donde se parte.
func (t *tablaPuesta) tiras(d *Doc, i int) colocado {
	var celdas []celdaEnTiras
	var rs []renglon
	for k := range t.celdas {
		if t.celdas[k].i != i {
			continue
		}
		c := celdaEnTiras{celdaColocada: &t.celdas[k]}
		c.baja = c.arriba + (t.alturas[i]-c.alto)*c.Vertical.parte()
		y := 0.0
		for _, p := range c.dentro.pasos {
			y = max(y, c.baja+p.y)
			c.ys = append(c.ys, y)
			rs = append(rs, renglon{y, c.baja + p.y + max(p.alto+p.debajo, p.cuelga)})
		}
		celdas = append(celdas, c)
	}
	cortes := cortesDe(rs, d.altoImagen/8)
	var out colocado
	for k, a := range cortes {
		b, hasta := t.alturas[i], math.Inf(1)
		if k+1 < len(cortes) {
			b, hasta = cortes[k+1], cortes[k+1]
		}
		q := paso{alto: b - a, nuevo: true, cuelga: cuelgaDe(rs, a, b, hasta)}
		tramos := make([][2]int, len(celdas))
		for j, c := range celdas {
			desde, _ := slices.BinarySearch(c.ys, a)
			fin, _ := slices.BinarySearch(c.ys, hasta)
			tramos[j] = [2]int{desde, fin}
			q.notas = append(q.notas, llamadasDe(c.dentro.pasos[desde:fin])...)
		}
		q.pinta = func(arriba float64) {
			alturas := make([]float64, len(t.alturas))
			alturas[i] = b - a
			t.marco(d, i, i+1, arriba, alturas, k == 0 && t.suelta(arriba), k == len(cortes)-1)
			t.fin = arriba - (b - a)
			for j, c := range celdas {
				c.dentro.pintarDe(arriba+a-c.baja, tramos[j][0], tramos[j][1])
			}
		}
		out.poner(colocado{alto: b - a, pasos: []paso{q}})
	}
	return out
}

// cortesDe es por dónde se parte una fila con esos renglones: donde ninguna celda tiene uno a medias o,
// si tarda más de tope en haberlo, por donde sea.
func cortesDe(rs []renglon, tope float64) []float64 {
	slices.SortStableFunc(rs, func(a, b renglon) int { return cmp.Compare(a.y, b.y) })
	cortes, fondo := []float64{0}, 0.0
	for _, r := range rs {
		if a := cortes[len(cortes)-1]; r.y > a && (r.y >= fondo-0.01 || r.y-a > tope) {
			cortes = append(cortes, r.y)
		}
		fondo = max(fondo, r.y2)
	}
	return cortes
}

// cuelgaDe es hasta dónde llegan, desde a, los renglones que empiezan antes de hasta; 0 si ninguno pasa de b.
func cuelgaDe(rs []renglon, a, b, hasta float64) (cuelga float64) {
	for _, r := range rs {
		if r.y >= a && r.y < hasta && r.y2 > b+0.01 {
			cuelga = max(cuelga, r.y2-a)
		}
	}
	return cuelga
}

// pintar pinta las filas de la de a la b, sin ella, desde arriba. Las que las comparten con otras van
// enteras.
func (t *tablaPuesta) pintar(d *Doc, a, b int, arriba float64) {
	ys := t.marco(d, a, b, arriba, t.alturas, t.suelta(arriba), true)
	t.fin = ys[b]
	for _, c := range t.celdas {
		if c.i >= a && c.i < b {
			c.dentro.pintar(ys[c.i] - c.arriba - (ys[c.i]-ys[c.i+c.rs]-c.alto)*c.Vertical.parte())
		}
	}
}

// marco pinta los fondos y los bordes de esas filas, con esas alturas, y dice dónde empieza cada una. Las
// rayas de encima y de debajo van si abre y si cierra.
func (t *tablaPuesta) marco(d *Doc, a, b int, arriba float64, alturas []float64, abre, cierra bool) []float64 {
	n := len(t.xs) - 1
	ys := make([]float64, len(alturas)+1)
	ys[a] = arriba
	for i := a; i < b; i++ {
		ys[i+1] = ys[i] - alturas[i]
	}
	d.artefacto(func(s *strings.Builder) {
		for _, c := range t.celdas {
			if col, ok := colorPDF(c.Fondo); ok && c.i >= a && c.i < b {
				s.WriteString("q " + col + " rg " + RectPDF(c.x, ys[c.i], c.ancho, ys[c.i]-ys[min(c.i+c.rs, b)]) + " f Q\n")
			}
		}
		for i := a; i <= b; i++ { // en orden, que el fichero salga siempre igual
			for j := range t.xs {
				if (i > a || abre) && (i < b || cierra) {
					d.lado(s, t.bordes[ladoTabla{i, j, false}], t.xs[j], ys[i], t.xs[min(j+1, n)], ys[i])
				}
				if i < b {
					d.lado(s, t.bordes[ladoTabla{i, j, true}], t.xs[j], ys[i], t.xs[j], ys[i+1])
				}
			}
		}
	})
	return ys
}

// celdasDe crea las filas y las celdas de la tabla y maqueta lo que llevan.
func (d *Doc) celdasDe(tabla *Elem, t *TablaCuadro, xs []float64) []celdaColocada {
	n := len(xs) - 1
	var out []celdaColocada
	for i, fila := range t.Filas {
		tr := d.nuevo("TR", tabla, true)
		cabeceras := make([]Celda, len(fila))
		for j, c := range fila {
			cabeceras[j] = Celda{Encabezado: c.Encabezado, Cubierta: c.Cubierta}
		}
		for j := range fila[:min(len(fila), n)] {
			c := &fila[j]
			if c.Cubierta {
				continue
			}
			o := celdaColocada{CeldaCuadro: c, i: i, j: j, rs: max(1, min(c.RowSpan, len(t.Filas)-i)), cs: max(1, min(c.ColSpan, n-j)), x: xs[j]}
			o.ancho = xs[j+o.cs] - o.x
			tipo := "TD"
			if c.Encabezado {
				tipo = "TH"
			}
			e := d.nuevo(tipo, tr, true)
			e.colSpan, e.rowSpan = o.cs, o.rs
			if c.Encabezado {
				e.scope = alcance(cabeceras, j)
			}
			var m [4]float64 // el margen y medio borde, que la otra mitad es de la vecina
			for k := range m {
				m[k] = c.Margen[k] + c.Bordes[k].Grosor/2
			}
			o.arriba = m[0]
			o.dentro = d.colocar(e, c.Bloques, o.x+m[3], max(o.ancho-m[1]-m[3], 1))
			o.alto = max(m[0]+o.dentro.alto+m[2], c.Alto)
			out = append(out, o)
		}
	}
	return out
}

// ladoTabla es un tramo de una raya de la tabla: el de encima (o el de la izquierda, si es vertical)
// de la casilla (i, j).
type ladoTabla struct {
	i, j     int
	vertical bool
}

// bordesFundidos son los bordes por tramos: en el que comparten dos celdas gana el más grueso.
func bordesFundidos(celdas []celdaColocada) map[ladoTabla]Borde {
	out := map[ladoTabla]Borde{}
	poner := func(l ladoTabla, b Borde) {
		if b.Grosor > out[l].Grosor {
			out[l] = b
		}
	}
	for _, c := range celdas {
		for k := range c.cs {
			poner(ladoTabla{c.i, c.j + k, false}, c.Bordes[0])
			poner(ladoTabla{c.i + c.rs, c.j + k, false}, c.Bordes[2])
		}
		for k := range c.rs {
			poner(ladoTabla{c.i + k, c.j + c.cs, true}, c.Bordes[1])
			poner(ladoTabla{c.i + k, c.j, true}, c.Bordes[3])
		}
	}
	return out
}

// lado pinta un tramo de borde.
func (d *Doc) lado(b *strings.Builder, t Borde, x1, y1, x2, y2 float64) {
	d.trazar(b, t, ftoa(x1)+" "+ftoa(y1)+" m "+ftoa(x2)+" "+ftoa(y2)+" l")
}

// trazar pinta un trazado con ese borde.
func (d *Doc) trazar(b *strings.Builder, t Borde, trazado string) {
	col, ok := colorPDF(t.Color)
	if !ok || t.Grosor <= 0 {
		return
	}
	b.WriteString("q " + d.Estado(1, t.Opacidad) + " " + col + " RG " + ftoa(t.Grosor) + " w ")
	if t.Trazo != "" {
		b.WriteString("[" + t.Trazo + "] 0 d ")
	}
	b.WriteString(trazado + " S Q\n")
}
