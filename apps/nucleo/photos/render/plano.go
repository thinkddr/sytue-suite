// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
)

// plano es una imagen de un solo valor por píxel, que cubre un trozo del marco y puede tener
// menos resolución que él: una silueta, una distancia, una altura.
type plano struct {
	w, h int
	v    []float32
	// caja es lo que cubre, en el marco.
	caja image.Rectangle
}

// ladoPlano es el lado largo mayor de un plano. Lo que se calcula en él es suave (una sombra)
// o se lee interpolando sin perder el borde (una distancia): a tamaño real, en una foto de
// 24 Mpx, serían cientos de megas.
const ladoPlano = 2048

func planoDe(caja image.Rectangle, lado int) *plano {
	w, h := max(1, caja.Dx()), max(1, caja.Dy())
	if k := float64(lado) / float64(max(w, h)); k < 1 {
		w, h = max(1, int(math.Round(float64(w)*k))), max(1, int(math.Round(float64(h)*k)))
	}
	return &plano{w: w, h: h, v: make([]float32, w*h), caja: caja}
}

func (p *plano) como() *plano {
	return &plano{w: p.w, h: p.h, v: make([]float32, len(p.v)), caja: p.caja}
}

// escala son los píxeles del plano por cada uno del marco.
func (p *plano) escala() float64 { return float64(p.w) / float64(max(1, p.caja.Dx())) }

// en lee el plano en un punto del marco, entre sus píxeles; fuera de él, el borde.
func (p *plano) en(x, y float64) float64 {
	x = (x-float64(p.caja.Min.X))*float64(p.w)/float64(p.caja.Dx()) - 0.5
	y = (y-float64(p.caja.Min.Y))*float64(p.h)/float64(p.caja.Dy()) - 0.5
	x, y = min(max(x, 0), float64(p.w-1)), min(max(y, 0), float64(p.h-1))
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, p.w-1), min(y0+1, p.h-1)
	fx, fy := x-float64(x0), y-float64(y0)
	a, b := float64(p.v[y0*p.w+x0]), float64(p.v[y0*p.w+x1])
	c, d := float64(p.v[y1*p.w+x0]), float64(p.v[y1*p.w+x1])
	arriba, abajo := a+(b-a)*fx, c+(d-c)*fx
	return arriba + (abajo-arriba)*fy
}

// centro es el punto del marco en el que cae el centro de un píxel del plano.
func (p *plano) centro(i, j int) (float64, float64) {
	return float64(p.caja.Min.X) + (float64(i)+0.5)*float64(p.caja.Dx())/float64(p.w),
		float64(p.caja.Min.Y) + (float64(j)+0.5)*float64(p.caja.Dy())/float64(p.h)
}

func (p *plano) llenar(f func(i, j int) float64) *plano {
	porFilas(p.h, func(j int) {
		for i := range p.w {
			p.v[j*p.w+i] = float32(f(i, j))
		}
	})
	return p
}

// mediaDe hace un plano con la media de lo que `valor` da en los píxeles de una imagen que
// caen en cada uno de los suyos.
func mediaDe(m *image.NRGBA, caja image.Rectangle, lado int, valor func(pix []uint8) float64) *plano {
	p := planoDe(caja, lado)
	return p.llenar(func(i, j int) float64 {
		x0, x1 := caja.Min.X+i*caja.Dx()/p.w, caja.Min.X+max(i*caja.Dx()/p.w+1, (i+1)*caja.Dx()/p.w)
		y0, y1 := caja.Min.Y+j*caja.Dy()/p.h, caja.Min.Y+max(j*caja.Dy()/p.h+1, (j+1)*caja.Dy()/p.h)
		r := image.Rect(x0, y0, x1, y1).Intersect(m.Rect)
		s := 0.0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				s += valor(m.Pix[m.PixOffset(x, y):][:4])
			}
		}
		return s / float64((x1-x0)*(y1-y0))
	})
}

// desenfocado es el plano con un desenfoque gaussiano de `sigma` píxeles del MARCO.
func (p *plano) desenfocado(sigma float64) *plano {
	sigma *= p.escala()
	if sigma < 0.05 {
		return p
	}
	m := p.como()
	porFilas(p.h, func(j int) {
		lin := make([]float64, p.w)
		for i := range lin {
			lin[i] = float64(p.v[j*p.w+i])
		}
		for i, v := range desenfocarLinea(lin, p.w, 1, sigma) {
			m.v[j*p.w+i] = float32(v)
		}
	})
	porFilas(p.w, func(i int) {
		lin := make([]float64, p.h)
		for j := range lin {
			lin[j] = float64(m.v[j*p.w+i])
		}
		for j, v := range desenfocarLinea(lin, p.h, 1, sigma) {
			m.v[j*p.w+i] = float32(v)
		}
	})
	return m
}

// distancias convierte una silueta (0..1) en lo lejos que queda su borde, en píxeles del
// marco: fuera, positivas. El borde a medias afina la distancia por debajo del píxel.
func (p *plano) distancias() *plano {
	fuera, dentro := p.como(), p.como()
	for i, a := range p.v {
		switch {
		case a >= 1:
			fuera.v[i], dentro.v[i] = 0, lejisimos
		case a <= 0:
			fuera.v[i], dentro.v[i] = lejisimos, 0
		default:
			d := 0.5 - a
			fuera.v[i], dentro.v[i] = max(0, d)*max(0, d), max(0, -d)*max(0, -d)
		}
	}
	fuera.transformar()
	dentro.transformar()
	k := 1 / p.escala()
	for i := range fuera.v {
		fuera.v[i] = float32((math.Sqrt(float64(fuera.v[i])) - math.Sqrt(float64(dentro.v[i]))) * k)
	}
	return fuera
}

const lejisimos = 1e12

// transformar es la transformada de distancias al cuadrado de Felzenszwalb y Huttenlocher: la
// envolvente inferior de una parábola por muestra, por columnas y por filas.
func (p *plano) transformar() {
	porFilas(p.w, func(i int) { envolvente(p.v[i:], p.h, p.w) })
	porFilas(p.h, func(j int) { envolvente(p.v[j*p.w:], p.w, 1) })
}

func envolvente(v []float32, n, salto int) {
	f, z, s := make([]float64, n), make([]float64, n+1), make([]int, n)
	for i := range f {
		f[i] = float64(v[i*salto])
	}
	k := 0
	z[0], z[1] = math.Inf(-1), math.Inf(1)
	corte := func(q, r int) float64 {
		return (f[q] - f[r] + float64(q*q-r*r)) / float64(2*(q-r))
	}
	for q := 1; q < n; q++ {
		c := corte(q, s[k])
		for c <= z[k] {
			k--
			c = corte(q, s[k])
		}
		k++
		s[k], z[k], z[k+1] = q, c, math.Inf(1)
	}
	k = 0
	for q := range n {
		for z[k+1] < float64(q) {
			k++
		}
		d := float64(q - s[k])
		v[q*salto] = float32(f[s[k]] + d*d)
	}
}
