// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestElLectorVacioEnsenaLosAtajos: bajo «Selecciona una conversación» van los seis atajos de
// MessageReader.tsx. MEDIDO en Chrome (739 × 688 de lector): tarjeta de 448 × 74 en dos líneas,
// a 24 del botón y centrada con él.
//
// VISTO EN ROJO sin la tarjeta, y con ella pintada también donde no cabe.
func TestElLectorVacioEnsenaLosAtajos(t *testing.T) {
	x := NuevoLector(traductor(t), "es")
	x.Estado = Vacio
	w := test.NewTempWindow(t, x)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(739, 688))
	r := x.r
	if !r.atajos.Visible() {
		t.Fatal("no se ven los atajos")
	}
	pos, tam := r.atajos.Position(), r.atajos.Size()
	if tam != fyne.NewSize(448, 74) || pos.X != (739-448)/2.0 {
		t.Errorf("la tarjeta está en %v y mide %v", pos, tam)
	}
	if hueco := pos.Y - r.vacio.Position().Y - r.vacio.Size().Height; hueco != 24 {
		t.Errorf("queda a %v del estado vacío", hueco)
	}
	if arriba, abajo := r.vacio.Position().Y, 688-pos.Y-tam.Height; math.Abs(float64(arriba-abajo)) > 1 {
		t.Errorf("sobran %v por arriba y %v por abajo", arriba, abajo)
	}
	if n := r.atajos.AccessibilityLabel(); !strings.Contains(n, "J / K, Conversación siguiente") {
		t.Errorf("se oye %q", n)
	}

	for _, c := range []struct {
		nombre string
		tam    fyne.Size
		pon    func()
	}{
		{"en un teléfono", fyne.NewSize(390, 744), func() {}},
		{"sin alto para todo", fyne.NewSize(739, 300), func() {}},
		{"con un error", fyne.NewSize(739, 688), func() { x.Estado = Error }},
		{"en solo lectura", fyne.NewSize(739, 688), func() { x.Estado, x.SoloLectura = Vacio, true }},
	} {
		c.pon()
		w.Resize(c.tam)
		x.Refresh()
		if r.atajos.Visible() {
			t.Errorf("%s: se ven los atajos", c.nombre)
		}
		if a := r.vacio; a.Position().Y < 0 || a.Position().Y+a.Size().Height > c.tam.Height {
			t.Errorf("%s: el estado vacío se sale", c.nombre)
		}
	}
}
