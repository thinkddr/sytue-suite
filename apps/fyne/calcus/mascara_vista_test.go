// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLaVistaPreviaDeLaMascaraSePinta: las cuatro filas de la vista previa se colocaban y
// tenían su texto, pero su tipo llevaba dentro el contenedor y Fyne no pinta eso: el recuadro
// salía en blanco. Se mira lo pintado y no el campo.
func TestLaVistaPreviaDeLaMascaraSePinta(t *testing.T) {
	lz := lienzoEnVentana(t, "")
	c := &editor.Contexto{Tipo: editor.Hoja, Lienzo: lz}
	disparador := editor.NuevoBotonCinta(iconos.EdFormatoNumero, "x", nil)
	w := test.NewTempWindow(t, disparador)
	w.Resize(fyne.NewSize(900, 700))
	lz.abrirMascara(c, disparador)
	capa := w.Canvas().Overlays().Top()
	var campo *ui.Entrada
	for _, o := range todos(capa) {
		if e, es := o.(*ui.Entrada); es {
			campo = e
		}
	}
	campo.PonerTexto("0.000")
	if pintado := textoDeLaVentana(capa); !strings.Contains(pintado, "1234.567") && !strings.Contains(pintado, "1234,567") {
		t.Errorf("con la máscara 0.000 se pinta: %s", pintado)
	}
	// Y cabe en su sitio: al cambiar de texto la muestra cambia de ancho, y la fila la recoloca.
	for _, o := range todos(capa) {
		if m, es := o.(*canvas.Text); es && strings.HasPrefix(m.Text, "1234") && m.Size().Width < m.MinSize().Width {
			t.Errorf("la muestra %q mide %v y necesita %v", m.Text, m.Size().Width, m.MinSize().Width)
		}
	}
}
