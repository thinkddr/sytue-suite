// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

type matriz = deformar.Matriz

// transformacion dice de qué punto de la foto de partida sale cada píxel del marco, que es
// la foto ya recortada y girada. Con ella una máscara sigue tapando lo mismo aunque
// después se recorte o se gire. La misma cuenta que `transformacionDe` de
// `editor/mascaras.ts`.
type transformacion struct {
	aOrigen     matriz // del marco, en los píxeles que se pintan, a la foto de partida (píxeles)
	w, h        int    // el marco
	ow, oh      int    // la foto de partida
	largo       float64
	ancho       int     // con cuántos píxeles de ancho se pinta el marco
	escalaMarco float64 // los que se pintan por cada píxel de la foto de partida
	// lejos es lo que ocupan juntos la foto de partida y el marco, en partes de ella: es más que la
	// foto solo si el lienzo se sale.
	lejos tramo
}

// LienzoDe es dónde cae un recorte, o un lienzo, en el marco que había, en sus píxeles.
func LienzoDe(p domain.Paso, marco image.Point) image.Rectangle {
	fw, fh := float64(marco.X), float64(marco.Y)
	r := image.Rectangle{
		Min: image.Pt(int(math.Round(p.Params["x"]*fw)), int(math.Round(p.Params["y"]*fh))),
		Max: image.Pt(max(1, int(math.Round(p.Params["ancho"]*fw))), max(1, int(math.Round(p.Params["alto"]*fh)))),
	}
	if p.Tipo == domain.PasoLienzo {
		r.Max.X, r.Max.Y = cabido(float64(r.Max.X), float64(r.Max.Y))
	}
	r.Max = r.Max.Add(r.Min)
	return r
}

// TamanyoDe es lo que mide un marco de w×h después de un [domain.PasoTamanyo].
func TamanyoDe(p domain.Paso, w, h int) (int, int) {
	return cabido(float64(w)*p.Params["ancho"], float64(h)*p.Params["alto"])
}

// cabido es lo que mide un marco que tendría que medir eso: con la misma proporción, lo que quepa.
func cabido(w, h float64) (int, int) {
	k := min(1, domain.MaxLadoDelMarco/w, domain.MaxLadoDelMarco/h, math.Sqrt(domain.MaxPixelesDelMarco/(w*h)))
	como := func(v float64) int { return max(1, int(math.Round(v))) }
	if k < 1 {
		como = func(v float64) int { return max(1, int(math.Floor(v*k))) }
	}
	return como(w), como(h)
}

func transformacionDe(ow, oh int, r domain.Receta) transformacion {
	m, w, h := matriz{1, 0, 0, 0, 1, 0, 0, 0, 1}, ow, oh
	escala, amplia := 1.0, false
	for _, p := range r.Pasos {
		fw, fh := float64(w), float64(h)
		switch p.Tipo {
		case domain.PasoRecorte, domain.PasoLienzo:
			r := LienzoDe(p, image.Pt(w, h))
			m = m.Por(matriz{1, 0, float64(r.Min.X), 0, 1, float64(r.Min.Y), 0, 0, 1})
			w, h = r.Dx(), r.Dy()
			amplia = amplia || p.Tipo == domain.PasoLienzo
		case domain.PasoTamanyo:
			w, h = TamanyoDe(p, w, h)
			kx, ky := fw/float64(w), fh/float64(h)
			m = m.Por(matriz{kx, 0, 0, 0, ky, 0, 0, 0, 1})
			escala /= math.Sqrt(kx * ky)
		case domain.PasoGiro:
			switch ((int(math.Round(p.Params["grados"])) % 360) + 360) % 360 {
			case 90:
				m, w, h = m.Por(matriz{0, 1, 0, -1, 0, fh, 0, 0, 1}), h, w
			case 180:
				m = m.Por(matriz{-1, 0, fw, 0, -1, fh, 0, 0, 1})
			case 270:
				m, w, h = m.Por(matriz{0, -1, fw, 1, 0, 0, 0, 0, 1}), h, w
			}
		case domain.PasoEspejo:
			if p.Eje == "v" {
				m = m.Por(matriz{1, 0, 0, 0, -1, fh, 0, 0, 1})
			} else {
				m = m.Por(matriz{-1, 0, fw, 0, 1, 0, 0, 0, 1})
			}
		case domain.PasoEnderezar:
			w, h = CajaEnderezada(w, h, p.Params["grados"])
			sen, cos := math.Sincos(p.Params["grados"] * math.Pi / 180)
			cx, cy := float64(w)/2, float64(h)/2
			m = m.Por(matriz{cos, sen, fw/2 - cos*cx - sen*cy, -sen, cos, fh/2 + sen*cx - cos*cy, 0, 0, 1})
		case domain.PasoPerspectiva:
			m = m.Por(perspectivaDe(fw, fh, p.Params["vertical"], p.Params["horizontal"]))
		}
	}
	t := transformacion{aOrigen: m, w: w, h: h, ow: ow, oh: oh, largo: float64(max(ow, oh)), ancho: w, escalaMarco: escala, lejos: tramo{0, 0, 1, 1}}
	if amplia {
		for _, e := range [][2]int{{0, 0}, {w, 0}, {0, h}, {w, h}} {
			x, y := m.Aplicar(float64(e[0]), float64(e[1]))
			x, y = x/float64(ow), y/float64(oh)
			t.lejos = t.lejos.con(tramo{x, y, x, y})
		}
	}
	return t
}

// enTamanyo es la misma transformación para un marco pintado a otro tamaño (la previa).
func (t transformacion) enTamanyo(w int) transformacion {
	k := float64(t.ancho) / float64(max(1, w))
	t.aOrigen = t.aOrigen.Por(matriz{k, 0, 0, 0, k, 0, 0, 0, 1})
	t.escalaMarco /= k
	t.ancho = max(1, w)
	return t
}

// perspectivaDe estira un trapecio de la foto hasta llenar el marco: endereza los edificios
// que se cierran hacia arriba (vertical) o hacia un lado (horizontal). El trapecio cabe
// siempre en la foto, así que no salen esquinas vacías.
func perspectivaDe(w, h, vertical, horizontal float64) matriz {
	const k = 0.25
	arriba, abajo := max(0, vertical)*k, max(0, -vertical)*k
	izquierda, derecha := max(0, horizontal)*k, max(0, -horizontal)*k
	m := deformar.DelCuadro(deformar.Cuadro{{arriba, izquierda}, {1 - arriba, derecha}, {1 - abajo, 1 - derecha}, {abajo, 1 - izquierda}})
	return matriz{w, 0, 0, 0, h, 0, 0, 0, 1}.Por(m).Por(matriz{1 / w, 0, 0, 0, 1 / h, 0, 0, 0, 1})
}

func corregirPerspectiva(src *image.NRGBA, vertical, horizontal float64) *image.NRGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	m := perspectivaDe(float64(w), float64(h), vertical, horizontal)
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	porFilas(h, func(y int) {
		for x := range w {
			sx, sy := m.Aplicar(float64(x)+0.5, float64(y)+0.5)
			bilineal(src, sx-0.5, sy-0.5, dst.Pix[dst.PixOffset(x, y):][:4])
		}
	})
	return dst
}

// bilineal lee la imagen entre píxeles; fuera de ella, el borde.
func bilineal(src *image.NRGBA, x, y float64, out []uint8) {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	x, y = min(max(x, 0), float64(w-1)), min(max(y, 0), float64(h-1))
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, w-1), min(y0+1, h-1)
	fx, fy := x-float64(x0), y-float64(y0)
	a, b := src.Pix[src.PixOffset(x0, y0):], src.Pix[src.PixOffset(x1, y0):]
	c, d := src.Pix[src.PixOffset(x0, y1):], src.Pix[src.PixOffset(x1, y1):]
	for i := range 4 {
		arriba := float64(a[i]) + (float64(b[i])-float64(a[i]))*fx
		abajo := float64(c[i]) + (float64(d[i])-float64(c[i]))*fx
		out[i] = uint8(math.Floor(arriba + (abajo-arriba)*fy + 0.5))
	}
}
