// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"regexp"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestInsertarDiceQueHaceCadaCosa: en «/» y en «+», cada elemento lleva debajo una línea
// que dice qué hace, y se busca también por ella; el dibujo de los paneles va en su color.
//
// VISTO EN ROJO (2026-12-27): la fila solo pintaba el nombre y «al terminarlas» no
// encontraba la lista de tareas.
func TestInsertarDiceQueHaceCadaCosa(t *testing.T) {
	ed := editorNotas(t, "")
	w := test.NewWindow(ed)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1000, 700))
	w.Canvas().Focus(ed.Zona())
	teclear(ed.zona, "/")
	desc := ed.tr.T("editor.paragraphDesc", nil)
	if !contieneTexto(ed.menu.panel, desc) {
		t.Errorf("«/» no pinta %q bajo «Párrafo»", desc)
	}
	teclear(ed.zona, "sección grande")
	if got := rotulos(ed); len(got) != 1 || !strings.HasPrefix(got[0], ed.tr.T("editor.heading1", nil)) {
		t.Errorf("«/sección grande» ofrece %v y quiero el título 1", got)
	}
	tecla(ed.zona, fyne.KeyEscape)

	test.Tap(ed.botones["insertar"])
	var campo *ui.Entrada
	var filas []*filaSugerencia
	mirar := func() {
		campo, filas = nil, nil
		recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ui.Entrada:
				campo = x
			case *filaSugerencia:
				filas = append(filas, x)
			}
		})
	}
	mirar()
	if campo == nil || len(filas) == 0 {
		t.Fatal("«+» no abre su lista")
	}
	r := test.WidgetRenderer(filas[0]).(*filaSugerenciaRenderer)
	if r.desc.Text != desc || r.desc.Position().Y <= r.texto.Position().Y {
		t.Errorf("la primera fila de «+» lleva debajo %q y quiero %q", r.desc.Text, desc)
	}
	campo.PonerTexto(ed.tr.T("editor.taskListDesc", nil))
	mirar()
	if len(filas) != 1 || filas[0].s.rotulo != ed.tr.T("editor.taskList", nil) {
		t.Errorf("buscar por lo que hace deja %d filas", len(filas))
	}
}

// TestElCatalogoVaEnElOrdenDeLaWeb: los dos editores comparten lista y descripciones; si
// `COMANDOS` cambia de orden o de texto, esto lo dice.
func TestElCatalogoVaEnElOrdenDeLaWeb(t *testing.T) {
	src := webref.Read(t, "apps/frontend/apps/notes/src/client/comandos.ts")
	src = src[strings.Index(src, "export const COMANDOS"):strings.Index(src, "const MAX_CONSULTA ")]
	hallados := regexp.MustCompile(`(?s)clave: '([^']+)',\s*descripcion: '([^']+)'`).FindAllStringSubmatch(src, -1)
	web := make([]string, 0, len(hallados))
	for _, m := range hallados {
		web = append(web, m[1]+" "+m[2])
	}
	aqui := make([]string, 0, len(comandos))
	for _, c := range comandos {
		if !c.propio { // la web enseña los dibujos y no los hace
			aqui = append(aqui, c.clave+" "+c.desc)
		}
	}
	if len(web) == 0 || strings.Join(aqui, "\n") != strings.Join(web, "\n") {
		t.Errorf("aquí:\n%s\n\nen la web:\n%s", strings.Join(aqui, "\n"), strings.Join(web, "\n"))
	}
}
