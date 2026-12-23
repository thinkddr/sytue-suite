// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLasNotasDeLecturaLlevanLaSombraDeLaWeb: cada nota de NotasSoloLectura
// (PublicNotebook.tsx :166) es `bg-surface border-border rounded-lg border p-4
// shadow-sm`, y en Notepads se ve dentro del Modal de importar, sobre su `panel-surface`.
// La sombra es la UTILIDAD `shadow-sm`, en la que Tailwind v4 escribe los valores del
// tema claro: en oscuro el `box-shadow` calculado de Chromium sigue siendo `0 1px 2px
// rgba(14,26,20,.06), 0 1px 3px rgba(14,26,20,.08)`, no el negro de `--shadow-sm`.
//
// Puntos, con una nota: el relleno a 5 del canto, el canto a media altura y la sombra en
// la primera fila de debajo, en mitad del ancho. Esa fila tiene su centro 0,5 bajo el
// canto, y cada capa es la caja bajada 1 px y desenfocada con σ = desenfoque/2: el punto
// queda 0,5 DENTRO del canto de la capa. Cobertura Φ(0,5/1) = .6915 en la de 2 px y
// Φ(0,5/1,5) = .6306 en la de 3 px; con el alfa en un byte (.06 → 15/255 = .0588,
// .08 → 20/255 = .0784), .0407 y .0494, y las dos juntas 1 − (1 − .0407)(1 − .0494) =
// .0881 de la tinta (14,26,20). Las demás cuentas, como siempre: source-over en sRGB,
// x + α·(tinta − x), con .14 → 36/255 = .1412.
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con la hoja de Notes compilada
// de este árbol (`tailwindcss -i src/styles/app.css`), la cadena de clases de la nota
// dentro de un panel con las de Modal.tsx. Tolerancia: 4 sumando los tres canales.
//
//	claro   relleno   surface (255,255,255); Chromium (255,255,255)
//	        borde     255 − .1412·(240,226,223) = (221,12 223,09 223,52) → (221,223,224);
//	                  Chromium (221,223,224)
//	        sombra    255 − .0881·(241,229,235) = (233,77 234,82 234,30) → (234,235,234);
//	                  Chromium (232,234,233)
//	oscuro  relleno   surface #1d2224 (29,34,36); Chromium (29,34,36)
//	        borde     (29,34,36) + .1412·(200,201,200) = (57,24 62,38 64,24) → (57,62,64);
//	                  Chromium (56,62,63)
//	        sombra    sobre el panel #24292b: (36,41,43) − .0881·(22,15,23) = (34,06 39,68
//	                  40,97) → (34,40,41); Chromium (32,39,39). Skia la oscurece más de lo
//	                  que da la cuenta sobre un fondo oscuro: sobre blanco y sobre #808080
//	                  pinta un .09-.10 de tinta y sobre #24292b, entre .13 y .18.
//
// La sombra negra de `tema.SombraSM` en oscuro (.4 → 102/255 y .3 → 77/255) daría
// 1 − (1 − .2766)(1 − .1904) = .4143 de negro: (21,24,25).
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay` y el código de antes en una copia):
// sin sombra, debajo de la caja queda el panel, (255,255,255) en claro y (36,41,43) en
// oscuro. Con `tema.SombraSM` a secas (las capas de la variante), en oscuro sale negra.
func TestLasNotasDeLecturaLlevanLaSombraDeLaWeb(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                   string
		relleno, borde, sombra [3]uint32
	}{
		{"claro", [3]uint32{255, 255, 255}, [3]uint32{221, 223, 224}, [3]uint32{234, 235, 234}},
		{"oscuro", [3]uint32{29, 34, 36}, [3]uint32{57, 62, 64}, [3]uint32{34, 40, 41}},
	} {
		// La caja compone el borde con el tema de la app, no con el `v` de la lista.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		w := test.NewWindow(nil)
		w.SetPadded(false)
		p := NuevaPantalla(trInterno(t), "es", nil, nil, w)
		lista := p.notasSoloLectura([]Nota{DeNota(api.Note{ID: "n1", Kind: "link", Title: "Acta", Content: "Texto"})}, v)
		const ancho, m = 462, 12
		alto := lista.MinSize().Height
		fondo := canvas.NewRectangle(tema.Color("panel-surface", v))
		fondo.Resize(fyne.NewSize(ancho+2*m, alto+2*m))
		lista.Move(fyne.NewPos(m, m))
		lista.Resize(fyne.NewSize(ancho, alto))
		w.SetContent(&fyne.Container{Objects: []fyne.CanvasObject{fondo, lista}})
		w.Resize(fondo.Size())
		img := w.Canvas().Capture()
		w.Close()
		debajo := m + int(math.Ceil(float64(alto)))
		for _, pt := range []struct {
			que  string
			x, y int
			rgb  [3]uint32
		}{
			{"el relleno", m + 5, m + int(alto/2), caso.relleno},
			{"el borde", m, m + int(alto/2), caso.borde},
			{"la sombra", m + ancho/2, debajo, caso.sombra},
		} {
			r, g, b, _ := img.At(pt.x, pt.y).RGBA()
			dif := func(a, b uint32) uint32 { return max(a, b) - min(a, b) }
			if dif(r>>8, pt.rgb[0])+dif(g>>8, pt.rgb[1])+dif(b>>8, pt.rgb[2]) > 4 {
				t.Errorf("%s: %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, pt.que, pt.x, pt.y, r>>8, g>>8, b>>8, pt.rgb[0], pt.rgb[1], pt.rgb[2])
			}
		}
	}
}
