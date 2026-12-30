// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import "slices"

// LAS TABLAS DE UN CORREO, que son su maqueta: el reparto automático de CSS («CSS Tables
// Level 3», que es el de Chromium). Una columna pide entre su palabra más larga y su renglón
// más largo; una tabla sin `width` mide lo que pide su contenido, y una con él reparte lo que
// sobra entre las columnas que no han dicho su ancho.

// columnaCorreo es lo que pide una columna. fija es la que ha dicho su ancho en px, y ciento,
// la que lo ha dicho en tanto por ciento.
type columnaCorreo struct {
	min, max, ciento float32
	fija             bool
}

// repartirAncho da a las columnas su parte de `total`: por niveles —el mínimo de todas, el
// tanto por ciento, las fijas y lo que piden las demás— y, si aún sobra, a las que no han
// dicho nada en proporción a lo que piden.
func repartirAncho(total float32, cs []columnaCorreo) []float32 {
	n := len(cs)
	niveles := [4][]float32{}
	for i := range niveles {
		niveles[i] = make([]float32, n)
	}
	for i, c := range cs {
		ciento := max(total*c.ciento/100, c.min)
		tope := max(c.max, c.min)
		v := [4]float32{c.min, c.min, c.min, tope}
		if c.fija {
			v[2] = tope
		}
		if c.ciento > 0 {
			v = [4]float32{c.min, ciento, ciento, ciento}
		}
		for k := range niveles {
			niveles[k][i] = v[k]
		}
	}
	antes := suma(niveles[0])
	if total <= antes {
		return niveles[0]
	}
	for k := 1; k < len(niveles); k++ {
		s := suma(niveles[k])
		if total < s {
			out := make([]float32, n)
			for i := range out {
				a, b := niveles[k-1][i], niveles[k][i]
				out[i] = a + (b-a)*(total-antes)/(s-antes)
			}
			return out
		}
		antes = s
	}
	return sobrar(niveles[3], cs, total-antes)
}

// sobrar reparte lo que sobra: entre las que no han dicho nada; si no hay, entre las fijas; y
// si tampoco, entre las del tanto por ciento.
func sobrar(out []float32, cs []columnaCorreo, resto float32) []float32 {
	for _, toca := range []func(columnaCorreo) bool{
		func(c columnaCorreo) bool { return !c.fija && c.ciento == 0 && c.max > 0 },
		func(c columnaCorreo) bool { return !c.fija && c.ciento == 0 },
		func(c columnaCorreo) bool { return c.fija && c.ciento == 0 },
		func(columnaCorreo) bool { return true },
	} {
		var peso float32
		cuantas := 0
		for i, c := range cs {
			if toca(c) {
				peso += out[i]
				cuantas++
			}
		}
		if cuantas == 0 {
			continue
		}
		for i, c := range cs {
			switch {
			case !toca(c):
			case peso > 0:
				out[i] += resto * out[i] / peso
			default:
				out[i] += resto / float32(cuantas)
			}
		}
		return out
	}
	return out
}

func suma(vs []float32) float32 {
	var s float32
	for _, v := range vs {
		s += v
	}
	return s
}

// hueco es el `cellspacing` a escala; con los bordes juntos, ninguno.
func (q *maquetaCorreo) hueco(n *nodoCorreo) (x, y float32) {
	if n.e.junta {
		return 0, 0
	}
	return n.e.hueco[0] * q.k, n.e.hueco[1] * q.k
}

// marcoTabla es lo que ocupan el borde y el relleno de la tabla por cada lado. Con los bordes
// juntos, la mitad del borde de fuera, que es de las celdas.
func (q *maquetaCorreo) marcoTabla(n *nodoCorreo) [4]float32 {
	var out [4]float32
	if !n.e.junta {
		for i := range out {
			out[i] = q.marco(&n.e, i, 0)
		}
		return out
	}
	r := n.rejilla()
	for _, f := range r.v {
		out[ladoIzquierda] = max(out[ladoIzquierda], f[0].an/2*q.k)
		out[ladoDerecha] = max(out[ladoDerecha], f[len(f)-1].an/2*q.k)
	}
	for _, b := range r.h[0] {
		out[ladoArriba] = max(out[ladoArriba], b.an/2*q.k)
	}
	for _, b := range r.h[len(r.h)-1] {
		out[ladoAbajo] = max(out[ladoAbajo], b.an/2*q.k)
	}
	return out
}

// marcoCelda es el borde más el relleno de una celda por cada lado.
func (q *maquetaCorreo) marcoCelda(n *nodoCorreo, c *celdaCorreo, base float32) [4]float32 {
	var out [4]float32
	if !n.e.junta {
		for i := range out {
			out[i] = q.marco(&c.n.e, i, base)
		}
		return out
	}
	r := n.rejilla()
	for i := range out {
		out[i] = max(c.n.e.relleno[i].de(base, q.k), 0)
	}
	for f := c.fila; f < c.fila+c.filas; f++ {
		out[ladoIzquierda] = max(out[ladoIzquierda], q.k*(r.v[f][c.col].an/2)+max(c.n.e.relleno[ladoIzquierda].de(base, q.k), 0))
		out[ladoDerecha] = max(out[ladoDerecha], q.k*(r.v[f][c.col+c.cols].an/2)+max(c.n.e.relleno[ladoDerecha].de(base, q.k), 0))
	}
	for k := c.col; k < c.col+c.cols; k++ {
		out[ladoArriba] = max(out[ladoArriba], q.k*(r.h[c.fila][k].an/2)+max(c.n.e.relleno[ladoArriba].de(base, q.k), 0))
		out[ladoAbajo] = max(out[ladoAbajo], q.k*(r.h[c.fila+c.filas][k].an/2)+max(c.n.e.relleno[ladoAbajo].de(base, q.k), 0))
	}
	return out
}

// columnasDe es lo que pide cada columna de la tabla.
func (q *maquetaCorreo) columnasDe(n *nodoCorreo) []columnaCorreo {
	if cs, ya := q.columnas[n]; ya {
		return cs
	}
	t := n.tabla
	hx, _ := q.hueco(n)
	cs := make([]columnaCorreo, t.ncol)
	for i := range cs {
		if i >= len(t.cols) {
			break
		}
		switch t.cols[i].u {
		case enPx:
			cs[i].max, cs[i].fija = t.cols[i].v*q.k, true
		case enCiento:
			cs[i].ciento = t.cols[i].v
		case sinMedida, enAuto:
		}
	}
	anchas := make([]*celdaCorreo, 0, len(t.celdas))
	for _, c := range t.celdas {
		if c.cols > 1 {
			anchas = append(anchas, c)
			continue
		}
		p := q.pideCelda(n, c)
		u := &cs[c.col]
		u.min, u.max, u.ciento = max(u.min, p.min), max(u.max, p.max), max(u.ciento, p.ciento)
		u.fija = u.fija || p.fija
	}
	// Las que ocupan varias, de menos a más: lo que les falta se reparte entre las suyas.
	slices.SortStableFunc(anchas, func(a, b *celdaCorreo) int { return a.cols - b.cols })
	for _, c := range anchas {
		p := q.pideCelda(n, c)
		suyas := cs[c.col : c.col+c.cols]
		hueco := hx * float32(c.cols-1)
		if p.ciento > 0 {
			repartirCiento(suyas, p.ciento)
		}
		minimos, maximos := repartirAncho(p.min-hueco, suyas), repartirAncho(max(p.max, p.min)-hueco, suyas)
		for i := range suyas {
			suyas[i].min = max(suyas[i].min, minimos[i])
			suyas[i].max = max(suyas[i].max, maximos[i], suyas[i].min)
		}
	}
	q.columnas[n] = cs
	return cs
}

// repartirCiento da a las columnas que no tienen el suyo lo que falta del de una celda que las
// ocupa a todas.
func repartirCiento(cs []columnaCorreo, ciento float32) {
	var peso float32
	sin := 0
	for _, c := range cs {
		ciento -= c.ciento
		if c.ciento == 0 {
			peso += c.max
			sin++
		}
	}
	if ciento <= 0 || sin == 0 {
		return
	}
	for i := range cs {
		switch {
		case cs[i].ciento > 0:
		case peso > 0:
			cs[i].ciento = ciento * cs[i].max / peso
		default:
			cs[i].ciento = ciento / float32(sin)
		}
	}
}

// pideCelda es lo que pide una celda sola, con su marco.
func (q *maquetaCorreo) pideCelda(n *nodoCorreo, c *celdaCorreo) columnaCorreo {
	e := &c.n.e
	marco := q.marcoCelda(n, c, 0)
	extra := marco[ladoIzquierda] + marco[ladoDerecha]
	minimo, maximo := q.anchosDentro(c.n)
	out := columnaCorreo{min: minimo + extra, max: maximo + extra}
	switch e.ancho.u {
	case enPx:
		w := e.ancho.v * q.k
		if !e.cajaBorde {
			w += extra
		}
		if w > 0 {
			out.max, out.fija = max(w, out.min), true
		}
	case enCiento:
		out.ciento = e.ancho.v
	case sinMedida, enAuto:
	}
	return out
}

// anchosDentro es anchosDe de lo que lleva una celda, sin su marco ni su `width`.
func (q *maquetaCorreo) anchosDentro(n *nodoCorreo) (minimo, maximo float32) {
	dentro := nodoCorreo{hijos: n.hijos, e: estiloCorreo{heredadoCorreo: n.e.heredadoCorreo, display: n.e.display, flex: n.e.flex}, opaca: true}
	minimo, maximo = q.anchosDe(&dentro)
	delete(q.anchos, &dentro)
	return minimo, maximo
}

// minimosTabla es anchosDe de una tabla.
func (q *maquetaCorreo) minimosTabla(n *nodoCorreo) (minimo, maximo float32) {
	hx, _ := q.hueco(n)
	marco := q.marcoTabla(n)
	extra := marco[ladoIzquierda] + marco[ladoDerecha] + hx*float32(n.tabla.ncol+1)
	var ciento, sinCiento, pide float32
	for _, c := range q.columnasDe(n) {
		minimo += c.min
		maximo += max(c.max, c.min)
		if c.ciento > 0 {
			ciento += c.ciento
			pide = max(pide, max(c.max, c.min)*100/c.ciento)
		} else {
			sinCiento += max(c.max, c.min)
		}
	}
	if ciento > 0 {
		// Lo que haría falta para que cada una fuera de verdad ese tanto por ciento.
		if ciento < 100 {
			pide = max(pide, sinCiento*100/(100-ciento))
		}
		maximo = max(maximo, min(pide, 1e5*q.k))
	}
	minimo, maximo = minimo+extra, maximo+extra
	if n.tabla.titulo != nil {
		m, _ := q.anchosDe(n.tabla.titulo)
		minimo, maximo = max(minimo, m), max(maximo, m)
	}
	return minimo, maximo
}

// tabla pone la tabla con su borde en (x, y) y un ancho `an`, y devuelve su alto, con su
// `<caption>` encima.
func (q *maquetaCorreo) tabla(n *nodoCorreo, x, y, an float32) float32 {
	t := n.tabla
	arriba := y
	if t.titulo != nil {
		y += q.caja(t.titulo, x, y, an)
	}
	hx, hy := q.hueco(n)
	marco := q.marcoTabla(n)
	anchos := repartirAncho(an-marco[ladoIzquierda]-marco[ladoDerecha]-hx*float32(t.ncol+1), q.columnasDe(n))
	xs := make([]float32, t.ncol+1)
	xs[0] = x + marco[ladoIzquierda] + hx
	for i, w := range anchos {
		xs[i+1] = xs[i] + w + hx
	}
	e := n.e
	if e.junta {
		e.borde = [4]bordeCorreo{} // se pintan con la rejilla
	}
	fondo := q.fondo(&e, x, y, an)
	filas := make([]int, len(t.filas))
	puestas := make([]celdaMaquetada, 0, len(t.celdas))
	k := 0
	for f := range t.filas {
		ef := &t.filas[f].e
		filas[f] = q.fondo(&estiloCorreo{heredadoCorreo: ef.heredadoCorreo, fondo: ef.fondo, fondos: ef.fondos}, xs[0], 0, xs[t.ncol]-hx-xs[0])
		for ; k < len(t.celdas) && t.celdas[k].fila == f; k++ {
			puestas = append(puestas, q.ponerCelda(n, t.celdas[k], xs, hx))
		}
	}
	altos := q.altosDeFilas(n, puestas, hy, marco)
	ys := make([]float32, len(t.filas)+1)
	ys[0] = y + marco[ladoArriba] + hy
	for i, h := range altos {
		ys[i+1] = ys[i] + h + hy
		if filas[i] >= 0 {
			q.m.Adornos[filas[i]].Y, q.m.Adornos[filas[i]].Al = ys[i], h
		}
	}
	for i := range puestas {
		q.asentarCelda(&puestas[i], ys, hy)
	}
	fin := ys[len(altos)] + marco[ladoAbajo]
	if e.junta {
		q.pintarRejilla(n, xs, ys)
	}
	q.cerrarFondo(fondo, fin-y)
	q.m.zonas = append(q.m.zonas, zonaCorreo{x, y, an, fin - y, e.href})
	return fin - arriba
}

// celdaMaquetada es una celda maquetada en y = 0, a falta de saber el alto de su fila.
type celdaMaquetada struct {
	c      *celdaCorreo
	x, an  float32
	marco  [4]float32
	alto   float32 // el que pide, con su marco
	dentro float32 // el de su contenido
	fondo  int
	de, a  marcaCorreo
}

func (q *maquetaCorreo) ponerCelda(n *nodoCorreo, c *celdaCorreo, xs []float32, hx float32) celdaMaquetada {
	p := celdaMaquetada{c: c, x: xs[c.col]}
	p.an = xs[c.col+c.cols] - hx - p.x
	p.marco = q.marcoCelda(n, c, p.an)
	e := c.n.e
	if n.e.junta {
		e.borde = [4]bordeCorreo{}
	}
	p.fondo = q.fondo(&e, p.x, 0, p.an)
	p.de = q.marca()
	p.dentro = q.flujo(c.n, p.x+p.marco[ladoIzquierda], 0, max(p.an-p.marco[ladoIzquierda]-p.marco[ladoDerecha], 0))
	p.a = q.marca()
	p.alto = p.dentro + p.marco[ladoArriba] + p.marco[ladoAbajo]
	if e.alto.u == enPx {
		pide := e.alto.v * q.k
		if !e.cajaBorde {
			pide += p.marco[ladoArriba] + p.marco[ladoAbajo]
		}
		p.alto = max(p.alto, pide)
	}
	return p
}

// altosDeFilas da a cada fila el de su celda más alta; lo que le falta a una que ocupa varias va
// a la última, y lo que la tabla pide de más se reparte en proporción.
func (q *maquetaCorreo) altosDeFilas(n *nodoCorreo, ps []celdaMaquetada, hy float32, marco [4]float32) []float32 {
	altos := make([]float32, len(n.tabla.filas))
	for i, f := range n.tabla.filas {
		if f.e.alto.u == enPx {
			altos[i] = f.e.alto.v * q.k
		}
	}
	for i := range ps {
		if ps[i].c.filas == 1 {
			altos[ps[i].c.fila] = max(altos[ps[i].c.fila], ps[i].alto)
		}
	}
	for i := range ps {
		c := ps[i].c
		if c.filas > 1 {
			hay := suma(altos[c.fila:c.fila+c.filas]) + hy*float32(c.filas-1)
			altos[c.fila+c.filas-1] += max(ps[i].alto-hay, 0)
		}
	}
	if n.e.alto.u != enPx {
		return altos
	}
	total := suma(altos)
	pide := n.e.alto.v*q.k - marco[ladoArriba] - marco[ladoAbajo] - hy*float32(len(altos)+1)
	if pide > total && total > 0 {
		for i := range altos {
			altos[i] *= pide / total
		}
	}
	return altos
}

// asentarCelda la lleva a su fila, con lo suyo arriba, en medio o abajo (`vertical-align`: en
// medio si no dice nada), y le da al puntero la celda entera.
func (q *maquetaCorreo) asentarCelda(p *celdaMaquetada, ys []float32, hy float32) {
	arriba := ys[p.c.fila]
	alto := ys[p.c.fila+p.c.filas] - hy - arriba
	if p.fondo >= 0 {
		q.m.Adornos[p.fondo].Y, q.m.Adornos[p.fondo].Al = arriba, alto
	}
	sobra := alto - p.marco[ladoArriba] - p.marco[ladoAbajo] - p.dentro
	dy := arriba + p.marco[ladoArriba]
	switch p.c.n.e.vertical {
	case "top", "baseline", "text-top":
	case "bottom", "text-bottom":
		dy += sobra
	default:
		dy += sobra / 2
	}
	q.correr(p.de, p.a, 0, dy)
	for i := p.de.lineas; i < p.a.lineas; i++ {
		if l := &q.m.Lineas[i]; l.ZonaY1 <= l.ZonaY0 {
			l.ZonaX0, l.ZonaX1, l.ZonaY0, l.ZonaY1 = p.x, p.x+p.an, arriba, arriba+alto
		}
	}
}

// ---- Los bordes juntos ----

// rejillaCorreo son los bordes de una tabla con `border-collapse: collapse`: los verticales por
// fila y los horizontales por columna, cada uno de quien gana entre los que se tocan.
type rejillaCorreo struct{ v, h [][]bordeCorreo }

func (n *nodoCorreo) rejilla() *rejillaCorreo {
	t := n.tabla
	if t.rejilla != nil {
		return t.rejilla
	}
	nf := len(t.filas)
	en := t.celdaEn()
	r := &rejillaCorreo{v: make([][]bordeCorreo, nf), h: make([][]bordeCorreo, nf+1)}
	for f := range nf {
		r.v[f] = make([]bordeCorreo, t.ncol+1)
		for c := range t.ncol + 1 {
			a, b := en(f, c-1), en(f, c)
			if a != nil && a == b {
				continue
			}
			g := gana(bordeDeCelda(a, ladoDerecha), bordeDeCelda(b, ladoIzquierda))
			switch c {
			case 0:
				g = gana(g, conTinta(&n.e, ladoIzquierda))
			case t.ncol:
				g = gana(g, conTinta(&n.e, ladoDerecha))
			}
			r.v[f][c] = g
		}
	}
	// de es el borde de la fila `f`, o el de la tabla si no hay esa fila.
	de := func(f, lado, delaTabla int) bordeCorreo {
		if f < 0 || f >= nf {
			return conTinta(&n.e, delaTabla)
		}
		return conTinta(&t.filas[f].e, lado)
	}
	for f := range nf + 1 {
		r.h[f] = make([]bordeCorreo, t.ncol)
		for c := range t.ncol {
			a, b := en(f-1, c), en(f, c)
			if a != nil && a == b {
				continue
			}
			g := gana(bordeDeCelda(a, ladoAbajo), bordeDeCelda(b, ladoArriba))
			r.h[f][c] = gana(gana(g, de(f-1, ladoAbajo, ladoArriba)), de(f, ladoArriba, ladoAbajo))
		}
	}
	t.rejilla = r
	return r
}

// celdaEn dice qué celda ocupa cada hueco de la rejilla; nil, ninguna.
func (t *tablaCorreo) celdaEn() func(f, c int) *celdaCorreo {
	celdas := make([]*celdaCorreo, len(t.filas)*t.ncol)
	for _, c := range t.celdas {
		for f := c.fila; f < c.fila+c.filas; f++ {
			for k := c.col; k < c.col+c.cols; k++ {
				celdas[f*t.ncol+k] = c
			}
		}
	}
	return func(f, c int) *celdaCorreo {
		if f < 0 || f >= len(t.filas) || c < 0 || c >= t.ncol {
			return nil
		}
		return celdas[f*t.ncol+c]
	}
}

func bordeDeCelda(c *celdaCorreo, lado int) bordeCorreo {
	if c == nil {
		return bordeCorreo{}
	}
	return conTinta(&c.n.e, lado)
}

// conTinta es el borde de un lado con su color ya resuelto al de la letra si no dice ninguno.
func conTinta(e *estiloCorreo, lado int) bordeCorreo {
	b := e.borde[lado]
	if !b.visible() {
		return bordeCorreo{}
	}
	if !b.hay {
		b.c, b.hay = e.tinta, true
	}
	return b
}

// gana es, de dos bordes que se tocan, el más ancho; a igual ancho, el primero.
func gana(a, b bordeCorreo) bordeCorreo {
	if b.an > a.an {
		return b
	}
	return a
}

// pintarRejilla pinta los bordes juntos, centrados en las líneas de la rejilla.
func (q *maquetaCorreo) pintarRejilla(n *nodoCorreo, xs, ys []float32) {
	r := n.rejilla()
	linea := func(b bordeCorreo, x, y, an, al float32, lado int) {
		p := &pinturaCorreo{}
		p.borde[lado] = q.bordePintado(b, &n.e)
		q.pintar(p, x, y, an, al)
	}
	for f, fila := range r.h {
		for c, b := range fila {
			if b.an > 0 {
				g := b.an * q.k
				linea(b, xs[c]-g/2, ys[f]-g/2, xs[c+1]-xs[c]+g, g, ladoArriba)
			}
		}
	}
	for f, fila := range r.v {
		for c, b := range fila {
			if b.an > 0 {
				g := b.an * q.k
				linea(b, xs[c]-g/2, ys[f]-g/2, g, ys[f+1]-ys[f]+g, ladoIzquierda)
			}
		}
	}
}
