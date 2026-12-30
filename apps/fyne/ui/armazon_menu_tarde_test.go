// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestElCarrilQueLlegaTardeNoDejaFranjaAbajo: Photos cuelga su armazón de la barra de la
// suite y le pone el carril al pintar la primera página. La barra del teléfono pasa
// entonces a ser la de la suite, el montaje le da al armazón la pantalla entera a mitad de
// su propio reparto, y ese reparto seguía con la medida de antes: 56 px vacíos abajo.
//
// VISTO EN ROJO sin la salida temprana de `Layout`: el contenido acaba en 628 de 684.
func TestElCarrilQueLlegaTardeNoDejaFranjaAbajo(t *testing.T) {
	b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Photos)
	t.Cleanup(b.Parar)
	contenido := container.NewStack()
	a := NuevoArmazon(contenido)
	w := test.NewTempWindow(t, b.Montar(a))
	w.Resize(fyne.NewSize(390, 700))
	a.Menu = NuevoLateral("Photos", container.NewStack())
	a.Refresh()
	if fin := contenido.Position().Y + contenido.Size().Height; fin != a.Size().Height {
		t.Errorf("el contenido acaba en %v y el armazón mide %v", fin, a.Size().Height)
	}
}
