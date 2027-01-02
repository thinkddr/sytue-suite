// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// LAS CAJAS FLEXIBLES DE UN CORREO: `display: flex`, en fila —con saltos o sin ellos— y en
// columna, y `display: grid` como lo que es en un correo, columnas que se rellenan por orden.
//
// ponytail: lo que reparte el alto sobrante entre varias filas (`align-content`), los saltos de
// una columna, y las áreas, las filas y lo que ocupa varias en una rejilla no están: el contenido
// sale igual, en su orden y desde arriba.

// contenedorFlex es lo que dice de sí un contenedor.
type contenedorFlex struct {
	columna, alReves, salta bool
	sep                     [2]medidaCSS // entre filas y entre columnas
	reparto                 string       // `justify-content`
	alinear                 string       // `align-items`
	alinearX                string       // `justify-items`, de una rejilla
	pistas                  []pistaCorreo
	// cuantas dice que las pistas se repiten las veces que quepan, y ajustada, que las que
	// sobran no dejan hueco (`auto-fit`).
	cuantas, ajustada bool
}

// pistaCorreo es una columna de `grid-template-columns`: una medida, una fracción o lo que pida
// lo suyo. min es la de un `minmax()`.
type pistaCorreo struct {
	an, min medidaCSS
	fr      float32
}

// piezaFlex es lo que dice de sí una pieza de un contenedor.
type piezaFlex struct {
	crece, encoge float32
	base          medidaCSS
	alinear       string // `align-self`
	alinearX      string // `justify-self`
	orden         int
	desde, ocupa  int // de una rejilla: su columna, desde uno, y cuántas; ocupa -1, hasta el final
}

// maxPistas son las columnas que se admiten en una rejilla: vienen de fuera.
const maxPistas = 48

var (
	contenedorCorriente = contenedorFlex{}
	piezaCorriente      = piezaFlex{encoge: 1}
)

func (e *estiloCorreo) contenedor() *contenedorFlex {
	if e.flex == nil {
		return &contenedorCorriente
	}
	return e.flex
}

func (e *estiloCorreo) enFlex() *piezaFlex {
	if e.pieza == nil {
		return &piezaCorriente
	}
	return e.pieza
}

// flexible dice si lo de dentro de `n` va como piezas.
func (n *nodoCorreo) flexible() bool {
	if n.clase != cajaBloque {
		return false
	}
	switch n.e.display {
	case "flex", "inline-flex", "grid", "inline-grid":
		return true
	}
	return false
}

func (e *estiloCorreo) rejilla() bool { return strings.HasSuffix(e.display, "grid") }

// aPieza convierte el estilo de un elemento en el de una pieza: una caja, diga lo que diga su
// `display`, y que no flota.
func (e *estiloCorreo) aPieza() {
	e.flota = ""
	switch e.display {
	case "none", "block", "list-item", "table", "flex", "grid":
	case "inline-flex", "inline-grid", "inline-table":
		e.display = strings.TrimPrefix(e.display, "inline-")
	default:
		e.display = "block"
	}
}

func (n *nodoCorreo) ordenarPiezas() {
	if n.flexible() {
		slices.SortStableFunc(n.hijos, func(a, b *nodoCorreo) int { return cmp.Compare(a.e.enFlex().orden, b.e.enFlex().orden) })
	}
}

// ---- Las propiedades ----

// declararFlex son las de `flex` y `grid`. Dice si la propiedad es suya.
func (e *estiloCorreo) declararFlex(prop, v string) bool {
	return e.declararContenedor(prop, v) || e.declararPieza(prop, v)
}

func (e *estiloCorreo) declararContenedor(prop, v string) bool {
	c := *e.contenedor()
	f := CamposCSS(v)
	if len(f) == 0 {
		return false
	}
	ultimo := f[len(f)-1]
	medida := func(donde *medidaCSS, s string) {
		if m, ok := medidaCSSDe(s, e.tam); ok && m.v >= 0 {
			*donde = m
		}
	}
	switch prop {
	case "flex-direction", "flex-wrap", "flex-flow":
		for _, s := range f {
			switch s {
			case "row", "row-reverse", "column", "column-reverse":
				c.columna, c.alReves = strings.HasPrefix(s, "column"), strings.HasSuffix(s, "-reverse")
			case "wrap", "wrap-reverse":
				c.salta = true
			case "nowrap":
				c.salta = false
			}
		}
	case "gap", "grid-gap":
		medida(&c.sep[0], f[0])
		medida(&c.sep[1], ultimo)
	case "row-gap", "grid-row-gap":
		medida(&c.sep[0], f[0])
	case "column-gap", "grid-column-gap":
		medida(&c.sep[1], f[0])
	case "justify-content", "place-content":
		c.reparto = ultimo
	case "align-items":
		c.alinear = ultimo
	case "justify-items":
		c.alinearX = ultimo
	case "place-items":
		c.alinear, c.alinearX = f[0], ultimo
	case "grid-template-columns":
		c.leerPistas(f, e.tam)
	default:
		return false
	}
	e.flex = &c
	return true
}

// leerPistas lee `200px 1fr`, `repeat(3, 1fr)` o `repeat(auto-fit, minmax(200px, 1fr))`.
func (c *contenedorFlex) leerPistas(f []string, em float32) {
	c.pistas, c.cuantas, c.ajustada = nil, false, false
	for _, s := range f {
		if len(c.pistas) >= maxPistas {
			return
		}
		dentro, ok := strings.CutPrefix(s, "repeat(")
		if !ok {
			if !strings.HasPrefix(s, "[") && s != "none" {
				c.pistas = append(c.pistas, pistaDe(s, em))
			}
			continue
		}
		veces, cuales, _ := strings.Cut(strings.TrimSuffix(dentro, ")"), ",")
		n, err := strconv.Atoi(strings.TrimSpace(veces))
		if err != nil {
			n, c.cuantas, c.ajustada = 1, true, strings.TrimSpace(veces) == "auto-fit"
		}
		var una []pistaCorreo
		for _, p := range CamposCSS(cuales) {
			una = append(una, pistaDe(p, em))
		}
		for range min(n, maxPistas) {
			c.pistas = append(c.pistas, una[:min(len(una), maxPistas)]...)
		}
	}
	c.pistas = c.pistas[:min(len(c.pistas), maxPistas)]
}

func pistaDe(s string, em float32) pistaCorreo {
	var p pistaCorreo
	if dentro, ok := strings.CutPrefix(s, "minmax("); ok {
		menos, mas, _ := strings.Cut(strings.TrimSuffix(dentro, ")"), ",")
		p.min, _ = medidaCSSDe(menos, em)
		s = strings.TrimSpace(mas)
	}
	if n, ok := strings.CutSuffix(s, "fr"); ok {
		if v, ok := numeroCSS(n); ok && v > 0 {
			p.fr = v
		}
		return p
	}
	p.an, _ = medidaCSSDe(s, em)
	return p
}

func (e *estiloCorreo) declararPieza(prop, v string) bool {
	p := *e.enFlex()
	switch prop {
	case "flex":
		p.atajo(CamposCSS(v), e.tam)
	case "flex-grow":
		if n, ok := numeroCSS(v); ok {
			p.crece = max(n, 0)
		}
	case "flex-shrink":
		if n, ok := numeroCSS(v); ok {
			p.encoge = max(n, 0)
		}
	case "flex-basis":
		p.base, _ = medidaCSSDe(v, e.tam)
	case "align-self":
		p.alinear = v
	case "justify-self":
		p.alinearX = v
	case "order":
		if n, err := strconv.Atoi(v); err == nil {
			p.orden = n
		}
	case "grid-column":
		p.sitio(v)
	default:
		return false
	}
	e.pieza = &p
	return true
}

// atajo es `flex`: `none`, `auto`, `1`, `1 200px` o `1 1 200px`.
func (p *piezaFlex) atajo(f []string, em float32) {
	if len(f) == 0 {
		return
	}
	p.crece, p.encoge, p.base = 0, 1, medidaCSS{}
	switch f[0] {
	case "none":
		p.encoge = 0
		return
	case "auto":
		p.crece = 1
		return
	case "initial":
		return
	}
	p.crece = 1
	p.base = medidaCSS{0, enCiento} // sin decirla, cero: se reparte todo el ancho y no lo que sobra
	numeros := 0
	for _, s := range f[:min(len(f), 3)] {
		n, ok := numeroCSS(s)
		switch {
		case ok && numeros == 0:
			p.crece = max(n, 0)
		case ok && numeros == 1:
			p.encoge = max(n, 0)
		default:
			p.base, _ = medidaCSSDe(s, em)
		}
		if ok {
			numeros++
		}
	}
}

// sitio es `grid-column`: `2`, `span 2`, `1 / 3` o `1 / -1`.
func (p *piezaFlex) sitio(v string) {
	p.desde, p.ocupa = 0, 1
	uno, dos, _ := strings.Cut(v, "/")
	leer := func(s string) (n int, span bool) {
		s, span = strings.CutPrefix(strings.TrimSpace(s), "span")
		n, _ = strconv.Atoi(strings.TrimSpace(s))
		return min(max(n, -1), maxPistas), span
	}
	a, spanA := leer(uno)
	b, spanB := leer(dos)
	switch {
	case spanA:
		p.ocupa = max(a, 1)
	case a > 0:
		p.desde = a
	}
	switch {
	case spanB:
		p.ocupa = max(b, 1)
	case b < 0:
		p.ocupa = -1
	case b > a && a > 0:
		p.ocupa = b - a
	}
}

// ---- La maqueta ----

// piezaPuesta es una pieza en marcha. Los anchos llevan su borde y no sus márgenes.
type piezaPuesta struct {
	n                    *nodoCorreo
	base, menos, mas, an float32
	marco                float32 // de los lados: no encoge
	crece, encoge        float32
	m                    [4]float32 // los márgenes
	auto                 [4]bool    // los que son `auto`
	alto, pie            float32    // pie es su línea base
	estirar              bool
	quieta               bool
	x                    float32
	de, a                marcaCorreo
}

func (p *piezaPuesta) ancho() float32 { return p.an + p.m[ladoIzquierda] + p.m[ladoDerecha] }
func (p *piezaPuesta) altura() float32 {
	return p.alto + p.m[ladoArriba] + p.m[ladoAbajo]
}

// maxRepasos es lo que se vuelve a maquetar en total por estirar una caja flexible que va dentro
// de otra, en líneas y adornos: anidadas, cada una dobla a las de dentro.
const maxRepasos = 50000

// flexible maqueta las piezas de `n` en un sitio de ancho `an`, con al menos `pide` de alto, y
// devuelve el que ocupan.
func (q *maquetaCorreo) flexible(n *nodoCorreo, x, y, an, pide float32) float32 {
	ps := make([]piezaPuesta, len(n.hijos))
	for i, h := range n.hijos {
		ps[i] = q.piezaDe(h, an)
	}
	switch c := n.e.contenedor(); {
	case n.e.rejilla():
		return q.enRejilla(n, ps, x, y, an, pide)
	case c.columna:
		return q.enColumna(c, ps, x, y, an, pide)
	default:
		return q.enFilas(c, ps, x, y, an, pide)
	}
}

func (q *maquetaCorreo) piezaDe(n *nodoCorreo, an float32) piezaPuesta {
	e, f := &n.e, n.e.enFlex()
	p := piezaPuesta{n: n, crece: f.crece, encoge: f.encoge, marco: q.marcoX(e, an), mas: 1e9}
	for i, m := range e.margen {
		p.m[i], p.auto[i] = m.de(an, q.k), m.u == enAuto
	}
	extra := p.marco
	if n.clase == cajaTabla || n.clase == cajaImagen || e.cajaBorde {
		extra = 0
	}
	minimo, maximo := q.anchosDe(n)
	p.menos, p.base = minimo, maximo
	if n.clase == cajaBloque {
		// Lo que pide lo de dentro, diga lo que diga su `width`, que aquí encoge.
		p.menos, _ = q.anchosDentro(n)
		p.menos = min(p.menos+p.marco, maximo)
	}
	switch {
	case f.base.u == enPx || f.base.u == enCiento:
		p.base = max(f.base.de(an, q.k)+extra, p.marco)
	case e.ancho.u == enCiento:
		p.base = q.anchoDe(n, an, an)
	}
	if e.maxAncho.u == enPx || e.maxAncho.u == enCiento {
		p.mas = max(e.maxAncho.de(an, q.k)+extra, 0)
		p.menos = min(p.menos, p.mas)
	}
	if e.minAncho.u == enPx || e.minAncho.u == enCiento {
		p.menos = max(e.minAncho.de(an, q.k)+extra, 0)
	}
	p.an = max(min(p.base, p.mas), p.menos)
	return p
}

// enFilas es `flex-direction: row`, con sus saltos.
func (q *maquetaCorreo) enFilas(c *contenedorFlex, ps []piezaPuesta, x, y, an, pide float32) float32 {
	sepY, sepX := c.sep[0].de(an, q.k), c.sep[1].de(an, q.k)
	cur := y
	for i := 0; i < len(ps); {
		fin, w := i+1, ps[i].ancho()
		for ; fin < len(ps) && (!c.salta || w+sepX+ps[fin].ancho() <= an+0.05); fin++ {
			w += sepX + ps[fin].ancho()
		}
		fila := ps[i:fin]
		libre := an - sepX*float32(len(fila)-1)
		flexionar(fila, libre)
		for k := range fila {
			libre -= fila[k].ancho()
		}
		repartirMargenes(fila, &libre, ladoIzquierda, ladoDerecha)
		antes, entre := repartoDe(c.reparto, libre, len(fila), c.alReves)
		px := antes
		for k := range fila {
			p := &fila[k]
			p.x = px + p.m[ladoIzquierda]
			px += p.ancho() + entre + sepX
			if c.alReves {
				p.x = an - p.x - p.an
			}
			p.x += x
		}
		minimo := float32(0)
		if fin == len(ps) && i == 0 {
			minimo = pide
		}
		if i > 0 {
			cur += sepY
		}
		cur += q.ponerFila(fila, c.alinear, cur, minimo)
		i = fin
	}
	return cur - y
}

// flexionar da su ancho a las piezas de una fila: lo que sobra se reparte por su `flex-grow`, y
// lo que falta se quita por su `flex-shrink` y lo que miden, sin que ninguna pase de sus topes.
func flexionar(ps []piezaPuesta, an float32) {
	var suma float32
	for i := range ps {
		suma += ps[i].ancho()
	}
	crecer := suma < an
	for i := range ps {
		p := &ps[i]
		p.quieta = crecer && (p.crece == 0 || p.base > p.an) || !crecer && (p.encoge == 0 || p.base < p.an)
	}
	const vueltas = 12 // cada una deja quieta a alguna; con más piezas, lo que quede es un pelo
	for range vueltas {
		libre, factor := porRepartir(ps, an, crecer)
		var pasan float32
		for i := range ps {
			if p := &ps[i]; !p.quieta {
				quiere := p.base
				if factor > 0 {
					quiere += libre * p.peso(crecer) / factor
				}
				p.an = max(min(quiere, p.mas), p.menos)
				pasan += p.an - quiere
			}
		}
		if pasan == 0 {
			return
		}
		for i := range ps {
			if p := &ps[i]; pasan > 0 && p.an == p.menos || pasan < 0 && p.an == p.mas {
				p.quieta = true
			}
		}
	}
}

// porRepartir es lo que sobra —o falta, negativo— con las quietas en lo suyo, y entre cuánto se
// reparte.
func porRepartir(ps []piezaPuesta, an float32, crecer bool) (libre, factor float32) {
	libre = an
	for i := range ps {
		p := &ps[i]
		libre -= p.m[ladoIzquierda] + p.m[ladoDerecha]
		if p.quieta {
			libre -= p.an
			continue
		}
		libre -= p.base
		factor += p.peso(crecer)
	}
	if factor <= 0 || crecer == (libre < 0) {
		return 0, factor
	}
	if crecer && factor < 1 {
		libre *= factor
	}
	return libre, factor
}

func (p *piezaPuesta) peso(crecer bool) float32 {
	if crecer {
		return p.crece
	}
	return p.encoge * max(p.base-p.marco, 0)
}

// repartirMargenes da lo que sobra a los márgenes `auto` de un eje: `margin-left: auto` manda la
// pieza al otro lado.
func repartirMargenes(ps []piezaPuesta, libre *float32, antes, detras int) {
	n := 0
	for i := range ps {
		for _, l := range [2]int{antes, detras} {
			if ps[i].auto[l] {
				n++
			}
		}
	}
	if n == 0 || *libre <= 0 {
		return
	}
	cada := *libre / float32(n)
	for i := range ps {
		for _, l := range [2]int{antes, detras} {
			if ps[i].auto[l] {
				ps[i].m[l] = cada
			}
		}
	}
	*libre = 0
}

// repartoDe es `justify-content`: lo que se deja delante de la primera y entre cada dos.
func repartoDe(como string, libre float32, n int, alReves bool) (antes, entre float32) {
	if libre <= 0 || n == 0 {
		return 0, 0 // al revés de CSS, lo que no cabe se sale solo por detrás: así se puede leer
	}
	switch como {
	case "center":
		return libre / 2, 0
	case "flex-end":
		return libre, 0
	case "end", "right":
		if !alReves {
			return libre, 0
		}
	case "start", "left":
		if alReves {
			return libre, 0
		}
	case "space-between":
		if n > 1 {
			return 0, libre / float32(n-1)
		}
	case "space-around":
		return libre / float32(2*n), libre / float32(n)
	case "space-evenly":
		return libre / float32(n+1), libre / float32(n+1)
	}
	return 0, 0
}

// ponerFila maqueta unas piezas que van una al lado de otra, ya con su sitio y su ancho, y
// devuelve lo que ocupan de alto, que es al menos `minimo`.
func (q *maquetaCorreo) ponerFila(ps []piezaPuesta, alinear string, y, minimo float32) float32 {
	desde := q.marca()
	q.medirPiezas(ps)
	alto, pie := minimo, float32(0)
	for i := range ps {
		p := &ps[i]
		p.estirar = enVertical(p, alinear) == "stretch" && !p.auto[ladoArriba] && !p.auto[ladoAbajo] && p.n.e.alto.u != enPx
		if enVertical(p, alinear) == "baseline" {
			pie = max(pie, p.m[ladoArriba]+p.pie)
		}
	}
	for i := range ps {
		p := &ps[i]
		h := p.altura()
		if enVertical(p, alinear) == "baseline" {
			h += pie - p.pie - p.m[ladoArriba]
		}
		alto = max(alto, h)
	}
	for i := range ps {
		if p := &ps[i]; p.estirar {
			q.estirar(p, alto-p.m[ladoArriba]-p.m[ladoAbajo])
		}
	}
	q.repasar(ps, desde)
	for i := range ps {
		p := &ps[i]
		sobra := alto - p.altura()
		dy := p.m[ladoArriba]
		switch como := enVertical(p, alinear); {
		case p.auto[ladoArriba] && p.auto[ladoAbajo]:
			dy += sobra / 2
		case p.auto[ladoArriba]:
			dy += sobra
		case p.auto[ladoAbajo]:
		case como == "center":
			dy += sobra / 2
		case como == "end":
			dy += sobra
		case como == "baseline":
			dy = pie - p.pie
		}
		q.correr(p.de, p.a, p.x, y+dy)
	}
	return alto
}

// enVertical es cómo se pone una pieza en el eje que cruza: `stretch`, `start`, `center`, `end` o
// `baseline`.
func enVertical(p *piezaPuesta, delContenedor string) string {
	return ejeCruzado(p.n.e.enFlex().alinear, delContenedor)
}

func ejeCruzado(suya, delContenedor string) string {
	if suya == "" || suya == "auto" {
		suya = delContenedor
	}
	switch suya {
	case "center", "baseline":
		return suya
	case "flex-end", "end", "self-end", "right":
		return "end"
	case "flex-start", "start", "self-start", "left":
		return "start"
	}
	return "stretch"
}

// medirPiezas las maqueta en el origen, a falta de saber dónde van.
func (q *maquetaCorreo) medirPiezas(ps []piezaPuesta) {
	for i := range ps {
		delete(q.estira, ps[i].n)
	}
	q.maquetarPiezas(ps)
}

func (q *maquetaCorreo) maquetarPiezas(ps []piezaPuesta) {
	for i := range ps {
		p := &ps[i]
		p.de = q.marca()
		p.alto = q.caja(p.n, 0, 0, p.an)
		p.a = q.marca()
		p.pie = p.alto
		if p.a.lineas > p.de.lineas {
			p.pie = q.m.Lineas[p.de.lineas].Base
		}
	}
}

// estirar le da a una pieza ya maquetada `alto` de alto. A la que no le cambia nada por dentro,
// solo se le alarga la caja; las otras las rehace repasar.
func (q *maquetaCorreo) estirar(p *piezaPuesta, alto float32) {
	if alto <= p.alto {
		return
	}
	q.estira[p.n] = alto
	if puesta, ya := q.puestas[p.n]; ya && p.n.clase == cajaBloque && !p.n.flexible() {
		q.cerrarFondo(puesta.fondo, alto)
		if puesta.zona >= 0 {
			q.m.zonas[puesta.zona].al = alto
		}
		p.alto = alto
	}
}

// repasar vuelve a maquetar unas piezas, que son lo último que se ha puesto, si alguna se ha
// estirado y con eso le cambia lo de dentro: la que es flexible también, y una imagen.
func (q *maquetaCorreo) repasar(ps []piezaPuesta, desde marcaCorreo) {
	if !slices.ContainsFunc(ps, func(p piezaPuesta) bool { return q.estira[p.n] > p.alto }) {
		return
	}
	hasta := q.marca()
	q.repasos += hasta.lineas - desde.lineas + hasta.adornos - desde.adornos + len(ps)
	if q.repasos > maxRepasos {
		return
	}
	q.m.Lineas, q.m.Adornos = q.m.Lineas[:desde.lineas], q.m.Adornos[:desde.adornos]
	q.m.zonas, q.m.Lados = q.m.zonas[:desde.zonas], q.m.Lados[:desde.lados]
	q.maquetarPiezas(ps)
}

// enColumna es `flex-direction: column`.
func (q *maquetaCorreo) enColumna(c *contenedorFlex, ps []piezaPuesta, x, y, an, pide float32) float32 {
	sep := c.sep[0].de(an, q.k)
	desde := q.marca()
	for i := range ps {
		p := &ps[i]
		p.an, p.x = q.anchoEnSitio(p, an, enVertical(p, c.alinear))
	}
	q.medirPiezas(ps)
	alto := sep * float32(max(len(ps)-1, 0))
	var crecen float32
	for i := range ps {
		p := &ps[i]
		if b := p.n.e.enFlex().base; b.u == enPx {
			q.estirar(p, b.v*q.k)
		}
		alto += p.altura()
		crecen += p.crece
	}
	libre := max(pide-alto, 0)
	if crecen > 0 && libre > 0 {
		for i := range ps {
			q.estirar(&ps[i], ps[i].alto+libre*ps[i].crece/max(crecen, 1))
		}
		libre -= libre * min(crecen, 1)
	}
	q.repasar(ps, desde)
	repartirMargenes(ps, &libre, ladoArriba, ladoAbajo)
	antes, entre := repartoDe(c.reparto, libre, len(ps), c.alReves)
	total := max(alto, pide)
	cur := antes
	for i := range ps {
		p := &ps[i]
		py := cur + p.m[ladoArriba]
		if c.alReves {
			py = total - py - p.alto
		}
		q.correr(p.de, p.a, x+p.x, y+py)
		cur += p.altura() + entre + sep
	}
	return total
}

// anchoEnSitio es el ancho de una pieza en un sitio de ancho `an`, y dónde cae en él: entera si se
// estira, y si no, lo que pide.
func (q *maquetaCorreo) anchoEnSitio(p *piezaPuesta, an float32, como string) (w, x float32) {
	ml, mr := p.m[ladoIzquierda], p.m[ladoDerecha]
	libre := max(an-ml-mr, 0)
	autos := p.auto[ladoIzquierda] || p.auto[ladoDerecha]
	e := &p.n.e
	if e.ancho.u == enPx || e.ancho.u == enCiento || p.n.clase == cajaImagen || p.n.clase == cajaTabla {
		w = q.anchoDe(p.n, libre, an)
	} else {
		w = libre
		if como != "stretch" || autos {
			minimo, maximo := q.anchosDe(p.n)
			w = min(max(minimo, libre), maximo)
		}
		w = max(min(w, p.mas), p.menosPropio())
	}
	sobra := max(libre-w, 0)
	switch {
	case p.auto[ladoIzquierda] && p.auto[ladoDerecha]:
		ml += sobra / 2
	case p.auto[ladoIzquierda]:
		ml += sobra
	case autos:
	case como == "center":
		ml += sobra / 2
	case como == "end":
		ml += sobra
	}
	return w, ml
}

// menosPropio es el `min-width` que ha dicho la pieza; el que le sale de su contenido solo cuenta
// en una fila.
func (p *piezaPuesta) menosPropio() float32 {
	if m := p.n.e.minAncho; m.u == enPx || m.u == enCiento {
		return p.menos
	}
	return 0
}

// ---- Las rejillas ----

// enRejilla es `display: grid`: las piezas, por orden, en las columnas que haya.
func (q *maquetaCorreo) enRejilla(n *nodoCorreo, ps []piezaPuesta, x, y, an, pide float32) float32 {
	c := n.e.contenedor()
	sepY, sepX := c.sep[0].de(an, q.k), c.sep[1].de(an, q.k)
	pistas := q.pistasEn(c, len(ps), an, sepX)
	sitios := colocarEnPistas(ps, len(pistas))
	anchos := q.anchosDePistas(pistas, ps, sitios, an-sepX*float32(len(pistas)-1), an)
	cur := y
	for i := 0; i < len(ps); {
		fin := i + 1
		for fin < len(ps) && sitios[fin].fila == sitios[i].fila {
			fin++
		}
		for k := i; k < fin; k++ {
			s := sitios[k]
			sitio := suma(anchos[s.desde:s.desde+s.ocupa]) + sepX*float32(s.ocupa-1)
			como := ejeCruzado(ps[k].n.e.enFlex().alinearX, c.alinearX)
			ps[k].an, ps[k].x = q.anchoEnSitio(&ps[k], sitio, como)
			ps[k].x += x + suma(anchos[:s.desde]) + sepX*float32(s.desde)
		}
		if i > 0 {
			cur += sepY
		}
		minimo := float32(0)
		if i == 0 && fin == len(ps) {
			minimo = pide
		}
		cur += q.ponerFila(ps[i:fin], c.alinear, cur, minimo)
		i = fin
	}
	return cur - y
}

// pistasEn son las columnas de una rejilla de ancho `an` con `n` piezas; sin decirlas, una.
func (q *maquetaCorreo) pistasEn(c *contenedorFlex, n int, an, sep float32) []pistaCorreo {
	if len(c.pistas) == 0 {
		return []pistaCorreo{{fr: 1}}
	}
	if !c.cuantas {
		return c.pistas
	}
	una := c.pistas[0]
	m := una.an.de(an, q.k)
	if una.min.u == enPx || una.min.u == enCiento {
		m = una.min.de(an, q.k)
	}
	caben := 1
	if m > 0 {
		caben = int(min(max((an+sep)/(m+sep), 1), maxPistas))
	}
	if c.ajustada {
		caben = min(caben, max(n, 1))
	}
	out := make([]pistaCorreo, 0, caben)
	for range caben {
		out = append(out, una)
	}
	return out
}

type sitioRejilla struct{ fila, desde, ocupa int }

func colocarEnPistas(ps []piezaPuesta, pistas int) []sitioRejilla {
	out := make([]sitioRejilla, len(ps))
	fila, col := 0, 0
	for i := range ps {
		f := ps[i].n.e.enFlex()
		desde, ocupa := f.desde-1, max(f.ocupa, 1)
		if f.ocupa < 0 {
			ocupa = pistas - max(desde, 0)
		}
		ocupa = min(max(ocupa, 1), pistas)
		if desde >= 0 {
			desde = min(desde, pistas-ocupa)
		} else {
			desde = col
		}
		if desde < col || desde+ocupa > pistas {
			fila++
			if f.desde == 0 {
				desde = 0
			}
		}
		out[i] = sitioRejilla{fila, desde, ocupa}
		if col = desde + ocupa; col >= pistas {
			fila, col = fila+1, 0
		}
	}
	return out
}

// anchosDePistas reparte `libre`: las que dicen su medida, la suya; las que no, lo que pide lo que
// llevan, y las fracciones, lo que quede.
func (q *maquetaCorreo) anchosDePistas(pistas []pistaCorreo, ps []piezaPuesta, sitios []sitioRejilla, libre, base float32) []float32 {
	out := make([]float32, len(pistas))
	pide := make([]columnaCorreo, len(pistas))
	for i := range ps {
		if s := sitios[i]; s.ocupa == 1 {
			a, b := q.anchosDe(ps[i].n)
			m := ps[i].m[ladoIzquierda] + ps[i].m[ladoDerecha]
			pide[s.desde].min, pide[s.desde].max = max(pide[s.desde].min, a+m), max(pide[s.desde].max, b+m)
		}
	}
	var fr float32
	var solas []int // las que miden lo que lo suyo
	for i, p := range pistas {
		if p.min.u == enPx || p.min.u == enCiento {
			pide[i].min = p.min.de(base, q.k)
			pide[i].max = max(pide[i].max, pide[i].min)
		}
		switch {
		case p.fr > 0:
			fr += p.fr
		case p.an.u == enPx || p.an.u == enCiento:
			out[i] = p.an.de(base, q.k)
			libre -= out[i]
		default:
			solas = append(solas, i)
		}
	}
	libre = max(libre, 0)
	if len(solas) > 0 {
		cs := make([]columnaCorreo, len(solas))
		var quieren float32
		for k, i := range solas {
			cs[k] = pide[i]
			quieren += max(cs[k].max, cs[k].min)
		}
		sobra := max(libre-quieren, 0)
		for k, w := range repartirAncho(min(libre, quieren), cs) {
			if out[solas[k]] = w; fr == 0 {
				out[solas[k]] += sobra / float32(len(solas))
			}
			libre -= w
		}
	}
	repartirFracciones(out, pistas, pide, max(libre, 0), fr)
	return out
}

// repartirFracciones reparte `libre` entre las pistas en `fr`, sin que ninguna baje de lo que pide
// su palabra más larga.
func repartirFracciones(out []float32, pistas []pistaCorreo, pide []columnaCorreo, libre, fr float32) {
	quietas := make([]bool, len(pistas))
	for range pistas {
		if fr <= 0 {
			return
		}
		una := max(libre, 0) / fr
		cambia := false
		for i, p := range pistas {
			if p.fr == 0 || quietas[i] {
				continue
			}
			out[i] = una * p.fr
			if out[i] < pide[i].min {
				out[i], quietas[i], cambia = pide[i].min, true, true
				libre -= out[i]
				fr -= p.fr
			}
		}
		if !cambia {
			return
		}
	}
}

// ---- Lo que piden ----

// anchosFlexible es anchosDe de lo que lleva un contenedor.
func (q *maquetaCorreo) anchosFlexible(n *nodoCorreo) (minimo, maximo float32) {
	c := n.e.contenedor()
	sep := c.sep[1].de(0, q.k)
	var masAncha, menosAncha, sumaMin, sumaMax float32
	for _, h := range n.hijos {
		a, b := q.anchosDe(h)
		m := h.e.margen[ladoIzquierda].de(0, q.k) + h.e.margen[ladoDerecha].de(0, q.k)
		a, b = a+m, b+m
		masAncha, menosAncha = max(masAncha, b), max(menosAncha, a)
		sumaMin, sumaMax = sumaMin+a, sumaMax+b
	}
	huecos := sep * float32(max(len(n.hijos)-1, 0))
	switch {
	case n.e.rejilla():
		cols := len(q.pistasEn(c, len(n.hijos), 0, sep))
		if c.cuantas {
			cols = max(len(n.hijos), 1)
		}
		huecos = sep * float32(cols-1)
		if cols == 1 {
			return menosAncha, masAncha
		}
		minimo, maximo = 0, 0
		if c.cuantas {
			return max(menosAncha, c.pistas[0].min.de(0, q.k)), sumaMax + huecos
		}
		for _, p := range c.pistas {
			a, b := menosAncha, masAncha
			if p.an.u == enPx {
				a, b = p.an.v*q.k, p.an.v*q.k
			}
			minimo, maximo = minimo+a, maximo+b
		}
		return minimo + huecos, maximo + huecos
	case c.columna:
		return menosAncha, masAncha
	case c.salta:
		return menosAncha, sumaMax + huecos
	}
	return sumaMin + huecos, sumaMax + huecos
}
