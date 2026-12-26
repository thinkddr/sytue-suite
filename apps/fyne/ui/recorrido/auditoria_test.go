// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"image/color"
	"strings"
	"testing"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// Una pantalla con un defecto de cada clase: si la auditoría no los ve aquí, su lista
// vacía en una app no dice nada.
func TestLaAuditoriaVeCadaDefecto(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	texto := func(s string, c color.Color, x, y float32) *canvas.Text {
		o := canvas.NewText(s, c)
		o.TextSize = 14
		o.Move(fyne.NewPos(x, y))
		o.Resize(o.MinSize())
		return o
	}
	fondo := canvas.NewRectangle(color.White)
	fondo.Resize(fyne.NewSize(200, 300))
	pequeno := widget.NewButton("p", nil)
	pequeno.Resize(fyne.NewSize(30, 30))
	salido := widget.NewButton("s", nil)
	salido.Resize(fyne.NewSize(60, 60))
	salido.Move(fyne.NewPos(170, 60))
	w := test.NewTempWindow(t, container.NewWithoutLayout(fondo, pequeno, salido,
		texto("un texto larguísimo que no cabe", color.Black, 100, 130),
		texto("abajo", color.Black, 10, 160), texto("encima", color.Black, 12, 161),
		texto("pálido", color.NRGBA{R: 200, G: 200, B: 200, A: 255}, 10, 200),
		texto("bien", color.Black, 10, 240)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(200, 300))
	var au auditoria
	au.pantalla(w.Canvas(), w.Canvas().Capture(), "prueba")
	hay := map[string]bool{}
	for k := range au.vistos {
		regla, que, _ := strings.Cut(k, "\t")
		hay[regla] = true
		if strings.Contains(que, "bien") {
			t.Errorf("da por malo lo que está bien: %s", k)
		}
	}
	for _, regla := range []string{"dedo", "fuera", "corte", "encima", "contraste"} {
		if !hay[regla] {
			t.Errorf("no ve el defecto de «%s»: %v", regla, au.vistos)
		}
	}
}

// TestElNombreDeLaCapturaValeEnTodasPartes: sin signos que el sistema de ficheros, la
// subida de artefactos o `mogrify` tomen por otra cosa, y sin partir una tilde al cortar.
//
// VISTO EN ROJO en el CI: `002-_ui_botonAvatar__?_.png` tiró la subida del retrato.
func TestElNombreDeLaCapturaValeEnTodasPartes(t *testing.T) {
	if got := limpiar("«¿Salir?» *ui.Boton: 50 %"); strings.ContainsAny(got, `?*:%"<>| /\«»¿.`) {
		t.Errorf("el nombre conserva signos: %q", got)
	}
	if got := limpiar(strings.Repeat("a", 59) + "ñandú"); !utf8.ValidString(got) || got != strings.Repeat("a", 59)+"ñ" {
		t.Errorf("cortado a 60 queda %q", got)
	}
}
