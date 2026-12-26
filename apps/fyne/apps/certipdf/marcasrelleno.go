// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"math"
	"slices"
)

// marcasDeRellenar son las de rellenar a mano un formulario sin campos: un clic las pone y
// arrastrar les da el tamaño. Son comentarios corrientes, y se mueven y se estiran como los
// demás.
var marcasDeRellenar = []Herramienta{PonerVisto, PonerAspa, PonerPunto, PonerAro, PonerRaya}

func esMarca(h Herramienta) bool { return slices.Contains(marcasDeRellenar, h) }

// deUnClic es lo que mide, en puntos, la primera que se pone de un clic.
var deUnClic = map[Herramienta][2]float64{
	PonerVisto: {12, 12}, PonerAspa: {12, 12}, PonerPunto: {6, 6}, PonerAro: {14, 14}, PonerRaya: {24, 0},
}

// trazosDeMarca son los de las que se dibujan a mano, en su caja del SVG.
func trazosDeMarca(hm Herramienta, x, y, w, h float64) [][][2]float64 {
	en := func(a, b float64) [2]float64 { return [2]float64{x + a*w, y + b*h} }
	switch hm {
	case PonerVisto:
		return [][][2]float64{{en(0, 0.55), en(0.35, 1), en(1, 0)}}
	case PonerAspa:
		return [][][2]float64{{en(0, 0), en(1, 1)}, {en(1, 0), en(0, 1)}}
	default:
		return nil
	}
}

// pintarMarca es la previa: como va a quedar.
func (p pincel) pintarMarca(hm Herramienta, g Gesto, tinta color.Color, grosor float64) {
	x, y, w, h := cajaDe(g.Desde[0], g.Desde[1], g.Hasta[0], g.Hasta[1])
	switch hm {
	case PonerRaya:
		p.linea([][2]float64{g.Desde, g.Hasta}, tinta, grosor)
	case PonerPunto:
		p.disco(x, y, w, h, tinta)
		p.elipse(x, y, w, h, tinta, grosor)
	case PonerAro:
		p.elipse(x, y, w, h, tinta, grosor)
	default:
		for _, t := range trazosDeMarca(hm, x, y, w, h) {
			p.linea(t, tinta, grosor)
		}
	}
}

// ponerMarca pone la del gesto. Un clic la centra donde se pulsa, del tamaño de la última.
func (p *Pantalla) ponerMarca(pag Pagina, hm Herramienta, g Gesto, rgb [3]float64, grosor float64) {
	dx, dy := g.Hasta[0]-g.Desde[0], g.Hasta[1]-g.Desde[1]
	if hm == PonerRaya && math.Hypot(dx, dy) > 4 || min(math.Abs(dx), math.Abs(dy)) > 2 {
		if p.marcas == nil {
			p.marcas = map[Herramienta][2]float64{}
		}
		p.marcas[hm] = [2]float64{dx, dy}
	} else {
		t, ok := p.marcas[hm]
		if !ok {
			t = deUnClic[hm]
		}
		g.Desde = [2]float64{g.Desde[0] - t[0]/2, g.Desde[1] - t[1]/2}
		g.Hasta = [2]float64{g.Desde[0] + t[0], g.Desde[1] + t[1]}
	}
	a := AnotacionNueva{Pagina: pag.Numero - 1, Color: rgb, Opacidad: 1, Grosor: grosor}
	aPDF := func(puntos [][2]float64) [][2]float64 {
		for i, q := range puntos {
			puntos[i][0], puntos[i][1] = APDF(pag, q[0], q[1])
		}
		return puntos
	}
	switch hm {
	case PonerRaya:
		a.Tipo, a.Puntos = "linea", aPDF([][2]float64{g.Desde, g.Hasta})
	case PonerPunto, PonerAro:
		rect := rectPDF(pag, g)
		a.Tipo, a.Rect = "elipse", &rect
		if hm == PonerPunto {
			a.ColorInterior = &rgb
		}
	default:
		x, y, w, h := cajaDe(g.Desde[0], g.Desde[1], g.Hasta[0], g.Hasta[1])
		a.Tipo = "tinta"
		for _, t := range trazosDeMarca(hm, x, y, w, h) {
			a.Trazos = append(a.Trazos, aPDF(t))
		}
	}
	p.comentar([]AnotacionNueva{a})
}

// gestoConMarca: sobre un comentario, lo elige y lo mueve; y con uno elegido, un clic fuera
// solo lo suelta.
func (p *Pantalla) gestoConMarca(h *Hoja, g Gesto, fin bool) bool {
	habia := len(p.comentarios) > 0
	h.sinPrevia = p.gestoSobreComentario(h, g, fin, p.sumando())
	return h.sinPrevia || habia && fin && g.Desde == g.Hasta
}
