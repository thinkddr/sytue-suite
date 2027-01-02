// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package dibujo es lo que se dibuja a mano en una nota: una hoja blanca con trazos de bolígrafo y
// de rotulador.
//
// Se guarda como una imagen PNG más de la nota, que ve cualquiera (la web, lo exportado, una nota
// pública), con los trazos dentro en un trozo propio del fichero (png.go): así la app lo puede
// abrir otra vez y seguir. Las medidas son unidades de la hoja, que tiene [AnchoHoja] de ancho.
package dibujo

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"

	"golang.org/x/image/vector"

	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// AnchoHoja es el de una hoja nueva.
const AnchoHoja float32 = 1000

// fuerzaDelRotulador es lo que tapa: lo escrito se tiene que leer.
const fuerzaDelRotulador = 0.4

// Papel es el de la hoja, blanco también con el tema oscuro: la tinta se elige para él.
var Papel = color.NRGBA{R: 255, G: 255, B: 255, A: 255}

// Punto es uno de un trazo. Ancho es la parte del grosor que toca ahí, de 0 a 1.
type Punto struct{ X, Y, Ancho float32 }

// Trazo no se cambia una vez hecho: deshacer comparte los de antes.
type Trazo struct {
	Color     color.NRGBA
	Grosor    float32
	Rotulador bool
	Puntos    []Punto
}

// Dibujo es la hoja.
type Dibujo struct {
	Ancho, Alto float32
	Trazos      []Trazo
}

// Caja es lo que ocupa el trazo pintado: izquierda, arriba, derecha y abajo.
func (t Trazo) Caja() (x0, y0, x1, y1 float32) {
	if len(t.Puntos) == 0 {
		return 0, 0, 0, 0
	}
	x0, y0, x1, y1 = math.MaxFloat32, math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32
	for _, p := range t.Puntos {
		x0, y0, x1, y1 = min(x0, p.X), min(y0, p.Y), max(x1, p.X), max(y1, p.Y)
	}
	r := t.Grosor / 2
	return x0 - r, y0 - r, x1 + r, y1 + r
}

// Toca dice si el segmento de `a` a `b` pasa a menos de `radio` de la tinta: es lo que borra la goma.
func (t Trazo) Toca(a, b Punto, radio float32) bool {
	x0, y0, x1, y1 := t.Caja()
	if max(a.X, b.X) < x0-radio || min(a.X, b.X) > x1+radio || max(a.Y, b.Y) < y0-radio || min(a.Y, b.Y) > y1+radio {
		return false
	}
	z := t.Puntos[0]
	for _, p := range t.Puntos {
		if distancia(a, b, z, p) <= radio+t.Grosor*max(z.Ancho, p.Ancho)/2 {
			return true
		}
		z = p
	}
	return false
}

// distancia es la que hay entre dos segmentos.
func distancia(a, b, c, d Punto) float32 {
	if seCruzan(a, b, c, d) {
		return 0
	}
	return min(aSegmento(a, c, d), aSegmento(b, c, d), aSegmento(c, a, b), aSegmento(d, a, b))
}

func seCruzan(a, b, c, d Punto) bool {
	lado := func(p, q, r Punto) float32 { return (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X) }
	return lado(a, b, c)*lado(a, b, d) < 0 && lado(c, d, a)*lado(c, d, b) < 0
}

func aSegmento(p, a, b Punto) float32 {
	dx, dy := b.X-a.X, b.Y-a.Y
	k := float32(0)
	if largo := dx*dx + dy*dy; largo > 0 {
		k = max(0, min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/largo))
	}
	return float32(math.Hypot(float64(p.X-a.X-k*dx), float64(p.Y-a.Y-k*dy)))
}

// Pintar pinta la hoja en toda la imagen. Los rotuladores van debajo de la tinta, como si la hoja
// ya estuviera subrayada, así que no la ensucian.
func (d Dibujo) Pintar(dst *image.RGBA) {
	draw.Draw(dst, dst.Rect, image.NewUniform(Papel), image.Point{}, draw.Src)
	escala := float32(dst.Rect.Dx()) / d.Ancho
	for _, rotulador := range []bool{true, false} {
		for _, t := range d.Trazos {
			if t.Rotulador == rotulador {
				t.Pintar(dst, escala, 0, 0)
			}
		}
	}
}

// Pintar pinta el trazo a esa escala en una imagen cuya esquina es ese punto de la hoja, en
// píxeles. Solo trabaja donde hay tinta.
func (t Trazo) Pintar(dst *image.RGBA, escala, izq, arr float32) {
	x0, y0, x1, y1 := t.Caja()
	caja := image.Rect(
		int(math.Floor(float64(x0*escala-izq)))-1, int(math.Floor(float64(y0*escala-arr)))-1,
		int(math.Ceil(float64(x1*escala-izq)))+1, int(math.Ceil(float64(y1*escala-arr)))+1,
	).Intersect(dst.Rect)
	if len(t.Puntos) == 0 || caja.Empty() {
		return
	}
	puntos, radios := t.curva(escala)
	for i := range puntos {
		puntos[i][0] -= izq + float32(caja.Min.X)
		puntos[i][1] -= arr + float32(caja.Min.Y)
	}
	p := trazo.Pluma{Ras: vector.NewRasterizer(caja.Dx(), caja.Dy())}
	p.Apretado(puntos, radios)
	tinta := t.Color
	if t.Rotulador {
		tinta.A = uint8(math.Round(fuerzaDelRotulador * float64(tinta.A)))
	}
	p.Ras.Draw(dst, caja, image.NewUniform(tinta), image.Point{})
}

// curva son los puntos a esa escala, redondeando las esquinas: un dedo rápido deja pocos, y a
// trozos rectos se nota. Pasa por la mitad de cada tramo y tira de ella el punto de entre dos.
func (t Trazo) curva(escala float32) ([]trazo.Punto, []float32) {
	puntos := make([]trazo.Punto, 0, len(t.Puntos))
	radios := make([]float32, 0, len(t.Puntos))
	sumar := func(p Punto) {
		puntos = append(puntos, trazo.Punto{p.X * escala, p.Y * escala})
		radios = append(radios, max(p.Ancho*t.Grosor*escala, 1)/2)
	}
	ps := t.Puntos
	sumar(ps[0])
	for i := 1; i < len(ps)-1; i++ {
		a, c, b := mitad(ps[i-1], ps[i]), ps[i], mitad(ps[i], ps[i+1])
		largo := math.Hypot(float64(b.X-a.X), float64(b.Y-a.Y)) * float64(escala)
		pasos := max(1, min(16, int(largo/3)))
		for k := range pasos + 1 {
			m := float32(k) / float32(pasos)
			sumar(entre(entre(a, c, m), entre(c, b, m), m))
		}
	}
	if len(ps) > 1 {
		sumar(ps[len(ps)-1])
	}
	return puntos, radios
}

func mitad(a, b Punto) Punto { return entre(a, b, 0.5) }

func entre(a, b Punto, k float32) Punto {
	return Punto{a.X + k*(b.X-a.X), a.Y + k*(b.Y-a.Y), a.Ancho + k*(b.Ancho-a.Ancho)}
}

// Aligerar quita los puntos que no se notan: los que están pegados al anterior con el mismo ancho.
func Aligerar(ps []Punto) []Punto {
	const cerca, parecido = 0.8, 0.04
	out := make([]Punto, 0, len(ps))
	for i, p := range ps {
		if n := len(out); n > 0 && i < len(ps)-1 {
			a := out[n-1]
			if math.Hypot(float64(p.X-a.X), float64(p.Y-a.Y)) < cerca && math.Abs(float64(p.Ancho-a.Ancho)) < parecido {
				continue
			}
		}
		out = append(out, p)
	}
	return slices.Clip(out)
}
