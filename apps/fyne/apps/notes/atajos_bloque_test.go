// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestElFormatoYLosBloquesTienenSuTecla: tachado, código, resaltado y quitar formato con
// Ctrl/⌘, Alt+Mayús+↑/↓ para subir o bajar el bloque y Mayús+F10 para su menú, como en
// RichText.tsx. En el redactor de Mail (`SinAsa`), nada de eso.
//
// VISTO EN ROJO (2026-12-27): ninguno hacía nada, y Ctrl+Mayús+H abría «Reemplazar».
func TestElFormatoYLosBloquesTienenSuTecla(t *testing.T) {
	const mod = fyne.KeyModifierShortcutDefault
	pulsar := func(ed *EditorNota, k fyne.KeyName, m fyne.KeyModifier) {
		ed.zona.TypedShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: m})
	}
	todo := func(html string) *EditorNota {
		ed := editorNotas(t, html)
		ed.zona.TypedShortcut(&fyne.ShortcutSelectAll{})
		return ed
	}
	for _, c := range []struct {
		k      fyne.KeyName
		m      fyne.KeyModifier
		quiero string
	}{
		{fyne.KeyX, mod | fyne.KeyModifierShift, "<s>uno</s>"},
		{fyne.KeyE, mod, "<code>uno</code>"},
		{fyne.KeyH, mod | fyne.KeyModifierShift, "background-color:#fff3a3"},
	} {
		ed := todo("<p>uno</p>")
		pulsar(ed, c.k, c.m)
		if !strings.Contains(ed.HTML(), c.quiero) {
			t.Errorf("%s deja %q y quiero %q", c.k, ed.HTML(), c.quiero)
		}
		pulsar(ed, fyne.KeyBackslash, mod)
		if got := ed.HTML(); got != "<p>uno</p>" {
			t.Errorf("quitar el formato deja %q", got)
		}
		mail := todo("<p>uno</p>")
		mail.SinAsa = true
		pulsar(mail, c.k, c.m)
		if strings.Contains(mail.HTML(), c.quiero) {
			t.Errorf("en el redactor de Mail %s da formato: %q", c.k, mail.HTML())
		}
	}

	ed := editorNotas(t, "<p>uno</p><p>dos</p><p>tres</p>")
	w := test.NewWindow(ed)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(900, 600))
	w.Canvas().Focus(ed.Zona())
	ed.cur = Pos{1, 2}
	ed.ancla = ed.cur
	const altMayus = fyne.KeyModifierAlt | fyne.KeyModifierShift
	for range 3 { // de la punta no se sale, ni deja pasos de deshacer que no deshacen nada
		pulsar(ed, fyne.KeyUp, altMayus)
	}
	if got := ed.HTML(); got != "<p>dos</p><p>uno</p><p>tres</p>" || ed.cur != (Pos{0, 2}) || len(ed.deshacer) != 1 {
		t.Errorf("Alt+Mayús+↑ deja %q, el cursor en %v y %d pasos de deshacer", got, ed.cur, len(ed.deshacer))
	}
	pulsar(ed, fyne.KeyDown, altMayus)
	if got := ed.HTML(); got != "<p>uno</p><p>dos</p><p>tres</p>" {
		t.Errorf("Alt+Mayús+↓ deja %q", got)
	}

	tecla(ed.zona, fyne.KeyF10)
	if w.Canvas().Overlays().Top() != nil {
		t.Error("F10 a solas abre algo")
	}
	ed.zona.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	tecla(ed.zona, fyne.KeyF10)
	duplicar := false
	if capa := w.Canvas().Overlays().Top(); capa != nil {
		recorrerInterno(capa, func(o fyne.CanvasObject) {
			if x, es := o.(*ui.ElementoMenu); es && x.Texto == ed.tr.T("editor.duplicate", nil) {
				duplicar = true
			}
		})
	}
	if !duplicar {
		t.Error("Mayús+F10 no abre el menú del bloque")
	}
	if ed.shift {
		t.Error("Mayús se queda pulsada al abrir el menú: la flecha siguiente seleccionaría")
	}
}

// TestLaHojaDelEditorEsLaDeLaWeb: los mismos apartados y las mismas teclas que
// `atajosDelEditor`.
func TestLaHojaDelEditorEsLaDeLaWeb(t *testing.T) {
	src := webref.Read(t, "apps/frontend/apps/notes/src/components/atajos-editor.ts")
	ed := editorNotas(t, "")
	var web, aqui []string
	comillas := regexp.MustCompile(`'((?:[^'\\]|\\.)*)'`)
	_, lista, _ := strings.Cut(src, "return [")
	for _, l := range strings.Split(lista, "\n") {
		if m := regexp.MustCompile(`titulo: t\('([^']+)'\)`).FindStringSubmatch(l); m != nil {
			web = append(web, "# "+ed.tr.T(m[1], nil))
		}
		if m := regexp.MustCompile(`teclas: (k\(|\[)(.*?)[\])],?( descripcion|$)`).FindStringSubmatch(l); m != nil {
			for _, x := range comillas.FindAllStringSubmatch(m[2], -1) {
				tecla := strings.ReplaceAll(x[1], `\\`, `\`)
				if m[1] == "k(" {
					tecla = ui.AtajoDelSistema(tecla)
				}
				web = append(web, tecla)
			}
		}
	}
	for _, g := range ed.gruposAtajosEditor() {
		aqui = append(aqui, "# "+g.Titulo)
		for _, a := range g.Atajos {
			aqui = append(aqui, a.Teclas...)
		}
	}
	if len(web) < 40 || !slices.Equal(aqui, web) {
		t.Errorf("la hoja trae\n%q\ny en la web\n%q", aqui, web)
	}
}

// TestLaTareaTrasladadaDiceDeQueDia: «Trasladada: 2» cuenta al pasar para qué día era.
//
// VISTO EN ROJO (2026-12-27): solo se veía cuántas veces.
func TestLaTareaTrasladadaDiceDeQueDia(t *testing.T) {
	tr := trInterno(t)
	for datos, quiero := range map[string]string{
		`{"carry_count":2,"carried_from":"2026-12-20"}`: tr.T("task.carriedFrom", i18n.Vars{"date": "20 dic 2026"}),
		`{"carry_count":2}`:                             "",
	} {
		n := DeNota(api.Note{ID: "a", Kind: "todo", Title: "Llamar", Data: json.RawMessage(datos)})
		w := test.NewWindow(nil)
		w.Resize(fyne.NewSize(900, 300)) // antes: la tarjeta se arma según el corte de la ventana
		w.SetContent(NuevaTarjeta(tr, n))
		w.Resize(fyne.NewSize(900, 300))
		if !contieneTexto(w.Content(), tr.T("task.carried", i18n.Vars{"count": 2})) {
			t.Fatal("la tarjeta no dice que se ha trasladado")
		}
		dice := ""
		recorrerInterno(w.Content(), func(o fyne.CanvasObject) {
			if x, es := o.(*ui.Pista); es && strings.Contains(x.Rotulo, "2026") {
				dice = x.Rotulo
			}
		})
		if dice != quiero {
			t.Errorf("con %s, al pasar dice %q y quiero %q", datos, dice, quiero)
		}
		w.Close()
	}
	if igualSitio(Nota{TrasladadaDe: "2026-12-20"}, Nota{}) {
		t.Error("la tarjeta no se repinta al cambiar el día de donde viene")
	}
}
