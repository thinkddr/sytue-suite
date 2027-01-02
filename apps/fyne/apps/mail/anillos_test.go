// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// anilloQueTapa dice si, con el foco, ese control pinta un anillo RELLENO sin una caja opaca
// que le cubra el centro: su rótulo queda sobre un bloque del color del anillo. Un control sin
// fondo pide el aro `Abierto()` (ui/foco.go).
func anilloQueTapa(w fyne.Widget) bool {
	relleno, tapado := false, false
	t := w.Size()
	for _, o := range test.WidgetRenderer(w).Objects() {
		r, ok := o.(*canvas.Rectangle)
		if !ok || !r.Visible() || r.FillColor == nil {
			continue
		}
		_, _, _, a := r.FillColor.RGBA()
		p, s := r.Position(), r.Size()
		switch {
		case a == 0:
		case p.X < 0 && p.Y < 0 && p.X+s.Width > t.Width && p.Y+s.Height > t.Height:
			relleno, tapado = true, false
		case a == 0xffff && s.Width >= t.Width-1 && s.Height >= t.Height-1:
			tapado = true
		}
	}
	return relleno && !tapado
}

// VISTO EN ROJO: «No leídos», «Destacados» y «Con adjuntos» eran un bloque de color al llegar a
// ellos con el tabulador. Solo se veía en la ventana.
func TestNingunAnilloTapaElRotulo(t *testing.T) {
	for _, tam := range []fyne.Size{fyne.NewSize(1280, 800), fyne.NewSize(390, 780)} {
		movil := tam.Width < ui.Estrecho
		t.Run(fmt.Sprint(tam.Width), func(t *testing.T) {
			if movil {
				t.Cleanup(ui.TactilDePrueba(true))
			}
			b, _ := buzonDePrueba(t, servicioDeEjemplo())
			v := test.NewWindow(b.P.Objeto())
			t.Cleanup(v.Close)
			v.SetPadded(false)
			v.Resize(tam)
			b.Arrancar(context.Background())
			vistos, malos := 0, map[string]bool{}
			mirar := func(donde string, raiz fyne.CanvasObject) {
				var ws []fyne.Focusable
				recorrer(raiz, func(o fyne.CanvasObject) {
					if f, ok := o.(fyne.Focusable); ok {
						ws = append(ws, f)
					}
				})
				for _, f := range ws {
					w, ok := f.(fyne.Widget)
					if !ok {
						continue
					}
					vistos++
					f.FocusGained()
					if anilloQueTapa(w) {
						malos[fmt.Sprintf("%s: %T", donde, f)] = true
					}
					f.FocusLost()
				}
			}
			mirar("lista", v.Content())
			b.Abrir(b.P.Bandeja.Conversaciones[0])
			mirar("lector", v.Content())
			b.Redactar()
			mirar("redactor", v.Content())
			for _, o := range v.Canvas().Overlays().List() {
				mirar("encima", o)
			}
			for m := range malos {
				t.Error(m)
			}
			if vistos < 30 {
				t.Errorf("solo %d controles", vistos)
			}
		})
	}
}
