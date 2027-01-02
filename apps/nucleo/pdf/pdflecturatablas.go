// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Las tablas de una página. Un PDF no las tiene: tiene rayas y textos alineados. Con rayas en
// las dos direcciones, las celdas son los huecos que dejan; sin ellas, lo que delata una tabla
// son varios renglones seguidos con los mismos blancos de arriba abajo.

// raya es un trazo recto: horizontal a la altura `fijo`, o vertical en ese sitio.
type raya struct{ fijo, desde, hasta float64 }

const (
	// grosorDeRaya: un rectángulo relleno más fino que eso es una raya.
	grosorDeRaya = 4.0
	// rayasCerca: a menos distancia, dos rayas son la misma, y dos que casi se tocan, se tocan.
	rayasCerca = 3.0
	// largoDeRaya es lo menos que mide la que separa celdas.
	largoDeRaya = 7.0
	maxRayas    = 4000
)

// lectorDeRayas junta los trazos rectos de una página, en los ejes de lectura.
type lectorDeRayas struct {
	l        *lecturaDePagina
	hs, vs   []raya
	rellenos [][4]float64 // rectángulos solo rellenos (sin trazo), para distinguir fondos de diapositiva
	trazos   [][4]float64 // cajas de rayas o recuadros trazados
	abiertos []*pdfStream
	// alRecuadro, si no es nil, se queda con los rectángulos, que entonces no dan rayas.
	alRecuadro func(a, b [2]float64)
}

type rayasDePagina struct {
	hs, vs   []raya
	rellenos [][4]float64
	trazos   [][4]float64
}

func (l *lecturaDePagina) rayas(d *PDFDoc, contenido []byte) rayasDePagina {
	lz := &lienzo{d: d, ocgApagados: d.ocgApagados()}
	r := &lectorDeRayas{l: l}
	r.leer(lz.nivelDePagina(l.pagina, contenido))
	return rayasDePagina{hs: juntarRayas(r.hs), vs: juntarRayas(r.vs), rellenos: r.rellenos, trazos: r.trazos}
}

func (r *lectorDeRayas) leer(n *nivelDeContenido) {
	n.recorrerTodo(func(k int, ln *lecturaDeNivel) {
		if len(ln.ocultas) > 0 || len(r.hs)+len(r.vs) > 4*maxRayas {
			return
		}
		switch op := n.ops[k].op; {
		case op == "Do":
			if len(r.abiertos) >= maxFormulariosDentro || !n.l.contarFormulario() {
				return
			}
			if f := n.nivelDeFormulario(k, ln.estado()); f != nil && !slices.Contains(r.abiertos, f.st) {
				r.abiertos = append(r.abiertos, f.st)
				r.leer(f)
				r.abiertos = r.abiertos[:len(r.abiertos)-1]
			}
		case acabaTrazado[op] && op != "n" && ln.trazado >= 0:
			r.trazado(n, ln.trazado, k, ln.estado().ctm)
		}
	}, func(int, *lecturaDeNivel) {})
}

// trazado apunta los lados rectos del que acaba en el operador k.
func (r *lectorDeRayas) trazado(n *nivelDeContenido, desde, k int, m matriz) {
	esTrazo := strings.ContainsAny(n.ops[k].op, "SsBb")
	punto := func(x, y float64) [2]float64 {
		x, y = puntoEn(m, x, y)
		a, b := alRenglon(r.l.cx, r.l.sy, x, y)
		return [2]float64{a, b}
	}
	var ini, en [2]float64
	for i := desde; i < k; i++ {
		v := n.numeros(n.ops[i])
		switch op := n.ops[i].op; {
		case op == "m" && len(v) >= 2:
			ini = punto(v[0], v[1])
			en = ini
		case op == "l" && len(v) >= 2:
			p := punto(v[0], v[1])
			r.ladoConTrazo(en, p, esTrazo)
			en = p
		case op == "h":
			r.ladoConTrazo(en, ini, esTrazo)
			en = ini
		case op == "c" && len(v) >= 6:
			en = punto(v[4], v[5])
		case (op == "v" || op == "y") && len(v) >= 4:
			en = punto(v[2], v[3])
		case op == "re" && len(v) >= 4:
			r.recuadroConTrazo(punto(v[0], v[1]), punto(v[0]+v[2], v[1]+v[3]), esTrazo)
		}
	}
}

func (r *lectorDeRayas) recuadro(p, q [2]float64) { r.recuadroConTrazo(p, q, true) }

func (r *lectorDeRayas) recuadroConTrazo(p, q [2]float64, esTrazo bool) {
	a, b := [2]float64{min(p[0], q[0]), min(p[1], q[1])}, [2]float64{max(p[0], q[0]), max(p[1], q[1])}
	caja := [4]float64{a[0], a[1], b[0], b[1]}
	switch {
	case r.alRecuadro != nil:
		r.alRecuadro(a, b)
	case b[1]-a[1] <= grosorDeRaya && b[0]-a[0] > b[1]-a[1]:
		r.hs = append(r.hs, raya{(a[1] + b[1]) / 2, a[0], b[0]})
		r.trazos = append(r.trazos, caja)
	case b[0]-a[0] <= grosorDeRaya:
		r.vs = append(r.vs, raya{(a[0] + b[0]) / 2, a[1], b[1]})
		r.trazos = append(r.trazos, caja)
	case !esTrazo && r.l.casiTodaLaHoja(caja):
		// El fondo de la página o de una diapositiva nunca es el borde de una tabla.
		return
	default:
		r.hs = append(r.hs, raya{a[1], a[0], b[0]}, raya{b[1], a[0], b[0]})
		r.vs = append(r.vs, raya{a[0], a[1], b[1]}, raya{b[0], a[1], b[1]})
		if esTrazo {
			r.trazos = append(r.trazos, caja)
		} else {
			r.rellenos = append(r.rellenos, caja)
		}
	}
}

func (r *lectorDeRayas) ladoConTrazo(p, q [2]float64, esTrazo bool) {
	switch dx, dy := math.Abs(p[0]-q[0]), math.Abs(p[1]-q[1]); {
	case dy <= 1 && dx > dy:
		r.hs = append(r.hs, raya{(p[1] + q[1]) / 2, min(p[0], q[0]), max(p[0], q[0])})
		if esTrazo {
			r.trazos = append(r.trazos, [4]float64{min(p[0], q[0]), min(p[1], q[1]), max(p[0], q[0]), max(p[1], q[1])})
		}
	case dx <= 1 && dy > dx:
		r.vs = append(r.vs, raya{(p[0] + q[0]) / 2, min(p[1], q[1]), max(p[1], q[1])})
		if esTrazo {
			r.trazos = append(r.trazos, [4]float64{min(p[0], q[0]), min(p[1], q[1]), max(p[0], q[0]), max(p[1], q[1])})
		}
	}
}

// juntarRayas hace una de las que van seguidas o una encima de otra.
func juntarRayas(rs []raya) []raya {
	slices.SortFunc(rs, func(p, q raya) int { return cmp.Or(cmp.Compare(p.fijo, q.fijo), cmp.Compare(p.desde, q.desde)) })
	var out []raya
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && rs[j].fijo-rs[i].fijo <= rayasCerca {
			j++
		}
		grupo := slices.Clone(rs[i:j])
		slices.SortFunc(grupo, func(p, q raya) int { return cmp.Compare(p.desde, q.desde) })
		en := grupo[0]
		for _, r := range grupo[1:] {
			if r.desde <= en.hasta+rayasCerca {
				en.hasta = max(en.hasta, r.hasta)
				continue
			}
			out = append(out, en)
			en = r
		}
		out = append(out, en)
		i = j
	}
	out = slices.DeleteFunc(out, func(r raya) bool { return r.hasta-r.desde < largoDeRaya })
	return out[:min(len(out), maxRayas)]
}

// --- Con rayas ----------------------------------------------------------------------

// rejilla es una tabla con sus rayas: xs son los bordes de las columnas, de izquierda a
// derecha, e ys los de las filas, de arriba abajo.
type rejilla struct {
	xs, ys []float64
	hs, vs []raya
}

// rejillas son los grupos de rayas que se cruzan.
func rejillas(hs, vs []raya) []rejilla {
	de := make([]int, len(hs)+len(vs))
	for i := range de {
		de[i] = i
	}
	var raiz func(i int) int
	raiz = func(i int) int {
		if de[i] != i {
			de[i] = raiz(de[i])
		}
		return de[i]
	}
	for i, h := range hs {
		for j, v := range vs {
			if h.cruza(v) {
				de[raiz(i)] = raiz(len(hs) + j)
			}
		}
	}
	grupos := map[int]*rejilla{}
	var orden []int
	de2 := func(i int) *rejilla {
		k := raiz(i)
		if grupos[k] == nil {
			grupos[k] = &rejilla{}
			orden = append(orden, k)
		}
		return grupos[k]
	}
	for i, h := range hs {
		g := de2(i)
		g.hs = append(g.hs, h)
	}
	for j, v := range vs {
		g := de2(len(hs) + j)
		g.vs = append(g.vs, v)
	}
	var out []rejilla
	for _, k := range orden {
		if g := grupos[k]; g.medir() {
			out = append(out, *g)
		}
	}
	return out
}

func (h raya) cruza(v raya) bool {
	return v.fijo >= h.desde-rayasCerca && v.fijo <= h.hasta+rayasCerca && h.fijo >= v.desde-rayasCerca && h.fijo <= v.hasta+rayasCerca
}

// medir busca los bordes de sus filas y columnas. Las rayas que sobresalen de la última que
// cruzan cierran una más, aunque no tenga la suya. Falso si no hay ni dos por dos.
func (g *rejilla) medir() bool {
	g.xs, g.ys = bordes(g.vs, g.hs), bordes(g.hs, g.vs)
	slices.Reverse(g.ys)
	return len(g.xs) >= 3 && len(g.ys) >= 3
}

func bordes(rs, cruzadas []raya) []float64 {
	var out []float64
	for _, r := range rs {
		out = append(out, r.fijo)
	}
	desde, hasta := math.Inf(1), math.Inf(-1)
	for _, c := range cruzadas {
		desde, hasta = min(desde, c.desde), max(hasta, c.hasta)
	}
	if len(cruzadas) > 0 {
		out = append(out, desde, hasta)
	}
	slices.Sort(out)
	return slices.CompactFunc(out, func(a, b float64) bool { return math.Abs(a-b) <= 2*rayasCerca })
}

// hay dice si una de las rayas pasa por ahí.
func hayRaya(rs []raya, fijo, en float64) bool {
	return slices.ContainsFunc(rs, func(r raya) bool {
		return math.Abs(r.fijo-fijo) <= 2*rayasCerca && r.desde <= en && r.hasta >= en
	})
}

// celdaDeTabla es un hueco de la tabla, que puede ocupar varias filas y columnas.
type celdaDeTabla struct {
	f, c, filas, columnas int
	caja                  [4]float64
	renglones             []*renglonDeTexto
	conCampo              bool
}

// celdas son los huecos que dejan sus rayas.
func (g *rejilla) celdas() []*celdaDeTabla {
	nf, nc := len(g.ys)-1, len(g.xs)-1
	suya := make([]*celdaDeTabla, nf*nc)
	var out []*celdaDeTabla
	for f := range nf {
		for c := range nc {
			if suya[f*nc+c] != nil {
				continue
			}
			x := &celdaDeTabla{f: f, c: c, filas: 1, columnas: 1}
			for c+x.columnas < nc && suya[f*nc+c+x.columnas] == nil && !hayRaya(g.vs, g.xs[c+x.columnas], (g.ys[f]+g.ys[f+1])/2) {
				x.columnas++
			}
			for f+x.filas < nf && g.abiertaPorAbajo(f+x.filas, c, x.columnas) {
				x.filas++
			}
			x.caja = [4]float64{g.xs[c], g.ys[f+x.filas], g.xs[c+x.columnas], g.ys[f]}
			for i := range x.filas {
				for j := range x.columnas {
					suya[(f+i)*nc+c+j] = x
				}
			}
			out = append(out, x)
		}
	}
	return out
}

// abiertaPorAbajo dice si entre la fila f y la de encima no hay raya en ninguna de esas columnas,
// ni entre las columnas mismas.
func (g *rejilla) abiertaPorAbajo(f, c, columnas int) bool {
	medio := (g.ys[f] + g.ys[f+1]) / 2
	for j := c; j < c+columnas; j++ {
		if hayRaya(g.hs, g.ys[f], (g.xs[j]+g.xs[j+1])/2) || j > c && hayRaya(g.vs, g.xs[j], medio) {
			return false
		}
	}
	return (c == 0 || hayRaya(g.vs, g.xs[c], medio)) && (c+columnas == len(g.xs)-1 || hayRaya(g.vs, g.xs[c+columnas], medio))
}

// conSusRotulos parte la fila en la que las rayas de unas columnas no llegan arriba, para dejar
// sitio al rótulo de todas ellas: es la fila de los rótulos y la de los nombres de cada una.
func (l *lecturaDePagina) conSusRotulos(g *rejilla, rs []*renglonDeTexto) {
	for f := len(g.ys) - 2; f >= 0; f-- {
		arriba, abajo := g.ys[f], g.ys[f+1]
		for c := 1; c < len(g.xs)-1; {
			corte, hasta := g.dondeAcaban(c, arriba, abajo)
			if hasta == c {
				c++
				continue
			}
			izq, der := g.xs[c-1], g.xs[hasta]
			if slices.ContainsFunc(rs, func(r *renglonDeTexto) bool {
				x := l.enSusEjes(r.esquinas())
				medio := (x[1] + x[3]) / 2
				return medio > corte && medio < arriba && x[0] > izq-r.em && x[2] < der+r.em
			}) {
				g.hs = append(g.hs, raya{fijo: corte, desde: izq, hasta: der})
				if g.ys[f+1] == abajo {
					g.ys = slices.Insert(g.ys, f+1, corte)
				}
			}
			c = hasta
		}
	}
}

// dondeAcaban dice a qué altura de la fila se quedan las rayas de las columnas desde la c, y la
// primera que ya no: la misma c, si la suya llega arriba o no está.
func (g *rejilla) dondeAcaban(c int, arriba, abajo float64) (corte float64, hasta int) {
	for hasta = c; hasta < len(g.xs)-1; hasta++ {
		i := slices.IndexFunc(g.vs, func(v raya) bool {
			return math.Abs(v.fijo-g.xs[hasta]) <= 2*rayasCerca && v.desde <= abajo+rayasCerca && v.hasta > abajo+2*rayasCerca
		})
		if i < 0 || g.vs[i].hasta >= arriba-2*rayasCerca || hasta > c && math.Abs(g.vs[i].hasta-corte) > rayasCerca {
			break
		}
		corte = g.vs[i].hasta
	}
	return corte, hasta
}

// conRayas saca de los renglones los de las tablas dibujadas con rayas.
// Las rejillas que llevan un gráfico en una celda o que salen de cajas de fondo de una
// presentación son los recuadros de la página.
func (l *lecturaDePagina) conRayas(rs []*renglonDeTexto, rejillas []rejilla, graficos, rellenos, trazos [][4]float64) (tablas []*piezaDePagina, quedan []*renglonDeTexto) {
	quedan = rs
	for _, g := range rejillas {
		l.conSusRotulos(&g, rs)
		celdas := g.celdas()
		if slices.ContainsFunc(celdas, func(x *celdaDeTabla) bool {
			return slices.ContainsFunc(graficos, func(c [4]float64) bool { return centradaEn(x.caja, c) })
		}) {
			continue
		}
		var fuera []*renglonDeTexto
		for _, r := range quedan {
			c := l.enSusEjes(r.esquinas())
			medio := (c[1] + c[3]) / 2
			i := slices.IndexFunc(celdas, func(x *celdaDeTabla) bool {
				ancho := min(c[2], x.caja[2]) - max(c[0], x.caja[0])
				return medio < x.caja[3] && medio > x.caja[1] && ancho > 0.5*(c[2]-c[0])
			})
			if i < 0 {
				fuera = append(fuera, r)
				continue
			}
			celdas[i].renglones = append(celdas[i].renglones, r)
		}
		for _, a := range l.annots {
			if a.tipo != etCampo {
				continue
			}
			for _, x := range celdas {
				x.conCampo = x.conCampo || centradaEn(x.caja, a.caja)
			}
		}
		celdas, notas := sinNotas(celdas)
		if l.esFondoDePresentacion(g, celdas, rellenos, trazos) {
			continue
		}
		celdas = l.partirFilasSinRaya(celdas)
		if t := l.tabla(celdas); t != nil {
			tablas = append(tablas, t)
			quedan = slices.Concat(fuera, notas)
		}
	}
	return tablas, quedan
}

// esFondoDePresentacion dice si la rejilla sale de cajas de fondo de una diapositiva
// (bandas, barras laterales o tarjetas superpuestas/rellenas) y no de una tabla real.
func (l *lecturaDePagina) esFondoDePresentacion(g rejilla, celdas []*celdaDeTabla, rellenos, trazos [][4]float64) bool {
	cajaG := [4]float64{g.xs[0], g.ys[len(g.ys)-1], g.xs[len(g.xs)-1], g.ys[0]}
	areaHoja := superficie(l.ancho)
	if areaHoja <= 0 {
		return false
	}
	tieneTrazo := slices.ContainsFunc(trazos, func(t [4]float64) bool { return seTocan(t, cajaG, rayasCerca) })
	if !tieneTrazo && fondosDePresentacion(rellenos, cajaG, celdas) {
		return true
	}
	if len(g.ys)-1 > 3 || len(g.xs)-1 > 3 {
		return false
	}
	return slices.ContainsFunc(celdas, func(x *celdaDeTabla) bool {
		return l.celdaDeTarjeta(x, areaHoja, tieneTrazo)
	})
}

func fondosDePresentacion(rellenos [][4]float64, cajaG [4]float64, celdas []*celdaDeTabla) bool {
	var suyas [][4]float64
	for _, r := range rellenos {
		if seTocan(r, cajaG, rayasCerca) {
			suyas = append(suyas, r)
		}
	}
	// Dos cajas de fondo superpuestas (cabecera + barra lateral, o tarjeta sobre panel)
	// forman cruces falsos que parecen una tabla 2×2.
	for i, a := range suyas {
		for _, b := range suyas[i+1:] {
			comun := superficie(cajaComun(a, b))
			menor := min(superficie(a), superficie(b))
			if comun > 0.05*menor && !casiCaja(a, b, rayasCerca) {
				return true
			}
		}
	}
	// Una celda fantasma sin caja de fondo propia nacida de prolongar dos cajas distintas.
	if len(celdas) > 9 {
		return false
	}
	return slices.ContainsFunc(celdas, func(x *celdaDeTabla) bool {
		return x.llena() && !slices.ContainsFunc(suyas, func(r [4]float64) bool {
			return superficie(cajaComun(r, x.caja)) >= 0.5*superficie(x.caja)
		})
	})
}

func (l *lecturaDePagina) celdaDeTarjeta(x *celdaDeTabla, areaHoja float64, tieneTrazo bool) bool {
	if len(x.renglones) == 0 {
		return false
	}
	// Un panel enorme de contenido en una rejilla 2×2 o 3×3 es maquetación.
	if superficie(x.caja) > 0.35*areaHoja {
		return true
	}
	// Una tarjeta con lista con viñetas o con título grande + cuerpo dentro
	// (sin contar marcas de agua giradas encima de una tabla).
	puntos, rectos, minEm, maxEm := 0, 0, math.Inf(1), 0.0
	for _, r := range x.renglones {
		if len(r.ops) > 0 && math.Abs(r.ops[0].cx*l.cx+r.ops[0].sy*l.sy) < 0.95 {
			continue
		}
		rectos++
		if trasElPunto(r) > 0 {
			puntos++
		}
		minEm, maxEm = min(minEm, r.em), max(maxEm, r.em)
	}
	return puntos >= 2 || rectos >= 2 && maxEm >= 1.3*minEm && (!tieneTrazo || x.caja[3]-x.caja[1] > 4*maxEm)
}

// partirFilasSinRaya divide las filas de una tabla con rayas verticales (y sin líneas
// horizontales entre cada fila de datos) cuando varias columnas comparten al menos dos
// líneas base alineadas.
func (l *lecturaDePagina) partirFilasSinRaya(celdas []*celdaDeTabla) []*celdaDeTabla {
	nf := 0
	for _, x := range celdas {
		nf = max(nf, x.f+x.filas)
	}
	if nf == 0 {
		return celdas
	}
	porFila := make([][]*celdaDeTabla, nf)
	cruza := make([]bool, nf)
	for _, x := range celdas {
		porFila[x.f] = append(porFila[x.f], x)
		if x.filas > 1 {
			for k := x.f; k < x.f+x.filas; k++ {
				cruza[k] = true
			}
		}
	}
	var out []*celdaDeTabla
	fNuevo := 0
	for f := range nf {
		fila := porFila[f]
		partidas := l.partirUnaFila(fila, cruza[f], fNuevo)
		if partidas == nil {
			for _, x := range fila {
				x.f = fNuevo
				out = append(out, x)
			}
			fNuevo++
			continue
		}
		out = append(out, partidas...)
		fNuevo = partidas[len(partidas)-1].f + 1
	}
	return out
}

func (l *lecturaDePagina) partirUnaFila(fila []*celdaDeTabla, cruzada bool, fBase int) []*celdaDeTabla {
	if cruzada || len(fila) < 2 {
		return nil
	}
	conVarias := 0
	var todos []*renglonDeTexto
	dueno := map[*renglonDeTexto]*celdaDeTabla{}
	for _, x := range fila {
		if len(x.renglones) >= 2 {
			conVarias++
		}
		for _, r := range x.renglones {
			todos = append(todos, r)
			dueno[r] = x
		}
	}
	if conVarias < 2 {
		return nil
	}
	subFilas := l.enFilas(todos)
	if len(subFilas) < 2 {
		return nil
	}
	celdasDe := func(sf *filaDeRenglones) int {
		vistas := map[*celdaDeTabla]bool{}
		for _, t := range sf.trozos {
			vistas[dueno[t.renglon]] = true
		}
		return len(vistas)
	}
	var grupos [][]*filaDeRenglones
	multi := 0
	for _, sf := range subFilas {
		switch {
		case celdasDe(sf) >= 2:
			multi++
			grupos = append(grupos, []*filaDeRenglones{sf})
		case len(grupos) > 0:
			grupos[len(grupos)-1] = append(grupos[len(grupos)-1], sf)
		default:
			grupos = append(grupos, []*filaDeRenglones{sf})
		}
	}
	if multi < 2 || len(grupos) < 2 {
		return nil
	}
	yTop, yBot := fila[0].caja[3], fila[0].caja[1]
	bordes := make([]float64, len(grupos)+1)
	bordes[0], bordes[len(grupos)] = yTop, yBot
	for k := 0; k < len(grupos)-1; k++ {
		a, b := grupos[k][len(grupos[k])-1], grupos[k+1][0]
		y := ((a.b - emBajoLaBase*a.em) + (b.b + emSobreLaBase*b.em)) / 2
		bordes[k+1] = min(max(y, yBot), bordes[k])
	}
	out := make([]*celdaDeTabla, 0, len(grupos)*len(fila))
	for k, g := range grupos {
		porCelda := map[*celdaDeTabla][]*renglonDeTexto{}
		for _, sf := range g {
			for _, t := range sf.trozos {
				c := dueno[t.renglon]
				porCelda[c] = append(porCelda[c], t.renglon)
			}
		}
		for _, x := range fila {
			out = append(out, &celdaDeTabla{
				f: fBase + k, c: x.c, filas: 1, columnas: x.columnas,
				caja:      [4]float64{x.caja[0], bordes[k+1], x.caja[2], bordes[k]},
				renglones: porCelda[x],
			})
		}
	}
	return out
}

// sinNotas aparta las filas de encima o de debajo que son un texto largo a todo lo ancho, dentro
// del mismo recuadro: no son de la tabla.
func sinNotas(celdas []*celdaDeTabla) (suyas []*celdaDeTabla, notas []*renglonDeTexto) {
	filas, columnas := 0, 0
	for _, x := range celdas {
		filas, columnas = max(filas, x.f+x.filas), max(columnas, x.c+x.columnas)
	}
	enteras := make([]*celdaDeTabla, filas)
	for _, x := range celdas {
		if x.columnas == columnas {
			enteras[x.f] = x
		}
	}
	fuera := map[*celdaDeTabla]bool{}
	seguidas := func(f, paso int) {
		var tira []*celdaDeTabla
		letras := 0
		for ; f >= 0 && f < filas && enteras[f] != nil; f += paso {
			tira = append(tira, enteras[f])
			letras += utf8.RuneCountInString(enteras[f].texto())
		}
		if letras <= letrasDeMaqueta {
			return
		}
		for _, x := range tira {
			fuera[x] = true
		}
	}
	seguidas(0, 1)
	seguidas(filas-1, -1)
	for _, x := range celdas {
		switch {
		case fuera[x]:
			notas = append(notas, x.renglones...)
		case utf8.RuneCountInString(x.texto()) > letrasDeMaqueta:
			return celdas, nil // tampoco lo demás es de una tabla
		default:
			suyas = append(suyas, x)
		}
	}
	return suyas, notas
}

// tabla escribe la de unas celdas, sin las filas ni las columnas vacías que solo son adorno.
// Nil si no lo es: con algo en una sola fila o columna, es un recuadro.
func (l *lecturaDePagina) tabla(celdas []*celdaDeTabla) *piezaDePagina {
	celdas = sinHuecos(celdas)
	filas, columnas := map[int]bool{}, map[int]bool{}
	nf := 0
	for _, x := range celdas {
		if x.llena() {
			filas[x.f], columnas[x.c] = true, true
		}
		nf = max(nf, x.f+x.filas)
	}
	if len(filas) < 2 || len(columnas) < 2 {
		return nil
	}
	if esMaquetacion(celdas) || slices.ContainsFunc(celdas, l.llevaColumnas) {
		return nil
	}
	t := &piezaDePagina{tipo: etTabla, caja: cajaDePuntos(nil), orden: math.MaxInt, bloque: -1}
	conTitulo := tieneCabecera(celdas)
	for f := range nf {
		fila := &piezaDePagina{tipo: etFila, caja: cajaDePuntos(nil)}
		for _, x := range celdas {
			if x.f != f {
				continue
			}
			z := l.celda(x)
			if f == 0 && conTitulo {
				z.tipo = etCabecera
			}
			fila.hijos = append(fila.hijos, z)
			fila.caja = cajaQueJunta(fila.caja, x.caja)
			t.orden = min(t.orden, z.orden)
		}
		t.hijos = append(t.hijos, fila)
		t.caja = cajaQueJunta(t.caja, fila.caja)
	}
	return t
}

const (
	// letrasDeMaqueta son las que ya no lleva una celda.
	letrasDeMaqueta = 500
	// columnasQueSiguen es qué parte de los bordes de las columnas tiene que estar en cada
	// fila: en un formulario, cada una lleva los suyos.
	columnasQueSiguen = 0.45
)

// esMaquetacion dice si las rayas son las de la página o las de un formulario, y no las de una
// tabla: una celda lleva ella sola casi todo el texto, o las columnas de una fila no son las
// de las otras.
func esMaquetacion(celdas []*celdaDeTabla) bool {
	todas, mayor, filas, columnas, bordes := 0, 0, 0, 0, 0
	for _, x := range celdas {
		n := utf8.RuneCountInString(x.texto())
		todas, mayor = todas+n, max(mayor, n)
		filas, columnas = max(filas, x.f+x.filas), max(columnas, x.c+x.columnas)
		if x.c > 0 {
			bordes += x.filas
		}
	}
	return mayor > letrasDeMaqueta && 2*mayor > todas || float64(bordes) < columnasQueSiguen*float64(filas*(columnas-1))
}

// llevaColumnas dice si en la celda hay textos uno al lado de otro, cada uno a su paso: es un
// recuadro de la página.
func (l *lecturaDePagina) llevaColumnas(x *celdaDeTabla) bool {
	if len(x.renglones) < 2*filasDeTabla {
		return false
	}
	filas := l.enFilas(x.renglones)
	return float64(len(filas)-len(enTiras(filas))) > columnasASuPaso*float64(len(filas)-1)
}

// llena dice si hay algo que leer o que rellenar.
func (x *celdaDeTabla) llena() bool { return len(x.renglones) > 0 || x.conCampo }

// centradaEn dice si el centro de una caja está en la otra.
func centradaEn(fuera, dentro [4]float64) bool {
	x, y := (dentro[0]+dentro[2])/2, (dentro[1]+dentro[3])/2
	return x > fuera[0] && x < fuera[2] && y > fuera[1] && y < fuera[3]
}

// sinHuecos quita las filas y las columnas en las que no hay nada.
func sinHuecos(celdas []*celdaDeTabla) []*celdaDeTabla {
	quitar := func(sitio func(x *celdaDeTabla) (en, cuantas *int)) {
		llenas := map[int]bool{}
		n := 0
		for _, x := range celdas {
			en, cuantas := sitio(x)
			n = max(n, *en+*cuantas)
			if x.llena() {
				// Una que ocupa varias llena la primera que nadie más llene: basta con esa.
				llenas[*en] = true
			}
		}
		nuevo := make([]int, n+1)
		for i := range n {
			nuevo[i+1] = nuevo[i]
			if llenas[i] {
				nuevo[i+1]++
			}
		}
		celdas = slices.DeleteFunc(celdas, func(x *celdaDeTabla) bool {
			en, cuantas := sitio(x)
			desde, hasta := nuevo[*en], nuevo[*en+*cuantas]
			*en, *cuantas = desde, hasta-desde
			return hasta == desde
		})
	}
	quitar(func(x *celdaDeTabla) (en, cuantas *int) { return &x.f, &x.filas })
	quitar(func(x *celdaDeTabla) (en, cuantas *int) { return &x.c, &x.columnas })
	return celdas
}

// celda es la pieza de una: con sus párrafos dentro, si son varios.
func (l *lecturaDePagina) celda(x *celdaDeTabla) *piezaDePagina {
	z := &piezaDePagina{tipo: etCelda, caja: x.caja, filas: x.filas, columnas: x.columnas, orden: math.MaxInt, vacia: true, bloque: -1}
	suyos := make([]*piezaDePagina, 0, len(x.renglones))
	for i, b := range enBloques(x.renglones) {
		suyos = append(suyos, l.parrafos(b, i)...)
	}
	slices.SortStableFunc(suyos, func(a, b *piezaDePagina) int { return cmp.Compare(b.caja[3], a.caja[3]) })
	for _, p := range suyos {
		z.orden = min(z.orden, p.orden)
		z.texto += p.texto + " "
	}
	z.texto = strings.TrimSpace(z.texto)
	if len(suyos) == 1 {
		z.ops, z.renglones, z.negrita, z.tam = suyos[0].ops, suyos[0].renglones, suyos[0].negrita, suyos[0].tam
	} else {
		z.hijos = suyos
	}
	return z
}

// tieneCabecera: la primera fila dice qué hay en cada columna si ninguna de sus celdas es un
// número.
func tieneCabecera(celdas []*celdaDeTabla) bool {
	llenas := 0
	for _, x := range celdas {
		if x.f != 0 || len(x.renglones) == 0 {
			continue
		}
		if esNumero(x.texto()) {
			return false
		}
		llenas++
	}
	return llenas > 0
}

func (x *celdaDeTabla) texto() string {
	var b strings.Builder
	for _, r := range x.renglones {
		b.WriteString(textoDeLetras(r.letras) + " ")
	}
	return strings.TrimSpace(b.String())
}

// esNumero: cifras con sus signos, y ninguna palabra.
func esNumero(s string) bool {
	return strings.ContainsFunc(s, unicode.IsDigit) && !strings.ContainsFunc(s, unicode.IsLetter)
}

// --- Sin rayas ----------------------------------------------------------------------

// filaDeRenglones son los que comparten línea base, de izquierda a derecha.
type filaDeRenglones struct {
	b, em  float64
	trozos []trozoDeFila
}

type trozoDeFila struct {
	caja    [4]float64
	renglon *renglonDeTexto
}

const (
	// emEntreFilas es lo más que separa dos filas seguidas de una tabla sin rayas.
	emEntreFilas = 3.5
	// filasDeTabla son las que hacen falta para fiarse de que lo es.
	filasDeTabla = 3
	// palabrasDeCelda: en una tabla la mayoría de las celdas no pasan de ahí; en dos columnas
	// de prosa, casi todos los renglones.
	palabrasDeCelda = 4
	// celdasLlenas es qué parte de ellas, al menos, dice algo.
	celdasLlenas = 0.5
	// emEntreRenglones: a menos, dos renglones se montan, y no son de la misma columna.
	emEntreRenglones = 0.8
	// columnasASuPaso es qué parte de los renglones de unas columnas de texto, al menos, cae a
	// media altura de los de al lado, y filasDescuadradas, la que se deja pasar en una tabla.
	columnasASuPaso   = 0.3
	filasDescuadradas = 0.1
)

// seMonta dice si la de debajo empieza antes de acabar esta.
func (f *filaDeRenglones) seMonta(otra *filaDeRenglones) bool {
	return f.b-otra.b < emEntreRenglones*max(f.em, otra.em)
}

// acaba dice si es solo el renglón siguiente de una frase de la fila de encima.
func (f *filaDeRenglones) acaba(encima *filaDeRenglones) bool {
	primera, _ := utf8.DecodeRuneInString(strings.TrimSpace(textoDeLetras(f.trozos[0].renglon.letras)))
	return len(f.trozos) == 1 && unicode.IsLower(primera) && encima.b-f.b <= 1.35*max(f.em, encima.em)
}

// enTiras junta las filas que se montan unas con otras.
func enTiras(filas []*filaDeRenglones) [][]*filaDeRenglones {
	var out [][]*filaDeRenglones
	desde := 0
	for i := range filas {
		if i+1 == len(filas) || !filas[i].seMonta(filas[i+1]) {
			out = append(out, filas[desde:i+1])
			desde = i + 1
		}
	}
	return out
}

// deUnaFila dice si las que se montan son una sola de la tabla, con sus celdas centradas a lo
// alto: una de dos renglones al lado de otra de tres.
func deUnaFila(tira []*filaDeRenglones, columnas [][2]float64) bool {
	alto, bajo := make([]float64, len(columnas)), make([]float64, len(columnas))
	for i := range columnas {
		alto[i], bajo[i] = math.Inf(-1), math.Inf(1)
	}
	em := 0.0
	for _, f := range tira {
		em = max(em, f.em)
		for _, t := range f.trozos {
			c := columnaDe(columnas, t.caja)
			alto[c], bajo[c] = max(alto[c], f.b), min(bajo[c], f.b)
		}
	}
	medio := math.NaN()
	for c := range columnas {
		if alto[c] < bajo[c] {
			continue
		}
		suyo := (alto[c] + bajo[c]) / 2
		if math.Abs(suyo-medio) > 0.25*em { // falso con la primera
			return false
		}
		medio = suyo
	}
	return true
}

func (l *lecturaDePagina) enFilas(rs []*renglonDeTexto) []*filaDeRenglones {
	trozos := make([]trozoDeFila, 0, len(rs))
	for _, r := range rs {
		trozos = append(trozos, trozoDeFila{caja: l.enSusEjes(r.esquinas()), renglon: r})
	}
	base := func(t trozoDeFila) float64 { return t.caja[1] + emBajoLaBase*t.renglon.em }
	slices.SortStableFunc(trozos, func(p, q trozoDeFila) int { return cmp.Compare(base(q), base(p)) })
	var out []*filaDeRenglones
	for _, t := range trozos {
		if n := len(out); n > 0 && out[n-1].b-base(t) <= 0.35*max(out[n-1].em, t.renglon.em) {
			out[n-1].trozos = append(out[n-1].trozos, t)
			out[n-1].em = max(out[n-1].em, t.renglon.em)
			continue
		}
		out = append(out, &filaDeRenglones{b: base(t), em: t.renglon.em, trozos: []trozoDeFila{t}})
	}
	for _, f := range out {
		slices.SortFunc(f.trozos, func(p, q trozoDeFila) int { return cmp.Compare(p.caja[0], q.caja[0]) })
	}
	return out
}

// sinRayas saca las tablas que solo se notan por cómo están alineadas.
func (l *lecturaDePagina) sinRayas(rs []*renglonDeTexto) (tablas []*piezaDePagina, quedan []*renglonDeTexto) {
	filas := l.enFilas(rs)
	usados := map[*renglonDeTexto]bool{}
	for i := 0; i < len(filas); i++ {
		if len(filas[i].trozos) < 2 && (i+1 == len(filas) || !filas[i].seMonta(filas[i+1])) {
			continue
		}
		columnas, n := seguirTabla(filas[i:])
		suyas := filas[i : i+n]
		if descuadran(suyas, columnas) || hayParrafo(suyas, columnas) {
			i += max(0, n-1) // ni ellas ni lo que quede de ellas
			continue
		}
		if !parecenTabla(suyas, columnas) {
			continue
		}
		if t := l.tabla(celdasDeFilas(suyas, columnas)); t != nil {
			tablas = append(tablas, t)
			for _, f := range suyas {
				for _, z := range f.trozos {
					usados[z.renglon] = true
				}
			}
			i += n - 1
		}
	}
	return tablas, slices.DeleteFunc(rs, func(r *renglonDeTexto) bool { return usados[r] })
}

// descuadran dice si cada columna va a su paso: son textos sueltos, uno al lado de otro.
func descuadran(filas []*filaDeRenglones, columnas [][2]float64) bool {
	sueltas := 0
	for _, tira := range enTiras(filas) {
		if !deUnaFila(tira, columnas) {
			sueltas += len(tira) - 1
		}
	}
	return float64(sueltas) > filasDescuadradas*float64(len(filas))
}

// seguirTabla dice cuántas de las primeras filas caben en las mismas columnas, y dónde van
// estas.
func seguirTabla(filas []*filaDeRenglones) (columnas [][2]float64, cuantas int) {
	llenas := 0
	for i, f := range filas {
		if i > 0 && filas[i-1].b-f.b > emEntreFilas*max(filas[i-1].em, f.em) {
			break
		}
		otras, ok := f.encajar(columnas)
		if !ok {
			break
		}
		columnas = otras
		if len(f.trozos) > 1 || i > 0 && (filas[i-1].seMonta(f) || llenas == i && f.acaba(filas[i-1])) {
			llenas = i + 1
		}
	}
	return columnas, llenas
}

// encajar reparte los trozos de la fila en las columnas, que se ensanchan o se añaden. Falso si
// uno pisa dos, o dos caen en la misma.
func (f *filaDeRenglones) encajar(columnas [][2]float64) ([][2]float64, bool) {
	out := slices.Clone(columnas)
	for _, t := range f.trozos {
		en := -1
		for i, c := range columnas {
			if t.caja[0] < c[1] && t.caja[2] > c[0] {
				if en >= 0 {
					return nil, false
				}
				en = i
			}
		}
		if en < 0 {
			out = append(out, [2]float64{t.caja[0], t.caja[2]})
			continue
		}
		out[en] = [2]float64{min(out[en][0], t.caja[0]), max(out[en][1], t.caja[2])}
	}
	slices.SortFunc(out, func(p, q [2]float64) int { return cmp.Compare(p[0], q[0]) })
	for i := range out[1:] {
		if out[i][1] > out[i+1][0] {
			return nil, false
		}
	}
	veces := map[int]bool{}
	for _, t := range f.trozos {
		c := columnaDe(out, t.caja)
		if veces[c] {
			return nil, false
		}
		veces[c] = true
	}
	return out, true
}

func columnaDe(columnas [][2]float64, caja [4]float64) int {
	return max(0, slices.IndexFunc(columnas, func(c [2]float64) bool { return caja[0] < c[1] && caja[2] > c[0] }))
}

// --- Índices ------------------------------------------------------------------------

// rePuntosDeIndice son los que llevan del título a su página, y reNumeroDePagina, la página.
var (
	rePuntosDeIndice = expresion.Perezosa(`(\.\s?){4,}|…{2,}|_{4,}`)
	reNumeroDePagina = expresion.Perezosa(`(?i)^(\d{1,4}|[ivxlc]{1,7})$`)
	// reEntradaDeIndice es una entera: el título, los puntos y la página.
	reEntradaDeIndice = expresion.Perezosa(`(?i)^[^\n]*\pL[^\n]*?((\.\s?){4,}|…{2,}|_{4,})\s*(\d{1,4}|[ivxlc]{1,7})\s*$`)
)

// lineasDeIndice: con menos, no se sabe si lo es.
const lineasDeIndice = 3

// entradaDeIndice dice si la fila es un título con su página detrás, cuál, y si la une una
// línea de puntos.
func (f *filaDeRenglones) entradaDeIndice() (pagina string, conPuntos, ok bool) {
	var b strings.Builder
	for _, t := range f.trozos {
		b.WriteString(textoDeLetras(t.renglon.letras) + " ")
	}
	texto := strings.TrimSpace(b.String())
	conPuntos = rePuntosDeIndice.MatchString(texto)
	palabras := strings.Fields(rePuntosDeIndice.ReplaceAllString(texto, " "))
	if len(palabras) < 2 || !conPuntos && len(f.trozos) != 2 {
		return "", false, false
	}
	ult := palabras[len(palabras)-1]
	return ult, conPuntos, reNumeroDePagina.MatchString(ult) && strings.ContainsFunc(strings.Join(palabras[:len(palabras)-1], ""), unicode.IsLetter)
}

// indices saca los índices: tres entradas seguidas o más, con puntos o con las páginas en
// orden y en columna. También reconoce índices a dos columnas comprobando si un corte vertical
// limpio deja un índice a cada lado.
func (l *lecturaDePagina) indices(rs []*renglonDeTexto) (indices []*piezaDePagina, quedan []*renglonDeTexto) {
	if izq, der, ok := l.corteDeIndiceEnDosColumnas(rs); ok {
		i1, q1 := l.indicesEnUno(izq)
		i2, q2 := l.indicesEnUno(der)
		if len(i1) > 0 && len(i2) > 0 {
			usados := map[*renglonDeTexto]bool{}
			for _, r := range izq {
				usados[r] = true
			}
			for _, r := range der {
				usados[r] = true
			}
			for _, r := range q1 {
				delete(usados, r)
			}
			for _, r := range q2 {
				delete(usados, r)
			}
			return append(i1, i2...), slices.DeleteFunc(rs, func(r *renglonDeTexto) bool { return usados[r] })
		}
	}
	return l.indicesEnUno(rs)
}

// corteDeIndiceEnDosColumnas busca un blanco vertical entre dos mitades de la página que no
// parte ningún renglón estrecho (los títulos de ancho entero se dejan fuera del corte).
func (l *lecturaDePagina) corteDeIndiceEnDosColumnas(rs []*renglonDeTexto) (izq, der []*renglonDeTexto, ok bool) {
	if len(rs) < 2*lineasDeIndice {
		return nil, nil, false
	}
	anchoHoja := l.ancho[2] - l.ancho[0]
	type tramo struct {
		x0, x1 float64
		r      *renglonDeTexto
	}
	var ts []tramo
	for _, r := range rs {
		c := l.enSusEjes(r.esquinas())
		if c[2]-c[0] > 0.6*anchoHoja {
			continue // un titular que cruza toda la página no impide partir debajo
		}
		ts = append(ts, tramo{c[0], c[2], r})
	}
	if len(ts) < 2*lineasDeIndice {
		return nil, nil, false
	}
	slices.SortFunc(ts, func(a, b tramo) int { return cmp.Compare(a.x0, b.x0) })
	hasta := ts[0].x1
	mejorHueco, corte := 0.0, 0.0
	for i := 1; i < len(ts); i++ {
		if hueco := ts[i].x0 - hasta; hueco > mejorHueco && i >= lineasDeIndice && len(ts)-i >= lineasDeIndice {
			mejorHueco, corte = hueco, (hasta+ts[i].x0)/2
		}
		hasta = max(hasta, ts[i].x1)
	}
	if mejorHueco < 1.5*ts[0].r.em {
		return nil, nil, false
	}
	for _, t := range ts {
		if t.x1 <= corte {
			izq = append(izq, t.r)
		} else if t.x0 >= corte {
			der = append(der, t.r)
		}
	}
	return izq, der, len(izq) >= lineasDeIndice && len(der) >= lineasDeIndice
}

func (l *lecturaDePagina) indicesEnUno(rs []*renglonDeTexto) (indices []*piezaDePagina, quedan []*renglonDeTexto) {
	filas := l.enFilas(rs)
	usados := map[*renglonDeTexto]bool{}
	for i := 0; i < len(filas); i++ {
		n := entradasSeguidas(filas[i:])
		if n < lineasDeIndice {
			continue
		}
		z := &piezaDePagina{tipo: etIndice, caja: cajaDePuntos(nil), orden: math.MaxInt, bloque: -1}
		for _, f := range filas[i : i+n] {
			e := &piezaDePagina{tipo: etEntrada, caja: cajaDePuntos(nil), orden: math.MaxInt, bloque: -1}
			for _, t := range f.trozos {
				p := l.parrafo([]*renglonDeTexto{t.renglon}, 0)
				e.ops, e.renglones = append(e.ops, p.ops...), append(e.renglones, t.renglon)
				e.caja, e.orden = cajaQueJunta(e.caja, p.caja), min(e.orden, p.orden)
				e.texto = strings.TrimSpace(e.texto + " " + p.texto)
				usados[t.renglon] = true
			}
			z.hijos = append(z.hijos, e)
			z.caja, z.orden = cajaQueJunta(z.caja, e.caja), min(z.orden, e.orden)
		}
		indices = append(indices, z)
		i += n - 1
	}
	return indices, slices.DeleteFunc(slices.Clone(rs), func(r *renglonDeTexto) bool { return usados[r] })
}

func entradasSeguidas(filas []*filaDeRenglones) int {
	antes, puntos := 0, 0
	for i, f := range filas {
		pagina, conPuntos, ok := f.entradaDeIndice()
		if !ok || i > 0 && filas[i-1].b-f.b > emEntreFilas*max(filas[i-1].em, f.em) {
			return i
		}
		if conPuntos {
			puntos++
		}
		if n, err := strconv.Atoi(pagina); err == nil {
			ult, primera := f.trozos[len(f.trozos)-1].caja, filas[0].trozos[len(filas[0].trozos)-1].caja
			if puntos == 0 && (n < antes || math.Abs(ult[2]-primera[2]) > f.em) {
				return i
			}
			antes = n
		}
	}
	return len(filas)
}

// hayParrafo dice si en una de las columnas hay tres renglones largos seguidos de una misma
// frase: llenos los que tienen otro debajo, y alguno que empieza en minúscula.
func hayParrafo(filas []*filaDeRenglones, columnas [][2]float64) bool {
	type seguida struct {
		renglones int
		b         float64
		aMedias   bool
	}
	van := make([]seguida, len(columnas))
	for _, f := range filas {
		for _, t := range f.trozos {
			c := columnaDe(columnas, t.caja)
			s := strings.TrimSpace(textoDeLetras(t.renglon.letras))
			if len(strings.Fields(s)) <= palabrasDeCelda {
				continue
			}
			if van[c].b-f.b > 1.5*f.em {
				van[c] = seguida{}
			}
			primera, _ := utf8.DecodeRuneInString(s)
			v := seguida{renglones: van[c].renglones + 1, b: f.b, aMedias: van[c].aMedias || van[c].renglones > 0 && unicode.IsLower(primera)}
			if v.renglones >= filasDeTabla && v.aMedias {
				return true
			}
			if t.caja[2]-t.caja[0] < 0.85*(columnas[c][1]-columnas[c][0]) {
				v = seguida{} // la frase acaba aquí
			}
			van[c] = v
		}
	}
	return false
}

// parecenTabla distingue una tabla de la prosa en columnas.
func parecenTabla(filas []*filaDeRenglones, columnas [][2]float64) bool {
	varias := 0
	for _, tira := range enTiras(filas) {
		if len(tira) > 1 || len(tira[0].trozos) > 1 {
			varias++
		}
	}
	suyas, celdas, cortas := 0, 0, 0
	minusculas, largas := make([]int, len(columnas)), make([]int, len(columnas))
	for i, f := range filas {
		if i > 0 && f.acaba(filas[i-1]) {
			continue
		}
		suyas++
		for _, t := range f.trozos {
			s := strings.TrimSpace(textoDeLetras(t.renglon.letras))
			celdas++
			if len(strings.Fields(s)) <= palabrasDeCelda {
				cortas++
				continue
			}
			c := columnaDe(columnas, t.caja)
			largas[c]++
			if r, _ := utf8.DecodeRuneInString(s); unicode.IsLower(r) {
				minusculas[c]++
			}
		}
	}
	for c, n := range largas {
		// Renglones largos que empiezan a media frase: es un texto corrido.
		if n >= filasDeTabla && 3*minusculas[c] > n {
			return false
		}
	}
	pide := 0.5
	if len(columnas) == 2 {
		pide = 0.7
	}
	return varias >= filasDeTabla && len(columnas) >= 2 && float64(cortas) >= pide*float64(celdas) &&
		float64(celdas) >= celdasLlenas*float64(suyas*len(columnas))
}

// celdasDeFilas reparte los trozos en celdas. Un renglón sin nada en la primera columna y
// pegado al de encima sigue sus celdas.
func celdasDeFilas(filas []*filaDeRenglones, columnas [][2]float64) []*celdaDeTabla {
	var out []*celdaDeTabla
	var de []*celdaDeTabla // las de la fila en curso, una por columna
	n := -1
	deLaTira := map[*filaDeRenglones]bool{} // las que no empiezan la suya
	for _, tira := range enTiras(filas) {
		for _, f := range tira[1:] {
			deLaTira[f] = true
		}
	}
	for i, f := range filas {
		sigue := deLaTira[f] || i > 0 && f.acaba(filas[i-1]) || i > 0 && columnaDe(columnas, f.trozos[0].caja) > 0 && filas[i-1].b-f.b <= 1.35*max(f.em, filas[i-1].em) && len(f.trozos) < len(filas[i-1].trozos)
		if !sigue {
			n++
			de = make([]*celdaDeTabla, len(columnas))
			for c := range columnas {
				de[c] = &celdaDeTabla{f: n, c: c, filas: 1, columnas: 1, caja: [4]float64{columnas[c][0], f.b - emBajoLaBase*f.em, columnas[c][1], f.b + emSobreLaBase*f.em}}
			}
			out = append(out, de...)
		}
		for _, t := range f.trozos {
			x := de[columnaDe(columnas, t.caja)]
			x.renglones = append(x.renglones, t.renglon)
			x.caja = cajaQueJunta(x.caja, t.caja)
		}
	}
	return out
}
