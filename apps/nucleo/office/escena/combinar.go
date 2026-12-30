// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// # Combinar formas (`packages/escena/src/combinar.ts`)
//
// Unir, combinar, fragmentar, intersecar y restar, como en PowerPoint. Entran y salen trazados en px
// («M x y L x y C … Z»), los mismos que da la web: comparten `testdata/combinar.json`.
//
// Cada borde se parte donde toca a otro. De cada trozo se mira qué formas tiene a cada lado: si la
// operación da lo mismo en los dos, no es borde del resultado; si no, lo es, y se recorre dejando lo de
// dentro a la izquierda. Así dos lados que coinciden no son un caso aparte. Una curva se trabaja en
// cuerdas que recuerdan de qué parte de ella son, y al final vuelve a ser una curva.

// Combinaciones son las operaciones, en el orden del menú.
var Combinaciones = []string{"union", "combine", "fragment", "intersect", "subtract"}

// trozo es una parte recta del borde de una forma; si es una cuerda de una curva, entre qué partes de ella.
type trozo struct {
	a, b  Punto
	curva *[4]Punto
	s, t  float64
}

const (
	cuerdas = 24
	rejilla = 1e-5 // lo que separa dos puntos distintos
	alLado  = 1e-4 // lo que se aparta uno de un borde para ver qué hay al lado
	// estrecho es el ancho medio, en px, de lo que no se ve: lo que dejan dos lados que casi coinciden.
	estrecho = 0.02
)

type nudo [2]int64

func (p Punto) nudo() nudo {
	return nudo{int64(redondo(p.X / rejilla)), int64(redondo(p.Y / rejilla))}
}

// ContornoDe es `contornoDe`: el borde de lo que se rellena de cualquier forma en una caja de w×h px, si
// su borde la mete e px hacia dentro. "" si no tiene nada que rellenar.
func ContornoDe(forma string, w, h, e float64) string {
	iw, ih := max(1, w-2*e), max(1, h-2*e)
	en := func(x, y float64) string { return " " + Punto{x + e, y + e}.svg() }
	switch forma {
	case "line", "arrow":
		return ""
	case "cylinder":
		rx, ry, cx, yt, yb := medidasCilindro(iw, ih)
		x0, x1, a, b := cx-rx, cx+rx, float64(cuarto*rx), float64(cuarto*ry)
		return "M" + en(x0, yt) + " C" + en(x0, yt-b) + en(cx-a, yt-ry) + en(cx, yt-ry) +
			" C" + en(cx+a, yt-ry) + en(x1, yt-b) + en(x1, yt) + " L" + en(x1, yb) +
			" C" + en(x1, yb+b) + en(cx+a, yb+ry) + en(cx, yb+ry) +
			" C" + en(cx-a, yb+ry) + en(x0, yb+b) + en(x0, yb) + " Z"
	}
	if f, ok := geometriaDe(forma); ok {
		return f.trazado(f.Cuerpo, Punto{e, e}, iw, ih)
	}
	if ps := Poligono(forma, iw, ih); len(ps) > 0 {
		var b strings.Builder
		b.WriteString("M")
		for i, p := range ps {
			if i > 0 {
				b.WriteString(" L")
			}
			b.WriteString(en(p.X, p.Y))
		}
		return b.String() + " Z"
	}
	// El rectángulo y la elipse se pintan a 1 px de su caja, y no a margenForma.
	const m = margenForma - 1
	d := "M 0 0 L 1 0 L 1 1 L 0 1 Z"
	if forma == "ellipse" {
		d = "M 0 .5 Y .5 0 X 1 .5 Y .5 1 X 0 .5 Z"
	}
	return formaDeCatalogo{}.trazado(d, Punto{e - m, e - m}, iw+2*m, ih+2*m)
}

// FormaDeTrazado es `formaDeTrazado`: de un trazado en px, la forma libre y la caja que la deja donde está,
// si su borde la mete e px hacia dentro.
func FormaDeTrazado(d string, e float64) (forma string, caja Rect) {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, t := range trozosDe(d) {
		x0, y0, x1, y1 = min(x0, t.a.X), min(y0, t.a.Y), max(x1, t.a.X), max(y1, t.a.Y)
	}
	w, h := x1-x0, y1-y0
	parte := func(v float64) string { return strconv.FormatFloat(redondo(v*1e5)/1e5+0, 'f', -1, 64) }
	m := margenForma + e
	return ConPuntos(d, func(p Punto) string { return parte((p.X-x0)/w) + " " + parte((p.Y-y0)/h) }),
		Rect{X: x0 - m, Y: y0 - m, W: w + 2*m, H: h + 2*m}
}

// ConPuntos es el trazado con cada punto pasado por f.
func ConPuntos(d string, f func(Punto) string) string {
	t := strings.Split(d, " ")
	out := make([]string, 0, len(t))
	for i := 0; i < len(t); {
		if c := t[i][0]; c >= 'A' && c <= 'Z' {
			out = append(out, t[i])
			i++
			continue
		}
		x, _ := strconv.ParseFloat(t[i], 64)
		y, _ := strconv.ParseFloat(t[i+1], 64)
		out = append(out, f(Punto{x, y}))
		i += 2
	}
	return strings.Join(out, " ")
}

func enRejilla(p Punto) Punto {
	return Punto{redondo(p.X/rejilla) * rejilla, redondo(p.Y/rejilla) * rejilla}
}

func cruz(o, a, b Punto) float64 {
	return float64((a.X-o.X)*(b.Y-o.Y)) - float64((a.Y-o.Y)*(b.X-o.X))
}

func enCurva(c *[4]Punto, t float64) Punto {
	u := 1 - t
	de := func(a, b, c, d float64) float64 {
		return float64(u*u*u*a) + float64(3*u*u*t*b) + float64(3*u*t*t*c) + float64(t*t*t*d)
	}
	return Punto{de(c[0].X, c[1].X, c[2].X, c[3].X), de(c[0].Y, c[1].Y, c[2].Y, c[3].Y)}
}

func derivada(c *[4]Punto, t float64) Punto {
	u := 1 - t
	de := func(a, b, c, d float64) float64 {
		return float64(3*u*u*(b-a)) + float64(6*u*t*(c-b)) + float64(3*t*t*(d-c))
	}
	return Punto{de(c[0].X, c[1].X, c[2].X, c[3].X), de(c[0].Y, c[1].Y, c[2].Y, c[3].Y)}
}

// trozosDe es el borde de una forma en trozos rectos, con cada tramo cerrado.
func trozosDe(d string) []trozo {
	var out []trozo
	var ini, cur Punto
	t := strings.Split(d, " ")
	i := 0
	leer := func() Punto {
		x, _ := strconv.ParseFloat(t[i], 64)
		y, _ := strconv.ParseFloat(t[i+1], 64)
		i += 2
		return Punto{x, y}
	}
	recta := func(b Punto) {
		if p, q := enRejilla(cur), enRejilla(b); p.nudo() != q.nudo() {
			out = append(out, trozo{a: p, b: q, t: 1})
		}
		cur = b
	}
	for i < len(t) {
		orden := t[i]
		i++
		switch orden {
		case "M":
			recta(ini)
			ini = leer()
			cur = ini
		case "L":
			recta(leer())
		case "C":
			c := &[4]Punto{cur, leer(), leer(), leer()}
			de := enRejilla(cur)
			for k := 1; k <= cuerdas; k++ {
				a := enRejilla(enCurva(c, float64(k)/cuerdas))
				if de.nudo() != a.nudo() {
					out = append(out, trozo{a: de, b: a, curva: c, s: float64(k-1) / cuerdas, t: float64(k) / cuerdas})
				}
				de = a
			}
			cur = c[3]
		default:
			recta(ini)
		}
	}
	recta(ini)
	return out
}

// sobre es dónde cae p en el trozo, de 0 a 1, si está en él; -1 si no.
func (e trozo) sobre(p Punto) float64 {
	dx, dy := e.b.X-e.a.X, e.b.Y-e.a.Y
	largo2 := float64(dx*dx) + float64(dy*dy)
	s := (float64((p.X-e.a.X)*dx) + float64((p.Y-e.a.Y)*dy)) / largo2
	if s <= 0 || s >= 1 {
		return -1
	}
	if c := cruz(e.a, e.b, p); c*c > rejilla*rejilla*largo2 {
		return -1
	}
	return s
}

// lejos dice si las cajas de dos trozos no se tocan.
func (e trozo) lejos(f trozo) bool {
	return max(e.a.X, e.b.X)+rejilla < min(f.a.X, f.b.X) || max(f.a.X, f.b.X)+rejilla < min(e.a.X, e.b.X) ||
		max(e.a.Y, e.b.Y)+rejilla < min(f.a.Y, f.b.Y) || max(f.a.Y, f.b.Y)+rejilla < min(e.a.Y, e.b.Y)
}

type corte struct {
	s float64
	p Punto
}

// cruce son los cortes que se hacen el uno al otro.
func (e trozo) cruce(f trozo) (enE, enF []corte) {
	tocan := false
	puntas := func(x, y trozo) (out []corte) {
		for _, p := range []Punto{y.a, y.b} {
			s := x.sobre(p)
			if s >= 0 {
				out = append(out, corte{s, p})
			}
			tocan = tocan || s >= 0 || p.nudo() == x.a.nudo() || p.nudo() == x.b.nudo()
		}
		return out
	}
	enE, enF = puntas(e, f), puntas(f, e)
	if tocan {
		return enE, enF
	}
	c1, c2 := cruz(f.a, f.b, e.a), cruz(f.a, f.b, e.b)
	c3, c4 := cruz(e.a, e.b, f.a), cruz(e.a, e.b, f.b)
	if c1 > 0 == (c2 > 0) || c3 > 0 == (c4 > 0) {
		return nil, nil
	}
	s := c1 / (c1 - c2)
	p := enRejilla(Punto{e.a.X + float64(s*(e.b.X-e.a.X)), e.a.Y + float64(s*(e.b.Y-e.a.Y))})
	return []corte{{s, p}}, []corte{{c3 / (c3 - c4), p}}
}

// partir devuelve los trozos partidos donde se tocan unos a otros.
func partir(todos []trozo) []trozo {
	cortes := make([][]corte, len(todos))
	for i, e := range todos {
		for j := i + 1; j < len(todos); j++ {
			if e.lejos(todos[j]) {
				continue
			}
			enE, enF := e.cruce(todos[j])
			cortes[i], cortes[j] = append(cortes[i], enE...), append(cortes[j], enF...)
		}
	}
	out := make([]trozo, 0, len(todos))
	for i, e := range todos {
		slices.SortStableFunc(cortes[i], func(x, y corte) int {
			switch {
			case x.s < y.s:
				return -1
			case x.s > y.s:
				return 1
			}
			return 0
		})
		de, s0 := e.a, 0.0
		for _, c := range append(cortes[i], corte{1, e.b}) {
			if de.nudo() == c.p.nudo() {
				continue
			}
			en := func(s float64) float64 { return e.s + float64(s*(e.t-e.s)) }
			out = append(out, trozo{a: de, b: c.p, curva: e.curva, s: en(s0), t: en(c.s)})
			de, s0 = c.p, c.s
		}
	}
	return out
}

func dentroDelBorde(p Punto, borde []trozo) bool {
	si := false
	for _, e := range borde {
		if e.a.Y > p.Y != (e.b.Y > p.Y) && p.X < e.a.X+float64((p.Y-e.a.Y)/(e.b.Y-e.a.Y)*(e.b.X-e.a.X)) {
			si = !si
		}
	}
	return si
}

func (e trozo) medio() Punto { return Punto{(e.a.X + e.b.X) / 2, (e.a.Y + e.b.Y) / 2} }

func (e trozo) rumbo() float64 { return math.Atan2(e.b.Y-e.a.Y, e.b.X-e.a.X) }

// contornos encadena los trozos. Donde se juntan varios, gira cuanto puede: cada contorno se cierra sobre
// lo suyo. En pantalla la y crece hacia abajo, y lo de dentro queda del lado en que el ángulo crece.
func contornos(trozos []trozo) [][]trozo {
	salen := make(map[nudo][]int, len(trozos))
	for i, e := range trozos {
		salen[e.a.nudo()] = append(salen[e.a.nudo()], i)
	}
	usados := make([]bool, len(trozos))
	var out [][]trozo
	for primero := range trozos {
		var vuelta []trozo
		for i := primero; i >= 0 && !usados[i]; {
			usados[i] = true
			vuelta = append(vuelta, trozos[i])
			ant := trozos[i]
			i = -1
			mejor := 0.0
			for _, k := range salen[ant.b.nudo()] {
				if usados[k] {
					continue
				}
				giro := trozos[k].rumbo() - ant.rumbo()
				if giro <= -math.Pi {
					giro += 2 * math.Pi
				} else if giro > math.Pi {
					giro -= 2 * math.Pi
				}
				if i < 0 || giro > mejor {
					i, mejor = k, giro
				}
			}
		}
		if len(vuelta) > 2 && seVe(vuelta) {
			out = append(out, vuelta)
		}
	}
	return out
}

func areaDe(c []trozo) float64 {
	n := 0.0
	for _, e := range c {
		n += (float64(e.a.X*e.b.Y) - float64(e.b.X*e.a.Y)) / 2
	}
	return n
}

func seVe(c []trozo) bool {
	largo := 0.0
	for _, e := range c {
		largo += math.Hypot(e.b.X-e.a.X, e.b.Y-e.a.Y)
	}
	return math.Abs(areaDe(c)) > estrecho*largo
}

// sigue dice si f es la continuación de e: la misma curva o la misma recta.
func (e trozo) sigue(f trozo) bool {
	if e.curva != nil || f.curva != nil {
		return e.curva == f.curva && math.Abs(e.t-f.s) < 1e-6 && e.t > e.s == (f.t > f.s)
	}
	l := math.Hypot(f.b.X-e.a.X, f.b.Y-e.a.Y)
	return math.Abs(cruz(e.a, e.b, f.b)) <= 2*rejilla*l &&
		float64((e.b.X-e.a.X)*(f.b.X-f.a.X))+float64((e.b.Y-e.a.Y)*(f.b.Y-f.a.Y)) > 0
}

func milesima(v float64) string {
	return strconv.FormatFloat(redondo(v*1000)/1000+0, 'f', -1, 64)
}

// trazadoDeVuelta es un contorno como trazado: las cuerdas seguidas de una curva vuelven a ser una, y los
// trozos en línea recta, un lado.
func trazadoDeVuelta(vuelta []trozo) string {
	n := len(vuelta)
	corte := 0
	for i := range vuelta {
		if !vuelta[(i+n-1)%n].sigue(vuelta[i]) {
			corte = i
			break
		}
	}
	var lados []trozo
	for i := range vuelta {
		e := vuelta[(corte+i)%n]
		if k := len(lados) - 1; k >= 0 && lados[k].sigue(e) {
			lados[k].b, lados[k].t = e.b, e.t
		} else {
			lados = append(lados, e)
		}
	}
	p := func(x, y float64) string { return " " + milesima(x) + " " + milesima(y) }
	var b strings.Builder
	b.WriteString("M" + p(lados[0].a.X, lados[0].a.Y))
	for i, e := range lados {
		switch {
		case e.curva != nil:
			d0, d1, k := derivada(e.curva, e.s), derivada(e.curva, e.t), (e.t-e.s)/3
			b.WriteString(" C" + p(e.a.X+float64(k*d0.X), e.a.Y+float64(k*d0.Y)) + p(e.b.X-float64(k*d1.X), e.b.Y-float64(k*d1.Y)) + p(e.b.X, e.b.Y))
		case i < len(lados)-1:
			b.WriteString(" L" + p(e.b.X, e.b.Y))
		}
	}
	return b.String() + " Z"
}

// conLados es un trozo y qué formas hay a cada lado, un «1» o un «0» por forma.
type conLados struct {
	trozo
	izq, der string
}

func ladosDe(trozos []trozo, bordes [][]trozo) []conLados {
	type par struct{ a, b nudo }
	vistos := make(map[par]bool, len(trozos))
	out := make([]conLados, 0, len(trozos))
	que := func(p Punto) string {
		s := make([]byte, len(bordes))
		for i, borde := range bordes {
			s[i] = '0'
			if dentroDelBorde(p, borde) {
				s[i] = '1'
			}
		}
		return string(s)
	}
	for _, e := range trozos {
		a, b := e.a.nudo(), e.b.nudo()
		if vistos[par{a, b}] || vistos[par{b, a}] {
			continue
		}
		vistos[par{a, b}] = true
		dx, dy := e.b.X-e.a.X, e.b.Y-e.a.Y
		l := alLado / math.Hypot(dx, dy)
		m := e.medio()
		out = append(out, conLados{e, que(Punto{m.X - float64(dy*l), m.Y + float64(dx*l)}), que(Punto{m.X + float64(dy*l), m.Y - float64(dx*l)})})
	}
	return out
}

// Combinar combina las formas, que son sus trazados en px. La primera es de la que se resta. Da uno solo,
// o varios al fragmentar; ninguno si no queda nada.
func Combinar(op string, formas []string) []string {
	bordes := make([][]trozo, len(formas))
	for i, d := range formas {
		bordes[i] = trozosDe(d)
	}
	lados := ladosDe(partir(slices.Concat(bordes...)), bordes)
	deEl := func(queda func(string) bool) [][]trozo {
		var out []trozo
		for _, e := range lados {
			izq, der := queda(e.izq), queda(e.der)
			switch {
			case izq && !der:
				out = append(out, e.trozo)
			case der && !izq:
				out = append(out, trozo{a: e.b, b: e.a, curva: e.curva, s: e.t, t: e.s})
			}
		}
		return contornos(out)
	}
	if op == "fragment" {
		clases := make([]string, 0, 2*len(lados))
		for _, e := range lados {
			clases = append(clases, e.izq, e.der)
		}
		slices.Sort(clases)
		var out []string
		for _, c := range slices.Compact(clases) {
			if strings.Contains(c, "1") {
				out = append(out, piezasDe(deEl(func(x string) bool { return x == c }))...)
			}
		}
		return out
	}
	cs := deEl(func(x string) bool {
		n := strings.Count(x, "1")
		switch op {
		case "union":
			return n > 0
		case "combine":
			return n%2 == 1
		case "intersect":
			return n == len(x)
		}
		return n == 1 && x[0] == '1'
	})
	if len(cs) == 0 {
		return nil
	}
	return []string{juntos(cs)}
}

func juntos(cs [][]trozo) string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = trazadoDeVuelta(c)
	}
	return strings.Join(out, " ")
}

// piezasDe es cada contorno de fuera con los huecos que lleva dentro.
func piezasDe(cs [][]trozo) []string {
	var out []string
	for _, c := range cs {
		if areaDe(c) <= 0 {
			continue
		}
		pieza := [][]trozo{c}
		for _, h := range cs {
			if areaDe(h) <= 0 && dentroDelBorde(h[0].medio(), c) {
				pieza = append(pieza, h)
			}
		}
		out = append(out, juntos(pieza))
	}
	return out
}
