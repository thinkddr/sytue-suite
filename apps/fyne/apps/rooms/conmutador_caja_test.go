// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLaListaDelConmutadorDejaVerElPanel: en QuickSwitcher.tsx (:88) la lista es `<ul
// class="border-border divide-border/60 … divide-y rounded-md border">`, sin fondo, dentro
// del Modal `sm`: se ve el `panel-surface` del diálogo, y encima el filete `border`, el de
// entre filas (`divide-border/60`) y el `bg-selected` de la fila señalada, los tres
// compuestos sobre ese panel. La caja era `surface`, que en oscuro es #1d2224 dentro de un
// panel #24292b, y el filete y la fila señalada partían de `surface`.
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con la hoja de Rooms compilada
// de este árbol (`tailwindcss -i src/styles/app.css`), la lista con su cadena de clases y
// la de cada `<button>` de fila dentro de un panel con las clases de Modal.tsx. Los
// ESPERADOS son la cuenta a mano desde colors.css, source-over en sRGB, x + α·(tinta − x),
// con el alfa en un byte (.14 → 36/255 = .1412, .16 → 41/255 = .1608) y el `/60` sin
// redondear (Chromium calcula 36/255 · .6 = .0847). Tolerancia: 4 sumando los tres canales.
//
// Claro: panel-surface #ffffff, tinta (15,29,32), selected rgba(15,118,128,.16).
// Oscuro: panel-surface #24292b, tinta (229,235,236), selected rgba(60,196,204,.16).
//
//	claro   fila       panel (255,255,255); Chromium (255,255,255)
//	        señalada   255 − .1608·(240,137,127) = (216,41 232,97 234,58) → (216,233,235);
//	                   Chromium (216,233,235)
//	        borde      255 − .1412·(240,226,223) = (221,12 223,09 223,52) → (221,223,224);
//	                   Chromium (221,223,224)
//	        filete     255 − .0847·(240,226,223) = (234,67 235,86 236,11) → (235,236,236);
//	                   Chromium (234,236,236)
//	oscuro  fila       panel (36,41,43); Chromium (36,41,43)
//	        señalada   (36,41,43) + .1608·(24,155,161) = (39,86 65,92 68,89) → (40,66,69);
//	                   Chromium (40,66,69)
//	        borde      (36,41,43) + .1412·(193,194,193) = (63,25 68,39 70,25) → (63,68,70);
//	                   Chromium (62,68,69)
//	        filete     (36,41,43) + .0847·(193,194,193) = (52,35 57,43 59,35) → (52,57,59);
//	                   Chromium (52,57,59)
//
// Al pasar por una fila, la web le mueve la señal (`onMouseEnter`): la segunda pasa a
// `bg-selected` y la primera se queda en el panel, con los mismos colores de arriba.
//
// En claro `surface` y `panel-surface` son el mismo blanco: lo que vigila esto se ve en
// oscuro. VISTO EN ROJO (2026-12-13, con `go test -overlay` y el código de antes en una
// copia), en oscuro: la fila (29,34,36), la señalada (34,60,63), el borde (57,62,64) y el
// filete (45,50,53). Cada arreglo por separado, quitado en su mutante: la caja `surface`
// (la otra fila y el borde en rojo), la señalada sobre `surface` (solo ella) y el filete
// `atenuado("border")` sobre el panel (solo él, (48,53,55)). Y con el `MouseIn` de la fila
// sin mover la señal, que ningún test del paquete miraba: al pasar, en los dos temas, la
// segunda fila se queda en el panel y la primera en la señalada.
func TestLaListaDelConmutadorDejaVerElPanel(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                          string
		fila, senalada, borde, filete [3]uint32
	}{
		{"claro", [3]uint32{255, 255, 255}, [3]uint32{216, 233, 235}, [3]uint32{221, 223, 224}, [3]uint32{235, 236, 236}},
		{"oscuro", [3]uint32{36, 41, 43}, [3]uint32{40, 66, 69}, [3]uint32{63, 68, 70}, [3]uint32{52, 57, 59}},
	} {
		// La caja compone el borde con el tema de la app: sin elegirlo, el oscuro saldría
		// a medias.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		c := NuevoConmutador(traductor(t), "es", []Canal{{ID: "a", Nombre: "Ventas"}, {ID: "b", Nombre: "Compras"}}, "")
		const ancho, m = 384, 8
		tam := fyne.NewSize(ancho, MedidaConmutador(2).Height)
		fondo := canvas.NewRectangle(tema.Color("panel-surface", v))
		fondo.Resize(fyne.NewSize(ancho+2*m, tam.Height+2*m))
		c.Move(fyne.NewPos(m, m))
		c.Resize(tam)
		w := test.NewWindow(&fyne.Container{Objects: []fyne.CanvasObject{fondo, c}})
		w.SetPadded(false)
		w.Resize(fondo.Size())
		img := w.Canvas().Capture()
		filas := filasConmutador(c)
		if len(filas) != 2 {
			t.Fatalf("%s: %d filas y no 2", caso.tema, len(filas))
		}
		filas[1].MouseIn(&desktop.MouseEvent{})
		pasando := w.Canvas().Capture()
		w.Close()

		// La lista empieza bajo la caja de escribir y su hueco; dentro del borde, la fila
		// señalada (la primera), el filete y la segunda.
		arriba := m + int(ui.MedidaEntrada(ui.CampoMD, 0, false).Height+HuecoConmutador)
		fila := int(AltoFilaConmutador)
		for _, p := range []struct {
			que  string
			img  image.Image
			x, y int
			rgb  [3]uint32
		}{
			{"la fila señalada", img, m + 5, arriba + 1 + 3, caso.senalada},
			{"el filete", img, m + 5, arriba + 1 + fila, caso.filete},
			{"la otra fila", img, m + 5, arriba + 2 + fila + 3, caso.fila},
			{"el borde", img, m, arriba + 1 + fila + 1 + fila/2, caso.borde},
			{"al pasar, la primera fila", pasando, m + 5, arriba + 1 + 3, caso.fila},
			{"al pasar, la segunda", pasando, m + 5, arriba + 2 + fila + 3, caso.senalada},
		} {
			r, g, b, _ := p.img.At(p.x, p.y).RGBA()
			dif := func(a, b uint32) uint32 { return max(a, b) - min(a, b) }
			if dif(r>>8, p.rgb[0])+dif(g>>8, p.rgb[1])+dif(b>>8, p.rgb[2]) > 4 {
				t.Errorf("%s: %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, p.que, p.x, p.y, r>>8, g>>8, b>>8, p.rgb[0], p.rgb[1], p.rgb[2])
			}
		}
	}
}

// filasConmutador son las filas que pinta el conmutador, en su orden.
func filasConmutador(o fyne.CanvasObject) []*FilaConmutador {
	if f, ok := o.(*FilaConmutador); ok {
		return []*FilaConmutador{f}
	}
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(x).Objects()
	}
	var filas []*FilaConmutador
	for _, h := range hijos {
		filas = append(filas, filasConmutador(h)...)
	}
	return filas
}
