// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"os"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
)

// TestCapturasEsteticas deja con SYTUE_CAPTURAS el mes de Calendar montado bajo la barra
// de la suite, como `cmd/calendar`, en las ocho combinaciones de la auditoría del
// 2026-11-24 (ver `montaje.Capturar`). Es la que hacía falta para «Calendar sin “+” en
// el teléfono en vertical»: las capturas del paquete pintan la app sola, sin la barra
// que la recoloca en el teléfono.
//
// Además de dejarlas (y solo entonces: sin la variable `Capturar` no monta nada),
// comprueba lo que se fue a mirar: en el teléfono el «+» flotante está, visible y dentro
// de la ventana, también con la barra puesta. VISTO EN ROJO quitando el botón de
// `capaFlotante`. Mirado el 2026-12-05: sale abajo a la derecha.
func TestCapturasEsteticas(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	a, w := appTelefono(t)
	montaje.Capturar(t, w, "calendar-mes", iconos.Calendar, func(m montaje.MedidaCaptura) {
		a.pintar()
		if !m.Tactil {
			return
		}
		var fab *ui.BotonFlotante
		recorrer(w.Canvas().Content(), func(o fyne.CanvasObject) {
			if f, es := o.(*ui.BotonFlotante); es && f.Visible() {
				fab = f
			}
		})
		if fab == nil {
			t.Fatalf("%s: con la barra de la suite no está el «+» flotante", m.Nombre)
		}
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(fab)
		if fin := pos.Add(fyne.NewPos(fab.Size().Width, fab.Size().Height)); fin.X > m.Tam.Width || fin.Y > m.Tam.Height || pos.X < 0 || pos.Y < 0 {
			t.Errorf("%s: el «+» flotante cae en %v–%v, fuera de la ventana de %v", m.Nombre, pos, fin, m.Tam)
		}
	})
}
