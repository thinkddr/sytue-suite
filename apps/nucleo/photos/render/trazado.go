// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// enSitioSuyo es una forma en su sitio del marco, lista para pintarla.
type enSitioSuyo struct {
	*trazado.Dibujo
	marco.Caja
	p     domain.Paso
	linea bool
}

// dibujar coloca la de una capa de [domain.PasoTrazado].
func (q *pintor) dibujar(p domain.Paso) enSitioSuyo {
	c, d, linea := trazado.EnMarco(&p, float64(q.w), float64(q.h))
	return enSitioSuyo{d, c, p, linea}
}

// tinta es de qué color es algo en un punto de su caja, que va de cero a uno, y cuánto tapa.
type tinta func(x, y float64) (rgb, float64)

// tintaDe es la del relleno, o con `l` delante, la de la línea; nil si no hay ninguna.
func (d *enSitioSuyo) tintaDe(antes string, paradas []float64) tinta {
	v := d.p.Params
	clase := int(v[antes+"tinta"])
	if antes == "l" {
		clase = int(v["lineatinta"])
	}
	tapa := oUno(v, antes+"tapa")
	if clase == domain.TintaNinguna {
		return nil
	}
	if clase == domain.TintaLisa || len(paradas) == 0 {
		color := rgb{v[antes+"r"], v[antes+"g"], v[antes+"b"]}
		return func(float64, float64) (rgb, float64) { return color, tapa }
	}
	en := degradadoDe(clase, v, antes, math.Abs(d.W), math.Abs(d.H))
	color := paradasDe(paradas)
	return func(x, y float64) (rgb, float64) {
		c, a := color(clamp01(en(x, y)))
		return c, a * tapa
	}
}

// degradadoDe es por dónde va un degradado en un punto de la caja, que mide w×h: 0 donde empieza y 1 donde
// acaba. Se mide en píxeles, para que un círculo lo sea también en una caja alargada.
func degradadoDe(clase int, v map[string]float64, antes string, w, h float64) func(x, y float64) float64 {
	x0, y0 := v[antes+"x0"]*w, v[antes+"y0"]*h
	dx, dy := v[antes+"x1"]*w-x0, v[antes+"y1"]*h-y0
	largo := max(1e-9, math.Hypot(dx, dy))
	dx, dy = dx/largo, dy/largo
	grueso := largo
	if clase == domain.TintaEliptica {
		grueso *= oUno(v, antes+"grueso")
	}
	return func(x, y float64) float64 {
		a, b := x*w-x0, y*h-y0
		a, b = a*dx+b*dy, b*dx-a*dy
		switch clase {
		case domain.TintaLineal:
			return a / largo
		case domain.TintaConica:
			t := math.Atan2(b, a) / (2 * math.Pi)
			return t - math.Floor(t)
		}
		return math.Hypot(a/largo, b/grueso)
	}
}

// trazada es la forma pintada, en una hoja de lo que ocupa.
func (q *pintor) trazada(p domain.Paso) *image.NRGBA {
	d := q.dibujar(p)
	caja := d.Dibujo.Caja().Intersect(image.Rect(0, 0, q.w, q.h))
	if caja.Empty() {
		return &image.NRGBA{}
	}
	m := q.hoja(caja)
	relleno := d.tintaDe("", p.Paradas)
	var linea tinta
	if d.linea {
		linea = d.tintaDe("l", p.ParadasLinea)
	}
	encima, debajo := linea, relleno
	detras := p.Params["detras"] == 1
	if detras {
		encima, debajo = relleno, linea
	}
	sx, sy := 1/d.W, 1/d.H
	if p.Params["espejoh"] == 1 {
		sx = -sx
	}
	if p.Params["espejov"] == 1 {
		sy = -sy
	}
	// Por bandas: cada una lleva sus lados al día de una fila a la siguiente.
	const banda = 64
	porFilas((caja.Dy()+banda-1)/banda, func(n int) {
		trozo := caja
		trozo.Min.Y += n * banda
		trozo.Max.Y = min(caja.Max.Y, trozo.Min.Y+banda)
		pintor := d.Pintor(trozo)
		for y := trozo.Min.Y; y < trozo.Max.Y; y++ {
			fila, hay := pintor.Fila(y)
			if !hay {
				continue
			}
			de := m.Pix[m.PixOffset(caja.Min.X, y):]
			for i, f := range fila.Relleno {
				l, dos := float64(fila.Linea[i]), float64(fila.Ambos[i])
				solo := float64(f) - dos
				if solo+l <= 0 {
					continue
				}
				u, v := d.Dentro(marco.Punto{float64(caja.Min.X+i) + 0.5, float64(y) + 0.5})
				u, v = u*sx+0.5, v*sy+0.5
				var junta sumaDeColor
				arriba, abajo := l-dos, solo
				if detras {
					arriba, abajo = abajo, arriba
				}
				ca, oa := tintaEn(encima, u, v, arriba+dos)
				cb, ob := tintaEn(debajo, u, v, abajo+dos)
				junta.mas(ca, oa*(arriba+dos))
				junta.mas(cb, ob*(abajo+dos*(1-oa)))
				junta.en(de[4*i:][:4])
			}
		}
	})
	return m
}

func tintaEn(t tinta, x, y, tapa float64) (rgb, float64) {
	if t == nil || tapa <= 0 {
		return rgb{}, 0
	}
	return t(x, y)
}

// sumaDeColor junta lo que ocupan varios en un píxel, sin que se pisen.
type sumaDeColor struct {
	c    rgb
	tapa float64
}

func (s *sumaDeColor) mas(c rgb, tapa float64) {
	for i := range s.c {
		s.c[i] += c[i] * tapa
	}
	s.tapa += tapa
}

func (s *sumaDeColor) en(p []uint8) {
	if s.tapa <= 0 {
		return
	}
	p[0], p[1], p[2], p[3] = a8(s.c[0]/s.tapa), a8(s.c[1]/s.tapa), a8(s.c[2]/s.tapa), a8(s.tapa)
}
