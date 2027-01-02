// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"slices"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// alfa dice cuánto se nota una capa en un píxel del marco, de 0 a 1. `c` es el color que
// tenía antes de ella.
type alfa func(c *rgb, x, y int) float64

// suave es el escalón suave de 0 a 1.
func suave(t float64) float64 {
	t = clamp01(t)
	return t * t * (3 - 2*t)
}

// formaDeMascara es lo que tapa una máscara, sin su curva ni invertirla. Las coordenadas son
// las de la foto de partida, y las distancias se miden en su lado largo para que un círculo
// sea un círculo.
func formaDeMascara(k *domain.Mascara, t transformacion) alfa {
	ax, ay := float64(t.ow)/t.largo, float64(t.oh)/t.largo
	enFoto := func(x, y int) (float64, float64) {
		u, v := t.aOrigen.Aplicar(float64(x)+0.5, float64(y)+0.5)
		return u / t.largo, v / t.largo
	}
	p := k.Params
	var f alfa
	switch k.Tipo {
	case domain.MascaraLineal:
		x0, y0 := p["x0"]*ax, p["y0"]*ay
		dx, dy := p["x1"]*ax-x0, p["y1"]*ay-y0
		largo := dx*dx + dy*dy
		f = func(_ *rgb, x, y int) float64 {
			if largo < 1e-12 {
				return 1
			}
			u, v := enFoto(x, y)
			return 1 - suave(((u-x0)*dx+(v-y0)*dy)/largo)
		}
	case domain.MascaraRadial:
		cx, cy, rx, ry, borde := p["x"]*ax, p["y"]*ay, p["rx"], p["ry"], p["difuminado"]
		sen, cos := math.Sincos(p["angulo"] * math.Pi / 180)
		f = func(_ *rgb, x, y int) float64 {
			u, v := enFoto(x, y)
			u, v = u-cx, v-cy
			d := math.Hypot((u*cos+v*sen)/rx, (v*cos-u*sen)/ry)
			return 1 - suave((d-(1-borde))/(borde+1e-6))
		}
	case domain.MascaraLuces:
		lo, hi, s := p["min"], p["max"], p["suavidad"]*0.5+1e-6
		f = func(c *rgb, _, _ int) float64 {
			l := clamp01(luminancia(c[0], c[1], c[2]))
			return suave((l-(lo-s))/s) * suave((hi+s-l)/s)
		}
	case domain.MascaraColor:
		tono, amplitud, s := p["tono"], p["amplitud"], p["suavidad"]*60+1e-6
		f = func(c *rgb, _, _ int) float64 {
			h, _, _, croma := aTSL(recortado(c))
			return (1 - suave((distanciaDeTono(h, tono)-amplitud)/s)) * min(1, croma*5)
		}
	case domain.MascaraCanal:
		f = canalDe(int(p["canal"]))
	case domain.MascaraMuestra:
		f = parecidoA(p)
	default:
		pincel := pincelDe(k, medioDe(t.ow, t.oh, t.lejos, ladoPincel))
		f = func(_ *rgb, x, y int) float64 { return pincel.en(enFoto(x, y)) }
	}
	return f
}

// ladoPincel es el lado largo en el que se dibujan los trazos, el mismo para la previa y
// para el original: la máscara es la misma en los dos.
const ladoPincel = 1024

// pincel son los trazos ya dibujados, uno encima de otro.
type pincel struct {
	medio
	pix []uint8
}

// pincelDe dibuja los trazos de una máscara, y difumina el conjunto si lo pide.
func pincelDe(k *domain.Mascara, m medio) *pincel {
	b := &pincel{medio: m, pix: make([]uint8, m.w*m.h)}
	trazo := make([]uint8, len(b.pix))
	for _, t := range k.Trazos {
		clear(trazo)
		if t.EsZona() {
			b.rellenar(trazo, t)
		} else {
			b.pasar(trazo, t)
		}
		b.juntar(trazo, t.Borrar)
	}
	b.difuminar(k.Params["difuminado"] * 0.05 * b.lado)
	return b
}

// juntar pone un trazo con los de antes, o lo quita de ellos.
func (b *pincel) juntar(trazo []uint8, borrar bool) {
	for i, a := range trazo {
		if borrar {
			b.pix[i] = uint8(math.Floor(float64(b.pix[i])*float64(255-a)/255 + 0.5))
		} else {
			b.pix[i] = max(b.pix[i], a)
		}
	}
}

// pasar dibuja una pincelada: una banda de su radio alrededor de sus puntos, y no una tira
// de sellos, así que no depende de lo deprisa que se moviera el puntero.
func (b *pincel) pasar(trazo []uint8, t domain.Trazo) {
	// Su radio en cada punto: con la presión de un lápiz cambia por el camino.
	radioEn := func(i int) float64 { return max(t.Radio*t.EnPunto(i)*b.lado, 0.5) }
	puntos := t.Camino()
	n := len(puntos) / 2
	for i := range max(1, n-1) {
		j := min(i+1, n-1)
		x0, y0 := b.medio.en(puntos[2*i], puntos[2*i+1])
		x1, y1 := b.medio.en(puntos[2*j], puntos[2*j+1])
		dx, dy := x1-x0, y1-y0
		largo2 := dx*dx + dy*dy
		r0, r1 := radioEn(i), radioEn(j)
		r := max(r0, r1)
		for y := max(0, int(math.Floor(min(y0, y1)-r))); y < min(b.h, int(math.Ceil(max(y0, y1)+r))); y++ {
			for x := max(0, int(math.Floor(min(x0, x1)-r))); x < min(b.w, int(math.Ceil(max(x0, x1)+r))); x++ {
				px, py := float64(x)+0.5-x0, float64(y)+0.5-y0
				var s float64
				if largo2 > 0 {
					s = clamp01((px*dx + py*dy) / largo2)
				}
				d := math.Sqrt((px-s*dx)*(px-s*dx) + (py-s*dy)*(py-s*dy))
				aqui := r0 + (r1-r0)*s
				if d >= aqui {
					continue
				}
				a := 1.0
				if duro := aqui * t.Dureza; d > duro {
					a = 1 - suave((d-duro)/(aqui-duro))
				}
				trazo[y*b.w+x] = max(trazo[y*b.w+x], uint8(math.Floor(a*255+0.5)))
			}
		}
	}
}

// rellenar dibuja una zona: lo de dentro de su línea, por la regla de par e impar. Cuatro
// líneas por píxel, y en cada una lo que ocupa de verdad: el borde sale suave.
func (b *pincel) rellenar(trazo []uint8, t domain.Trazo) {
	n := len(t.Puntos) / 2
	fila := make([]float64, b.w)
	var cortes []float64
	for y := range b.h {
		clear(fila)
		hay := false
		for s := range 4 {
			ys := float64(y) + (float64(s)+0.5)/4
			cortes = cortes[:0]
			for i := range n {
				j := (i + 1) % n
				x0, y0 := b.medio.en(t.Puntos[2*i], t.Puntos[2*i+1])
				x1, y1 := b.medio.en(t.Puntos[2*j], t.Puntos[2*j+1])
				if (y0 <= ys) != (y1 <= ys) {
					cortes = append(cortes, x0+(ys-y0)*(x1-x0)/(y1-y0))
				}
			}
			slices.Sort(cortes)
			for i := 0; i+1 < len(cortes); i += 2 {
				de, a := max(cortes[i], 0), min(cortes[i+1], float64(b.w))
				for x := int(de); float64(x) < a; x++ {
					fila[x] += (min(a, float64(x+1)) - max(de, float64(x))) / 4
					hay = true
				}
			}
		}
		if !hay {
			continue
		}
		for x, v := range fila {
			trazo[y*b.w+x] = uint8(math.Floor(clamp01(v)*255 + 0.5))
		}
	}
}

// difuminar deshace el borde de todo lo pintado.
func (b *pincel) difuminar(sigma float64) {
	if sigma < 0.05 {
		return
	}
	m := image.NewNRGBA(image.Rect(0, 0, b.w, b.h))
	for i, a := range b.pix {
		m.Pix[4*i] = a
	}
	m = desenfocar(m, sigma)
	for i := range b.pix {
		b.pix[i] = m.Pix[4*i]
	}
}

// en lee los trazos en un punto de la foto, medido en su lado largo.
func (b *pincel) en(u, v float64) float64 {
	x := min(max(u*b.lado+b.x0-0.5, 0), float64(b.w-1))
	y := min(max(v*b.lado+b.y0-0.5, 0), float64(b.h-1))
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, b.w-1), min(y0+1, b.h-1)
	fx, fy := x-float64(x0), y-float64(y0)
	at := func(x, y int) float64 { return float64(b.pix[y*b.w+x]) }
	arriba := at(x0, y0) + (at(x1, y0)-at(x0, y0))*fx
	abajo := at(x0, y1) + (at(x1, y1)-at(x0, y1))*fx
	return (arriba + (abajo-arriba)*fy) / 255
}
