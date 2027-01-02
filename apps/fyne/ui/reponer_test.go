// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestReponerNoDejaHuecoAbajo: con párrafos, que no saben su alto hasta que se colocan, el
// contenido nuevo y más corto acaba donde acaba la ventana, y no antes.
func TestReponerNoDejaHuecoAbajo(t *testing.T) {
	texto := strings.Repeat("Muy claro, gracias. ¿Se puede compartir la hoja de la diapositiva doce? ", 4)
	pagina := func(n int) fyne.CanvasObject {
		ps := make([]fyne.CanvasObject, 0, n)
		for range n {
			ps = append(ps, NuevoParrafo(texto, tema.TextoSM, Normal, "text", tema.Claro))
		}
		return container.New(Columna{Hueco: 8}, ps...)
	}
	s := container.NewVScroll(pagina(12))
	w := test.NewTempWindow(t, s)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(500, 300))
	s.ScrollToBottom()
	antes := s.Offset.Y
	Reponer(s, pagina(8))
	if s.Offset.Y >= antes || s.Offset.Y <= 0 {
		t.Fatalf("estaba en %v y ahora en %v", antes, s.Offset.Y)
	}
	if final := s.Content.MinSize().Height - s.Size().Height; s.Offset.Y != final {
		t.Errorf("se queda en %v y el final es %v", s.Offset.Y, final)
	}
}
