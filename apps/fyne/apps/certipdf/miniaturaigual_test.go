// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"runtime"
	"testing"
	"weak"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// Pasar a otra página repinta su fila y la de antes: la miniatura solo se hace otra vez si su dibujo es
// otro, que son 35 ms, y no se queda con el grande, que son 20 MB.
//
// VISTO EN ROJO sin mirar de cuál se hizo, dando siempre la que había y guardando el dibujo en vez de su
// marca.
func TestLaMiniaturaSoloSeRehaceSiCambiaElDibujo(t *testing.T) {
	test.NewTempApp(t)
	grande := func() *image.RGBA { return image.NewRGBA(image.Rect(0, 0, 600, 850)) }
	dibujo := grande()
	f := nuevaFilaMiniatura(Pagina{Numero: 1, Ancho: 595, Alto: 842}, "1", "Dice algo", 200, func() image.Image {
		if dibujo == nil {
			return nil
		}
		return dibujo
	})
	r, _ := test.TempWidgetRenderer(t, f).(*filaMiniaturaRenderer)
	f.Resize(fyne.NewSize(200, 130))
	una := r.generar(62, 88)
	f.actual = true
	f.Refresh()
	if r.generar(62, 88) != una {
		t.Error("al resaltarla se hace otra vez")
	}
	dibujo = grande()
	if r.generar(62, 88) == una {
		t.Error("con otro dibujo sigue la de antes")
	}
	marca := weak.Make(dibujo)
	dibujo = nil
	runtime.GC()
	if marca.Value() != nil {
		t.Error("la miniatura se queda con el dibujo grande")
	}
}
