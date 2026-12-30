// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"fmt"
	"math"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// decoracion es un subrayado o tachado pendiente de dibujar como artefacto.
type decoracion struct {
	x1, x2, y, grosor float64
	color             string // los tres componentes
	clase             string // la de su [efectos.Raya]
}

// subrayado es el de una racha de ese cuerpo sobre la línea base y.
func (e *estilo) subrayado(x1, x2, y, t float64) decoracion {
	color, ok := colorPDF(e.raya.Color)
	if !ok {
		color = e.tinta()
	}
	return decoracion{x1, x2, y - t*0.12, t * 0.06, color, e.raya.Clase}
}

func (e *estilo) tachado(x1, x2, y, t float64) decoracion {
	clase := ""
	if e.doble {
		clase = efectos.RayaDoble
	}
	return decoracion{x1, x2, y + t*0.3, t * 0.06, e.tinta(), clase}
}

func (e *estilo) tinta() string {
	return fmt.Sprintf("%.3f %.3f %.3f", e.color[0], e.color[1], e.color[2])
}

// rayar pinta los subrayados y los tachados de una línea.
func (d *Doc) rayar(decos []decoracion) {
	if len(decos) == 0 {
		return
	}
	d.artefacto(func(b *strings.Builder) {
		for _, dc := range decos {
			dc.trazar(b)
		}
	})
}

func (dc decoracion) trazar(b *strings.Builder) {
	g, guiones, ys := dc.grosor, "", []float64{dc.y}
	switch dc.clase {
	case efectos.RayaGruesa:
		g *= 2
	case efectos.RayaDoble: // dos más finas, con su hueco
		g *= 0.75
		ys = []float64{dc.y + g, dc.y - g}
	case efectos.RayaPuntos:
		guiones = "[" + ftoa(g) + "] 0 d "
	case efectos.RayaGuiones:
		guiones = "[" + ftoa(4*g) + " " + ftoa(2*g) + "] 0 d "
	}
	fmt.Fprintf(b, "q %s RG %s w %s", dc.color, ftoa(g), guiones)
	if dc.clase == efectos.RayaOndulada {
		b.WriteString(dc.onda())
	} else {
		for _, y := range ys {
			fmt.Fprintf(b, "%s %s m %s %s l ", ftoa(dc.x1), ftoa(y), ftoa(dc.x2), ftoa(y))
		}
	}
	b.WriteString("S Q\n")
}

// onda es una raya ondulada: medias ondas enteras de lado a lado.
func (dc decoracion) onda() string {
	ancho := dc.x2 - dc.x1
	n := max(1, math.Round(ancho/(2.5*dc.grosor)))
	paso, alto := ancho/n, 1.6*dc.grosor
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s m ", ftoa(dc.x1), ftoa(dc.y))
	for k := range int(n) {
		x := dc.x1 + float64(paso*float64(k))
		fmt.Fprintf(&b, "%s %s %s %s %s %s c ", ftoa(x+paso/3), ftoa(dc.y+alto), ftoa(x+2*paso/3), ftoa(dc.y+alto), ftoa(x+paso), ftoa(dc.y))
		alto = -alto
	}
	return b.String()
}
