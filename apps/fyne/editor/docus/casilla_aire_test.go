// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
)

// TestElAroDelCampoNoTocaLaLetra: el aro del foco (2 px fuera de la caja) se pintaba
// sobre el único espacio entre la palabra y la casilla, y rellenando «Acepto ☑ las
// bases» la caja enfocada tocaba las dos palabras. Cada campo lleva a los lados el sitio
// del aro y algo de aire (`margin: 0 calc(0.15em + 2px)` de editor.css).
func TestElAroDelCampoNoTocaLaLetra(t *testing.T) {
	f, _ := folioFormulario(t)
	vistos := 0
	for _, c := range f.cajas {
		for _, l := range c.lineas {
			for _, p := range l.piezas {
				if p.campo == nil {
					continue
				}
				vistos++
				x := c.izq + l.x0 + p.x
				var fc *fichaCampo
				for _, ficha := range f.fichasCampo() {
					if ficha.campo == p.campo {
						fc = &ficha
					}
				}
				if fc == nil {
					t.Fatalf("el campo %q no tiene ficha", p.campo.Nombre)
				}
				aire := aroFicha + 0.1*p.est.Tamano
				if izq, der := fc.x-x, x+p.ancho-(fc.x+fc.w); izq < aire || der < aire {
					t.Errorf("campo %q: %.1f a la izquierda y %.1f a la derecha de su caja; el aro necesita %.1f", p.campo.Nombre, izq, der, aire)
				}
			}
		}
	}
	if vistos != 3 {
		t.Fatalf("hay %d campos en la maqueta", vistos)
	}
}

// TestLaCasillaSinMarcarSeVe: la caja vacía, con el filete del folio (1,4:1 sobre el
// papel), apenas se distinguía; y rellenando, con el latón al 35 %, 1,7:1. Una casilla no
// tiene texto que la anuncie: su borde pide 3:1 (WCAG 1.4.11) en los dos modos.
func TestLaCasillaSinMarcarSeVe(t *testing.T) {
	f, _ := folioFormulario(t)
	borde := func() color.NRGBA {
		t.Helper()
		for _, c := range f.cajas {
			for _, l := range c.lineas {
				for _, p := range l.piezas {
					if p.campo == nil || p.campo.Tipo != rico.CampoCasilla {
						continue
					}
					objs := f.pintarFicha(nil, p, 0, 20, 0, 0, 1, false)
					return objs[len(objs)-1].(*canvas.Rectangle).StrokeColor.(color.NRGBA)
				}
			}
		}
		t.Fatal("sin casilla")
		return color.NRGBA{}
	}
	if r := contrasteSobrePapel(borde()); r < 3 {
		t.Errorf("la casilla vacía tiene el borde a %.2f:1 del papel", r)
	}
	f.AlternarRellenar()
	if r := contrasteSobrePapel(borde()); r < 3 {
		t.Errorf("rellenando, la casilla vacía tiene el borde a %.2f:1 del papel", r)
	}
}

// contrasteSobrePapel es la razón de WCAG de c, compuesto sobre el papel blanco.
func contrasteSobrePapel(c color.NRGBA) float64 {
	luz := func(v float64) float64 {
		v /= 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	a := float64(c.A) / 255
	sobre := func(x uint8) float64 { return luz(float64(x)*a + 255*(1-a)) }
	l := 0.2126*sobre(c.R) + 0.7152*sobre(c.G) + 0.0722*sobre(c.B)
	return 1.05 / (l + 0.05)
}
