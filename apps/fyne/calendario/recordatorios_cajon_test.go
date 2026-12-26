// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/software"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLosRecordatoriosDelCajonLlevanSuBorde: desplegados en el cajón, los recordatorios
// van en `bg-surface border-border overflow-hidden rounded-md border` (ReminderCenter
// con `disparador="fila"`): una hoja con su canto, y la lista dentro de él.
//
// Lo esperado, a mano, con colors.css: el `--sytue-border` (alfa 0,14 × 255 = 35,7 → 36,
// a = 0,1412) sobre la `surface` de la propia caja, en sRGB a 8 bits:
//
//	claro   rgba(15,29,32,.14) sobre #ffffff: 255 + (15−255)·0,1412 = 221,12 ·
//	        255 + (29−255)·0,1412 = 223,09 · 255 + (32−255)·0,1412 = 223,52 →
//	        (221,223,224); Chromium (221,223,224)
//	oscuro  rgba(229,235,236,.14) sobre #1d2224 (29,34,36): 29 + 200·0,1412 = 57,24 ·
//	        34 + 201·0,1412 = 62,38 · 36 + 200·0,1412 = 64,24 → (57,62,64);
//	        Chromium (56,62,63)
//
// Medido en Chromium 158 con esa caja de 200×60 sobre `bg`, a ×1 y a ×2: el canto es
// una columna y una fila a ×1 y dos a ×2, y por dentro la `surface`. Los lados se miran
// arriba, por encima del aviso de la lista vacía.
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay` y el menú de antes en una copia):
// la caja iba apilada con sus dos rectángulos a tamaño completo, el relleno tapaba el
// borde y el canto salía de la `surface`, (255,255,255) en claro y (29,34,36) en oscuro,
// en los doce puntos de cada tema (cuatro a ×1 y ocho a ×2).
func TestLosRecordatoriosDelCajonLlevanSuBorde(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                  string
		superficie, canto, bg color.NRGBA
	}{
		{"claro", color.NRGBA{255, 255, 255, 255}, color.NRGBA{221, 223, 224, 255}, color.NRGBA{245, 247, 248, 255}},
		{"oscuro", color.NRGBA{29, 34, 36, 255}, color.NRGBA{57, 62, 64, 255}, color.NRGBA{22, 27, 29, 255}},
	} {
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		if got := tema.Color("surface", v); got != caso.superficie {
			t.Fatalf("%s: la `surface` es %v y la cuenta se hizo con %v", caso.tema, got, caso.superficie)
		}
		p := pantallaCaptura(t)
		p.recCargando = false
		hoja := p.recordatoriosEnCajon(v)
		for _, esc := range []float32{1, 2} {
			fondo := fcanvas.NewRectangle(caso.bg)
			fondo.Resize(fyne.NewSize(300, 140))
			hoja.Move(fyne.NewPos(20, 20))
			hoja.Resize(fyne.NewSize(240, 100))
			c := software.NewCanvas()
			c.SetPadded(false)
			c.SetContent(container.NewWithoutLayout(fondo, hoja))
			c.SetScale(esc)
			c.Resize(fyne.NewSize(300, 140))
			img := c.Capture()
			e := int(esc)
			for i := range e {
				for _, punto := range []struct {
					donde string
					x, y  int
				}{
					{"a la izquierda", 20*e + i, 30 * e},
					{"a la derecha", 260*e - 1 - i, 30 * e},
					{"arriba", 140 * e, 20*e + i},
					{"abajo", 140 * e, 120*e - 1 - i},
				} {
					if got := px(img, punto.x, punto.y); !mismoColor(got, caso.canto) {
						t.Errorf("%s ×%g: el canto %s (%d,%d) pinta %v y va %v", caso.tema, esc, punto.donde, punto.x, punto.y, got, caso.canto)
					}
				}
			}
			if got := px(img, 20*e+e, 30*e); !mismoColor(got, caso.superficie) {
				t.Errorf("%s ×%g: dentro del canto pinta %v y va la `surface` %v", caso.tema, esc, got, caso.superficie)
			}
		}
	}
}
