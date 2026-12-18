// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLaPaletaLlevaSuAire: las seis muestras son una pieza del grupo con `gap-1.5
// px-0.5`. Medido en Ribbon.tsx real a 1280 el 2026-11-29: la primera en x 196 y cada
// una a 30 de la anterior (24 de muestra y 6 de aire). A los 2 px del grupo se tocaban
// y la elegida, un 10 % mayor, pisaba a la de al lado. VISTO EN ROJO con el hueco del
// grupo.
func TestLaPaletaLlevaSuAire(t *testing.T) {
	tv := traductorES(t)
	b := NuevaBarra(func(c string) string { return tv(c, nil) })
	w := ventanaSinRelleno(b.Objeto())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, AltoBarra()))
	var xs []float32
	todos(w.Content(), func(o fyne.CanvasObject) {
		if m, ok := o.(*ui.MuestraColor); ok {
			xs = append(xs, absoluta(m).X)
		}
	})
	if len(xs) != len(ColoresAnotacion) {
		t.Fatalf("hay %d muestras; la paleta tiene %d", len(xs), len(ColoresAnotacion))
	}
	if math.Abs(float64(xs[0]-196)) > 0.05 {
		t.Errorf("la primera muestra está en x=%g; la web, 196", xs[0])
	}
	for i := 1; i < len(xs); i++ {
		if d := xs[i] - xs[i-1]; math.Abs(float64(d-30)) > 0.05 {
			t.Errorf("la muestra %d va a %g de la anterior; la web, a 30 (24 y 6 de aire)", i, d)
		}
	}
}
