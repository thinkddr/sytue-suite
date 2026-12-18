// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestElInterroganteDeLosAlbumesAbreLaHojaDeLaSuite: en los álbumes Photos no tiene hoja
// propia (la suya es la de la galería y la del visor), así que «?» abre la de la suite,
// como en la web (`HojaDeAtajos.tsx`). Se monta como en conjunto.Solo: la barra primero y
// la app, que se queda la ranura de runas, al arrancar.
//
// PEDIDO (roadmap, «Notepads, 5 + 5 mejoras»): «la que pone su ranura de teclas después
// de montar la barra de la suite se queda sin la hoja de «?»».
// VISTO EN ROJO (2026-12-06): con `SetOnTypedRune(a.runaSuelta)` en `Arrancar`, en los
// álbumes «?» no abre nada («“?” en los álbumes abre 0 hojas»).
func TestElInterroganteDeLosAlbumesAbreLaHojaDeLaSuite(t *testing.T) {
	a, w := appDePrueba(t, &servicioFalso{fotos: fotosDelServicio(4), porPagina: 100})
	barra, parar := ui.BarraSuiteDePrueba(a.v.T, iconos.Photos)
	t.Cleanup(parar)
	w.SetContent(barra.Montar(a.Objeto()))
	w.Resize(fyne.NewSize(1280, 800))
	_ = w.Canvas().Capture()
	a.Arrancar()
	a.Ir(RutaAlbumes)

	c := w.Canvas()
	fyne.DoAndWait(func() { c.OnTypedRune()('?') })
	var hojas []*ui.Dialogo
	var mirar func(fyne.CanvasObject)
	mirar = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Dialogo:
			hojas = append(hojas, x)
		case *fyne.Container:
			for _, h := range x.Objects {
				mirar(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(x).Objects() {
				mirar(h)
			}
		}
	}
	for _, o := range c.Overlays().List() {
		mirar(o)
	}
	if len(hojas) != 1 || hojas[0].Titulo != a.v.Traduce("shell.shortcuts.title") {
		t.Fatalf("“?” en los álbumes abre %d hojas", len(hojas))
	}
}
