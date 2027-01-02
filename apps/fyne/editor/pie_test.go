// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

type lienzoGris struct{ lienzoDePrueba }

func (*lienzoGris) FondoPie() color.NRGBA { return color.NRGBA{R: 90, G: 90, B: 90, A: 255} }

// Bajo la barra de inicio sigue lo que haya justo encima: la barra de estado o, en un teléfono
// tumbado, que no la tiene, el papel del documento.
func TestLoDeAbajoSigueHastaElBorde(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	defer ui.PieDePrueba(20)()
	for _, c := range []struct {
		lienzo Lienzo
		quiero color.NRGBA
	}{
		{&lienzoGris{}, color.NRGBA{R: 90, G: 90, B: 90, A: 255}},
		{&lienzoDePrueba{}, tema.Color("surface", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))},
	} {
		m := NuevoMarco(&Contexto{Tipo: Hoja, Estado: Listo, Zoom: 100, Lienzo: c.lienzo}, Genericas(), nil)
		w := test.NewTempWindow(t, m)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(750, 330))
		pie := test.WidgetRenderer(m).(*marcoRenderer).pie
		if !pie.Visible() || pie.FillColor != c.quiero || pie.Position().Y != 330 || pie.Size() != fyne.NewSize(750, 20) {
			t.Errorf("tumbado: visible=%v %v en %v mide %v; quería %v", pie.Visible(), pie.FillColor, pie.Position(), pie.Size(), c.quiero)
		}
		w.Resize(fyne.NewSize(1024, 768))
		if pie.Visible() {
			t.Error("con barra de estado pinta otra cosa debajo")
		}
		barra := test.WidgetRenderer(m.estado).Objects()[0]
		if fin := m.estado.Position().Y + barra.Position().Y + barra.Size().Height; fin != 768+20 {
			t.Errorf("la barra de estado acaba en %v", fin)
		}
	}
}
