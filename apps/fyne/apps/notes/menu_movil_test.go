// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestCerrarUnMenuEnElTelefonoSigueEscribiendo: en el teléfono, abrir algo de la barra recoge el
// teclado —taparía lo que se abre— y cerrarlo, sin elegir nada, deja el cursor donde estaba.
//
// VISTO EN ROJO: el driver quita el foco al tocar el botón, así que al cerrar el menú no había a
// quién devolverlo: la nota se quedaba abierta sin cursor ni teclado, y con la barra arriba.
func TestCerrarUnMenuEnElTelefonoSigueEscribiendo(t *testing.T) {
	defer ui.MovilDePrueba(true)()
	defer ui.TactilDePrueba(true)()
	p, w := montarCaptura(t, 390, 844, "list")
	c := w.Canvas()
	p.abrirEditor(p.notas[0])
	c.Capture()
	ed := p.edicion.editor
	probar := func(que string, abrir func()) {
		t.Helper()
		p.enfocar(ed.zona)
		cur := ed.cur
		abrir()
		if len(c.Overlays().List()) != 1 || ed.zona.enfocado {
			t.Fatalf("%s: %d capas, y el cuerpo con el foco: %v", que, len(c.Overlays().List()), ed.zona.enfocado)
		}
		c.OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
		if len(c.Overlays().List()) != 0 || c.Focused() != fyne.Focusable(ed.zona) || p.edicion == nil || ed.cur != cur {
			t.Errorf("%s: al cerrarlo quedan %d capas, el foco en %T y el cursor en %v", que, len(c.Overlays().List()), c.Focused(), ed.cur)
		}
	}
	// tocar es lo que hace el driver: quita el foco y después da el toque.
	tocar := func(b *botonBarra) func() {
		return func() {
			c.Unfocus()
			b.Tapped(&fyne.PointEvent{})
		}
	}
	probar("Más", tocar(ed.barraEd.mas))
	for _, k := range []string{"bloque", "formato", "color", "alinear", "simbolos", "insertar", "enlace"} {
		probar(k, tocar(ed.botones[k]))
	}
	// Un comando que abre un panel, pulsado en su menú con el dedo.
	for _, id := range []string{"fecha", "estado", "simbolo", "emoji"} {
		probar(id, func() {
			f := nuevaFilaSugerencia(ed, sugerencia{elegir: func() { ed.aplicarComando(comando{id: id}) }}, 0, true, 200, p.variante())
			f.Tapped(&fyne.PointEvent{})
		})
	}
}
