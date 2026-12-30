// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import (
	"slices"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"git.sytue.eu/sytue/one/apps/nucleo/fuentes"
)

// La maqueta de una ecuación donde no hay navegador que la pinte: la app nativa y el PDF. Son cajas que
// se colocan unas respecto a otras, con las proporciones corrientes de la composición matemática (los
// índices al 70 %, la raya de una fracción en el eje del signo menos). Todo va en em: quien la pinta
// multiplica por el cuerpo de su letra.

type punto struct{ x, y float64 }

// letra es un texto en su línea base; propia es la letra del documento, no la matemática.
type letra struct {
	texto       string
	x, y, talla float64
	propia      bool
}

// trazo es una línea quebrada.
type trazo struct {
	puntos []punto
	grueso float64
}

// Caja es una ecuación, o una pieza suya, ya maquetada. Sube y Baja son lo que ocupa desde la línea base.
type Caja struct {
	Ancho, Sube, Baja float64

	letras []letra
	trazos []trazo
}

// Proporciones, en em.
const (
	eje   = 0.2775 // la altura del signo menos, donde van las rayas de las fracciones
	raya  = 0.055
	fina  = 0.167
	media = 0.222
	larga = 0.278
)

// caso es cómo se maqueta un nodo: su cuerpo, si va aparte (con los índices de una suma encima y
// debajo) y si es un índice, que va sin aire en los operadores.
type caso struct {
	talla  float64
	aparte bool
	indice bool
}

func (c caso) menor() caso {
	return caso{talla: max(c.talla*0.7, 0.5), indice: true}
}

// parte es el caso del numerador y del denominador.
func (c caso) parte() caso {
	if c.aparte {
		return caso{talla: c.talla}
	}
	return c.menor()
}

func (c caso) dentro() caso { return caso{talla: c.talla, indice: c.indice} }

// Maquetar coloca una ecuación. Aparte es una ecuación en su propio renglón.
func (n *Nodo) Maquetar(aparte bool) *Caja {
	c := n.caja(caso{talla: 1, aparte: aparte})
	if c.Ancho <= 0 { // una ecuación vacía también tiene que verse
		c = signo(Hueco, 1)
	}
	return c
}

// poner añade otra caja con su origen en (x, y).
func (c *Caja) poner(h *Caja, x, y float64) {
	for _, l := range h.letras {
		l.x, l.y = l.x+x, l.y+y
		c.letras = append(c.letras, l)
	}
	for _, t := range h.trazos {
		c.trazar(t.grueso, mover(t.puntos, x, y)...)
	}
	c.Sube, c.Baja, c.Ancho = max(c.Sube, h.Sube-y), max(c.Baja, h.Baja+y), max(c.Ancho, x+h.Ancho)
}

func mover(ps []punto, x, y float64) []punto {
	out := make([]punto, len(ps))
	for i, p := range ps {
		out[i] = punto{p.x + x, p.y + y}
	}
	return out
}

func (c *Caja) trazar(grueso float64, ps ...punto) {
	c.trazos = append(c.trazos, trazo{ps, grueso})
}

// ---- las letras ----

type cara struct {
	f   *sfnt.Font
	upm float64
}

type medida struct{ avance, izq, der, sube, baja float64 }

var (
	matematica = sync.OnceValue(func() *cara { return abrirCara(fuentes.Matematica) })
	documento  = sync.OnceValue(func() *cara { return abrirCara(fuentes.Documento[0]) })
)

func abrirCara(nombre string) *cara {
	f, err := sfnt.Parse(fuentes.Leer(nombre))
	if err != nil {
		panic(err) // va embebida: es un error de programación
	}
	return &cara{f, float64(f.UnitsPerEm())}
}

func (c *cara) glifo(b *sfnt.Buffer, r rune) sfnt.GlyphIndex {
	g, _ := c.f.GlyphIndex(b, r)
	return g
}

// medir es lo que ocupa un texto a cuerpo 1.
func (c *cara) medir(s string) medida {
	var b sfnt.Buffer
	var m medida
	for i, r := range []rune(s) {
		caja, av, err := c.f.GlyphBounds(&b, c.glifo(&b, r), fixed.Int26_6(c.upm), font.HintingNone)
		if err != nil {
			continue
		}
		if i == 0 {
			m.izq = float64(caja.Min.X) / c.upm
		}
		m.der = m.avance + float64(caja.Max.X)/c.upm
		m.avance += float64(av) / c.upm
		m.sube, m.baja = max(m.sube, -float64(caja.Min.Y)/c.upm), max(m.baja, float64(caja.Max.Y)/c.upm)
	}
	return m
}

// tiene dice si la letra sabe escribir el texto entero.
func (c *cara) tiene(s string) bool {
	var b sfnt.Buffer
	return !slices.ContainsFunc([]rune(s), func(r rune) bool { return c.glifo(&b, r) == 0 })
}

// escribir es un texto a un cuerpo, con la letra matemática o con la del documento; lo que una no tiene
// va con la otra.
func escribir(s string, talla float64, propia bool) (*Caja, medida) {
	c, otra := matematica(), documento()
	if propia {
		c, otra = otra, c
	}
	if !c.tiene(s) && (!propia || otra.tiene(s)) {
		c, propia = otra, !propia
	}
	m := c.medir(s)
	m = medida{m.avance * talla, m.izq * talla, m.der * talla, m.sube * talla, m.baja * talla}
	return &Caja{Ancho: m.avance, Sube: m.sube, Baja: m.baja, letras: []letra{{texto: s, talla: talla, propia: propia}}}, m
}

// signo es una pieza con la letra matemática. Lo que una cursiva se sale por la derecha cuenta en su
// ancho: lo que lleve detrás no la pisa.
func signo(s string, talla float64) *Caja {
	c, m := escribir(s, talla, false)
	c.Ancho = max(m.avance, m.der)
	return c
}

// inclinada es la cursiva matemática de una letra: así se escriben las variables. Las mayúsculas
// griegas y los símbolos van rectos.
func inclinada(r rune) rune {
	switch {
	case r == 'h':
		return 'ℎ'
	case r >= 'a' && r <= 'z':
		return r - 'a' + '𝑎'
	case r >= 'A' && r <= 'Z':
		return r - 'A' + '𝐴'
	case r >= 'α' && r <= 'ω':
		return r - 'α' + '𝛼'
	case r == 'ϵ':
		return '𝜖'
	case r == 'ϑ':
		return '𝜗'
	case r == 'ϕ':
		return '𝜙'
	}
	return r
}

// ---- el aire entre las piezas ----

type clase uint8

const (
	corriente clase = iota
	operacion
	binario
	relacional
	abre
	cierra
	puntuacion
	blanco
)

func (n *Nodo) clase() clase {
	switch n.Tipo {
	case Nario, Funcion:
		return operacion
	case Indices, Raya:
		if b := n.hijo(0); b != nil && b.Tipo != Fila {
			return b.clase()
		}
		return corriente
	case Espacio:
		return blanco
	case Op:
		switch {
		case binarios[n.Texto]:
			return binario
		case relacion[n.Texto]:
			return relacional
		case strings.ContainsRune("([{⟨⌊⌈", inicial(n.Texto)):
			return abre
		case strings.ContainsRune(")]}⟩⌋⌉!", inicial(n.Texto)):
			return cierra
		case n.Texto == "," || n.Texto == ";":
			return puntuacion
		}
	default:
	}
	return corriente
}

// primera es la clase de la primera pieza de una fila.
func (n *Nodo) primera() clase {
	if len(n.Hijos) == 0 {
		return corriente
	}
	if h := n.Hijos[0]; h.Tipo == Fila {
		return h.primera()
	}
	return n.Hijos[0].clase()
}

// aire es la separación entre dos piezas seguidas.
func aire(a, b clase, c caso) float64 {
	if a == blanco || b == blanco || a == abre || b == cierra {
		return 0
	}
	switch {
	case a == operacion && b != relacional, b == operacion && (a == corriente || a == cierra):
		if b == abre {
			return 0
		}
		return fina * c.talla
	case c.indice:
		return 0
	case a == relacional && b == relacional:
		return 0
	case a == relacional || b == relacional:
		return larga * c.talla
	case a == binario || b == binario:
		return media * c.talla
	case a == puntuacion:
		return fina * c.talla
	}
	return 0
}

func (n *Nodo) cajaFila(c caso) *Caja {
	out := &Caja{}
	clases := make([]clase, len(n.Hijos))
	for i, h := range n.Hijos {
		clases[i] = h.clase()
		// Un signo sin nada delante no suma: es el signo de lo que lleva detrás.
		if clases[i] == binario && (i == 0 || slices.Contains([]clase{operacion, binario, relacional, abre, puntuacion}, clases[i-1])) {
			clases[i] = corriente
		}
	}
	for i, h := range n.Hijos {
		x := out.Ancho
		if i > 0 {
			x += aire(clases[i-1], clases[i], c)
		}
		out.poner(h.caja(c), x, 0)
		if h.Tipo == Espacio {
			out.Ancho = max(0, x+h.Ancho*c.talla)
		}
	}
	return out
}

// ---- cada nodo ----

//nolint:gocyclo // una rama por clase de nodo: la ramificación ES la tabla
func (n *Nodo) caja(c caso) *Caja {
	if n == nil {
		return &Caja{}
	}
	switch n.Tipo {
	case Fila:
		return n.cajaFila(c)
	case ID:
		if n.Recta {
			return signo(n.Texto, c.talla)
		}
		return signo(strings.Map(inclinada, n.Texto), c.talla)
	case Num:
		return signo(n.Texto, c.talla)
	case Op:
		if n.Texto == "-" {
			return signo("−", c.talla)
		}
		return signo(n.Texto, c.talla)
	case Letrero:
		out, _ := escribir(n.Texto, c.talla, true)
		return out
	case Espacio:
		return &Caja{}
	case Funcion:
		return signo(strings.NewReplacer("limsup", "lim sup", "liminf", "lim inf").Replace(n.Texto), c.talla)
	case Nario:
		return n.cajaNario(c)
	case Fraccion:
		return n.cajaFraccion(c)
	case Raiz:
		return n.cajaRaiz(c)
	case Indices:
		return n.cajaIndices(c)
	case Grupo:
		return entreDelimitadores(n.hijo(0).caja(c), n.Texto, n.Cierre, c.talla)
	case Matriz:
		return n.cajaMatriz(c)
	case Acento:
		return n.cajaAcento(c)
	case Raya:
		return n.cajaRaya(c)
	}
	return &Caja{}
}

// cajaNario es el signo de una suma, más grande si va aparte y centrado en el eje.
func (n *Nodo) cajaNario(c caso) *Caja {
	talla := c.talla
	if c.aparte {
		talla *= 1.45
	}
	g := signo(n.Texto, talla)
	out := &Caja{}
	out.poner(g, 0, (g.Sube-g.Baja)/2-eje*c.talla)
	return out
}

func (n *Nodo) cajaFraccion(c caso) *Caja {
	num, den := n.hijo(0).caja(c.parte()), n.hijo(1).caja(c.parte())
	e, r, hueco := eje*c.talla, raya*c.talla, 0.09*c.talla
	if c.aparte {
		hueco = 0.16 * c.talla
	}
	ancho := max(num.Ancho, den.Ancho, 0.4*c.talla) + 0.2*c.talla
	out := &Caja{Ancho: ancho + 0.12*c.talla}
	x := 0.06 * c.talla
	out.poner(num, x+(ancho-num.Ancho)/2, -(e + r/2 + hueco + num.Baja))
	out.poner(den, x+(ancho-den.Ancho)/2, -e+r/2+hueco+den.Sube)
	if n.SinRaya {
		return entreDelimitadores(out, "(", ")", c.talla)
	}
	out.trazar(r, punto{x, -e}, punto{x + ancho, -e})
	return out
}

func (n *Nodo) cajaRaiz(c caso) *Caja {
	d, t := n.hijo(0).caja(c.dentro()), c.talla
	r := raya * t
	alto, baja := max(d.Sube, 0.55*t)+0.14*t, max(d.Baja, 0.05*t)
	todo := alto + baja
	signoX := 0.0
	out := &Caja{Sube: alto + r, Baja: baja}
	if i := n.hijo(1); !i.vacio() {
		ind := i.caja(caso{talla: max(c.talla*0.55, 0.45), indice: true})
		signoX = max(0, ind.Ancho-0.26*t)
		out.poner(ind, signoX+0.26*t-ind.Ancho, baja-0.5*todo-0.12*t-ind.Baja)
	}
	w := min(0.5+0.06*todo/t, 0.8) * t
	out.poner(d, signoX+w+0.08*t, 0)
	fin := out.Ancho + 0.06*t
	out.trazar(r, punto{signoX + 0.04*t, baja - 0.42*todo}, punto{signoX + 0.14*t, baja - 0.48*todo})
	out.trazar(r*1.6, punto{signoX + 0.14*t, baja - 0.48*todo}, punto{signoX + 0.32*t, baja})
	out.trazar(r, punto{signoX + 0.32*t, baja}, punto{signoX + w, -alto}, punto{fin, -alto})
	out.Ancho = fin + 0.06*t
	return out
}

func (n *Nodo) cajaIndices(c caso) *Caja {
	base := n.hijo(0)
	b, m := base.caja(c), c.menor()
	sub, sup := n.hijo(1), n.hijo(2)
	if base != nil && base.limites() && (c.aparte || base.Tipo == Raya) {
		return encimaYDebajo(b, sup, sub, m)
	}
	out := &Caja{}
	out.poner(b, 0, 0)
	t, x := c.talla, b.Ancho // el de arriba; el de abajo no se separa por lo que la cursiva se sale
	xAbajo := x
	if base != nil && base.Tipo == ID && len(b.letras) == 1 {
		_, md := escribir(b.letras[0].texto, t, b.letras[0].propia)
		xAbajo = md.avance
	}
	if base != nil && base.Tipo == Nario { // el pie de una integral está más a la izquierda
		xAbajo -= 0.2 * t
	}
	arriba, abajo := 0.38*t, 0.16*t
	if base == nil || !slices.Contains([]Tipo{ID, Num, Op, Funcion, Letrero}, base.Tipo) {
		arriba, abajo = max(arriba, b.Sube-0.27*t), max(abajo, b.Baja+0.03*t)
	}
	var cs, ci *Caja
	if sup != nil {
		cs = sup.caja(m)
		arriba = max(arriba, cs.Baja+0.12*t)
		if soloPrimas(sup) { // la prima ya está alta en su letra
			cs, arriba = sup.caja(c.dentro()), max(0, b.Sube-0.75*t)
		}
	}
	if sub != nil {
		ci = sub.caja(m)
		abajo = max(abajo, ci.Sube-0.4*t)
		if cs != nil { // que no se toquen
			abajo = max(abajo, ci.Sube-(arriba-cs.Baja)+0.16*t)
		}
		out.poner(ci, xAbajo, abajo)
	}
	if cs != nil {
		out.poner(cs, x, -arriba)
	}
	out.Ancho += 0.04 * t
	return out
}

func soloPrimas(n *Nodo) bool {
	if n.Tipo == ID {
		return n.Texto == "′"
	}
	return n.Tipo == Fila && len(n.Hijos) > 0 && !slices.ContainsFunc(n.Hijos, func(h *Nodo) bool { return !soloPrimas(h) })
}

func encimaYDebajo(b *Caja, sup, sub *Nodo, m caso) *Caja {
	cs, ci := sup.caja(m), sub.caja(m)
	w := max(b.Ancho, cs.Ancho, ci.Ancho)
	out := &Caja{}
	out.poner(b, (w-b.Ancho)/2, 0)
	if sup != nil {
		out.poner(cs, (w-cs.Ancho)/2, -(b.Sube + 0.14*m.talla/0.7 + cs.Baja))
	}
	if sub != nil {
		out.poner(ci, (w-ci.Ancho)/2, b.Baja+0.14*m.talla/0.7+ci.Sube)
	}
	return out
}

func (n *Nodo) cajaMatriz(c caso) *Caja {
	t := c.talla
	dentro, entre, renglon := caso{talla: t}, 0.9*t, 0.12*t
	alineada := n.Texto == "aligned"
	if alineada {
		dentro.aparte, entre, renglon = true, 0, 0.3*t
	}
	anchos, celdas := make([]float64, n.Cols), make([]*Caja, len(n.Hijos))
	for i, h := range n.Hijos {
		celdas[i] = h.caja(dentro)
		if alineada && i%n.Cols%2 == 1 && !h.vacio() { // el signo en el que se alinean conserva su aire
			k := &Caja{}
			k.poner(celdas[i], aire(corriente, fila(h).primera(), dentro), 0)
			celdas[i] = k
		}
		anchos[i%n.Cols] = max(anchos[i%n.Cols], celdas[i].Ancho)
	}
	d := &Caja{}
	y := 0.0
	for f := 0; f < len(celdas); f += n.Cols {
		sube, baja := 0.75*t, 0.25*t
		for _, x := range celdas[f : f+n.Cols] {
			sube, baja = max(sube, x.Sube), max(baja, x.Baja)
		}
		if f > 0 {
			y += renglon
		}
		y += sube
		x := 0.0
		for j, k := range celdas[f : f+n.Cols] {
			hueco := anchos[j] - k.Ancho
			switch {
			case n.Texto == "cases" || alineada && j%2 == 1:
				hueco = 0
			case !alineada:
				hueco /= 2
			}
			d.poner(k, x+hueco, y)
			x += anchos[j] + entre
			if alineada && j%2 == 1 {
				x += t
			}
		}
		d.Ancho = max(d.Ancho, x-entre)
		y += baja
	}
	out := &Caja{}
	out.poner(d, 0, -y/2-eje*t)
	out.Sube, out.Baja = y/2+eje*t, y/2-eje*t
	par := append([]rune(Datos.Entornos[n.Texto]), 0, 0)
	if par[0] == 0 {
		return out
	}
	cierre := ""
	if par[1] != 0 {
		cierre = string(par[1])
	}
	return entreDelimitadores(out, string(par[0]), cierre, t)
}

func (n *Nodo) cajaAcento(c caso) *Caja {
	b, t := n.hijo(0).caja(c.dentro()), c.talla
	x, y := b.Ancho/2+0.04*t, -(b.Sube + 0.09*t) // el centro y el pie del acento
	b.Sube += 0.28 * t
	r := raya * t
	p := func(dx, dy float64) punto { return punto{x + dx*t, y - dy*t} }
	switch n.Texto {
	case "\u0302":
		b.trazar(r, p(-0.15, 0), p(0, 0.13), p(0.15, 0))
	case "\u030c":
		b.trazar(r, p(-0.15, 0.13), p(0, 0), p(0.15, 0.13))
	case "\u0304":
		b.trazar(r, p(-0.18, 0.05), p(0.18, 0.05))
	case "\u20d7":
		w := max(0.22, b.Ancho/t/2)
		b.trazar(r, p(-w, 0.08), p(w, 0.08))
		b.trazar(r, p(w-0.1, 0.16), p(w, 0.08), p(w-0.1, 0))
	case "\u0307":
		b.trazar(0.11*t, p(-0.055, 0.06), p(0.055, 0.06))
	case "\u0308":
		b.trazar(0.1*t, p(-0.15, 0.06), p(-0.05, 0.06))
		b.trazar(0.1*t, p(0.05, 0.06), p(0.15, 0.06))
	case "\u0303":
		b.trazar(r, curva(p(-0.18, 0.02), p(-0.08, 0.2), p(0.08, -0.1), p(0.18, 0.09))...)
	default:
		b.trazar(r, curva(p(-0.15, 0.13), p(-0.12, -0.03), p(0.12, -0.03), p(0.15, 0.13))...)
	}
	return b
}

func (n *Nodo) cajaRaya(c caso) *Caja {
	b, t := n.hijo(0).caja(c), c.talla
	w := b.Ancho
	switch n.Texto {
	case "overline":
		b.trazar(raya*t, punto{0, -(b.Sube + 0.12*t)}, punto{w, -(b.Sube + 0.12*t)})
		b.Sube += 0.2 * t
	case "underline":
		b.trazar(raya*t, punto{0, b.Baja + 0.12*t}, punto{w, b.Baja + 0.12*t})
		b.Baja += 0.2 * t
	default:
		alto := 0.22 * t
		arriba := n.Texto == "overbrace"
		for _, tr := range llave(w/2, alto, raya*t) {
			ps := make([]punto, len(tr.puntos))
			for i, p := range tr.puntos { // la llave, tumbada
				if ps[i] = (punto{w/2 + p.y, b.Baja + 0.1*t + alto - p.x}); arriba {
					ps[i].y = -(b.Sube + 0.1*t + alto - p.x)
				}
			}
			b.trazar(tr.grueso, ps...)
		}
		if arriba {
			b.Sube += alto + 0.12*t
		} else {
			b.Baja += alto + 0.12*t
		}
	}
	return b
}

// ---- los delimitadores ----

// curva es una Bézier cúbica en segmentos.
func curva(a, b, c, d punto) []punto {
	const n = 10
	out := make([]punto, 0, n+1)
	for i := range n + 1 {
		t := float64(i) / n
		u := 1 - t
		k := [4]float64{u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t}
		out = append(out, punto{
			float64(k[0]*a.x) + float64(k[1]*b.x) + float64(k[2]*c.x) + float64(k[3]*d.x),
			float64(k[0]*a.y) + float64(k[1]*b.y) + float64(k[2]*c.y) + float64(k[3]*d.y),
		})
	}
	return out
}

// llave es «{» de mitad de alto h y ancho w, con el centro en y = 0.
func llave(h, w, grueso float64) []trazo {
	m := w / 2
	k := min(h/2, w*1.2)
	media := func(s float64) trazo {
		ps := curva(punto{w, -h * s}, punto{m, -h * s}, punto{m, -h * s}, punto{m, -(h - k) * s})
		return trazo{append(ps, curva(punto{m, -k * s}, punto{m, 0}, punto{m, 0}, punto{0, 0})...), grueso}
	}
	return []trazo{media(1), media(-1)}
}

// delimitador es un paréntesis tan alto como lo que encierra, centrado en el eje. El corriente vale
// hasta su altura; a partir de ahí se dibuja.
func delimitador(d string, medio, t float64) *Caja {
	if d == "" {
		return &Caja{Ancho: 0.1 * t}
	}
	if medio <= 0.52*t {
		return signo(d, t)
	}
	e, r := eje*t, raya*t*1.15
	w := min(0.24*t+0.05*medio, 0.42*t)
	c := &Caja{Sube: medio + e, Baja: medio - e}
	var ts []trazo
	recto := func(ps ...punto) { ts = append(ts, trazo{ps, r}) }
	izquierda := strings.ContainsRune("([{⟨⌊⌈", inicial(d))
	switch d {
	case "(", ")":
		k := min(0.35*t+0.25*medio, 0.8*medio)
		ps := curva(punto{w, -medio}, punto{0.25 * w, -medio + 0.4*k}, punto{0, -medio + 0.8*k}, punto{0, -medio + 1.2*k})
		if 1.2*k >= medio {
			ps = curva(punto{w, -medio}, punto{0.3 * w, -0.66 * medio}, punto{0, -0.33 * medio}, punto{0, 0})
		}
		abajo := make([]punto, len(ps))
		for i, p := range ps {
			abajo[len(ps)-1-i] = punto{p.x, -p.y}
		}
		recto(append(ps, abajo...)...)
	case "[", "]", "⌊", "⌋", "⌈", "⌉":
		ps := []punto{{0, -medio}, {0, medio}}
		if d != "⌊" && d != "⌋" {
			ps = append([]punto{{w, -medio}}, ps...)
		}
		if d != "⌈" && d != "⌉" {
			ps = append(ps, punto{w, medio})
		}
		recto(ps...)
	case "{", "}":
		ts = llave(medio, w*1.15, r)
		w *= 1.15
	case "⟨", "⟩":
		recto(punto{w, -medio}, punto{0, 0}, punto{w, medio})
	case "/":
		w = 0.9 * medio
		recto(punto{w, -medio}, punto{0, medio})
	case "‖":
		w, izquierda = 0.16*t, true
		recto(punto{0, -medio}, punto{0, medio})
		recto(punto{w, -medio}, punto{w, medio})
	default: // |
		w, izquierda = 0, true
		recto(punto{0, -medio}, punto{0, medio})
	}
	margen := 0.09 * t
	for _, x := range ts {
		ps := make([]punto, len(x.puntos))
		for i, p := range x.puntos {
			if !izquierda && d != "/" {
				p.x = w - p.x
			}
			ps[i] = punto{p.x + margen, p.y - e}
		}
		c.trazar(x.grueso, ps...)
	}
	c.Ancho = w + 2*margen
	return c
}

// entreDelimitadores pone una caja entre dos delimitadores de su alto.
func entreDelimitadores(d *Caja, abre, cierra string, t float64) *Caja {
	e := eje * t
	medio := max(d.Sube-e, d.Baja+e)*0.98 + 0.02*t
	out := &Caja{}
	out.poner(delimitador(abre, medio, t), 0, 0)
	out.poner(d, out.Ancho, 0)
	out.poner(delimitador(cierra, medio, t), out.Ancho, 0)
	return out
}
