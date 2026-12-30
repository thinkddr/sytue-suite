// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package reescalar cambia de tamaño una imagen, con los mismos bytes que draw.CatmullRom.Scale y
// draw.BiLinear.Scale de x/image y sin su búfer: aquel guarda la imagen entera estrechada, en coma
// flotante, a 32 bytes el píxel. Una página de PDF que cambia un 3 % de tamaño eran 156 MB de golpe, y
// reducir una foto de 12 MP para un correo, otros tantos, también en un teléfono. Aquí se guardan solo
// las filas que mira la que se está pintando.
package reescalar

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

// nucleo es cuánto pesa un píxel según a qué distancia está, y hasta dónde llega.
type nucleo struct {
	alcance float64
	peso    func(t float64) float64
}

var (
	bilineal   = nucleo{1, func(t float64) float64 { return 1 - t }}
	catmullRom = nucleo{2, func(t float64) float64 {
		if t < 1 {
			return float64((float64(1.5*t)-2.5)*t*t) + 1
		}
		return float64((float64(float64(float64(-0.5*t)+2.5)*t)-4)*t) + 2
	}}
)

// tramo es de qué píxeles de origen sale uno de destino: los que van desde `de`, cada uno con su peso, y
// por cuánto se multiplica la suma.
type tramo struct {
	de      int
	pesos   []float64
	inverso float64
}

// repartir da los tramos de un eje, con las cuentas de newDistrib (x/image/draw).
func (q nucleo) repartir(destino, origen int) []tramo {
	escala := float64(origen) / float64(destino)
	medio, k := q.alcance, 1.0
	if escala > 1 { // al reducir se miran todos los píxeles
		medio *= escala
		k = 1 / escala
	}
	out := make([]tramo, destino)
	pesos := make([]float64, 0, destino*(int(2*medio)+2))
	for x := range out {
		centro := float64((float64(x)+0.5)*escala) - 0.5
		de, total := -1, 0.0
		ini := len(pesos)
		for i := max(int(math.Floor(centro-medio)), 0); i < min(int(math.Ceil(centro+medio)), origen); i++ {
			t := math.Abs((centro - float64(i)) * k)
			p := 0.0
			if t < q.alcance {
				p = q.peso(t)
			}
			if de < 0 {
				if p == 0 {
					continue
				}
				de = i
			}
			total += p
			pesos = append(pesos, p)
		}
		out[x] = tramo{max(de, 0), pesos[ini:len(pesos):len(pesos)], 1 / total}
	}
	return out
}

// Escalar pinta en dst entero lo que hay en `de`, que ha de estar dentro de src, tapando lo que hubiera.
// Con Catmull-Rom: nítido, y sin dientes al reducir mucho.
func Escalar(dst draw.Image, src image.Image, de image.Rectangle) { catmullRom.escalar(dst, src, de) }

// Bilineal es Escalar con el núcleo corto: la mitad de trabajo, y vale si casi no se reduce.
func Bilineal(dst draw.Image, src image.Image, de image.Rectangle) { bilineal.escalar(dst, src, de) }

func (q nucleo) escalar(dst draw.Image, src image.Image, de image.Rectangle) {
	r := dst.Bounds()
	w, h := r.Dx(), r.Dy()
	if r.Empty() || de.Empty() || !de.In(src.Bounds()) {
		return
	}
	columnas, filas := q.repartir(w, de.Dx()), q.repartir(h, de.Dy())
	n := 0
	for _, f := range filas {
		n = max(n, len(f.pesos))
	}
	// Las últimas n filas de origen, ya a la anchura de destino: la fila y está en y%n.
	guardadas, cual := make([][4]float64, n*w), make([]int, n)
	for i := range cual {
		cual[i] = -1
	}
	cruda, suma := make([][4]float64, de.Dx()), make([][4]float64, w)
	leer := lector(src, de)
	for y, f := range filas {
		clear(suma)
		for i, p := range f.pesos {
			o := f.de + i
			fila := guardadas[o%n*w:][:w]
			if cual[o%n] != o {
				cual[o%n] = o
				leer(cruda, de.Min.Y+o)
				estrechar(fila, cruda, columnas)
			}
			for x := range suma {
				s, q := &suma[x], &fila[x]
				s[0] += float64(q[0] * p)
				s[1] += float64(q[1] * p)
				s[2] += float64(q[2] * p)
				s[3] += float64(q[3] * p)
			}
		}
		escribir(dst, r.Min.Y+y, suma, f.inverso)
	}
}

// estrechar lleva una fila de origen a la anchura de destino.
func estrechar(out, fila [][4]float64, columnas []tramo) {
	for x, c := range columnas {
		var r, g, b, a float64
		for i, q := range fila[c.de:][:len(c.pesos)] {
			p := c.pesos[i]
			r += float64(q[0] * p)
			g += float64(q[1] * p)
			b += float64(q[2] * p)
			a += float64(q[3] * p)
		}
		k := c.inverso / 0xffff
		out[x] = [4]float64{r * k, g * k, b * k, a * k}
	}
}

func escribir(dst draw.Image, y int, fila [][4]float64, k float64) {
	r := dst.Bounds()
	rgba, directo := dst.(*image.RGBA)
	ancho, _ := dst.(draw.RGBA64Image)
	for x, p := range fila {
		a := p[3]
		c := color.RGBA64{R: a16(min(p[0], a) * k), G: a16(min(p[1], a) * k), B: a16(min(p[2], a) * k), A: a16(a * k)}
		switch {
		case directo:
			i := rgba.PixOffset(r.Min.X+x, y)
			q := rgba.Pix[i : i+4 : i+4]
			q[0], q[1], q[2], q[3] = uint8(c.R>>8), uint8(c.G>>8), uint8(c.B>>8), uint8(c.A>>8)
		case ancho != nil:
			ancho.SetRGBA64(r.Min.X+x, y, c)
		default:
			dst.Set(r.Min.X+x, y, c)
		}
	}
}

func a16(f float64) uint16 {
	return uint16(max(min(int32(float64(0xffff*f)+0.5), 0xffff), 0))
}

// lector lee una fila de `de` con el color multiplicado por su alfa, de 0 a 0xffff. Los tipos que salen de
// descodificar una foto van directos; los demás, por la interfaz.
func lector(src image.Image, de image.Rectangle) func(out [][4]float64, y int) {
	switch m := src.(type) {
	case *image.RGBA:
		return func(out [][4]float64, y int) {
			p := m.Pix[m.PixOffset(de.Min.X, y):]
			for x := range out {
				q := p[4*x : 4*x+4 : 4*x+4]
				out[x] = [4]float64{float64(uint32(q[0]) * 0x101), float64(uint32(q[1]) * 0x101), float64(uint32(q[2]) * 0x101), float64(uint32(q[3]) * 0x101)}
			}
		}
	case *image.YCbCr:
		return func(out [][4]float64, y int) {
			for x := range out {
				i, j := m.YOffset(de.Min.X+x, y), m.COffset(de.Min.X+x, y)
				r, g, b, _ := color.YCbCr{Y: m.Y[i], Cb: m.Cb[j], Cr: m.Cr[j]}.RGBA()
				out[x] = [4]float64{float64(r), float64(g), float64(b), 0xffff}
			}
		}
	case *image.NRGBA:
		return func(out [][4]float64, y int) {
			p := m.Pix[m.PixOffset(de.Min.X, y):]
			for x := range out {
				q := p[4*x : 4*x+4 : 4*x+4]
				a := uint32(q[3]) * 0x101
				out[x] = [4]float64{float64(uint32(q[0]) * a / 0xff), float64(uint32(q[1]) * a / 0xff), float64(uint32(q[2]) * a / 0xff), float64(a)}
			}
		}
	}
	return func(out [][4]float64, y int) {
		for x := range out {
			r, g, b, a := src.At(de.Min.X+x, y).RGBA()
			out[x] = [4]float64{float64(r), float64(g), float64(b), float64(a)}
		}
	}
}
