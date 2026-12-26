// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestElRotuloDeLaPestanaNoTocaElBorde: la píldora iba a 6 de arriba y el rótulo
// debajo, con su línea hasta el último píxel de la barra; las letras quedaban a 3 del
// borde de la pantalla (las capturas de 390 de la auditoría). Píldora y rótulo van
// centrados juntos: el aire de abajo, hasta la letra, no es menor que el de arriba.
func TestElRotuloDeLaPestanaNoTocaElBorde(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	var diario []string
	h := armarDePrueba(t, nuevaFalsa("one", &diario), nuevaFalsa("docs", &diario), nuevaFalsa("sheets", &diario))
	h.w.Resize(fyne.NewSize(390, 844))
	img := h.w.Canvas().Capture()
	barra := h.nav.pestanas
	escala := float32(img.Bounds().Dy()) / h.w.Canvas().Size().Height
	y0 := int((barra.Position().Y + 2*tema.Borde) * escala)
	y1 := int((barra.Position().Y + barra.Size().Height) * escala)
	// La segunda pestaña, que no es la activa: sin píldora pintada, lo de arriba es la
	// marca y lo de abajo, el rótulo.
	x0 := int(barra.Size().Width / 3 * escala)
	x1 := int(barra.Size().Width * 2 / 3 * escala)
	fondo := img.At(x0+2, y1-1)
	distinta := func(y int) bool {
		for x := x0 + 2; x < x1-2; x++ {
			if difiere(img, x, y, fondo) {
				return true
			}
		}
		return false
	}
	arriba, abajo := -1, -1
	for y := y0; y < y1; y++ {
		if distinta(y) {
			if arriba < 0 {
				arriba = y
			}
			abajo = y
		}
	}
	if arriba < 0 {
		t.Fatal("la pestaña no pinta nada")
	}
	aireArriba := float32(arriba-y0) / escala
	aireAbajo := float32(y1-1-abajo) / escala
	if aireAbajo < tema.Espacio(1.5) || aireAbajo+1 < aireArriba {
		t.Fatalf("la letra del rótulo queda a %.1f del borde de abajo, con %.1f de aire arriba", aireAbajo, aireArriba)
	}
}

func difiere(img image.Image, x, y int, c interface{ RGBA() (r, g, b, a uint32) }) bool {
	r1, g1, b1, _ := img.At(x, y).RGBA()
	r2, g2, b2, _ := c.RGBA()
	d := func(a, b uint32) uint32 {
		if a > b {
			return a - b
		}
		return b - a
	}
	return d(r1, r2)+d(g1, g2)+d(b1, b2) > 3*0x1800
}
