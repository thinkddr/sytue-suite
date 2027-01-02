// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package trazo pinta lo que se dibuja a mano: líneas de puntas redondas, de un grosor o de uno
// en cada punto, y qué grosor sale de lo que se aprieta un lápiz. Lo usan el editor de Sytue Photos
// y los dibujos de Notepads.
package trazo

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/vector"
)

const (
	// aprietaDelTodo es con qué parte de lo que mide el lápiz se llega al ancho entero: escribiendo
	// se aprieta entre una quinta parte y la mitad, y llegar al tope cansa. curvaDePresion hace que
	// apretando poco también se note la diferencia, y masFino es lo más fino que queda.
	aprietaDelTodo = 0.6
	curvaDePresion = 0.6
	masFino        = 0.1
)

// Ancho es la parte del grosor que toca con esa presión, de 0 a 1; cero si no se sabe.
func Ancho(presion float32) float64 {
	if presion <= 0 {
		return 0
	}
	return max(masFino, min(1, math.Pow(float64(presion)/aprietaDelTodo, curvaDePresion)))
}

// Punto es uno de la imagen, en píxeles.
type Punto = [2]float32

// Pluma pinta en una imagen. Lo que se traza entre [Pluma.Empezar] y [Pluma.Rellenar] se pinta de
// una vez, así que con una tinta translúcida no se marca donde se cruza consigo mismo.
type Pluma struct {
	Img *image.RGBA
	Ras *vector.Rasterizer
}

// Nueva pinta en una imagen vacía de ese tamaño.
func Nueva(ancho, alto int) Pluma {
	return Pluma{Img: image.NewRGBA(image.Rect(0, 0, ancho, alto)), Ras: vector.NewRasterizer(ancho, alto)}
}

// Empezar olvida lo trazado.
func (p *Pluma) Empezar() { p.Ras.Reset(p.Img.Rect.Dx(), p.Img.Rect.Dy()) }

// Rellenar pinta lo trazado.
func (p *Pluma) Rellenar(tinta color.NRGBA) {
	p.Ras.Draw(p.Img, p.Img.Rect, image.NewUniform(tinta), image.Point{})
}

// Apretado traza una línea con otro radio en cada punto.
func (p *Pluma) Apretado(puntos []Punto, radios []float32) {
	if len(puntos) == 0 {
		return
	}
	z, rz := puntos[0], radios[0]
	for i, a := range puntos {
		p.Circulo(a, radios[i])
		p.cuna(z, a, rz, radios[i])
		z, rz = a, radios[i]
	}
}

// Tramo traza un segmento, sin puntas.
func (p *Pluma) Tramo(z, a Punto, r float32) { p.cuna(z, a, r, r) }

// cuna son los cuatro picos de un segmento, siempre en el mismo sentido: el relleno es por vueltas,
// y dos que se pisan suman en vez de taparse.
func (p *Pluma) cuna(z, a Punto, rz, ra float32) {
	dx, dy := a[0]-z[0], a[1]-z[1]
	largo := float32(math.Hypot(float64(dx), float64(dy)))
	if largo == 0 {
		return
	}
	nx, ny := -dy/largo, dx/largo
	p.Ras.MoveTo(z[0]+nx*rz, z[1]+ny*rz)
	p.Ras.LineTo(z[0]-nx*rz, z[1]-ny*rz)
	p.Ras.LineTo(a[0]-nx*ra, a[1]-ny*ra)
	p.Ras.LineTo(a[0]+nx*ra, a[1]+ny*ra)
	p.Ras.ClosePath()
}

// Circulo traza uno.
func (p *Pluma) Circulo(c Punto, r float32) {
	const lados = 24
	for i := range lados {
		sen, cos := math.Sincos(float64(i) / lados * 2 * math.Pi)
		x, y := c[0]+r*float32(cos), c[1]+r*float32(sen)
		if i == 0 {
			p.Ras.MoveTo(x, y)
		} else {
			p.Ras.LineTo(x, y)
		}
	}
	p.Ras.ClosePath()
}
