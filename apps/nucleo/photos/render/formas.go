// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"sync"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/puntas"
)

// forma es el dibujo de una punta, con sus tamaños: del suyo a un píxel, cada uno la mitad del
// anterior. Posarla en pequeño leyendo la grande serían motas que bailan de un toque a otro.
type forma struct {
	color   bool
	niveles []nivel
	// ax y ay son la parte del cuadrado de la punta que ocupa: el lado largo, entero.
	ax, ay float64
}

// nivel es un tamaño. El color va multiplicado por lo que tapa.
type nivel struct {
	w, h  int
	tapa  []float32
	pinta [][3]float32
}

// deSerie son las que se dibujan solas, que se usan una y otra vez.
var deSerie sync.Map

func huellaDe(d domain.Dibujo) *forma {
	if d.Serie == "" {
		return nuevaForma(d)
	}
	if ya, _ := deSerie.Load(d.Serie); ya != nil {
		if f, es := ya.(*forma); es {
			return f
		}
	}
	suyo, hay := puntas.Serie(d.Serie)
	f := nuevaForma(suyo)
	if hay {
		deSerie.Store(d.Serie, f) // una que no se conoce no se guarda: el nombre lo pone cualquiera
	}
	return f
}

func nuevaForma(d domain.Dibujo) *forma {
	largo := float64(max(d.Ancho, d.Alto))
	f := &forma{color: d.Color, ax: float64(d.Ancho) / largo, ay: float64(d.Alto) / largo}
	n := nivel{w: d.Ancho, h: d.Alto, tapa: make([]float32, d.Ancho*d.Alto)}
	if d.Color {
		n.pinta = make([][3]float32, len(n.tapa))
	}
	for i := range n.tapa {
		c := d.En(i%d.Ancho, i/d.Ancho)
		n.tapa[i] = float32(c[3])
		if d.Color {
			n.pinta[i] = [3]float32{float32(c[0] * c[3]), float32(c[1] * c[3]), float32(c[2] * c[3])}
		}
	}
	for f.niveles = append(f.niveles, n); max(n.w, n.h) > 1; f.niveles = append(f.niveles, n) {
		n = n.mitad()
	}
	return f
}

func (n nivel) mitad() nivel {
	m := nivel{w: (n.w + 1) / 2, h: (n.h + 1) / 2}
	m.tapa = make([]float32, m.w*m.h)
	if n.pinta != nil {
		m.pinta = make([][3]float32, len(m.tapa))
	}
	for i := range m.tapa {
		for k := range 4 {
			x, y := 2*(i%m.w)+k%2, 2*(i/m.w)+k/2
			if x >= n.w || y >= n.h {
				continue
			}
			o := y*n.w + x
			m.tapa[i] += n.tapa[o] / 4
			if n.pinta != nil {
				for j := range 3 {
					m.pinta[i][j] += n.pinta[o][j] / 4
				}
			}
		}
	}
	return m
}

// nivelDe es el que tiene al menos tantos píxeles como la punta de ese radio.
func (f *forma) nivelDe(r float64) *nivel {
	k := 0
	for k+1 < len(f.niveles) && float64(max(f.niveles[k+1].w, f.niveles[k+1].h)) >= 2*r {
		k++
	}
	return &f.niveles[k]
}

// en lee la forma en un punto de la punta, que va de -1 a 1. Fuera no hay nada.
func (f *forma) en(n *nivel, u, v float64) (tapa float32, color [3]float32) {
	x, y := (u/f.ax+1)/2*float64(n.w)-0.5, (v/f.ay+1)/2*float64(n.h)-0.5
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	if x0 < -1 || y0 < -1 || x0 >= n.w || y0 >= n.h {
		return 0, color
	}
	fx, fy := float32(x-float64(x0)), float32(y-float64(y0))
	for k := range 4 {
		i, j := x0+k%2, y0+k/2
		if i < 0 || j < 0 || i >= n.w || j >= n.h {
			continue
		}
		peso := fx
		if k%2 == 0 {
			peso = 1 - fx
		}
		if k/2 == 0 {
			peso *= 1 - fy
		} else {
			peso *= fy
		}
		o := j*n.w + i
		tapa += n.tapa[o] * peso
		if n.pinta != nil {
			for c := range color {
				color[c] += n.pinta[o][c] * peso
			}
		}
	}
	if n.pinta != nil && tapa > 0 {
		for c := range color {
			color[c] = min(1, color[c]/tapa)
		}
	}
	return tapa, color
}

// papel es lo que asoma por debajo de la pintura: un dibujo que se repite por toda la foto.
type papel struct {
	*nivel
	k     float64 // píxeles suyos por cada uno del plano
	reves bool
	// dónde empieza la foto en el plano: el papel no se mueve al agrandar el lienzo.
	x0, y0 float64
}

// ladoPapel es lo que mide una vez, en partes del lado largo, a su tamaño.
const ladoPapel = 0.125

func papelDe(d domain.Dibujo, escala float64, reves bool, m medio) *papel {
	f := huellaDe(d)
	mide := ladoPapel * escala * m.lado
	n := f.nivelDe(mide / 2)
	return &papel{nivel: n, k: float64(max(n.w, n.h)) / mide, reves: reves, x0: m.x0, y0: m.y0}
}

func (p *papel) en(x, y int) float32 {
	u, v := (float64(x)-p.x0+0.5)*p.k-0.5, (float64(y)-p.y0+0.5)*p.k-0.5
	x0, y0 := math.Floor(u), math.Floor(v)
	fx, fy := float32(u-x0), float32(v-y0)
	i, j := modulo(int(x0), p.w), modulo(int(y0), p.h)
	i1, j1 := modulo(i+1, p.w), modulo(j+1, p.h)
	arriba := p.tapa[j*p.w+i]*(1-fx) + p.tapa[j*p.w+i1]*fx
	abajo := p.tapa[j1*p.w+i]*(1-fx) + p.tapa[j1*p.w+i1]*fx
	t := arriba*(1-fy) + abajo*fy
	if p.reves {
		return 1 - t
	}
	return t
}

func modulo(a, b int) int { return ((a % b) + b) % b }

func (p *papel) quitar(tapa []float32, x, y int) {
	for k, t := range tapa {
		if t > 0 {
			tapa[k] = t * p.en(x+k, y)
		}
	}
}

func (p *papel) quitar16(tapa []uint16, x, y int) {
	for k, t := range tapa {
		if t > 0 {
			tapa[k] = uint16(float32(t)*p.en(x+k, y) + 0.5)
		}
	}
}

// recorte es dónde puede caer un toque que solo coge lo que se parece.
type recorte struct {
	image.Rectangle
	pasa []uint8
}

func (r *recorte) quitar(tapa []float32, x, y int) {
	if y < r.Min.Y || y >= r.Max.Y {
		clear(tapa)
		return
	}
	fila := r.pasa[(y-r.Min.Y)*r.Dx():][:r.Dx()]
	for k := range tapa {
		if i := x + k - r.Min.X; i >= 0 && i < len(fila) {
			tapa[k] *= float32(fila[i]) / 255
		} else {
			tapa[k] = 0
		}
	}
}
