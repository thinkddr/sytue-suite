// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestElDegradadoDeLaPaleta: se pone hacia un lado, se le cambian los colores y el ángulo, y un color
// lo quita (`degradados.test.tsx`).
func TestElDegradadoDeLaPaleta(t *testing.T) {
	coloresSueltos = nil
	t.Cleanup(func() { coloresSueltos = nil })
	m := NuevaMuestraCinta(&Contexto{}, iconos.EdNinguno, "Relleno", "#2563EB", nil, nil)
	w := test.NewTempWindow(t, container.NewWithoutLayout(m))
	w.Resize(fyne.NewSize(400, 600))
	m.Resize(MedidaBotonCinta())
	test.Tap(m)
	if m.degradados != nil {
		t.Fatal("un color de letra no puede ser un degradado")
	}
	test.Tap(m)
	m.Degradados = true
	hacia := func(i int, quiere string) {
		t.Helper()
		test.Tap(m)
		test.Tap(m.degradados.celdas[i].(*celdaPaleta))
		if m.Color != quiere {
			t.Fatalf("hacia %s queda %q y quería %q", haciaDegradado[i].clave, m.Color, quiere)
		}
	}
	escribir := func(i, campos int, s, quiere string) {
		t.Helper()
		test.Tap(m)
		if len(m.extremos) != campos {
			t.Fatalf("salen %d campos y quería %d", len(m.extremos), campos)
		}
		m.extremos[i].PonerTexto(s)
		m.extremos[i].AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
		if m.Color != quiere {
			t.Fatalf("con %q queda %q y quería %q", s, m.Color, quiere)
		}
	}
	hacia(1, "linear:90:#2563EB@0,#A8C1F7@100")
	escribir(1, 3, "7c3aed", "linear:90:#2563EB@0,#7C3AED@100")
	escribir(2, 3, "30", "linear:30:#2563EB@0,#7C3AED@100")
	escribir(2, 3, "mucho", "linear:30:#2563EB@0,#7C3AED@100")
	if !m.extremos[2].Invalida || !m.emergente.Abierto() {
		t.Error("lo que no es un número tenía que quedarse marcado, sin cerrar")
	}
	test.Tap(m)
	hacia(4, "radial:#2563EB@0,#7C3AED@100")
	escribir(0, 2, "#0A0A0A", "radial:#0A0A0A@0,#7C3AED@100")
	if len(ColoresRecientes()) != 0 {
		t.Errorf("un degradado se ha colado en los recientes: %v", ColoresRecientes())
	}
	test.Tap(m)
	test.Tap(m.paleta.celdas[1].(*celdaPaleta))
	if m.Color != PaletaContenido[1] {
		t.Errorf("un color de la paleta deja %q", m.Color)
	}
}

// TestElDegradadoSePinta: la muestra va del primer color al último, y no de un color liso.
func TestElDegradadoSePinta(t *testing.T) {
	c := nuevaCeldaPaleta("linear:0:#FF0000@0,#0000FF@100", "Degradado", false, nil)
	w := test.NewTempWindow(t, container.NewWithoutLayout(c))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(100, 100))
	c.Resize(fyne.NewSquareSize(LadoMuestra))
	img := w.Canvas().Capture()
	m := int(LadoMuestra / 2)
	r0, _, b0, _ := img.At(3, m).RGBA()
	r1, _, b1, _ := img.At(2*m-4, m).RGBA()
	if r0 < 2*b0 || b1 < 2*r1 {
		t.Errorf("a la izquierda %x/%x y a la derecha %x/%x", r0>>8, b0>>8, r1>>8, b1>>8)
	}
}
