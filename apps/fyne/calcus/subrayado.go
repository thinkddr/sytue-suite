// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// subrayar pinta, debajo de cada trozo subrayado de la celda, la raya que no es la simple: doble, o de
// contabilidad, que va más abajo que la «g» y la «p». La simple la pone la letra.
//
// ponytail: un texto girado se queda con la simple.
func (cp *celdaPintada) subrayar(clase string) {
	if clase == "" {
		return
	}
	puestas := 0
	raya := func(t *canvas.Text, y, grosor float32) {
		if puestas == len(cp.rayas) {
			r := canvas.NewRectangle(t.Color)
			cp.rayas, cp.caja.objs = append(cp.rayas, r), append(cp.caja.objs, r)
		}
		r := cp.rayas[puestas]
		puestas++
		r.FillColor = t.Color
		r.Move(fyne.NewPos(t.Position().X, y))
		r.Resize(fyne.NewSize(t.MinSize().Width, grosor))
		r.Show()
		r.Refresh()
	}
	for _, t := range append([]*canvas.Text{cp.texto}, cp.mas...) {
		if !t.Visible() || !t.TextStyle.Underline {
			continue
		}
		t.TextStyle.Underline = false
		_, base := fyne.CurrentApp().Driver().RenderedTextSize("x", t.TextSize, t.TextStyle, t.FontSource)
		grosor, baja := max(t.TextSize/16, 1), t.TextSize*ui.SubrayadoLetra
		if strings.HasSuffix(clase, "Accounting") {
			baja = t.TextSize * 0.25
		}
		y := t.Position().Y + base + baja
		raya(t, y, grosor)
		if strings.HasPrefix(clase, "double") {
			raya(t, y+2*grosor, grosor)
		}
	}
}
