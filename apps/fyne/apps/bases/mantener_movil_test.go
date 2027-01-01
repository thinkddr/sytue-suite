// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestMantenerEnMovilMarcaFilaYRespetaMenuCabecera: en Bases móvil, mantener pulsada una
// fila de la rejilla (envuelta en ui.DesplazaLado) marca esa fila para acciones en lote
// sin entrar en edición, mientras que mantener pulsada la cabecera sigue abriendo su menú.
func TestMantenerEnMovilMarcaFilaYRespetaMenuCabecera(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))

	g := nuevaRejilla(func(clave string, _ ...i18n.Vars) string { return clave })
	g.Tabla = "Clientes"
	g.PuedeEditar = true
	g.Campos = []api.BasesField{{ID: "nom", Name: "Nombre", Kind: api.BasesKindText}}
	g.Registros = []api.BasesRecord{
		{ID: "r1", Data: map[string]any{"nom": "Ana"}},
		{ID: "r2", Data: map[string]any{"nom": "Luis"}},
	}
	var marcadas []int
	g.AlMarcar = func(fila int, _ bool) { marcadas = append(marcadas, fila) }
	g.AlCampo = func(accionCampo, api.BasesField) {}

	lado := ui.NuevoDesplazaLado(g, 0, nil)
	w := test.NewWindow(ui.NuevoArmazon(lado))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 400))
	_ = w.Canvas().Capture()

	// 1. Mantener sobre una celda de la segunda fila (índice 1) la marca sin abrir el editor.
	posRejilla := fyne.CurrentApp().Driver().AbsolutePositionForObject(g)
	caja, tam := g.r.cajaDe(celda{fila: 1, col: 0})
	puntoFila := posRejilla.Add(fyne.NewPos(caja.X+tam.Width/2, caja.Y+tam.Height/2))
	if !ui.MantenerDePrueba(w.Canvas(), puntoFila, 600*time.Millisecond, fyne.NewDelta(3, 2)) {
		t.Fatal("mantener pulsada una fila de Bases en móvil no disparó la selección")
	}
	if g.editando {
		t.Fatal("mantener pulsada abrió el editor de celda")
	}
	if len(marcadas) != 1 || marcadas[0] != 1 {
		t.Fatalf("marcadas=%v; quiero [1]", marcadas)
	}

	// 2. Mantener sobre la cabecera de columna sigue abriendo su menú (overlay) sin marcar filas.
	puntoCab := posRejilla.Add(fyne.NewPos(caja.X+tam.Width/2, g.altoCab()/2))
	if !ui.MantenerDePrueba(w.Canvas(), puntoCab, 600*time.Millisecond, fyne.Delta{}) {
		t.Fatal("mantener pulsada la cabecera de Bases no abrió el menú de columna")
	}
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("mantener sobre la cabecera no abrió el menú emergente")
	}
	if len(marcadas) != 1 {
		t.Fatalf("mantener sobre la cabecera marcó filas extra: %v", marcadas)
	}
}
