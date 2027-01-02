// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package marco es la caja de una imagen puesta sobre una foto: dónde cae y qué le pasa cuando
// se tira de una de sus asas. La usan el motor, para pintarla, y el editor nativo.
//
// El navegador hace lo mismo en `apps/frontend/apps/photos/src/editor/marcoDeImagen.ts`, y los dos pasan
// los casos de `testdata/marco.json`.
package marco

import (
	"image"
	"maps"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Punto son dos coordenadas, en píxeles.
type Punto [2]float64

// Caja es dónde cae una imagen: su centro y lo que ocupa, en píxeles, y cómo está girada e
// inclinada.
type Caja struct {
	CX, CY, W, H  float64
	Sen, Cos, Tan float64
}

func oUno(q map[string]float64, p string) float64 {
	if v, hay := q[p]; hay {
		return v
	}
	return 1
}

// De es la de una capa de [model.PasoImagen], en una foto de w×h; la imagen mide sw×sh.
func De(q map[string]float64, w, h, sw, sh float64) Caja {
	c := Caja{CX: q["x"] * w, CY: q["y"] * h, W: q["ancho"] * max(w, h)}
	c.H = c.W * sh / sw * oUno(q, "estirar")
	c.Sen, c.Cos = math.Sincos(q["angulo"] * math.Pi / 180)
	c.Tan = math.Tan(q["inclinar"] * math.Pi / 180)
	return c
}

// En es un punto de la caja, desde su centro y en píxeles suyos, en la foto.
func (c Caja) En(u, v float64) Punto {
	u += c.Tan * v
	return Punto{c.CX + u*c.Cos - v*c.Sen, c.CY + u*c.Sen + v*c.Cos}
}

// Dentro es el camino de vuelta.
func (c Caja) Dentro(p Punto) (u, v float64) {
	dx, dy := p[0]-c.CX, p[1]-c.CY
	u, v = dx*c.Cos+dy*c.Sen, dy*c.Cos-dx*c.Sen
	return u - c.Tan*v, v
}

// Asa es una de las ocho, por su lado: {1, 1} es la esquina de abajo a la derecha y {1, 0} la
// mitad del lado derecho.
type Asa [2]int

// Asas son todas, en el orden en el que se dan vueltas a la caja.
var Asas = [...]Asa{{-1, -1}, {0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}}

// Donde es dónde está un asa.
func (c Caja) Donde(a Asa) Punto {
	return c.En(float64(a[0])*c.W/2, float64(a[1])*c.H/2)
}

// Redondeado deja seis decimales, que son los que distinguen una receta de otra: en la foto más grande,
// una centésima de píxel. Con menos, lo que se pega a una guía no se queda en ella.
func Redondeado(v float64) float64 { return math.Floor(v*1e6+0.5) / 1e6 }

// Limites es entre qué dos valores va un parámetro.
type Limites func(p string) [2]float64

func (de Limites) dentro(p string, v float64) float64 {
	l := de(p)
	return Redondeado(min(l[1], max(l[0], v)))
}

func dentroDe(p string, v float64) float64 { return Limites(model.LimiteDeImagen).dentro(p, v) }

// ConAsa son los parámetros con un asa llevada a ese punto; el lado o la esquina de enfrente no
// se mueve. Una esquina guarda la proporción, y `libre` no.
func ConAsa(q map[string]float64, w, h, sw, sh float64, a Asa, hasta Punto, libre bool) map[string]float64 {
	return ConAsaDe(model.LimiteDeImagen, q, w, h, sw, sh, a, hasta, libre)
}

// ConAsaDe es lo mismo para lo que no es una imagen, con sus propios límites.
func ConAsaDe(de Limites, q map[string]float64, w, h, sw, sh float64, a Asa, hasta Punto, libre bool) map[string]float64 {
	c := De(q, w, h, sw, sh)
	i, j := float64(a[0]), float64(a[1])
	fijo, enfrente := c, c.Donde(Asa{-a[0], -a[1]})
	fijo.CX, fijo.CY = enfrente[0], enfrente[1]
	u, v := fijo.Dentro(hasta)
	nw, nh := c.W, c.H
	conProporcion := i != 0 && j != 0 && !libre
	switch {
	case conProporcion:
		nw *= max(0, (u*i*c.W+v*j*c.H)/(c.W*c.W+c.H*c.H))
	case i == 0:
		nh = max(0, v*j)
	case j == 0:
		nw = max(0, u*i)
	default:
		nw, nh = max(0, u*i), max(0, v*j)
	}
	largo := max(w, h)
	sale := maps.Clone(q)
	sale["ancho"] = de.dentro("ancho", nw/largo)
	nw = sale["ancho"] * largo
	if !conProporcion {
		sale["estirar"] = de.dentro("estirar", nh*sw/(nw*sh))
	}
	nh = nw * sh / sw * oUno(sale, "estirar")
	centro := fijo.En(i*nw/2, j*nh/2)
	sale["x"], sale["y"] = de.dentro("x", centro[0]/w), de.dentro("y", centro[1]/h)
	return sale
}

// ConGiro son los parámetros con el asa de girar, que sale por arriba, llevada a ese punto; con
// `recto`, de quince en quince grados.
func ConGiro(q map[string]float64, w, h float64, hasta Punto, recto bool) map[string]float64 {
	grados := math.Atan2(hasta[1]-q["y"]*h, hasta[0]-q["x"]*w)*180/math.Pi + 90
	if recto {
		grados = 15 * math.Floor(grados/15+0.5)
	}
	if grados > 180 {
		grados -= 360
	}
	sale := maps.Clone(q)
	sale["angulo"] = dentroDe("angulo", grados)
	return sale
}

// Pieza es lo que ocupa un trozo de la foto, en píxeles suyos: su centro y lo que mide.
type Pieza struct{ CX, CY, W, H float64 }

// PiezaDe es lo que ocupa lo cogido, en una foto de w×h; falso si no coge nada.
func PiezaDe(coge *image.Alpha, w, h float64) (Pieza, bool) {
	b := coge.Rect
	var caja image.Rectangle
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if coge.AlphaAt(x, y).A >= 8 {
				caja = caja.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if caja.Empty() {
		return Pieza{}, false
	}
	kx, ky := w/float64(b.Dx()), h/float64(b.Dy())
	return Pieza{
		CX: float64(caja.Min.X+caja.Max.X-2*b.Min.X) / 2 * kx,
		CY: float64(caja.Min.Y+caja.Max.Y-2*b.Min.Y) / 2 * ky,
		W:  float64(caja.Dx()) * kx,
		H:  float64(caja.Dy()) * ky,
	}, true
}

// centroDePieza es a dónde va el centro de una pieza, desde el de la caja que lleva la foto entera.
func centroDePieza(q map[string]float64, c Caja, w, h float64, z Pieza) Punto {
	u, v := (z.CX-w/2)*c.W/w, (z.CY-h/2)*c.H/h
	if q["espejoh"] != 0 {
		u = -u
	}
	if q["espejov"] != 0 {
		v = -v
	}
	return c.En(u, v)
}

// APieza son los parámetros de la pieza que se ve de una copia, en una foto de w×h. Una copia se
// coloca moviendo la foto entera; quien la edita maneja solo la pieza, que así gira y crece
// alrededor de su centro. [DePieza] es el camino de vuelta.
func APieza(q map[string]float64, w, h float64, z Pieza) map[string]float64 {
	p := centroDePieza(q, De(q, w, h, w, h), w, h, z)
	sale := maps.Clone(q)
	sale["x"], sale["y"], sale["ancho"] = p[0]/w, p[1]/h, z.W*q["ancho"]/w
	return sale
}

// DePieza son los de la copia, con los de su pieza.
func DePieza(q map[string]float64, w, h float64, z Pieza) map[string]float64 {
	sale := maps.Clone(q)
	sale["ancho"] = dentroDe("ancho", q["ancho"]*w/z.W)
	sale["x"], sale["y"] = 0, 0
	p := centroDePieza(q, De(sale, w, h, w, h), w, h, z)
	sale["x"], sale["y"] = dentroDe("x", q["x"]-p[0]/w), dentroDe("y", q["y"]-p[1]/h)
	return sale
}

// Ajustada son los parámetros con la imagen derecha y en el centro: con `llena`, tapando toda la
// foto; si no, entera y ocupando `parte` de ella.
func Ajustada(q map[string]float64, w, h, sw, sh, parte float64, llena bool) map[string]float64 {
	k := parte * min(w/sw, h/sh)
	if llena {
		k = parte * max(w/sw, h/sh)
	}
	sale := maps.Clone(q)
	if sale == nil {
		sale = map[string]float64{}
	}
	delete(sale, "angulo")
	delete(sale, "inclinar")
	delete(sale, "estirar")
	sale["x"], sale["y"], sale["ancho"] = 0.5, 0.5, dentroDe("ancho", k*sw/max(w, h))
	return sale
}
