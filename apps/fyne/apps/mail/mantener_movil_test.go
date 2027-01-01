// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestMantenerEnMovilSeleccionaConversacionYRespetaDeslizar: en móvil, mantener pulsada
// una conversación dentro de Bandeja (widget.List con ConFilasGestos) la marca para
// operar en lote sin abrir el lector, y conserva el deslizamiento lateral.
func TestMantenerEnMovilSeleccionaConversacionYRespetaDeslizar(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))

	tr := traductor(t)
	b := NuevaBandeja(tr, "es")
	b.Ahora = reloj()
	b.Titulo, b.Estado, b.ModoMovil = "Recibidos", Listo, true
	b.Conversaciones = ejemplo()

	var abiertas, marcadas []string
	b.AlElegir = func(c Conversacion) { abiertas = append(abiertas, c.HiloID) }
	b.AlMarcar = func(c Conversacion, _ int) { marcadas = append(marcadas, c.HiloID) }
	deslizadas := 0
	b.GestoDerecha = &GestoFila{Accion: "Archivar", Hacer: func(Conversacion) { deslizadas++ }}

	w := test.NewWindow(ui.NuevoArmazon(b))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 744))
	_ = w.Canvas().Capture()

	var fila *FilaConversacion
	for _, o := range b.r.reserva.Filas(w.Canvas()) {
		if celda, ok := o.(*celdaBandeja); ok && celda.Visible() && celda.fila != nil && celda.fila.Visible() && celda.fila.Conv.HiloID != "" {
			fila = celda.fila
			break
		}
	}
	if fila == nil {
		t.Fatal("no se encontró ninguna FilaConversacion visible en la bandeja")
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(fila)
	centro := fyne.NewPos(pos.X+fila.Size().Width/2, pos.Y+fila.Size().Height/2)

	if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(4, -3)) {
		t.Fatal("mantener pulsada la conversación en el móvil no activó la selección")
	}
	if len(abiertas) != 0 || len(marcadas) != 1 || marcadas[0] != fila.Conv.HiloID {
		t.Fatalf("abiertas=%q marcadas=%q; quiero solo %s", abiertas, marcadas, fila.Conv.HiloID)
	}

	// El gesto horizontal sobre la fila sigue funcionando intacto.
	fila.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(110, 0)})
	fila.DragEnd()
	if deslizadas != 1 {
		t.Fatalf("deslizadas=%d; quiero 1", deslizadas)
	}
}
