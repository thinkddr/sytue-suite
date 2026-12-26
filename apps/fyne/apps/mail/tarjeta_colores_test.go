// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaTarjetaDelMensajeEsLaCardPlana: la tarjeta de cada mensaje del hilo es `<Card
// raised={false} class="overflow-hidden p-0">` (MessageReader.tsx :1331), así que pinta
// lo de `.sytue-card`: el `surface` y el filete `border-subtle` compuesto sobre él, en
// los dos temas. La clase que le añade en claro, `sytue-correo-tarjeta-clara` (styles/
// app.css), vuelve a poner `surface`. Puntos, sobre el `bg` del lector y con la tarjeta
// plegada: el relleno a 10 del canto izquierdo (dentro del `px-5`, antes del avatar) y el
// canto, a media altura. Y los mismos con el puntero en la cabecera, que es un `<button
// class="hover:bg-bg-subtle …">` DENTRO del borde de la Card: se pinta el `bg-subtle` y
// el canto sigue siendo el de la Card.
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con la hoja de Mail compilada
// de este árbol (`tailwindcss -i src/styles/app.css`), Card del dist de @sytue/ui con esa
// cadena de clases sobre un `bg-bg`. Los ESPERADOS son la cuenta a mano desde colors.css,
// source-over en sRGB, x + α·(tinta − x), con el alfa en un byte (.09 → 23/255 = .0902);
// tolerancia, 4 sumando los tres canales.
//
//	claro   relleno   surface #ffffff (255,255,255); Chromium (255,255,255)
//	        borde     255 − .0902·(240,226,223) = (233,35 234,62 234,89) → (233,235,235);
//	                  Chromium (233,235,235)
//	oscuro  relleno   surface #1d2224 (29,34,36); Chromium (29,34,36)
//	        borde     (29,34,36) + .0902·(200,201,200) = (47,04 52,13 54,04) → (47,52,54);
//	                  Chromium (47,51,53)
//	al pasar, claro   cabecera  bg-subtle #eceeef (236,238,239); Chromium (236,238,239)
//	                  borde     el de reposo, (233,235,235)
//	al pasar, oscuro  cabecera  bg-subtle #2a2f31 (42,47,49); Chromium (42,47,49)
//	                  borde     el de reposo, (47,52,54)
//
// Plegada (`.sytue-mail-thread-collapsed`) el relleno es `surface` al 60 % con
// `bg-subtle`, y el mismo borde va sobre ESE relleno. A mano:
//
//	claro   255 − .4·(19,17,16) = (247,4 248,2 248,6) → (247,248,249), y el borde
//	        (247,248,249) − .0902·(232,219,217) = (226,07 228,25 229,43) → (226,228,229)
//	oscuro  (29,34,36) + .4·13 = (34,2 39,2 41,2) → (34,39,41), y el borde
//	        (34,39,41) + .0902·(195,196,195) = (51,59 56,68 58,59) → (52,57,59)
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay` y el código de antes en una copia):
// el borde `border` sale (221,223,224) en claro, y en oscuro el relleno es el
// `surface-raised` (36,41,43) y el borde, compuesto sobre él, (63,68,70). Y el velo, que
// sin los puntos de al pasar ningún test del paquete miraba: pintado de `surface`, la
// cabecera sale (255,255,255) y (29,34,36); puesto en (0,0) a todo el tamaño, tapa el
// canto, (236,238,239) y (42,47,49).
func TestLaTarjetaDelMensajeEsLaCardPlana(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                   string
		abierta                bool
		relleno, borde, encima [3]uint32
	}{
		{"claro", true, [3]uint32{255, 255, 255}, [3]uint32{233, 235, 235}, [3]uint32{236, 238, 239}},
		{"oscuro", true, [3]uint32{29, 34, 36}, [3]uint32{47, 52, 54}, [3]uint32{42, 47, 49}},
		{"claro", false, [3]uint32{247, 248, 249}, [3]uint32{226, 228, 229}, [3]uint32{236, 238, 239}},
		{"oscuro", false, [3]uint32{34, 39, 41}, [3]uint32{52, 57, 59}, [3]uint32{42, 47, 49}},
	} {
		// La tarjeta se pinta con el tema de la app, no con un `v` suyo.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		l := NuevoLector(traductor(t), "es")
		c := nuevaTarjetaMensaje(l, MensajeDe(api.MailMessage{ID: "m1", From: "ana@ejemplo.eu", Subject: "Hola"}), caso.abierta)
		// Desde `sm:`: por debajo la tarjeta va de borde a borde, sin filetes a los lados.
		const ancho, m = 700, 12
		// La ventana, antes: la tarjeta le pregunta su ancho para saber si es un teléfono.
		fondo := canvas.NewRectangle(tema.Color("bg", v))
		w := test.NewWindow(&fyne.Container{Objects: []fyne.CanvasObject{fondo, c}})
		w.SetPadded(false)
		w.Resize(fyne.NewSize(ancho+2*m, 400))
		alto := c.MinSize().Height
		fondo.Resize(fyne.NewSize(ancho+2*m, alto+2*m))
		c.Move(fyne.NewPos(m, m))
		c.Resize(fyne.NewSize(ancho, alto))
		reposo := w.Canvas().Capture()
		c.MouseIn(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)}})
		pasando := w.Canvas().Capture()
		w.Close()
		medio := m + int(alto/2)
		for _, p := range []struct {
			que  string
			img  image.Image
			x, y int
			rgb  [3]uint32
		}{
			{"el relleno", reposo, m + 10, medio, caso.relleno},
			{"el borde", reposo, m, medio, caso.borde},
			{"la cabecera al pasar", pasando, m + 10, m + 16, caso.encima},
			{"el borde al pasar", pasando, m, medio, caso.borde},
		} {
			r, g, b, _ := p.img.At(p.x, p.y).RGBA()
			dif := func(a, b uint32) uint32 { return max(a, b) - min(a, b) }
			if dif(r>>8, p.rgb[0])+dif(g>>8, p.rgb[1])+dif(b>>8, p.rgb[2]) > 4 {
				t.Errorf("%s (abierta %v): %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, caso.abierta, p.que, p.x, p.y, r>>8, g>>8, b>>8, p.rgb[0], p.rgb[1], p.rgb[2])
			}
		}
	}
}
