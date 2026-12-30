// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"math"
	"strconv"
	"strings"
)

// distSegmento es la distancia de p al segmento a–b.
func distSegmento(p, a, b Punto) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 != 0 {
		t = max(0, min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l2))
	}
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}

func distPolilinea(p Punto, pts []Punto) float64 {
	d := math.Inf(1)
	if len(pts) == 1 {
		return math.Hypot(p.X-pts[0].X, p.Y-pts[0].Y)
	}
	for i := 0; i+1 < len(pts); i++ {
		d = min(d, distSegmento(p, pts[i], pts[i+1]))
	}
	return d
}

func dentroDe(p Punto, pts []Punto) bool {
	dentro := false
	for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
		a, b := pts[i], pts[j]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			dentro = !dentro
		}
	}
	return dentro
}

// puntosDeRuta es el trazado de un conector como polilínea; la curva se muestrea.
func puntosDeRuta(d string) []Punto {
	var out []Punto
	var nums []float64
	orden := ""
	cerrar := func() {
		if orden == "C" && len(nums) == 6 && len(out) > 0 {
			a, b, c, e := out[len(out)-1], Punto{nums[0], nums[1]}, Punto{nums[2], nums[3]}, Punto{nums[4], nums[5]}
			for k := 1; k <= 16; k++ {
				s := float64(k) / 16
				u := 1 - s
				f := func(a, b, c, e float64) float64 { return u*u*u*a + 3*u*u*s*b + 3*u*s*s*c + s*s*s*e }
				out = append(out, Punto{f(a.X, b.X, c.X, e.X), f(a.Y, b.Y, c.Y, e.Y)})
			}
		} else {
			out = append(out, paresDe(nums)...)
		}
		nums = nums[:0]
	}
	for _, t := range strings.Fields(d) {
		if v, err := strconv.ParseFloat(t, 64); err == nil {
			nums = append(nums, v)
			continue
		}
		cerrar()
		orden = t
	}
	cerrar()
	return out
}

func (e *Escena) toca(n *Nodo, p Punto, tol float64) bool {
	grueso := n.GrosorTrazo()/2 + tol
	switch n.Tipo {
	case Linea:
		return distSegmento(p, Punto{n.X1, n.Y1}, Punto{n.X2, n.Y2}) <= grueso
	case Trazo:
		return distPolilinea(p, paresDe(n.Puntos)) <= grueso
	case Conector:
		return distPolilinea(p, puntosDeRuta(RutaDe(e, n).D)) <= grueso
	default: // los que llevan caja, más abajo
	}
	inv, ok := MatrizDe(n).Invertir()
	if !ok {
		return false
	}
	q := inv.Aplicar(p)
	switch {
	case n.Tipo == Grupo:
		for i := len(n.Hijos) - 1; i >= 0; i-- {
			if e.toca(n.Hijos[i], q, tol) {
				return true
			}
		}
		return false
	case n.Forma == "ellipse":
		x, y := (q.X-n.W/2)/(n.W/2+tol), (q.Y-n.H/2)/(n.H/2+tol)
		return x*x+y*y <= 1
	}
	if poli := Poligono(n.Forma, n.W, n.H); poli != nil {
		return dentroDe(q, poli) || distPolilinea(q, append(poli, poli[0])) <= tol
	}
	if cuerpo, _, ok := TrazadoDeForma(n.Forma, n.W, n.H); ok && cuerpo != "" {
		return dentroDeForma(q, cuerpo, tol)
	}
	return q.X >= -tol && q.X <= n.W+tol && q.Y >= -tol && q.Y <= n.H+tol
}

// Golpear es el nodo de primer nivel más alto bajo p, con `tol` unidades de margen, y su
// capa; nil si no hay. Un clic en un hijo de un grupo da el grupo. Las capas ocultas y las
// bloqueadas no cuentan.
func Golpear(e *Escena, p Punto, tol float64) (*Nodo, *Capa) {
	for i := len(e.Capas) - 1; i >= 0; i-- {
		c := e.Capas[i]
		if !c.Visible || c.Bloqueada {
			continue
		}
		for j := len(c.Nodos) - 1; j >= 0; j-- {
			if e.toca(c.Nodos[j], p, tol) {
				return c.Nodos[j], c
			}
		}
	}
	return nil, nil
}

// EnRect son los nodos de primer nivel que toca el marco, de las capas visibles y sin
// bloquear.
func EnRect(e *Escena, r Rect) []string {
	var out []string
	for _, c := range e.Capas {
		if !c.Visible || c.Bloqueada {
			continue
		}
		for _, n := range c.Nodos {
			b, ok := CajaMundo(e, n.ID)
			if ok && b.X <= r.X+r.W && b.X+b.W >= r.X && b.Y <= r.Y+r.H && b.Y+b.H >= r.Y {
				out = append(out, n.ID)
			}
		}
	}
	return out
}

// Limpiar simplifica un trazo a mano alzada: quita los puntos casi iguales al anterior y los
// que no se apartan de la recta entre sus vecinos (Ramer–Douglas–Peucker). Conserva el
// primero y donde se soltó; un toque es un punto.
func Limpiar(puntos []float64) []float64 {
	const minimo, tolerancia = 0.5, 0.8
	var pts []Punto
	var ultimo Punto
	descartado := false
	for _, p := range paresDe(puntos) {
		if math.IsNaN(p.X-p.X) || math.IsNaN(p.Y-p.Y) { // NaN o infinito
			continue
		}
		if n := len(pts); n > 0 && math.Hypot(p.X-pts[n-1].X, p.Y-pts[n-1].Y) < minimo {
			ultimo, descartado = p, true
			continue
		}
		descartado = false
		pts = append(pts, p)
	}
	if n := len(pts); descartado && n > 1 {
		pts[n-1] = ultimo
	}
	guardar := make([]bool, len(pts))
	if n := len(pts); n > 0 {
		guardar[0], guardar[n-1] = true, true
	}
	pila := [][2]int{{0, len(pts) - 1}}
	for len(pila) > 0 {
		a, b := pila[len(pila)-1][0], pila[len(pila)-1][1]
		pila = pila[:len(pila)-1]
		lejos, idx := 0.0, -1
		for i := a + 1; i < b; i++ {
			if d := distSegmento(pts[i], pts[a], pts[b]); d > lejos {
				lejos, idx = d, i
			}
		}
		if idx >= 0 && lejos > tolerancia {
			guardar[idx] = true
			pila = append(pila, [2]int{a, idx}, [2]int{idx, b})
		}
	}
	var out []float64
	for i, p := range pts {
		if guardar[i] {
			out = append(out, a1(p.X), a1(p.Y))
		}
	}
	return out
}
