// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestElCampoConElipsisRecortaSinElFoco: el `text-overflow: ellipsis` de un `<input>`.
// Sin el foco, el valor que no cabe acaba en «…» en vez de cortarse a tijera en el
// borde; con el foco vuelve el texto entero, que se desplaza. El valor no cambia.
func TestElCampoConElipsisRecortaSinElFoco(t *testing.T) {
	const largo = "Resultados del trimestre de otoño"
	e := NuevaEntrada("Título")
	e.Elipsis = true
	e.Ancho = 120
	e.PonerTexto(largo)
	w := test.NewWindow(e)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(160, 60))
	e.Resize(fyne.NewSize(120, e.MinSize().Height))

	r := e.Recortado()
	if !strings.HasSuffix(r, "…") || !strings.HasPrefix(largo, strings.TrimSuffix(r, "…")) {
		t.Fatalf("sin el foco enseña %q; tocaba el principio de %q con «…»", r, largo)
	}
	if a := e.r.reposo.MinSize().Width; a > e.r.anchoTexto {
		t.Errorf("lo recortado mide %v y caben %v", a, e.r.anchoTexto)
	}
	if e.temaEd.tintaTexto != (color.NRGBA{}) {
		t.Error("el texto del editor sigue pintado debajo del recortado")
	}
	if e.Texto() != largo {
		t.Errorf("recortar cambió el valor: %q", e.Texto())
	}

	w.Canvas().Focus(e)
	if e.Recortado() != "" || e.temaEd.tintaTexto != nil {
		t.Errorf("con el foco sigue recortado (%q)", e.Recortado())
	}
	w.Canvas().Unfocus()
	if e.Recortado() == "" {
		t.Error("al perder el foco no vuelve el recorte")
	}

	e.PonerTexto("Corto") // escrito desde fuera, sin el foco: el recorte se va solo
	if e.Recortado() != "" {
		t.Errorf("un valor que cabe sale recortado: %q", e.Recortado())
	}
}

// TestElCampoApagadoConElipsisNoPintaDosVeces: apagado, el editor pinta su valor con
// el color de «Disabled» y no con el del texto, así que apagar solo el del texto dejaba
// el valor entero debajo del recortado: «trim…» encima de «trimes».
func TestElCampoApagadoConElipsisNoPintaDosVeces(t *testing.T) {
	e := NuevaEntrada("Título")
	e.Elipsis = true
	e.Ancho = 120
	e.PonerTexto("Resultados del trimestre de otoño")
	e.Inerte(true)
	w := test.NewWindow(e)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(160, 60))
	e.Resize(fyne.NewSize(120, e.MinSize().Height))
	if e.Recortado() == "" {
		t.Fatal("apagado no se recorta")
	}
	if e.temaEd.tintaMarca != (color.NRGBA{}) {
		t.Error("el valor del editor apagado sigue pintado debajo del recortado")
	}
	if c := e.r.reposo.Color; c == (color.NRGBA{}) {
		t.Error("el recortado sale transparente")
	}
}
