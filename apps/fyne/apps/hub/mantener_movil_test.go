// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestMantenerEnMovilSeleccionaAvisoEnBandeja: mantener pulsado un aviso en la bandeja
// del Hub entra en selección múltiple con ese aviso ya marcado sin abrirlo.
func TestMantenerEnMovilSeleccionaAvisoEnBandeja(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))

	a, _ := bandejaDePrueba(t)
	abiertas := 0
	a.AlAbrir = func(api.HubNotification) { abiertas++ }

	w := test.NewWindow(ui.NuevoArmazon(a))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 744))
	_ = w.Canvas().Capture()

	if a.r == nil || len(a.r.filas) == 0 {
		t.Fatal("la bandeja no montó filas de avisos")
	}
	fila := a.r.filas[0]
	id := a.r.ids[0]
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(fila)
	centro := fyne.NewPos(pos.X+fila.Size().Width/2, pos.Y+fila.Size().Height/2)

	if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(4, -2)) {
		t.Fatal("mantener pulsado un aviso en Hub móvil no activó la selección")
	}
	if abiertas != 0 {
		t.Fatalf("mantener pulsado abrió %d avisos", abiertas)
	}
	if !a.Eligiendo || !a.Elegidos[id] || len(a.Elegidos) != 1 {
		t.Fatalf("Eligiendo=%v Elegidos=%v; quiero solo %s", a.Eligiendo, a.Elegidos, id)
	}
}
