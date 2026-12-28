// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// Reponer cambia lo que se desplaza sin moverse de donde se estaba, y si lo nuevo es más
// corto vuelve a su final. Fyne acota el desplazamiento con lo que pide el contenido ANTES de
// colocarlo, cuando los párrafos aún no saben en cuántas líneas parten: al bloquear a alguien
// en Cast desaparecía su comentario y quedaba un hueco en blanco abajo hasta mover la rueda.
func Reponer(s *container.Scroll, contenido fyne.CanvasObject) {
	s.Content = contenido
	s.Refresh()
	if final := max(0, contenido.MinSize().Height-s.Size().Height); s.Offset.Y > final {
		s.ScrollToOffset(fyne.NewPos(s.Offset.X, final))
	}
}
