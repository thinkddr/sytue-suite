// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"math"
	"slices"
	"strconv"
)

// Lo que se convierte seguido pierde el fondo de la hoja: una foto, un degradado. El texto claro que
// iba encima no se vería sobre el papel, y se queda sin su color.

// legible es el documento sin los colores que no se ven sobre lo que llevan detrás.
func legible(d Documento) Documento {
	d.Hojas = slices.Clone(d.Hojas)
	for i := range d.Hojas {
		d.Hojas[i].Piezas = legibles(d.Hojas[i].Piezas, "")
	}
	return d
}

func legibles(ps []Pieza, fondo string) []Pieza {
	ps = slices.Clone(ps)
	for i := range ps {
		p := &ps[i]
		suyo := cual(p.Relleno, fondo)
		p.Tramos = slices.Clone(p.Tramos)
		for k := range p.Tramos {
			if l := &p.Tramos[k].Letra; !seVe(l.Color, cual(l.Resaltado, suyo)) {
				l.Color = ""
				if Oscuro(cual(l.Resaltado, suyo)) {
					l.Color = "ffffff"
				}
			}
		}
		p.Filas = slices.Clone(p.Filas)
		for f := range p.Filas {
			p.Filas[f].Celdas = slices.Clone(p.Filas[f].Celdas)
			for c := range p.Filas[f].Celdas {
				x := &p.Filas[f].Celdas[c]
				x.Piezas = legibles(x.Piezas, x.Fondo)
			}
		}
	}
	return ps
}

// seVe dice si un color se distingue de otro. Vacíos son el negro de la letra y el blanco del papel.
func seVe(letra, fondo string) bool {
	a, b := claridad(cual(letra, "000000")), claridad(cual(fondo, "ffffff"))
	return (max(a, b)+0.05)/(min(a, b)+0.05) >= 1.25
}

// Oscuro dice si sobre ese color se lee mejor en blanco.
func Oscuro(color string) bool { return color != "" && claridad(color) < 0.18 }

// claridad es la luminancia relativa de un «rrggbb» (WCAG 2).
func claridad(color string) float64 {
	v, err := strconv.ParseUint(color, 16, 32)
	if err != nil {
		return 0
	}
	lineal := func(x uint64) float64 {
		c := float64(x&0xff) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lineal(v>>16) + 0.7152*lineal(v>>8) + 0.0722*lineal(v)
}
