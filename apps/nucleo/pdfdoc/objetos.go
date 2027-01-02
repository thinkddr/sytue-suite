// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"fmt"
	"math"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// Objeto es lo que flota sobre las celdas de una Rejilla: un gráfico, una imagen o una forma. Va
// en el orden de la lista, el último encima, y sale en cada página que toca, recortado a ella.
type Objeto struct {
	X, Y, W, H float64  // la caja, en puntos desde la esquina de la hoja y hacia abajo
	Alt        string   // lo que dice; sin él, un adorno
	Imagen     bool     // es una imagen: sin Alt se cuenta en SinAlt
	Escala     float64  // puntos por unidad de los dibujos
	Dibujos    []Dibujo // desde la esquina de la caja
	Texto      Dibujo   // lo que tiene escrito, encima: es texto y no parte de la figura
}

// tramo es un trozo seguido de un eje en la página: dónde empieza en la hoja, dónde en el papel y
// lo que mide. Con unas filas o columnas sin imprimir por medio hay más de uno.
type tramo struct{ ini, papel, mide float64 }

// tramos son los de una página. `borde` es dónde empieza cada unidad en el papel, que en las filas
// va hacia abajo; los títulos repetidos no cuentan: lo que flota no se repite con ellos.
func tramos(p analisis.PaginaEje, borde []float64) (out []tramo) {
	for i := p.Fijas; i < len(p.Ejes); i++ {
		e := p.Ejes[i]
		if n := len(out) - 1; n >= 0 && math.Abs(out[n].ini+out[n].mide-e.Ini) < 0.01 {
			out[n].mide += e.Medida
			continue
		}
		out = append(out, tramo{ini: e.Ini, papel: borde[i], mide: e.Medida})
	}
	return out
}

func (t tramo) toca(a, largo float64) bool { return a < t.ini+t.mide && a+largo > t.ini }

// objetos pinta los que caen en la página.
func (h *hojaPDF) objetos(t *trozo) {
	d := h.d
	for i := range h.Objetos {
		o := &h.Objetos[i]
		for _, c := range tramos(t.cols, t.xs) {
			for _, f := range tramos(t.filas, t.ys) {
				if !c.toca(o.X, o.W) || !f.toca(o.Y, o.H) {
					continue
				}
				d.cerrarMC()
				fmt.Fprintf(&d.cur.contenido, "q %s %s %s %s re W n\n", ftoa(c.papel), ftoa(f.papel-f.mide), ftoa(c.mide), ftoa(f.mide))
				h.objeto(o, c, f, !h.dichos[i])
				d.cur.contenido.WriteString("Q\n")
				h.dichos[i] = true
			}
		}
	}
}

// objeto pinta uno en un trozo de la página. Solo la primera vez es contenido: en la página
// siguiente no se dice otra vez.
func (h *hojaPDF) objeto(o *Objeto, c, f tramo, primera bool) {
	d := h.d
	x, y := c.papel+o.X-c.ini, f.papel-(o.Y-f.ini)
	pintar := func(s *strings.Builder, dibs ...Dibujo) {
		for _, dib := range dibs {
			dib.X, dib.Y, dib.Escala = dib.X*o.Escala, dib.Y*o.Escala, dib.Escala*o.Escala
			d.dibujar(s, dib, x, y)
		}
	}
	figura := func(s *strings.Builder) { pintar(s, o.Dibujos...) }
	texto := func(s *strings.Builder) { pintar(s, o.Texto) }
	if primera && o.Alt != "" {
		e := d.figura(h.padre, o.Alt, figura)
		e.caja = [4]float64{max(x, c.papel), max(y-o.H, f.papel-f.mide), min(x+o.W, c.papel+c.mide), min(y, f.papel)}
	} else {
		d.artefacto(figura)
	}
	if primera && o.Alt == "" && o.Imagen {
		d.sinAlt++
	}
	switch {
	case len(o.Texto.Trazos) == 0:
	case primera:
		d.elemento("P", h.padre, "", texto)
	default:
		d.artefacto(texto)
	}
}
