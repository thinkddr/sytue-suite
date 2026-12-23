// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package compartir

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Las cajas de la lista, sobre el panel del diálogo (2026-12-13)
//
// En CompartirConPersonas.tsx la caja de carga (`border-border grid h-16 rounded-md
// border`, :212) y la lista (`divide-border/60 border-border divide-y rounded-md
// border`, :225) no tienen fondo propio: se ve el `panel-surface` del Modal, con el
// filete `border` compuesto encima. La del error (:216) sí lleva `bg-bg-subtle`.
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con la hoja de Photos
// compilada de este árbol (`tailwindcss -i src/styles/app.css`), las cadenas de clases
// de arriba dentro de un panel con las de Modal.tsx. Los ESPERADOS son la cuenta a mano
// desde colors.css: source-over en sRGB, canal a canal, x + α·(tinta − x), con el alfa
// guardado en un byte (.14 → 36/255 = .1412) y redondeando al final. El `/60` de
// `divide-border/60` multiplica ese alfa sin redondear: Chromium da .0847059 de alfa
// calculado (36/255 · .6). La tolerancia, 4 sumando los tres canales.
//
// Claro: panel-surface #ffffff, bg-subtle #eceeef, tinta (15,29,32).
// Oscuro: panel-surface #24292b, bg-subtle #2a2f31, tinta (229,235,236).
//
//	claro   interior   panel (255,255,255); Chromium (255,255,255)
//	        borde      255 − .1412·(240,226,223) = (221,12 223,09 223,52) → (221,223,224);
//	                   Chromium (221,223,224)
//	        filete     255 − .0847·(240,226,223) = (234,67 235,86 236,11) → (235,236,236);
//	                   Chromium (234,236,236)
//	        error      (236,238,239) − .1412·(221,209,207) = (204,80 208,49 209,78)
//	                   → (205,208,210); Chromium (204,208,210)
//	oscuro  interior   panel (36,41,43); Chromium (36,41,43)
//	        borde      (36,41,43) + .1412·(193,194,193) = (63,25 68,39 70,25) → (63,68,70);
//	                   Chromium (62,68,69)
//	        filete     (36,41,43) + .0847·(193,194,193) = (52,35 57,43 59,35) → (52,57,59);
//	                   Chromium (52,57,59)
//	        error      (42,47,49) + .1412·(187,188,187) = (68,40 73,54 75,40) → (68,74,75);
//	                   Chromium (68,73,75)
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay` y el código de antes en una copia):
// con el relleno transparente, el interior de la caja de carga y el de la lista salen
// del color del borde, (221,223,223) en claro y (63,68,70) en oscuro: `ui.Caja` pinta el
// borde como un rectángulo por debajo. Con el layout de la caja (hoy `ui.EnCaja`) poniendo
// los dos rectángulos a tamaño completo, el canto sale del color del relleno: (255,
// 255,255) y (36,41,43) en las cajas sin fondo, y la del error pierde su filete,
// (236,238,239) y (42,47,49). Con el filete de antes (`border` aplanado sobre `surface`
// al 60 %), en oscuro sale (48,53,55). El código de antes entero falla en ocho de los
// doce puntos: todos menos el canto de las dos cajas sin fondo, en los dos temas.
//
// Y el alto de la caja del error, que Chromium mide 50 (`border px-3 py-2` alrededor del
// botón `sm` de 32). Con el relleno contado desde el canto y no desde dentro del borde,
// salía 48, VISTO EN ROJO con ese margen en una copia.
func TestLasCajasDeLaListaDejanVerElPanel(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	antes := ui.SinMovimiento
	ui.SinMovimiento = true // la rueda de la caja de carga, quieta
	t.Cleanup(func() { ui.SinMovimiento = antes })
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	for _, caso := range []struct {
		tema                           string
		panel, borde, filete, errBorde [3]uint32
	}{
		{"claro", [3]uint32{255, 255, 255}, [3]uint32{221, 223, 224}, [3]uint32{235, 236, 236}, [3]uint32{205, 208, 210}},
		{"oscuro", [3]uint32{36, 41, 43}, [3]uint32{63, 68, 70}, [3]uint32{52, 57, 59}, [3]uint32{68, 74, 75}},
	} {
		// `ui.Caja` compone el borde con el tema de la app, no con el `v` del diálogo.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		d := &Dialogo{o: Opciones{T: tr, V: v}, caras: map[string]api.Persona{}}
		const ancho = 400
		m := margenPanel

		carga := d.lista(v)
		img := sobrePanel(v, carga, fyne.NewSize(ancho, carga.MinSize().Height))
		alto := int(carga.MinSize().Height)
		mirar(t, caso.tema+", cargando", img, []punto{
			{"el interior", m + 5, m + 4, caso.panel},
			{"el borde", m, m + alto/2, caso.borde},
		})

		d.personas = []api.PersonaCompartida{{Sub: "a", Permiso: api.NivelVer}, {Sub: "b", Permiso: api.NivelVer}}
		lista := d.lista(v)
		img = sobrePanel(v, lista, fyne.NewSize(ancho, lista.MinSize().Height))
		// Dos filas iguales entre los dos bordes: el filete de la segunda es su primera
		// línea (`divide-y` lo pone arriba), a un borde y una fila del canto de arriba.
		fila := (int(lista.MinSize().Height) - 2) / 2
		mirar(t, caso.tema+", la lista", img, []punto{
			{"el interior", m + 5, m + 4, caso.panel},
			{"el borde", m, m + 1 + fila/2, caso.borde},
			{"el filete", m + 5, m + 1 + fila, caso.filete},
		})

		d.personas, d.falloLista = nil, true
		fallo := d.lista(v)
		// `border px-3 py-2` con el botón `sm` (`h-8`) dentro: 1 + 8 + 32 + 8 + 1.
		if alto := fallo.MinSize().Height; alto != 50 {
			t.Errorf("%s, el error: la caja mide %g de alto; la web 50", caso.tema, alto)
		}
		img = sobrePanel(v, fallo, fyne.NewSize(ancho, fallo.MinSize().Height))
		mirar(t, caso.tema+", el error", img, []punto{
			{"el borde", m, m + int(fallo.MinSize().Height)/2, caso.errBorde},
		})
	}
}

// margenPanel es lo que la caja queda separada del borde de la ventana.
const margenPanel = 8

// sobrePanel pinta `o` de `tam` a margenPanel del canto, sobre el `panel-surface` del
// diálogo, que es lo que tiene detrás.
func sobrePanel(v tema.Variante, o fyne.CanvasObject, tam fyne.Size) image.Image {
	m := float32(margenPanel)
	todo := fyne.NewSize(tam.Width+2*m, tam.Height+2*m)
	fondo := canvas.NewRectangle(tema.Color("panel-surface", v))
	fondo.Resize(todo)
	o.Move(fyne.NewPos(m, m))
	o.Resize(tam)
	w := test.NewWindow(&fyne.Container{Objects: []fyne.CanvasObject{fondo, o}})
	defer w.Close()
	w.SetPadded(false)
	w.Resize(todo)
	return w.Canvas().Capture()
}

// punto es un píxel con el color que se espera en él.
type punto struct {
	que  string
	x, y int
	rgb  [3]uint32
}

// mirar compara cada punto con 4 de tolerancia sumando los tres canales.
func mirar(t *testing.T, caso string, img image.Image, ps []punto) {
	t.Helper()
	dif := func(a, b uint32) uint32 { return max(a, b) - min(a, b) }
	for _, p := range ps {
		r, g, b, _ := img.At(p.x, p.y).RGBA()
		if dif(r>>8, p.rgb[0])+dif(g>>8, p.rgb[1])+dif(b>>8, p.rgb[2]) > 4 {
			t.Errorf("%s: %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", caso, p.que, p.x, p.y, r>>8, g>>8, b>>8, p.rgb[0], p.rgb[1], p.rgb[2])
		}
	}
}
