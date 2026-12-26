// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaListaDeUnidadesDejaVerLaTarjeta: en TeamDrives.tsx (:378) la lista es `<ul
// class="divide-border/60 border-border divide-y rounded-md border">`, sin fondo, dentro de
// SettingsSection, que es un Card: se ve el `surface` de la tarjeta, con el borde y el
// filete de entre filas compuestos encima. La caja era `surface-raised`, que en oscuro es
// #24292b dentro de una tarjeta #1d2224.
//
// Puntos, sobre el `surface` de la tarjeta, con dos unidades: el interior (dentro del
// `py-2.5` de la primera fila), el canto a media altura de ella y el filete de entre las
// dos. Con el puntero en la primera fila, su `hover:bg-bg-subtle` y el filete otra vez; y
// con el puntero en la segunda, el filete.
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con la hoja de Drive compilada
// de este árbol (`tailwindcss -i src/styles/global.css`), SettingsSection del dist de
// @sytue/ui con la lista y las filas de TeamDrives.tsx dentro. Los ESPERADOS son la cuenta
// a mano desde colors.css, source-over en sRGB, x + α·(tinta − x), con el alfa en un byte
// (.14 → 36/255 = .1412) y el `/60` sin redondear (Chromium calcula 36/255 · .6 = .0847);
// tolerancia, 4 sumando los tres canales.
//
//	claro   interior   surface (255,255,255); Chromium (255,255,255)
//	        borde      255 − .1412·(240,226,223) = (221,12 223,09 223,52) → (221,223,224);
//	                   Chromium (221,223,224)
//	        filete     255 − .0847·(240,226,223) = (234,67 235,86 236,11) → (235,236,236);
//	                   Chromium (234,236,236)
//	oscuro  interior   surface #1d2224 (29,34,36); Chromium (29,34,36)
//	        borde      (29,34,36) + .1412·(200,201,200) = (57,24 62,38 64,24) → (57,62,64);
//	                   Chromium (56,62,63)
//	        filete     (29,34,36) + .0847·(200,201,200) = (45,94 51,03 52,94) → (46,51,53);
//	                   Chromium (46,51,52)
//	al pasar           bg-subtle, claro #eceeef (236,238,239) y oscuro #2a2f31 (42,47,49);
//	                   Chromium (236,238,239) y (42,47,49)
//
// El filete es de la fila de ENCIMA: en Tailwind v4 `divide-y` es el `border-bottom` de
// cada fila menos la última (Chromium 158 lo calcula así en las dos primeras de tres, con
// `border-bottom-width: 1px`), y se pinta sobre el fondo de esa fila. Con el puntero en la
// primera va sobre su `bg-subtle`; con el puntero en la segunda, sobre el `surface` de la
// primera, como en reposo:
//
//	claro   bajo la fila encima  236 − .0847·(221,209,207) = (217,28 220,30 221,47)
//	                             → (217,220,221); Chromium (216,220,221)
//	        sobre la fila encima (235,236,236), el de reposo; Chromium (234,236,236)
//	oscuro  bajo la fila encima  (42,47,49) + .0847·(187,188,187) = (57,84 62,92 64,84)
//	                             → (58,63,65); Chromium (58,62,64)
//	        sobre la fila encima (46,51,53); Chromium (46,51,52)
//
// VISTO EN ROJO (2026-12-14, `go test -overlay` con el filete arriba de la fila siguiente,
// como estaba): bajo la fila encima sale (235,236,236) y (46,51,53), y sobre ella
// (217,220,222) y (58,63,65): el filete iba con el velo de la otra fila. Y con el filete
// abajo pero quitado de la primera fila en vez de la última, no hay filete entre las dos.
//
// En claro `surface` y `surface-raised` son el mismo blanco: esto se ve en oscuro. VISTO
// EN ROJO (2026-12-13, con `go test -overlay` y el código de antes en una copia), en
// oscuro: el interior (36,41,43), el borde (63,68,70) y el filete (48,53,55). El velo de
// la fila, que ningún test del paquete miraba: pintado de `surface`, al pasar sale
// (255,255,255) y (29,34,36).
func TestLaListaDeUnidadesDejaVerLaTarjeta(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                                        string
		interior, borde, filete, encima, bajoEncima [3]uint8
	}{
		{"claro", [3]uint8{255, 255, 255}, [3]uint8{221, 223, 224}, [3]uint8{235, 236, 236}, [3]uint8{236, 238, 239}, [3]uint8{217, 220, 221}},
		{"oscuro", [3]uint8{29, 34, 36}, [3]uint8{57, 62, 64}, [3]uint8{46, 51, 53}, [3]uint8{42, 47, 49}, [3]uint8{58, 63, 65}},
	} {
		// La caja y las filas se pintan con el tema de la app, no con el `v` de la vista.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		q := NuevaVistaEquipos(traductor(t))
		q.Fase = Exito
		q.Unidades = []api.UnidadEquipo{{ID: "u1", Name: "Ventas", Role: api.RolVer}, {ID: "u2", Name: "Legal", Role: api.RolVer}}
		const ancho = 600
		anchoLista := float32(ancho)
		lista := q.contenidoLista(v, &anchoLista)
		alto := lista.MinSize().Height
		en := pintarSobre(t, lista, tema.Color("surface", v), fyne.NewSize(ancho, alto))
		filas := filasPlanas(lista)
		if len(filas) != 2 {
			t.Fatalf("la lista tiene %d filas y son dos unidades", len(filas))
		}
		dentro := &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(5, 5)}}
		filas[0].MouseIn(dentro)
		pasando := pintarSobre(t, lista, tema.Color("surface", v), fyne.NewSize(ancho, alto))
		filas[0].MouseOut()
		filas[1].MouseIn(dentro)
		pasandoSegunda := pintarSobre(t, lista, tema.Color("surface", v), fyne.NewSize(ancho, alto))
		fila := (alto - 2*tema.Borde - tema.Borde) / 2
		for _, p := range []struct {
			que  string
			en   func(x, y float32) color.NRGBA
			x, y float32
			rgb  [3]uint8
		}{
			{"el interior", en, 5, tema.Borde + 3, caso.interior},
			{"el borde", en, 0, tema.Borde + fila/2, caso.borde},
			{"el filete", en, 5, tema.Borde + fila, caso.filete},
			{"el interior al pasar", pasando, 5, tema.Borde + 3, caso.encima},
			{"el filete bajo la fila encima", pasando, 5, tema.Borde + fila, caso.bajoEncima},
			{"el filete sobre la fila encima", pasandoSegunda, 5, tema.Borde + fila, caso.filete},
		} {
			c := p.en(p.x, p.y)
			dif := func(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }
			if dif(c.R, p.rgb[0])+dif(c.G, p.rgb[1])+dif(c.B, p.rgb[2]) > 4 {
				t.Errorf("%s: %s en (%g,%g) pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, p.que, p.x, p.y, c.R, c.G, c.B, p.rgb[0], p.rgb[1], p.rgb[2])
			}
		}
	}
}

// filasPlanas son las FilaPlana que cuelgan de `o`, en orden.
func filasPlanas(o fyne.CanvasObject) []*FilaPlana {
	if f, ok := o.(*FilaPlana); ok {
		return []*FilaPlana{f}
	}
	var out []*FilaPlana
	if c, ok := o.(*fyne.Container); ok {
		for _, h := range c.Objects {
			out = append(out, filasPlanas(h)...)
		}
	}
	return out
}
