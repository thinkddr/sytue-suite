// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestElHiloDejaVerElPanel: cada hilo del panel de comentarios (PanelComentarios.tsx
// :144) es `<li class="border-border flex flex-col gap-2 rounded-md border p-3">`, sin
// fondo, dentro del Modal lateral: se ve su `panel-surface`, con el borde compuesto
// encima. Las respuestas van en un `<ul class="border-border … border-l-2 pl-3">`: la
// raya, del mismo borde sobre el mismo panel.
//
// Puntos, sobre el panel, con una raíz de 20 de alto y una respuesta de 18 (dos rellenos
// a medida): el interior a 5 del canto, el canto a media altura y la raya, que empieza
// tras el borde y el `p-3` (13 del canto, como en Chromium: el hilo en x = 45 y su
// `<ul>` de respuestas en x = 58), a media altura de la respuesta.
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con la hoja de Bases compilada
// de este árbol (`tailwindcss -i src/styles/app.css`), el hilo con sus cadenas de clases
// dentro de un panel con las de Modal.tsx. Los ESPERADOS son la cuenta a mano desde
// colors.css, source-over en sRGB, x + α·(tinta − x), con el alfa en un byte (.14 →
// 36/255 = .1412); tolerancia, 4 sumando los tres canales.
//
//	claro   interior  panel-surface (255,255,255); Chromium (255,255,255)
//	        borde     255 − .1412·(240,226,223) = (221,12 223,09 223,52) → (221,223,224);
//	                  Chromium (221,223,224); la raya, igual
//	oscuro  interior  panel-surface #24292b (36,41,43); Chromium (36,41,43)
//	        borde     (36,41,43) + .1412·(193,194,193) = (63,25 68,39 70,25) → (63,68,70);
//	                  Chromium (62,68,69); la raya, igual
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay` y la caja y la raya de antes en una
// copia): en oscuro, el interior (29,34,36), el `surface`, y la raya (57,62,64), el borde aplanado
// sobre `surface`. El canto, con el trazo de Fyne a caballo del contorno, sale a media
// fuerza: (238,239,240) en claro y (43,48,50) en oscuro. Y con el `p-3` contado desde el
// canto y no desde dentro del borde, todo lo de dentro cae un píxel antes: la segunda
// columna de la raya queda en el relleno, (255,255,255) en claro y en oscuro (29,34,36)
// con la caja de antes o (36,41,43) con la nueva. Cada arreglo, quitado
// en su mutante, falla solo: la caja de antes (interior, canto y raya desplazada), la raya
// sobre `surface` (las dos columnas en oscuro) y el margen sin el borde (la raya).
func TestElHiloDejaVerElPanel(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema            string
		interior, borde [3]uint32
	}{
		{"claro", [3]uint32{255, 255, 255}, [3]uint32{221, 223, 224}},
		{"oscuro", [3]uint32{36, 41, 43}, [3]uint32{63, 68, 70}},
	} {
		// La caja compone el borde con el tema de la app.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		relleno := func(alto float32) fyne.CanvasObject {
			r := canvas.NewRectangle(tema.Color(fondoComentarios, v))
			r.SetMinSize(fyne.NewSize(0, alto))
			return r
		}
		h := recuadro(v, container.New(ui.Columna{Hueco: tema.Espacio(2)}, relleno(20), respuesta(v, relleno(18))))
		const ancho, m = 398, 12
		alto := h.MinSize().Height
		fondo := canvas.NewRectangle(tema.Color("panel-surface", v))
		fondo.Resize(fyne.NewSize(ancho+2*m, alto+2*m))
		h.Move(fyne.NewPos(m, m))
		h.Resize(fyne.NewSize(ancho, alto))
		w := test.NewWindow(&fyne.Container{Objects: []fyne.CanvasObject{fondo, h}})
		w.SetPadded(false)
		w.Resize(fondo.Size())
		img := w.Canvas().Capture()
		w.Close()
		for _, p := range []struct {
			que  string
			x, y int
			rgb  [3]uint32
		}{
			{"el interior", m + 5, m + 5, caso.interior},
			{"el borde", m, m + int(alto/2), caso.borde},
			{"la raya", m + 13, m + 13 + 20 + 8 + 9, caso.borde},
			{"la raya, su segunda columna", m + 14, m + 13 + 20 + 8 + 9, caso.borde},
		} {
			r, g, b, _ := img.At(p.x, p.y).RGBA()
			dif := func(a, b uint32) uint32 { return max(a, b) - min(a, b) }
			if dif(r>>8, p.rgb[0])+dif(g>>8, p.rgb[1])+dif(b>>8, p.rgb[2]) > 4 {
				t.Errorf("%s: %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, p.que, p.x, p.y, r>>8, g>>8, b>>8, p.rgb[0], p.rgb[1], p.rgb[2])
			}
		}
	}
}
