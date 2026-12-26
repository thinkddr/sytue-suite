// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

func TestElPanelTraslucidoOcultaElDocumento(t *testing.T) {
	tema.Elegir("traslucido")
	t.Cleanup(func() { tema.Elegir("") })
	tam := fyne.NewSize(AnchoPanel, 400)
	for _, caso := range []struct {
		nombre string
		y      float32
		crear  func() fyne.CanvasObject
	}{
		{"panel", 300, func() fyne.CanvasObject {
			return NuevoPanelLateral(traductorES(t), &Contenido{}).Objeto()
		}},
		{"cabecera del cajón", 5, func() fyne.CanvasObject {
			p := NuevaPantalla(traductorES(t))
			p.panel = NuevoPanelLateral(traductorES(t), &Contenido{})
			return p.panelCajon()
		}},
	} {
		panel := caso.crear()
		panel.Resize(tam)
		for _, fondo := range []color.NRGBA{{R: 255, A: 255}, {B: 255, A: 255}} {
			debajo := canvas.NewRectangle(fondo)
			debajo.Resize(tam)
			w := test.NewWindow(container.NewWithoutLayout(debajo, panel))
			w.SetPadded(false)
			w.Resize(tam)
			img := w.Canvas().Capture()
			escala := float32(img.Bounds().Dx()) / tam.Width
			got := px(img, int(100*escala), int(caso.y*escala))
			if want := tema.Color("menu-surface", tema.Translucido); got != want {
				t.Errorf("el PDF %v se mezcla con %s: %v; el papel opaco es %v", fondo, caso.nombre, got, want)
			}
			w.Close()
		}
	}
}

// TestLaSombraDelCajonEsLaUtilidad: en estrecho el panel es un cajón con
// `max-lg:shadow-xl` (Paneles.tsx :847), la UTILIDAD: en oscuro Chromium 158 calcula
// `rgba(14, 26, 20, 0.2) 0px 24px 48px` —alfa 0,2·255 = 51—, la del claro, y el token
// `var(--shadow-xl)` pasaría al negro al 65 %. Diez px bajo una caja de 100 sobre `bg`
// oscuro (22,27,29): con la utilidad (20,26,27), con el token (12,14,15).
//
// VISTO EN ROJO (2026-12-14, `go test -overlay`) con `ui.NuevaSombra(tema.SombraXL, 0)`,
// la de antes: en oscuro, negro con alfa 166.
func TestLaSombraDelCajonEsLaUtilidad(t *testing.T) {
	p := NuevaPantalla(traductorES(t))
	p.panel = NuevoPanelLateral(traductorES(t), &Contenido{})
	p.panelCajon()
	want := []tema.CapaSombra{{DesplY: 24, Desenfoque: 48, Color: color.NRGBA{R: 14, G: 26, B: 20, A: 51}}}
	for nombre, v := range map[string]tema.Variante{"claro": tema.Claro, "oscuro": tema.Oscuro} {
		if got := p.sombraCajon.Capas(v); !slices.Equal(got, want) {
			t.Errorf("en %s el cajón lleva %+v y la web, en los dos temas, %+v", nombre, got, want)
		}
	}
}
