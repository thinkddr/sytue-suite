// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// EnMarco es la forma de una capa en su sitio de un marco de w×h píxeles: dónde cae su caja, lo que hay que
// pintar, y si lleva línea. Una que no se puede dibujar, como un código con demasiado texto, no ocupa nada.
func EnMarco(p *model.Paso, w, h float64) (marco.Caja, *Dibujo, bool) {
	caja, c, err := enElMarco(p, w, h)
	if err != nil {
		return caja, &Dibujo{}, false
	}
	l, hay := LineaDe(p, max(w, h))
	if !hay {
		return caja, Dibujar(c, p.Params["parimpar"] == 1, nil), false
	}
	return caja, Dibujar(c, p.Params["parimpar"] == 1, &l), true
}

// Contorno es por dónde va una forma, en rectas y en píxeles del marco: lo que la rodea, sin su línea.
func Contorno(p *model.Paso, w, h float64) [][]Punto {
	_, c, err := enElMarco(p, w, h)
	if err != nil {
		return nil
	}
	var sale [][]Punto
	for _, k := range c {
		if rectas := k.rectas(); len(rectas) > 1 {
			sale = append(sale, puntosDe(rectas))
		}
	}
	return sale
}

// Mandos es lo que enseña un editor encima de una forma: por dónde va, en partes de su caja, y sus asas, en
// píxeles de ella.
type Mandos struct {
	Camino string `json:"camino"`
	Asas   []Asa  `json:"asas"`
}

// MandosDe son los de una capa en un marco de w×h píxeles.
func MandosDe(p *model.Paso, w, h float64) (Mandos, error) {
	if p.EsCompuesta() {
		caja, c, _ := enElMarco(p, w, h)
		return Mandos{c.a(EnFigura(caja, p.Params)).SVG(caja.W, caja.H), []Asa{}}, nil
	}
	caja := marco.De(p.Params, w, h, 1, 1)
	f := figurar(p, caja.W, caja.H, max(w, h))
	// Sin asas, una lista vacía: en JSON, una que no está es otra cosa.
	return Mandos{f.hecho.SVG(caja.W, caja.H), append([]Asa{}, f.asas...)}, f.err
}

// Sitio lleva un punto de la caja de una forma al del marco.
func Sitio(c marco.Caja, q map[string]float64) func(Punto) Punto {
	sx, sy := 1-2*q["espejoh"], 1-2*q["espejov"]
	return func(p Punto) Punto { return c.En(sx*(p[0]-c.W/2), sy*(p[1]-c.H/2)) }
}

// SVG es el camino como lo escribe un `path`, con los números en partes de una caja de w×h.
func (c Camino) SVG(w, h float64) string {
	var b strings.Builder
	pon := func(orden byte, puntos ...Punto) {
		b.WriteByte(orden)
		for i, p := range puntos {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(corto(p[0] / w))
			b.WriteByte(' ')
			b.WriteString(corto(p[1] / h))
		}
	}
	for _, k := range c {
		for i, t := range k.Tramos() {
			if i == 0 {
				pon('M', t.A)
			}
			if largoDe(menos(t.B, t.A)) < 1e-9 && largoDe(menos(t.C, t.D)) < 1e-9 {
				pon('L', t.D)
			} else {
				pon('C', t.B, t.C, t.D)
			}
		}
		if k.Cerrada {
			b.WriteByte('Z')
		}
	}
	return b.String()
}

func corto(v float64) string {
	return strconv.FormatFloat(math.Round(v*1e5)/1e5, 'f', -1, 64)
}
