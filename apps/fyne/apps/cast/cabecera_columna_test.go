// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestElTituloDeLaCabeceraVaEnLaColumna: la cabecera a sangre llevaba el `px-4` de la
// suite y las secciones el `px-4 sm:px-6` de la página; desde `sm` «Inicio» y «Emitir»
// quedaban 8 px por fuera de la columna (auditoría del 2026-12-22). El título empieza
// donde empiezan las secciones, en el teléfono y en el escritorio.
func TestElTituloDeLaCabeceraVaEnLaColumna(t *testing.T) {
	for _, ancho := range []float32{390, 1020} {
		v := vistaDePrueba(t, tema.Claro)
		v.Ventana = ancho
		p := PantallaInicio(v, Inicio{Mios: misVideos()})
		w := test.NewWindow(p)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(ancho, 900))
		w.Canvas().Capture()
		var cab *ui.CabeceraApp
		for _, o := range p.Objects {
			if c, es := o.(*ui.CabeceraApp); es {
				cab = c
			}
		}
		titulo := textoLlamado(cab, v.Traduce("home.title"))
		if titulo == nil {
			t.Fatalf("a %v no encuentro el título de la cabecera", ancho)
		}
		x, _ := CajaPagina(ancho)
		got := fyne.CurrentApp().Driver().AbsolutePositionForObject(titulo).X
		if got != x {
			t.Errorf("a %v el título empieza en x=%v y las secciones en x=%v", ancho, got, x)
		}
		w.Close()
	}
}

// textoLlamado busca, en el árbol de o, el texto pintado que dice exactamente eso.
func textoLlamado(o fyne.CanvasObject, texto string) *canvas.Text {
	switch v := o.(type) {
	case *canvas.Text:
		if v.Text == texto {
			return v
		}
	case *fyne.Container:
		for _, h := range v.Objects {
			if t := textoLlamado(h, texto); t != nil {
				return t
			}
		}
	case fyne.Widget:
		for _, h := range test.WidgetRenderer(v).Objects() {
			if t := textoLlamado(h, texto); t != nil {
				return t
			}
		}
	}
	return nil
}
