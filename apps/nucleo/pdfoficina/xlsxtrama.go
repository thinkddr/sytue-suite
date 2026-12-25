// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// Una página en una hoja de cálculo: las columnas son las de sus tablas, y el texto suelto va en la
// que le cae debajo o encima, cada renglón en su fila. Partir las columnas de una tabla por lo que
// lleva alrededor la llenaría de celdas combinadas, y ya no se podría ordenar ni sumar.

// suelto es algo de la página con su caja.
type suelto struct {
	p Pieza
	c Caja
}

func (s suelto) centro() float64 { return (s.c[1] + s.c[3]) / 2 }

// tablaPuesta es una con los bordes de sus filas y sus columnas en la página.
type tablaPuesta struct {
	t    Pieza
	x, y []float64
}

// franja es una fila de la hoja: de qué altura a qué altura va en la página.
type franja struct {
	a, b  float64
	vacia bool // solo separa
}

func (f franja) centro() float64 { return (f.a + f.b) / 2 }

// paginaPuesta son las piezas de una, según cómo se colocan.
type paginaPuesta struct {
	tablas             []tablaPuesta
	renglones, bloques []suelto
	figuras            []suelto
	filas              []franja
	desde              int // la fila de la hoja en la que empieza
}

const (
	// holguraDeBorde es lo que se separan dos bordes que son el mismo, y holguraDeTexto, lo que un texto
	// entra o sale de la columna en la que va.
	holguraDeBorde = 4
	holguraDeTexto = 12
	// huecoVisto es la separación que ya se ve como una línea en blanco, y maxHueco, lo que ocupa.
	huecoVisto = 10
	maxHueco   = 30
	// anchoMinimo es el de una columna que nada dice dónde acaba.
	anchoMinimo = 60
)

// conSusTablas son las páginas para ponerlas todas en una hoja: cada tabla entera en la suya, aunque
// siga en otras.
func conSusTablas(d Documento) []Hoja {
	var ps []*puesta
	for i, h := range d.Hojas {
		for _, p := range h.Piezas {
			if p.Papel == "" && p.Giro == 0 {
				ps = append(ps, colocada(p, i))
			}
		}
	}
	_, giradas := seguidas(d)
	out := slices.Clone(d.Hojas)
	for i, suyas := range deCorrido(d, juntarTablas(ps), giradas) {
		out[i].Piezas = make([]Pieza, len(suyas))
		for k, p := range suyas {
			out[i].Piezas[k] = p.Pieza
		}
	}
	return out
}

// trama pone unas páginas en una hoja, una debajo de otra.
func (l *libro) trama(nombre string, hojas []Hoja) {
	var ps []*paginaPuesta
	for _, h := range hojas {
		if p := l.repartir(h, hojas[0].RTL); len(p.tablas)+len(p.renglones)+len(p.bloques)+len(p.figuras) > 0 {
			ps = append(ps, p)
		}
	}
	if len(ps) == 0 {
		return
	}
	h := l.hoja(nombre, hojas[0])
	columnas := empiezanLasColumnas(ps)
	usadas := 0
	for i, p := range ps {
		if i > 0 {
			h.altos = append(h.altos, maxHueco)
		}
		p.desde, p.filas = len(h.altos), p.enFilas()
		l.colocar(h, p, columnas)
		for _, f := range p.filas {
			alto := max(f.b-f.a, 3)
			if f.vacia {
				alto = min(alto, maxHueco)
			}
			h.altos = append(h.altos, alto)
		}
		for _, g := range p.figuras {
			usadas = max(usadas, columnaDe(columnas, g.c)+1)
		}
	}
	for s := range h.celdas {
		usadas = max(usadas, s.c+1)
	}
	h.anchos = make([]float64, usadas)
	for c := range h.anchos {
		h.anchos[c] = anchoMinimo
		if c+1 < len(columnas) {
			h.anchos[c] = columnas[c+1] - columnas[c]
		} else if c < len(columnas) {
			h.anchos[c] = max(anchoMinimo, derechaDe(ps)-columnas[c])
		}
	}
}

// colocar pone las piezas de una página en la hoja.
func (l *libro) colocar(h *hojaDeCalculo, p *paginaPuesta, columnas []float64) {
	for _, t := range p.tablas {
		l.tabla(h, t.t, func(f, c int) sitio {
			f, c = min(f, len(t.y)-1), min(c, len(t.x)-1)
			s := sitio{c: bordeDe(columnas, t.x[c])}
			if f == len(t.y)-1 {
				s.f = p.desde + filaDe(p.filas, (t.y[f-1]+t.y[f])/2) + 1
			} else {
				s.f = p.desde + filaDe(p.filas, (t.y[f]+t.y[f+1])/2)
			}
			return s
		})
	}
	for _, r := range p.renglones {
		c := columnaDe(columnas, r.c)
		x := celdaDeCalculo{sitio: sitio{p.desde + filaDe(p.filas, r.centro()), c}, tramos: tramosDe(r.p), dato: l.cifras.suelta(r.p.Texto()), fondo: r.p.Relleno}
		if c+1 < len(columnas) && math.Abs(columnas[c+1]-r.c[2]) < holguraDeTexto && r.c[0] > columnas[c]+holguraDeTexto {
			x.alinear = Derecha
		}
		h.poner(x)
	}
	for _, b := range p.bloques {
		c := columnaDe(columnas, b.c)
		desde, hasta := filasQueOcupa(p.filas, b.c)
		x := celdaDeCalculo{
			sitio: sitio{p.desde + desde, c}, filas: hasta - desde + 1, columnas: 1,
			tramos: tramosDe(b.p), alinear: b.p.Alinear, ajusta: b.p.Giro == 0, giro: b.p.Giro, fondo: b.p.Relleno,
		}
		for c+x.columnas < len(columnas) && columnas[c+x.columnas] < b.c[2]-holguraDeTexto {
			x.columnas++
		}
		h.poner(x)
	}
	for _, g := range p.figuras {
		c := columnaDe(columnas, g.c)
		f, _ := filasQueOcupa(p.filas, g.c)
		h.figuras = append(h.figuras, figuraDeCalculo{
			sitio: sitio{p.desde + f, c}, dx: max(0, g.c[0]-columnas[c]), dy: max(0, g.c[1]-p.filas[f].a),
			ancho: g.c.Ancho(), alto: g.c.Alto(), imagen: g.p.Imagen, alt: g.p.Alt,
		})
	}
}

// lleva dice si ese punto está dentro.
func (c Caja) lleva(x, y float64) bool { return c[0] < x && x < c[2] && c[1] < y && y < c[3] }

// repartir separa las piezas de una página según cómo se colocan. Una marca de agua no es de ninguna
// celda.
func (l *libro) repartir(h Hoja, rtl bool) *paginaPuesta {
	enSuSitio := func(c Caja) Caja {
		if rtl { // la primera columna es la de la derecha
			c[0], c[2] = h.Ancho-c[2], h.Ancho-c[0]
		}
		return c
	}
	var e paginaPuesta
	for _, p := range h.Piezas {
		switch {
		case p.Clase == Tabla:
			p = enOrden(p, rtl)
			c := enSuSitio(p.Caja)
			e.tablas = append(e.tablas, tablaPuesta{t: p, x: limites(c[0], c[2], p.Anchos), y: bordesEnY(p)})
		case l.op.SoloTablas || p.Cruzada() || !l.seEscribe(p):
		case p.Clase == Figura:
			e.figuras = append(e.figuras, suelto{p: p, c: enSuSitio(p.Caja)})
		default:
			for _, q := range enRenglones(p) {
				s := suelto{p: q, c: enSuSitio(q.Caja)}
				if q.Renglones > 1 || q.Giro != 0 {
					e.bloques = append(e.bloques, s)
				} else {
					e.renglones = append(e.renglones, s)
				}
			}
		}
	}
	// Una imagen va por encima de las celdas: la que lleva texto encima lo taparía.
	e.figuras = slices.DeleteFunc(e.figuras, func(g suelto) bool {
		return slices.ContainsFunc(slices.Concat(e.renglones, e.bloques), func(s suelto) bool {
			return g.c.lleva((s.c[0]+s.c[2])/2, s.centro())
		})
	})
	return &e
}

// bordesEnY son los de sus filas: donde empiezan sus celdas.
func bordesEnY(t Pieza) []float64 {
	y := t.Caja[1]
	out := make([]float64, 0, len(t.Filas)+1)
	for _, f := range t.Filas {
		if len(f.Celdas) > 0 {
			y = max(y, f.Celdas[0].Caja[1])
		}
		out = append(out, y)
		y += max(f.Alto, 1)
	}
	return append(out, y)
}

// enRenglones parte un párrafo cuyas líneas acaban todas por su cuenta, como las de una dirección.
func enRenglones(p Pieza) []Pieza {
	renglones := partir(p.Tramos, "\n")
	n := len(renglones)
	if n == 1 || n != p.Renglones || p.Giro != 0 {
		return []Pieza{p}
	}
	out := make([]Pieza, n)
	alto := p.Caja.Alto() / float64(n)
	for i := range out {
		out[i] = p
		out[i].Renglones, out[i].Tramos = 1, renglones[i]
		out[i].Caja[1] = p.Caja[1] + float64(i)*alto
		out[i].Caja[3] = out[i].Caja[1] + alto
		if i > 0 {
			out[i].Signo = ""
		}
	}
	return slices.DeleteFunc(out, func(p Pieza) bool { return strings.TrimSpace(p.Texto()) == "" })
}

// enFilas son las de la página: las de sus tablas, una por cada altura a la que hay renglones, las que
// hagan falta para lo que ocupa varias, y las que separan. Ordena de paso los renglones.
func (e *paginaPuesta) enFilas() []franja {
	var filas []franja
	bordes := make([]float64, 0, 2*len(e.tablas))
	for _, t := range e.tablas {
		bordes = append(bordes, t.y...)
	}
	filas = entre(juntar(bordes, 2), filas, func(y float64) bool {
		return slices.ContainsFunc(e.tablas, func(t tablaPuesta) bool { return t.y[0] < y && y < t.y[len(t.y)-1] })
	})
	deTablas := len(filas)
	slices.SortStableFunc(e.renglones, func(a, b suelto) int { return cmp.Compare(a.centro(), b.centro()) })
	desde := 0
	for i := 1; i <= len(e.renglones); i++ {
		if i < len(e.renglones) {
			a, b := e.renglones[desde], e.renglones[i]
			if b.centro()-a.centro() <= min(a.c.Alto(), b.c.Alto())/2 {
				continue
			}
		}
		grupo := e.renglones[desde:i]
		slices.SortStableFunc(grupo, func(a, b suelto) int { return cmp.Compare(a.c[0], b.c[0]) })
		f := franja{a: grupo[0].c[1], b: grupo[0].c[3]}
		for _, s := range grupo {
			f.a, f.b = min(f.a, s.c[1]), max(f.b, s.c[3])
		}
		if !slices.ContainsFunc(filas[:deTablas], func(t franja) bool { return t.a < f.centro() && f.centro() < t.b }) {
			filas = append(filas, f)
		}
		desde = i
	}
	bordes = bordes[:0]
	for _, f := range filas {
		bordes = append(bordes, f.a, f.b)
	}
	grandes := slices.Concat(e.bloques, e.figuras)
	for _, b := range grandes {
		bordes = append(bordes, b.c[1], b.c[3])
	}
	filas = entre(juntar(bordes, holguraDeBorde), filas, func(y float64) bool {
		return slices.ContainsFunc(grandes, func(b suelto) bool { return b.c[1] < y && y < b.c[3] })
	})
	if len(filas) == 0 && len(grandes) > 0 { // más baja que lo que separa dos bordes
		filas = append(filas, franja{a: grandes[0].c[1], b: grandes[0].c[3]})
	}
	return conHuecos(filas)
}

// entre añade a unas filas las que hay entre esos bordes, si llevan algo y no están ya.
func entre(bordes []float64, filas []franja, llevaAlgo func(y float64) bool) []franja {
	ya := len(filas)
	for i := 1; i < len(bordes); i++ {
		f := franja{a: bordes[i-1], b: bordes[i]}
		if y := f.centro(); llevaAlgo(y) && !slices.ContainsFunc(filas[:ya], func(t franja) bool { return t.a < y && y < t.b }) {
			filas = append(filas, f)
		}
	}
	return filas
}

// juntar ordena unos bordes y deja uno de los que son el mismo.
func juntar(v []float64, margen float64) []float64 {
	slices.Sort(v)
	out := v[:0:0]
	for _, x := range v {
		if len(out) == 0 || x-out[len(out)-1] > margen {
			out = append(out, x)
		}
	}
	return out
}

func conHuecos(filas []franja) []franja {
	slices.SortStableFunc(filas, func(a, b franja) int { return cmp.Compare(a.centro(), b.centro()) })
	out := make([]franja, 0, 2*len(filas))
	for i, f := range filas {
		if i > 0 {
			k := len(out) - 1
			switch d := f.a - out[k].b; {
			case d > huecoVisto:
				out = append(out, franja{a: out[k].b, b: f.a, vacia: true})
			case d > 0:
				out[k].b = f.a
			}
		}
		out = append(out, f)
	}
	return out
}

// filaDe es la fila de esa altura.
func filaDe(filas []franja, y float64) int {
	mejor, lejos := 0, math.Inf(1)
	for i, f := range filas {
		d := math.Abs(f.centro() - y)
		if f.a > y || y > f.b {
			d += 1e6
		}
		if d < lejos {
			mejor, lejos = i, d
		}
	}
	return mejor
}

// filasQueOcupa son las primera y la última de las que ocupa una caja.
func filasQueOcupa(filas []franja, c Caja) (desde, hasta int) {
	desde = -1
	for i, f := range filas {
		if y := f.centro(); c[1] < y && y < c[3] {
			if desde < 0 {
				desde = i
			}
			hasta = i
		}
	}
	if desde < 0 {
		desde = filaDe(filas, (c[1]+c[3])/2)
		hasta = desde
	}
	return desde, hasta
}

// empiezanLasColumnas son los bordes izquierdos de las de la hoja: los de las tablas y, fuera de ellas, donde
// empieza lo que va al lado de otra cosa.
func empiezanLasColumnas(ps []*paginaPuesta) []float64 {
	var out []float64
	for _, p := range ps {
		for _, t := range p.tablas {
			out = append(out, t.x...)
		}
	}
	out = juntar(out, holguraDeBorde)
	izq, der, primero := math.Inf(1), math.Inf(-1), math.Inf(1)
	if len(out) > 0 {
		izq, der = out[0], out[len(out)-1]
	}
	for _, p := range ps {
		for _, s := range p.sueltos() {
			primero = min(primero, s.c[0])
		}
	}
	medio := (min(primero, izq) + max(derechaDe(ps), der)) / 2
	poner := func(x float64) {
		if x > izq-holguraDeTexto && x < der || slices.ContainsFunc(out, func(y float64) bool { return math.Abs(x-y) < holguraDeTexto }) {
			return
		}
		out = append(out, x)
	}
	if !math.IsInf(primero, 1) {
		poner(primero)
	}
	for _, p := range ps {
		todos := p.sueltos()
		for _, s := range todos {
			if s.c[0] > medio || slices.ContainsFunc(todos, func(o suelto) bool {
				return o.c[2] <= s.c[0] && min(o.c[3], s.c[3])-max(o.c[1], s.c[1]) > min(o.c.Alto(), s.c.Alto())/2
			}) {
				poner(s.c[0])
			}
		}
	}
	slices.Sort(out)
	return out
}

func (e *paginaPuesta) sueltos() []suelto { return slices.Concat(e.renglones, e.bloques, e.figuras) }

func derechaDe(ps []*paginaPuesta) float64 {
	der := 0.0
	for _, p := range ps {
		for _, s := range p.sueltos() {
			der = max(der, s.c[2])
		}
	}
	return der
}

// bordeDe es la columna que empieza más cerca de ahí.
func bordeDe(columnas []float64, x float64) int {
	c, _ := slices.BinarySearch(columnas, x)
	if c > 0 && (c == len(columnas) || x-columnas[c-1] < columnas[c]-x) {
		c--
	}
	return c
}

// columnaDe es en la que va un texto: la que acaba donde él, si lo lleva casi entero, o en la que
// empieza.
func columnaDe(columnas []float64, c Caja) int {
	empieza := 0
	for i, x := range columnas {
		if i+1 < len(columnas) && math.Abs(columnas[i+1]-c[2]) <= holguraDeBorde && c[0] > x-holguraDeTexto {
			return i
		}
		if x <= c[0]+holguraDeTexto {
			empieza = i
		}
	}
	return empieza
}
