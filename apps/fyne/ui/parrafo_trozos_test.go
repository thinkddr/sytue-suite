// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLosTrozosDeUnParrafoSePulsan: el trozo con acción es un enlace en su sitio de la línea,
// lo demás sigue siendo texto, y repintar no lo cambia por otro (perdería el foco).
func TestLosTrozosDeUnParrafoSePulsan(t *testing.T) {
	pulsado := 0
	p := NuevoParrafo("Mira el 1:23 y sigue", tema.TextoSM, Normal, "text", tema.Claro)
	p.Trozos = func(lineas []string) [][]TrozoDeParrafo {
		out := make([][]TrozoDeParrafo, len(lineas))
		for i, l := range lineas {
			if antes, despues, hay := strings.Cut(l, "1:23"); hay {
				out[i] = []TrozoDeParrafo{{Texto: antes}, {Texto: "1:23", Rotulo: "Ir a 1:23", Peso: Medio, Al: func() { pulsado++ }}, {Texto: despues}}
			}
		}
		return out
	}
	enlace := func(ancho float32) (*Enlace, int) {
		p.Resize(fyne.NewSize(ancho, 200))
		var e *Enlace
		textos := 0
		for _, o := range test.WidgetRenderer(p).Objects() {
			switch x := o.(type) {
			case *Enlace:
				e = x
			case *canvas.Text:
				textos++
			}
		}
		if e == nil {
			t.Fatalf("a %v de ancho no se pulsa nada", ancho)
		}
		return e, textos
	}
	e, textos := enlace(400)
	if x := Medir("Mira el ", tema.TextoSM, Normal).Width; textos != 2 || e.Position() != fyne.NewPos(x, 0) {
		t.Errorf("con %d textos, el enlace cae en %v; quiero x = %v", textos, e.Position(), x)
	}
	if e.AccessibilityLabel() != "Ir a 1:23" {
		t.Errorf("se llama %q", e.AccessibilityLabel())
	}
	test.Tap(e)
	if pulsado != 1 {
		t.Error("pulsarlo no hace nada")
	}
	p.Refresh()
	if otro, _ := enlace(400); otro != e {
		t.Error("repintar cambia el enlace por otro")
	}
	// Partido en líneas, va con la suya.
	estrecho, _ := enlace(Medir("Mira el", tema.TextoSM, Normal).Width + 1)
	if estrecho.Position() != fyne.NewPos(0, tema.TextoSM.Linea) {
		t.Errorf("en la segunda línea cae en %v", estrecho.Position())
	}
}
