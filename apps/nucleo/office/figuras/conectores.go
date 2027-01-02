// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package figuras

import (
	"fmt"
	"math"
	"strings"
)

// Los conectores de una diapositiva: `slides/connector.ts` (el trazado, puro) y
// `ConnectorLayer` (una capa SVG del tamaño del escenario ENCIMA de las cajas). Se
// recalculan al pintar desde la posición actual de las cajas ancladas.

// AnchoEscenario es el ancho del escenario de una diapositiva, en px: las cajas se miden en %
// de él.
const AnchoEscenario = 960

// Conector es `SlideConnector`.
type Conector struct {
	ID          string  `json:"id"`
	Trazado     string  `json:"kind"`
	Desde       Extremo `json:"from"`
	Hasta       Extremo `json:"to"`
	PuntaInicio *bool   `json:"startArrow,omitempty"`
	PuntaFin    *bool   `json:"endArrow,omitempty"`
	Trazo       string  `json:"stroke,omitempty"`
	// Grosor y Raya, como los de una forma.
	Grosor *float64 `json:"strokeWidth,omitempty"`
	Raya   string   `json:"dash,omitempty"`
}

// Extremo es `ConnectorEnd`: anclado a una caja o punto libre en % del lienzo.
type Extremo struct {
	Caja    string   `json:"boxId,omitempty"`
	Anclaje string   `json:"anchor,omitempty"`
	X       *float64 `json:"x,omitempty"`
	Y       *float64 `json:"y,omitempty"`
}

// Rect es `CRect`: una caja, en px del escenario.
type Rect struct{ X, Y, W, H float64 }

func (r Rect) centro() Punto { return Punto{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// RectDe es la caja que mide esos % en un escenario de `sh` px de alto.
func RectDe(x, y, w, h, sh float64) Rect {
	return Rect{x / 100 * AnchoEscenario, y / 100 * sh, w / 100 * AnchoEscenario, h / 100 * sh}
}

// extremoC es `ConnEnd`: anclado a un rectángulo por un lado, o punto libre.
type extremoC struct {
	rect    *Rect
	anclaje string
	punto   Punto
}

func (e extremoC) objetivo() Punto {
	if e.rect != nil {
		return e.rect.centro()
	}
	return e.punto
}

// Remate es `EndCap`: dónde acaba el trazado y hacia dónde apunta.
type Remate struct{ X, Y, Ang float64 }

// Ruta es `ConnectorRoute`, y `Puntos` el trazado como polilínea (la curva, en
// tramos) para saber si una pulsación cae encima.
type Ruta struct {
	D             string
	Inicio, Final Remate
	Puntos        []Punto
}

func angulo(de, a Punto) float64 { return math.Atan2(a.Y-de.Y, a.X-de.X) }

// salidaRayo es `rayExit`: dónde corta el borde el rayo del centro hacia `a`.
func salidaRayo(r Rect, a Punto) Punto {
	c := r.centro()
	dx, dy := a.X-c.X, a.Y-c.Y
	if dx == 0 && dy == 0 {
		return Punto{X: r.X + r.W, Y: c.Y}
	}
	tx, ty := math.Inf(1), math.Inf(1)
	if dx != 0 {
		tx = r.W / 2 / math.Abs(dx)
	}
	if dy != 0 {
		ty = r.H / 2 / math.Abs(dy)
	}
	t := min(tx, ty)
	return Punto{X: c.X + dx*t, Y: c.Y + dy*t}
}

func mitadLado(r Rect, lado string) Punto {
	switch lado {
	case "top":
		return Punto{X: r.X + r.W/2, Y: r.Y}
	case "bottom":
		return Punto{X: r.X + r.W/2, Y: r.Y + r.H}
	case "left":
		return Punto{X: r.X, Y: r.Y + r.H/2}
	case "right":
		return Punto{X: r.X + r.W, Y: r.Y + r.H/2}
	}
	return r.centro()
}

// puntoAnclaje es `anchorPoint`.
func puntoAnclaje(e extremoC, a Punto) Punto {
	if e.rect == nil {
		return e.punto
	}
	if e.anclaje == "" || e.anclaje == "auto" {
		return salidaRayo(*e.rect, a)
	}
	return mitadLado(*e.rect, e.anclaje)
}

// dirSalida es `outDir`: perpendicular al borde de la forma, o hacia el otro extremo.
func dirSalida(e extremoC, en, a Punto) Punto {
	if r := e.rect; r != nil {
		switch {
		case math.Abs(en.X-r.X) < 0.5:
			return Punto{X: -1, Y: 0}
		case math.Abs(en.X-(r.X+r.W)) < 0.5:
			return Punto{X: 1, Y: 0}
		case math.Abs(en.Y-r.Y) < 0.5:
			return Punto{X: 0, Y: -1}
		case math.Abs(en.Y-(r.Y+r.H)) < 0.5:
			return Punto{X: 0, Y: 1}
		}
	}
	dx, dy := a.X-en.X, a.Y-en.Y
	l := math.Hypot(dx, dy)
	if l == 0 {
		l = 1
	}
	return Punto{X: dx / l, Y: dy / l}
}

// rutaConector es `connectorRoute`.
func rutaConector(desde, hasta extremoC, tipo string) Ruta {
	a := puntoAnclaje(desde, hasta.objetivo())
	b := puntoAnclaje(hasta, desde.objetivo())
	switch tipo {
	case "elbow":
		var m1, m2 Punto
		if math.Abs(b.X-a.X) >= math.Abs(b.Y-a.Y) {
			mx := (a.X + b.X) / 2
			m1, m2 = Punto{X: mx, Y: a.Y}, Punto{X: mx, Y: b.Y}
		} else {
			my := (a.Y + b.Y) / 2
			m1, m2 = Punto{X: a.X, Y: my}, Punto{X: b.X, Y: my}
		}
		return Ruta{
			D: fmt.Sprintf("M %s %s L %s %s L %s %s L %s %s",
				N2(a.X), N2(a.Y), N2(m1.X), N2(m1.Y), N2(m2.X), N2(m2.Y), N2(b.X), N2(b.Y)),
			Inicio: Remate{a.X, a.Y, angulo(m1, a)}, Final: Remate{b.X, b.Y, angulo(m2, b)},
			Puntos: []Punto{a, m1, m2, b},
		}
	case "curved":
		da, db := dirSalida(desde, a, b), dirSalida(hasta, b, a)
		k := max(24, math.Hypot(b.X-a.X, b.Y-a.Y)*0.4)
		c1, c2 := Punto{X: a.X + da.X*k, Y: a.Y + da.Y*k}, Punto{X: b.X + db.X*k, Y: b.Y + db.Y*k}
		const tramos = 24
		pts := make([]Punto, 0, tramos+1)
		for i := range tramos + 1 {
			t := float64(i) / tramos
			u := 1 - t
			pts = append(pts, Punto{
				X: u*u*u*a.X + 3*u*u*t*c1.X + 3*u*t*t*c2.X + t*t*t*b.X,
				Y: u*u*u*a.Y + 3*u*u*t*c1.Y + 3*u*t*t*c2.Y + t*t*t*b.Y,
			})
		}
		return Ruta{
			D: fmt.Sprintf("M %s %s C %s %s %s %s %s %s",
				N2(a.X), N2(a.Y), N2(c1.X), N2(c1.Y), N2(c2.X), N2(c2.Y), N2(b.X), N2(b.Y)),
			Inicio: Remate{a.X, a.Y, angulo(c1, a)}, Final: Remate{b.X, b.Y, angulo(c2, b)},
			Puntos: pts,
		}
	}
	return Ruta{
		D:      fmt.Sprintf("M %s %s L %s %s", N2(a.X), N2(a.Y), N2(b.X), N2(b.Y)),
		Inicio: Remate{a.X, a.Y, angulo(b, a)}, Final: Remate{b.X, b.Y, angulo(a, b)},
		Puntos: []Punto{a, b},
	}
}

// Distancia es la de `p` a la polilínea, en px del escenario.
func Distancia(p Punto, pts []Punto) float64 {
	mejor := math.Inf(1)
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		dx, dy := b.X-a.X, b.Y-a.Y
		t := 0.0
		if l := dx*dx + dy*dy; l > 0 {
			t = min(max(((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l, 0), 1)
		}
		mejor = min(mejor, math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy)))
	}
	return mejor
}

// ConectorTrazado es un conector con su trazado resuelto.
type ConectorTrazado struct {
	Conector
	Ruta Ruta
}

// Trazar resuelve los extremos contra las cajas (por su id, en px de un escenario de `sh` de
// alto) y traza cada conector; el que ha perdido su caja no está, como no se pinta.
func Trazar(con []Conector, cajas map[string]Rect, sh float64) []ConectorTrazado {
	extremo := func(e Extremo) (extremoC, bool) {
		if e.Caja != "" {
			r, ok := cajas[e.Caja]
			return extremoC{rect: &r, anclaje: e.Anclaje}, ok
		}
		var x, y float64
		if e.X != nil {
			x = *e.X
		}
		if e.Y != nil {
			y = *e.Y
		}
		return extremoC{punto: Punto{X: x / 100 * AnchoEscenario, Y: y / 100 * sh}}, true
	}
	fuera := make([]ConectorTrazado, 0, len(con))
	for _, c := range con {
		desde, ok1 := extremo(c.Desde)
		hasta, ok2 := extremo(c.Hasta)
		if ok1 && ok2 {
			fuera = append(fuera, ConectorTrazado{c, rutaConector(desde, hasta, c.Trazado)})
		}
	}
	return fuera
}

// Holgura es la mitad del trazo invisible que agranda la zona de clic: de 14, o lo
// que mida el conector si es más grueso.
func (c *Conector) Holgura() float64 { return max(14, GrosorDe(c.Grosor, 2)) / 2 }

// puntaConector es el largo de las barbas de una punta con el grosor de serie.
const puntaConector = 9.0

// puntaFlecha es `arrowHead`: las dos barbas de `tam` px en (x, y) apuntando a `ang`.
func puntaFlecha(r Remate, tam float64) string {
	const abre = math.Pi / 7
	return fmt.Sprintf("M %s %s L %s %s L %s %s",
		N2(r.X-tam*math.Cos(r.Ang-abre)), N2(r.Y-tam*math.Sin(r.Ang-abre)), N2(r.X), N2(r.Y),
		N2(r.X-tam*math.Cos(r.Ang+abre)), N2(r.Y-tam*math.Sin(r.Ang+abre)))
}

// SVGConectores es `ConnectorLayer`: la capa del tamaño del escenario con cada conector,
// sus puntas y el trazo en su color o en la tinta de la diapositiva, y bajo el
// `elegido` el halo del acento al 30 %, 5 más ancho que el trazo. nil si no hay ninguno.
func SVGConectores(con []ConectorTrazado, sh float64, tinta, elegido, acento string) []byte {
	if len(con) == 0 {
		return nil
	}
	var b strings.Builder
	CabeceraSVG(&b, AnchoEscenario, sh)
	for _, c := range con {
		grosor := GrosorDe(c.Grosor, 2)
		if elegido != "" && c.ID == elegido {
			fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="%s" stroke-opacity="0.3" stroke-width="%s"`+
				` stroke-linecap="round" stroke-linejoin="round"/>`, c.Ruta.D, acento, N2(grosor+5))
		}
		color := ColorSVG(c.Trazo, tinta)
		linea := func(d, raya string) {
			fmt.Fprintf(&b, `<path d="%s" fill="none" %s stroke-linecap="%s" stroke-linejoin="round"/>`,
				d, TrazoSVG(color, grosor, raya), Cabo(raya))
		}
		punta := puntaConector * max(1, grosor/2)
		linea(c.Ruta.D, c.Raya)
		if c.PuntaInicio != nil && *c.PuntaInicio {
			linea(puntaFlecha(c.Ruta.Inicio, punta), "")
		}
		if c.PuntaFin != nil && *c.PuntaFin {
			linea(puntaFlecha(c.Ruta.Final, punta), "")
		}
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}
