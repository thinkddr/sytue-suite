// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestElRecuadroDejaVerSuFondo: las fichas del panel lateral (Adjuntos, Firmas, Buscar,
// Comentarios) son `<li class="border-border rounded-md border p-2">` (Paneles.tsx :477
// y :1167), sin fondo, dentro del `aside` `sytue-popover-surface` de :847, que pinta
// `menu-surface`. Se ve el fondo de detrás con el borde compuesto encima. El recuadro
// era `surface`, que en oscuro es #1d2224 dentro de un panel #24292b.
//
// Puntos, sobre su fondo: el interior a 5 del canto y el canto a media altura.
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con la hoja de @sytue/office
// compilada de este árbol (`tailwindcss -i src/styles/global.css`), el `aside` y la ficha
// con sus cadenas de clases. Los ESPERADOS son la cuenta a mano desde colors.css,
// source-over en sRGB, x + α·(tinta − x), con el alfa en un byte (.14 → 36/255 = .1412);
// tolerancia, 4 sumando los tres canales.
//
//	claro   interior  (255,255,255); Chromium (255,255,255)
//	        borde     255 − .1412·(240,226,223) = (221,12 223,09 223,52) → (221,223,224);
//	                  Chromium (221,223,224)
//	oscuro  interior  (36,41,43); Chromium (36,41,43)
//	        borde     (36,41,43) + .1412·(193,194,193) = (63,25 68,39 70,25) → (63,68,70);
//	                  Chromium (62,68,69)
//
// En claro `surface` es el mismo blanco: esto se ve en oscuro. VISTO EN ROJO
// (2026-12-13, con `go test -overlay` y el relleno de antes, `surface`, en una copia), en
// oscuro: el interior (29,34,36) y el borde, compuesto sobre él, (57,62,64).
func TestElRecuadroDejaVerSuFondo(t *testing.T) {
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

		const ancho, alto, m = 263, 50, 12
		fondo := canvas.NewRectangle(tema.Color(fondoPanel, v))
		fondo.Resize(fyne.NewSize(ancho+2*m, alto+2*m))
		ficha := nuevoRecuadro(canvas.NewRectangle(tema.Color(fondoPanel, v)))
		ficha.Move(fyne.NewPos(m, m))
		ficha.Resize(fyne.NewSize(ancho, alto))
		w := ventanaSinRelleno(&fyne.Container{Objects: []fyne.CanvasObject{fondo, ficha}})
		w.Resize(fondo.Size())
		img := w.Canvas().Capture()
		w.Close()
		mirarRecuadro(t, caso.tema+", el del panel", img, fyne.NewPos(m, m), ficha.Size(), caso.interior, caso.borde)
	}
}

// mirarRecuadro compara el interior (a 5 del canto) y el canto (a media altura) de la
// ficha que está en `en` con 4 de tolerancia sumando los tres canales.
func mirarRecuadro(t *testing.T, que string, img image.Image, en fyne.Position, tam fyne.Size, interior, borde [3]uint32) {
	t.Helper()
	x, y := int(en.X), int(en.Y)
	for _, p := range []struct {
		que  string
		x, y int
		rgb  [3]uint32
	}{
		{"el interior", x + 5, y + 5, interior},
		{"el borde", x, y + int(tam.Height/2), borde},
	} {
		cr, cg, cb, _ := img.At(p.x, p.y).RGBA()
		dif := func(a, b uint32) uint32 { return max(a, b) - min(a, b) }
		if dif(cr>>8, p.rgb[0])+dif(cg>>8, p.rgb[1])+dif(cb>>8, p.rgb[2]) > 4 {
			t.Errorf("%s: %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", que, p.que, p.x, p.y, cr>>8, cg>>8, cb>>8, p.rgb[0], p.rgb[1], p.rgb[2])
		}
	}
}
