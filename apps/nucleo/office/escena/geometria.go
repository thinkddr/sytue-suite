// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"math"
	"strconv"
	"strings"
)

// Matriz es [a b c d e f] como en SVG: x' = a·x + c·y + e, y' = b·x + d·y + f.
//
// Las conversiones `float64(…)` de un producto evitan que el compilador lo funda con la suma
// en arm64 (FMA): daría un último bit distinto del de la web y, al redondear, otro número.
type Matriz [6]float64

// Identidad no mueve nada.
var Identidad = Matriz{1, 0, 0, 1, 0, 0}

// Por es m · n: aplica primero n y después m.
func (m Matriz) Por(n Matriz) Matriz {
	return Matriz{
		float64(m[0]*n[0]) + float64(m[2]*n[1]),
		float64(m[1]*n[0]) + float64(m[3]*n[1]),
		float64(m[0]*n[2]) + float64(m[2]*n[3]),
		float64(m[1]*n[2]) + float64(m[3]*n[3]),
		float64(m[0]*n[4]) + float64(m[2]*n[5]) + m[4],
		float64(m[1]*n[4]) + float64(m[3]*n[5]) + m[5],
	}
}

// Aplicar lleva un punto con la matriz.
func (m Matriz) Aplicar(p Punto) Punto {
	return Punto{float64(m[0]*p.X) + float64(m[2]*p.Y) + m[4], float64(m[1]*p.X) + float64(m[3]*p.Y) + m[5]}
}

// Invertir es la inversa, o false si no tiene.
func (m Matriz) Invertir() (Matriz, bool) {
	det := float64(m[0]*m[3]) - float64(m[1]*m[2])
	if math.IsNaN(det) || math.IsInf(det, 0) || math.Abs(det) < 1e-12 {
		return Matriz{}, false
	}
	a, b, c, d := m[3]/det, -m[1]/det, -m[2]/det, m[0]/det
	return Matriz{a, b, c, d, -(float64(a*m[4]) + float64(c*m[5])), -(float64(b*m[4]) + float64(d*m[5]))}, true
}

func (m Matriz) svg() string {
	partes := make([]string, 6)
	for i, v := range m {
		partes[i] = strconv.FormatFloat(redondo(v*1e4)/1e4+0, 'f', -1, 64)
	}
	return "matrix(" + strings.Join(partes, " ") + ")"
}

func trasladar(dx, dy float64) Matriz { return Matriz{1, 0, 0, 1, dx, dy} }

func girar(grados float64) Matriz {
	s, c := math.Sincos(grados * (math.Pi / 180))
	return Matriz{c, s, -s, c, 0, 0}
}

// MatrizDe lleva el sistema local de un nodo con caja (el origen en su esquina) al de su
// padre: el giro es alrededor del centro. Los demás ya están en el del padre.
func MatrizDe(n *Nodo) Matriz {
	if !n.EsCaja() {
		return Identidad
	}
	return trasladar(n.X+n.W/2, n.Y+n.H/2).Por(girar(n.Rot).Por(trasladar(-n.W/2, -n.H/2)))
}

// matrizMundo lleva el sistema de los hijos de `camino` al lienzo.
func matrizMundo(camino []*Nodo) Matriz {
	m := Identidad
	for _, g := range camino {
		m = m.Por(MatrizDe(g))
	}
	return m
}

// Rect es una caja sin girar.
type Rect struct{ X, Y, W, H float64 }

func comoCaja(p Punto) Rect { return Rect{X: p.X, Y: p.Y} }

// Envolvente es la caja mínima que contiene todas; sin ninguna, el origen.
func Envolvente(rs ...Rect) Rect {
	if len(rs) == 0 {
		return Rect{}
	}
	x1, y1, x2, y2 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, r := range rs {
		x1, y1 = min(x1, r.X), min(y1, r.Y)
		x2, y2 = max(x2, r.X+r.W), max(y2, r.Y+r.H)
	}
	return Rect{x1, y1, x2 - x1, y2 - y1}
}

func envolventeDe(pts []Punto) Rect {
	rs := make([]Rect, len(pts))
	for i, p := range pts {
		rs[i] = comoCaja(p)
	}
	return Envolvente(rs...)
}

func paresDe(puntos []float64) []Punto {
	out := make([]Punto, 0, len(puntos)/2)
	for i := 0; i+1 < len(puntos); i += 2 {
		out = append(out, Punto{puntos[i], puntos[i+1]})
	}
	return out
}

// puntosDe son los que delimitan al nodo en el sistema de su padre. Un conector no tiene:
// los da su ruta.
func puntosDe(n *Nodo) []Punto {
	switch n.Tipo {
	case Linea:
		return []Punto{{n.X1, n.Y1}, {n.X2, n.Y2}}
	case Trazo:
		return paresDe(n.Puntos)
	case Conector:
		return nil
	default: // los que llevan caja
	}
	m := MatrizDe(n)
	return []Punto{m.Aplicar(Punto{}), m.Aplicar(Punto{n.W, 0}), m.Aplicar(Punto{n.W, n.H}), m.Aplicar(Punto{0, n.H})}
}

// CajaMundo es la caja que envuelve a un nodo en el lienzo.
func CajaMundo(e *Escena, id string) (Rect, bool) {
	v, ok := Buscar(e, id)
	if !ok {
		return Rect{}, false
	}
	if v.Nodo.Tipo == Conector {
		r := RutaDe(e, v.Nodo)
		return Envolvente(comoCaja(r.Ini.Punto), comoCaja(r.Fin.Punto)), true
	}
	m := matrizMundo(v.Camino)
	pts := puntosDe(v.Nodo)
	for i := range pts {
		pts[i] = m.Aplicar(pts[i])
	}
	return envolventeDe(pts), true
}

// ---- formas (`formas.ts`) ----

const margenForma = 2 // para que el trazo no se recorte en el borde

func regular(cx, cy, rx, ry float64, n int, inicio, interior float64) []Punto {
	pasos, vuelta := n, 2*math.Pi
	if interior != 1 { // una estrella: radios alternos
		pasos, vuelta = 2*n, math.Pi
	}
	out := make([]Punto, pasos)
	for k := range out {
		s, c := math.Sincos(inicio + float64(k)*vuelta/float64(n))
		r := 1.0
		if k%2 == 1 {
			r = interior
		}
		out[k] = Punto{cx + float64(rx*r*c), cy + float64(ry*r*s)}
	}
	return out
}

// Poligono son los vértices de una forma poligonal en una caja w×h, o nil si no lo es
// (rectángulo, elipse y cilindro).
func Poligono(forma string, w, h float64) []Punto {
	const p = margenForma
	cx, cy := w/2, h/2
	rx, ry := max(0.5, cx-p), max(0.5, cy-p)
	x0, x1, y0, y1 := float64(p), w-p, float64(p), h-p
	switch forma {
	case "triangle":
		return []Punto{{cx, y0}, {x1, y1}, {x0, y1}}
	case "diamond":
		return []Punto{{cx, y0}, {x1, cy}, {cx, y1}, {x0, cy}}
	case "pentagon":
		return regular(cx, cy, rx, ry, 5, -math.Pi/2, 1)
	case "hexagon":
		return regular(cx, cy, rx, ry, 6, 0, 1)
	case "star":
		return regular(cx, cy, rx, ry, 5, -math.Pi/2, 0.42)
	case "callout":
		cola := min(max(4, (y1-y0)*0.45), max(4, h*0.22))
		yb := y1 - cola
		bx := x0 + float64(w*0.16)
		bw := min(w*0.16, x1-bx)
		punta := min(x1, max(x0, x0+float64(w*0.06)))
		return []Punto{{x0, y0}, {x1, y0}, {x1, yb}, {bx + bw, yb}, {punta, y1}, {bx, yb}, {x0, yb}}
	}
	return nil
}

// Cilindro son el cuerpo y la costura de un cilindro en la caja de esquina (x, y), como trazados.
func Cilindro(x, y, w, h float64) (cuerpo, costura string) {
	rx, ry, cx, arriba, abajo := medidasCilindro(w, h)
	xl, xr := s2(x+cx-rx), s2(x+cx+rx)
	yt, yb := s2(y+arriba), s2(y+abajo)
	r := s2(rx) + " " + s2(ry)
	cuerpo = "M " + xl + " " + yt + " V " + yb + " A " + r + " 0 0 0 " + xr + " " + yb +
		" V " + yt + " A " + r + " 0 0 0 " + xl + " " + yt + " Z"
	costura = "M " + xl + " " + yt + " A " + r + " 0 0 0 " + xr + " " + yt
	return cuerpo, costura
}

// medidasCilindro es `cylinderDims`: los radios de sus tapas, el centro y la altura de cada una.
func medidasCilindro(w, h float64) (rx, ry, cx, yt, yb float64) {
	const p = margenForma
	rx = max(0.5, w/2-p)
	ry = min(max(3, h/2-p), max(3, h*0.14))
	return rx, ry, w / 2, p + ry, h - p - ry
}

// s2 escribe un número con dos decimales como mucho.
func s2(v float64) string { return strconv.FormatFloat(a2(v), 'f', -1, 64) }

// ---- conectores (`conector.ts`) ----

// Remate es un extremo del trazado: dónde acaba y hacia dónde apunta su flecha.
type Remate struct {
	Punto
	Angulo float64
}

// Ruta es el trazado de un conector en el lienzo.
type Ruta struct {
	D        string
	Ini, Fin Remate
}

type extremoFijo struct {
	caja  Rect
	lado  string
	en    Punto
	suelo bool // un punto libre, sin caja
}

func resolver(e *Escena, x Extremo) extremoFijo {
	if x.Nodo == "" {
		return extremoFijo{en: Punto{x.X, x.Y}, suelo: true}
	}
	if c, ok := CajaMundo(e, x.Nodo); ok {
		return extremoFijo{caja: c, lado: x.Lado}
	}
	return extremoFijo{suelo: true}
}

func (r Rect) centro() Punto { return Punto{r.X + r.W/2, r.Y + r.H/2} }

func (x extremoFijo) objetivo() Punto {
	if x.suelo {
		return x.en
	}
	return x.caja.centro()
}

func (x extremoFijo) anclaje(a Punto) Punto {
	if x.suelo {
		return x.en
	}
	r := x.caja
	switch x.lado {
	case "top":
		return Punto{r.X + r.W/2, r.Y}
	case "bottom":
		return Punto{r.X + r.W/2, r.Y + r.H}
	case "left":
		return Punto{r.X, r.Y + r.H/2}
	case "right":
		return Punto{r.X + r.W, r.Y + r.H/2}
	}
	// Por el borde que mira al otro extremo.
	c := r.centro()
	dx, dy := a.X-c.X, a.Y-c.Y
	if dx == 0 && dy == 0 {
		return Punto{r.X + r.W, c.Y}
	}
	tx, ty := math.Inf(1), math.Inf(1)
	if dx != 0 {
		tx = r.W / 2 / math.Abs(dx)
	}
	if dy != 0 {
		ty = r.H / 2 / math.Abs(dy)
	}
	t := min(tx, ty)
	return Punto{c.X + float64(dx*t), c.Y + float64(dy*t)}
}

// salida es la dirección (unitaria) con la que sale de su anclaje: perpendicular al borde.
func (x extremoFijo) salida(en, a Punto) Punto {
	if !x.suelo {
		r := x.caja
		switch {
		case math.Abs(en.X-r.X) < 0.5:
			return Punto{-1, 0}
		case math.Abs(en.X-(r.X+r.W)) < 0.5:
			return Punto{1, 0}
		case math.Abs(en.Y-r.Y) < 0.5:
			return Punto{0, -1}
		case math.Abs(en.Y-(r.Y+r.H)) < 0.5:
			return Punto{0, 1}
		}
	}
	dx, dy := a.X-en.X, a.Y-en.Y
	l := math.Hypot(dx, dy)
	if l == 0 {
		l = 1
	}
	return Punto{dx / l, dy / l}
}

func rumbo(de, a Punto) float64 { return math.Atan2(a.Y-de.Y, a.X-de.X) }

func (p Punto) svg() string { return s2(p.X) + " " + s2(p.Y) }

// RutaDe es el trazado de un conector de la escena. Se recalcula solo al mover las formas.
func RutaDe(e *Escena, c *Nodo) Ruta {
	de, ha := resolver(e, c.Desde), resolver(e, c.Hasta)
	a, b := de.anclaje(ha.objetivo()), ha.anclaje(de.objetivo())
	switch c.Trazado {
	case "elbow":
		m1, m2 := Punto{(a.X + b.X) / 2, a.Y}, Punto{(a.X + b.X) / 2, b.Y}
		if math.Abs(b.X-a.X) < math.Abs(b.Y-a.Y) {
			m1, m2 = Punto{a.X, (a.Y + b.Y) / 2}, Punto{b.X, (a.Y + b.Y) / 2}
		}
		return Ruta{"M " + a.svg() + " L " + m1.svg() + " L " + m2.svg() + " L " + b.svg(), Remate{a, rumbo(m1, a)}, Remate{b, rumbo(m2, b)}}
	case "curved":
		da, db := de.salida(a, b), ha.salida(b, a)
		k := max(24, math.Hypot(b.X-a.X, b.Y-a.Y)*0.4)
		c1 := Punto{a.X + float64(da.X*k), a.Y + float64(da.Y*k)}
		c2 := Punto{b.X + float64(db.X*k), b.Y + float64(db.Y*k)}
		return Ruta{"M " + a.svg() + " C " + c1.svg() + " " + c2.svg() + " " + b.svg(), Remate{a, rumbo(c1, a)}, Remate{b, rumbo(c2, b)}}
	}
	return Ruta{"M " + a.svg() + " L " + b.svg(), Remate{a, rumbo(b, a)}, Remate{b, rumbo(a, b)}}
}

// flecha es una punta de dos barbas en p apuntando al ángulo.
func flecha(p Punto, angulo, tam float64) string {
	const abre = math.Pi / 7
	barba := func(g float64) string {
		s, c := math.Sincos(g)
		return Punto{p.X - float64(tam*c), p.Y - float64(tam*s)}.svg()
	}
	return "M " + barba(angulo-abre) + " L " + p.svg() + " L " + barba(angulo+abre)
}
