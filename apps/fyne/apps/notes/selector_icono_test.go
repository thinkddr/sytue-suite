// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// TestElSelectorDeIconoNoRecortaSusRotulos: tres columnas en todos los anchos y `px-1.5`
// en cada casilla (IconPickerModal.tsx). Con cuatro y `p-3`, el diálogo dejaba 56 px al
// rótulo y «Destacada» y «Encabezado» salían cortados; en el teléfono, «Encabeza…».
// Y la raya de «Sin icono» ocupa lo que un glifo de 22: con su línea de `text-xs`, su
// rótulo quedaba más alto que los de al lado. La pareja web es `selector-icono.test.tsx`.
func TestElSelectorDeIconoNoRecortaSusRotulos(t *testing.T) {
	for _, tam := range []fyne.Size{{Width: 1280, Height: 800}, {Width: 360, Height: 740}} {
		p, w := montarCaptura(t, tam.Width, tam.Height, "columns")
		conIconoPin(p)
		p.dialogoIcono(p.notas[3])
		p.Repintar()
		y := map[string]float32{}
		d := fyne.CurrentApp().Driver()
		for _, o := range w.Canvas().Overlays().List() {
			recorrer(o, func(o fyne.CanvasObject) {
				if tx, ok := o.(*canvas.Text); ok && o.Visible() {
					// El título ya trae sus puntos («Configurar icono…»).
					if strings.HasSuffix(tx.Text, "…") && tx.Text != p.tr.T("note.setIcon", nil) {
						t.Errorf("a %v, un rótulo sale cortado: %q", tam.Width, tx.Text)
					}
					y[tx.Text] = d.AbsolutePositionForObject(o).Y
				}
			})
		}
		sin, nota := y[p.tr.T("icon.none", nil)], y[p.tr.T("icon.note", nil)]
		if sin == 0 || nota == 0 || sin != nota {
			t.Errorf("a %v, «Sin icono» va a y=%v y «Nota» a y=%v", tam.Width, sin, nota)
		}
	}
}

// recorrer visita o y todo lo que pinta, contenedores y renderers.
func recorrer(o fyne.CanvasObject, f func(fyne.CanvasObject)) {
	f(o)
	switch c := o.(type) {
	case *fyne.Container:
		for _, h := range c.Objects {
			recorrer(h, f)
		}
	case fyne.Widget:
		for _, h := range test.WidgetRenderer(c).Objects() {
			recorrer(h, f)
		}
	}
}
