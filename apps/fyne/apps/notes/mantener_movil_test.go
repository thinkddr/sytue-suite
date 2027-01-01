// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestMantenerEnMovilEmpiezaLoteConNotaMarcada: mantener pulsada una nota en el lienzo
// entra en el modo de selección múltiple dejando esa nota ya marcada sin abrir el editor.
func TestMantenerEnMovilEmpiezaLoteConNotaMarcada(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))
	test.NewTempApp(t)

	p, _ := pantallaConServicio(t, nil,
		api.Note{ID: "n1", NotebookID: "c1", Kind: "text", Title: "Primera nota", Content: "Cuerpo"},
		api.Note{ID: "n2", NotebookID: "c1", Kind: "text", Title: "Segunda nota", Content: "Texto"},
	)
	p.sincronizar()
	w := test.NewWindow(p.Objeto())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 744))
	_ = w.Canvas().Capture()

	tj := p.lienzo.vivas["n1"]
	if tj == nil {
		t.Fatal("no se encontró la tarjeta montada para n1")
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(tj)
	centro := fyne.NewPos(pos.X+tj.Size().Width/2, pos.Y+tj.Size().Height/2)

	if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(3, -3)) {
		t.Fatal("mantener pulsada la tarjeta en Notes móvil no inició la selección múltiple")
	}
	if p.edicion != nil {
		t.Fatal("mantener pulsada abrió el editor en lugar de entrar en lote")
	}
	if !p.eligiendo() || !p.lote.marcadas["n1"] || len(p.lote.marcadas) != 1 {
		t.Fatalf("eligiendo=%v lote=%+v; quiero solo n1", p.eligiendo(), p.lote)
	}
}
