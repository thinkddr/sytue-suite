// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLosFiletesDelPanelSeComponenSobreSuPapel: las líneas del panel lateral —su
// `border-r`, el `border-b` de la cabecera del cajón y de la tira de pestañas, el
// `border-t` de una sección y del descargo de las firmas, y el `border-l` de una
// respuesta (Paneles.tsx :847, :851, :873, :1258, :1752 y :1830)— son `border-border` sobre el `menu-surface` del panel
// (`sytue-popover-surface`). A mano, source-over en sRGB con el alfa del borde en un byte
// (.14 → 36/255 = .1412):
//
//	claro   menu-surface (255,255,255): 255 − .1412·(240,226,223) = (221,12 223,09 223,52)
//	        → (221,223,224); Chromium (221,223,224)
//	oscuro  menu-surface #24292b (36,41,43) + .1412·(193,194,193) = (63,25 68,39 70,25)
//	        → (63,68,70); Chromium (62,68,69)
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con esas clases compiladas
// contra theme.css de este árbol, en las cuatro líneas. `ui.NuevoLiso("border")` es el
// borde aplanado sobre `surface`: en oscuro, (57,62,64). Tolerancia: 4 sumando los tres
// canales, como los demás guardianes de bordes.
//
// VISTO EN ROJO (2026-12-14, `go test -overlay`): con filetePanel devolviendo
// `ui.NuevoLiso("border")`, las seis líneas salen (57,62,64) en oscuro; y devolviendo a
// `ui.NuevoLiso("border")` cada sitio por separado —el borde derecho, la tira, la
// cabecera, la sección, la respuesta y el descargo—, sale esa línea sola. La de la
// validación a largo plazo (`seccionLTV`) va por el mismo filetePanel y no se pinta aquí:
// pide un panel de firmas con documento.
func TestLosFiletesDelPanelSeComponenSobreSuPapel(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema string
		rgb  [3]uint8
	}{
		{"claro", [3]uint8{221, 223, 224}},
		{"oscuro", [3]uint8{63, 68, 70}},
	} {
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		comprobar := func(que string, c color.NRGBA) {
			t.Helper()
			dif := func(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }
			if dif(c.R, caso.rgb[0])+dif(c.G, caso.rgb[1])+dif(c.B, caso.rgb[2]) > 4 {
				t.Errorf("%s: %s pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, que, c.R, c.G, c.B, caso.rgb[0], caso.rgb[1], caso.rgb[2])
			}
		}

		// El cajón, pintado: la cabecera, la tira y el borde derecho del panel.
		p := NuevaPantalla(traductorES(t))
		p.panel = NuevoPanelLateral(traductorES(t), &Contenido{Total: 2})
		cajon := p.panelCajon().(*fyne.Container).Objects[1] // el `Objects[0]` es su sombra
		tam := fyne.NewSize(AnchoPanel, 400)
		w := test.NewWindow(container.NewWithoutLayout(cajon))
		w.SetPadded(false)
		w.Resize(tam)
		cajon.Resize(tam)
		img := w.Canvas().Capture()
		escala := float32(img.Bounds().Dx()) / tam.Width
		var lineas []*ui.Liso
		lisosDe(cajon, &lineas)
		n := 0
		for _, l := range lineas {
			s := l.Size()
			if s.Width != tema.Borde && s.Height != tema.Borde {
				continue
			}
			n++
			o := fyne.CurrentApp().Driver().AbsolutePositionForObject(l)
			x, y := o.X+min(s.Width/2, 100), o.Y+min(s.Height/2, 100)
			comprobar(fmt.Sprintf("la línea en (%g,%g)", o.X, o.Y), color.NRGBAModel.Convert(img.At(int(x*escala), int(y*escala))).(color.NRGBA)) //nolint:forcetypeassert // el modelo devuelve eso
		}
		w.Close()
		if n != 3 {
			t.Errorf("%s: el cajón tiene %d líneas y son tres: la cabecera, la tira y el borde derecho", caso.tema, n)
		}

		// Las de dentro de las pestañas, por la pieza que las arma.
		sec := seccion("Comprimir", true, ui.NuevoRotulo("x", tema.TextoSM, ui.Normal, "text")).(*fyne.Container) //nolint:forcetypeassert // con borde es el contenedor
		var deSeccion, deRespuesta, dePie []*ui.Liso
		lisosDe(sec.Objects[0], &deSeccion)
		lisosDe(respuesta("Ana", "Hecho", anchoUtil(), nil, nil), &deRespuesta)
		lisosDe((&panelFirmas{}).pie("Descargo"), &dePie)
		for _, l := range [][]*ui.Liso{deSeccion, deRespuesta, dePie} {
			if len(l) != 1 {
				t.Fatalf("%s: %d líneas donde va una", caso.tema, len(l))
			}
		}
		comprobar("el `border-t` de la sección", deSeccion[0].Color(v))
		comprobar("el `border-l` de la respuesta", deRespuesta[0].Color(v))
		comprobar("el `border-t` del descargo de las firmas", dePie[0].Color(v))
	}
}

// lisosDe junta los ui.Liso que cuelgan de `o`, también dentro de los widgets.
func lisosDe(o fyne.CanvasObject, out *[]*ui.Liso) {
	switch x := o.(type) {
	case *ui.Liso:
		*out = append(*out, x)
	case *fyne.Container:
		for _, h := range x.Objects {
			lisosDe(h, out)
		}
	case fyne.Widget:
		for _, h := range test.WidgetRenderer(x).Objects() {
			lisosDe(h, out)
		}
	}
}

// TestElBotonDelPanelNoPintaSuperficie: el botón secundario del panel lateral
// (Paneles.tsx :727, `border-border text-text … rounded-control border px-2 py-1.5
// text-xs`, y :3295 con `disabled:opacity-40`) no lleva fondo: dentro y detrás de su
// borde se ve el `menu-surface` del panel. A mano (borde .14 → 36/255 = .1412; .4 de
// opacidad → 102/255 = .4):
//
//	claro   relleno (255,255,255); borde (221,223,224) como los filetes de arriba;
//	        rótulo apagado 255 − .4·(240,226,223) = (159 164,6 165,8) → (159,165,166)
//	        Chromium 158: (255,255,255), (221,223,224) y (158,164,165)
//	oscuro  relleno menu-surface (36,41,43); borde (63,68,70); rótulo apagado
//	        (36,41,43) + .4·(193,194,193) = (113,2 118,6 120,2) → (113,119,120)
//	        Chromium: (36,41,43), (62,68,69) y (113,119,120)
//
// El borde del apagado no se mira: sale (44,49,51) donde Chromium pinta (46,52,53),
// porque se apaga el `border` aplanado sobre `surface`. Componerlo antes sobre el panel
// daría (47,52,54), que es justo el `border-subtle` aplanado, y la caja lo recompone
// como tal: (53,58,60).
//
// VISTO EN ROJO (2026-12-14, `go test -overlay`) con el botonPanel de antes, sin `Sobre`:
// en oscuro el relleno salía (29,34,36), una caja más oscura que el panel, el borde
// (57,62,64) y el rótulo apagado (109,114,116). Y con `Accion.sobre` sin mirar `Sobre`.
func TestElBotonDelPanelNoPintaSuperficie(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                  string
		relleno, borde, tinta [3]uint8
	}{
		{"claro", [3]uint8{255, 255, 255}, [3]uint8{221, 223, 224}, [3]uint8{159, 165, 166}},
		{"oscuro", [3]uint8{36, 41, 43}, [3]uint8{63, 68, 70}, [3]uint8{113, 119, 120}},
	} {
		tema.Elegir(caso.tema)
		comprobar := func(que string, c color.Color, want [3]uint8) {
			t.Helper()
			n, _ := color.NRGBAModel.Convert(c).(color.NRGBA)
			dif := func(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }
			if dif(n.R, want[0])+dif(n.G, want[1])+dif(n.B, want[2]) > 4 {
				t.Errorf("%s: %s pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, que, n.R, n.G, n.B, want[0], want[1], want[2])
			}
		}
		vivo := botonPanel("Cancelar", tema.TextoXS, tema.Espacio(1.5), func() {})
		apagado := botonPanel("Guardar", tema.TextoXS, tema.Espacio(1.5), func() {})
		apagado.Inerte = true
		panel := ui.NuevoLiso(fondoPanel)
		w := test.NewTempWindow(t, container.NewStack(panel, container.NewPadded(container.NewVBox(container.NewHBox(vivo), container.NewHBox(apagado)))))
		w.SetPadded(false)
		w.Resize(fyne.NewSize(400, 300))
		img := w.Canvas().Capture()
		p := fyne.CurrentApp().Driver().AbsolutePositionForObject(vivo)
		y := int(p.Y + vivo.Size().Height/2)
		comprobar("el borde del botón", img.At(int(p.X), y), caso.borde)
		comprobar("el relleno del botón", img.At(int(p.X)+3, y), caso.relleno)
		r := test.WidgetRenderer(apagado).(*accionRenderer)
		comprobar("el rótulo del botón apagado", r.rotulos[0].Color, caso.tinta)
	}
}
