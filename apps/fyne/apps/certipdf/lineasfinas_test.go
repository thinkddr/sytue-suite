// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"math"
	"strings"
	"testing"
)

// gruesoEn es lo que mide, en píxeles, lo pintado en la columna de en medio de una hoja.
func gruesoEn(img image.Image) float64 {
	var suma float64
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		r, _, _, _ := img.At(b.Min.X+b.Dx()/2, y).RGBA()
		suma += 1 - float64(r)/0xffff
	}
	return suma
}

// Con las líneas finas, los trazos van a un píxel a cualquier zoom, y también bajo la lupa. No es
// cosa del documento ni endereza la vista, y se recuerda.
func TestVerLasLineasFinas(t *testing.T) {
	memoria := memoriaDePrueba{}
	p, _, _ := abrirDeVerdad(t, pdfDeHojas("20 w 0 400 m 600 400 l S\n"), func(p *Pantalla) { p.Almacen = memoria })
	grueso := func() (g float64) {
		t.Helper()
		hasta(t, func() bool {
			if p.imagenes[1] == nil {
				return false
			}
			g = gruesoEn(p.imagenes[1])
			return true
		})
		return g
	}
	if g, quiero := grueso(), 20*p.escala; math.Abs(g-quiero) > 1 {
		t.Fatalf("de entrada mide %v; quería %v", g, quiero)
	}
	p.girarVista()
	datos := string(p.doc.datos)
	botonDeVer(t, p, "pdf.view.thinLines").Tapped(nil)
	if g := grueso(); math.Abs(g-1) > 0.1 {
		t.Errorf("fina mide %v", g)
	}
	if !botonDeVer(t, p, "pdf.view.thinLines").Pulsado || p.giro != 90 || string(p.doc.datos) != datos {
		t.Errorf("el giro queda a %d", p.giro)
	}
	if !strings.Contains(memoria[claveReglas], `"finas":true`) {
		t.Errorf("no se recuerda: %q", memoria[claveReglas])
	}
	p.CambiarZoom(1)
	if g := grueso(); p.escala < 1.5 || math.Abs(g-1) > 0.1 {
		t.Errorf("a %v mide %v", p.escala, g)
	}
	p.girarVista()
	p.girarVista()
	p.girarVista()
	p.alternarLupa()
	hasta(t, func() bool { return p.lupa.nitida != nil })
	if g := gruesoEn(p.lupa.nitida); math.Abs(g-1) > 0.1 {
		t.Errorf("en la lupa mide %v", g)
	}
	botonDeVer(t, p, "pdf.view.thinLines").Tapped(nil)
	if g, quiero := grueso(), 20*p.escala; math.Abs(g-quiero) > 1 {
		t.Errorf("al quitarlas mide %v; quería %v", g, quiero)
	}
	hasta(t, func() bool { return gruesoEn(p.lupa.nitida) > 20 })

	otra, _, _ := abrirDeVerdad(t, pdfDeHojas("20 w 0 400 m 600 400 l S\n"), func(p *Pantalla) { p.Almacen = memoriaDePrueba{claveReglas: `{"finas":true}`} })
	if g := gruesoEn(otra.imagenes[1]); math.Abs(g-1) > 0.1 {
		t.Errorf("al abrir otro mide %v", g)
	}
}
