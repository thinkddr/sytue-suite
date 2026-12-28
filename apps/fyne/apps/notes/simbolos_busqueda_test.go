// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"regexp"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestElSelectorDeSimbolosBusca: arriba se busca un símbolo o un emoji por sus palabras, en
// castellano o en inglés y sin tildes; Intro escribe el primero que casa, y si no casa
// ninguno lo dice. «Emoji…» abre solo los emoji, pero busca en todo.
//
// VISTO EN ROJO (2026-12-27): había que encontrarlo a ojo entre los ciento y pico.
func TestElSelectorDeSimbolosBusca(t *testing.T) {
	fyne.CurrentApp().Preferences().SetStringList(clavePrefSimbolos, nil)
	t.Cleanup(func() { fyne.CurrentApp().Preferences().SetStringList(clavePrefSimbolos, nil) })
	ed := editorNotas(t, "<p>a</p>")
	w := test.NewWindow(ed)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1000, 700))
	w.Canvas().Focus(ed.Zona())
	test.Tap(ed.botones["simbolos"])
	s, busca := ed.simbolos, ed.buscaSimbolos
	if alto := s.desplazador.Size().Height; alto > altoSelector || s.MinSize().Height <= alto {
		t.Errorf("la rejilla se ve a %v de alto; el tope son %v", alto, altoSelector)
	}
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	if s.desplazador.Offset.Y == 0 {
		t.Error("ir al último no lo enseña")
	}
	for q, quiero := range map[string][]string{
		"Menor":        {"≤"},
		"corazón":      {"♥", "😍", "❤", "💔"},
		"arrow double": {"⇒"},
		"✓":            {"✓"},
	} {
		busca.PonerTexto(q)
		if !slices.Equal(s.todos, quiero) {
			t.Errorf("%q encuentra %v y quiero %v", q, s.todos, quiero)
		}
	}
	busca.PonerTexto("zzz")
	if !contieneTexto(w.Canvas().Overlays().Top(), ed.tr.T("editor.slashNoResults", nil)) {
		t.Error("sin nada que case no lo dice")
	}
	busca.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if got := ed.HTML(); got != "<p>a</p>" {
		t.Errorf("Intro sin resultados escribe %q", got)
	}
	busca.PonerTexto("cohete")
	busca.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if got := ed.HTML(); got != "<p>a🚀</p>" {
		t.Errorf("Intro deja %q", got)
	}

	ed.abrirEmoji(ed.botones["simbolos"])
	if s := ed.simbolos; len(s.secciones) != 1 || !slices.Equal(s.todos, dibujosDe(Emoji)) {
		t.Errorf("«Emoji…» ofrece %d apartados", len(s.secciones))
	}
	ed.buscaSimbolos.PonerTexto("euro")
	if !slices.Contains(ed.simbolos.todos, "€") {
		t.Errorf("«Emoji…» no busca en los demás: %v", ed.simbolos.todos)
	}
	ed.simbolos.cerrar()
}

// TestLosSimbolosSonLosDeLaWeb: los mismos, en el mismo orden y con las mismas palabras que
// `CATEGORIAS` y `FRECUENTES` de client/simbolos.ts.
func TestLosSimbolosSonLosDeLaWeb(t *testing.T) {
	src := webref.Read(t, "apps/frontend/apps/notes/src/client/simbolos.ts")
	hallados := regexp.MustCompile(`\n\s+s\('([^']+)', '([^']+)'\)`).FindAllStringSubmatch(src, -1)
	web, aqui := make([]simboloEmoji, 0, len(hallados)), make([]simboloEmoji, 0, len(hallados))
	for _, m := range hallados {
		web = append(web, simboloEmoji{m[1], m[2]})
	}
	for _, c := range CategoriasSimbolos {
		aqui = append(aqui, c.Simbolos...)
	}
	if aqui = append(aqui, Emoji...); len(web) < 100 || !slices.Equal(aqui, web) {
		t.Errorf("aquí hay %d y en la web %d, o cambian de orden o de palabras", len(aqui), len(web))
	}
	lista := regexp.MustCompile(`FRECUENTES[^=]*= \[(.*?)\]`).FindStringSubmatch(src)
	socorridos := regexp.MustCompile(`'([^']+)'`).FindAllStringSubmatch(lista[1], -1)
	frecuentes := make([]string, 0, len(socorridos))
	for _, m := range socorridos {
		frecuentes = append(frecuentes, m[1])
	}
	if !slices.Equal(frecuentes, frecuentesSimbolos) {
		t.Errorf("los socorridos son %v y en la web %v", frecuentesSimbolos, frecuentes)
	}
}
