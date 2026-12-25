// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaHojaDeAtajosCuentaLosDeNotepads: la hoja de «?» trae los atajos que atiende
// `atajos` —la `n`, «Ir a», Alt+flechas, Esc, deshacer y los del diario— y, solo si alguno
// tiene tecla, los estados de etiqueta con su nombre. Es la lista de atajos-app.ts.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones. Notepads no declaraba sus atajos y no
// había dónde aprenderlos.
// VISTO EN ROJO (2026-12-05): quitando de GruposDeAtajos la fila de «Ir a», que `atajos`
// sí atiende, la lista deja de ser la que quiero.
func TestLaHojaDeAtajosCuentaLosDeNotepads(t *testing.T) {
	p, _ := pantallaConServicio(t, nil)
	tr := func(k string) string { return p.tr.T(k, nil) }
	filas := func() []string {
		var out []string
		for _, g := range p.GruposDeAtajos() {
			for _, a := range g.Atajos {
				out = append(out, g.Titulo+" | "+strings.Join(a.Teclas, " ")+" = "+a.Descripcion)
			}
		}
		return out
	}
	k := ui.AtajoDelSistema
	notas, diario := tr("shortcuts.group.notes"), tr("shortcuts.group.daily")
	quiero := []string{
		notas + " | n = " + tr("note.new"),
		notas + " | " + k("Ctrl+P") + " " + k("Ctrl+O") + " = " + tr("quickOpen.title"),
		notas + " | Alt+Shift+← = " + tr("nav.back"),
		notas + " | Alt+Shift+→ = " + tr("nav.forward"),
		notas + " | Alt+↑ Alt+↓ Alt+← Alt+→ = " + tr("shortcuts.moveNote"),
		notas + " | Esc = " + tr("shortcuts.deselect"),
		notas + " | " + k("Ctrl+Shift+F") + " = " + tr("note.focusMode"),
		notas + " | " + k("Ctrl+Z") + " = " + tr("history.undo"),
		notas + " | " + k("Ctrl+Y") + " = " + tr("history.redo"),
		diario + " | " + k("Ctrl+D") + " = " + tr("daily.today"),
		diario + " | " + k("Ctrl+Shift+←") + " = " + tr("daily.previous"),
		diario + " | " + k("Ctrl+Shift+→") + " = " + tr("daily.next"),
		diario + " | " + k("Ctrl+K") + " = " + tr("capture.label"),
	}
	if got := filas(); !slices.Equal(got, quiero) {
		t.Errorf("la hoja trae\n%q\ny quiero\n%q", got, quiero)
	}
	p.etiquetas = []api.Tag{{ID: "tg", Name: "Prioridad", States: []api.TagState{
		{ID: "alta", Name: "Alta", Shortcut: "1"}, {ID: "baja", Name: "Baja"},
	}}}
	if got := filas(); len(got) != len(quiero)+1 || got[len(got)-1] != tr("tags.title")+" | 1 = Prioridad: Alta" {
		t.Errorf("con una etiqueta con tecla, la hoja acaba en %q", got[len(got)-1])
	}
}

// TestInterrogacionYElMenuAbrenLaHojaDeAtajos: «?» fuera de un campo abre la hoja (los de
// Notepads y, detrás, los de la suite), y el «…» del cuaderno la ofrece también.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones. La ranura de runas de Notepads pisa
// la de la barra de la suite, y «?» no abría nada; tampoco había entrada en ningún menú.
// VISTO EN ROJO (2026-12-05): sin el cambio «?» no pone ninguna capa y el «…» no tiene
// «Atajos de teclado».
func TestInterrogacionYElMenuAbrenLaHojaDeAtajos(t *testing.T) {
	p, w := montarCaptura(t, 1280, 800, "list")
	p.Repintar()
	hoja := func() fyne.CanvasObject { return w.Canvas().Overlays().Top() }
	p.tecla('?')
	if hoja() == nil {
		t.Fatal("«?» no abre la hoja de atajos")
	}
	textos := textosInternos(hoja())
	// Los de Notepads y, detrás, los de la suite.
	suite := ui.GrupoDeAtajosDeLaSuite(p.tr.Locale()).Atajos[0].Descripcion
	for _, quiero := range []string{p.tr.T("note.new", nil), p.tr.T("daily.previous", nil), p.tr.T("capture.label", nil), suite} {
		if !slices.Contains(textos, quiero) {
			t.Errorf("la hoja no dice %q", quiero)
		}
	}
	w.Canvas().Overlays().Remove(hoja())

	m := p.barra.menuMas()
	var entrada *ui.ElementoMenu
	for _, e := range m.Elementos {
		if it, ok := e.(*ui.ElementoMenu); ok && it.Texto == p.tr.T("editor.shortcuts", nil) {
			entrada = it
		}
	}
	if entrada == nil {
		t.Fatal("el «…» del cuaderno no ofrece «Atajos de teclado»")
	}
	entrada.AlPulsar()
	if hoja() == nil || !slices.Contains(textosInternos(hoja()), p.tr.T("note.new", nil)) {
		t.Fatal("la entrada del menú no abre la hoja")
	}
	// Con una capa delante, «?» no apila otra.
	antes := len(w.Canvas().Overlays().List())
	p.tecla('?')
	if n := len(w.Canvas().Overlays().List()); n != antes {
		t.Errorf("con la hoja abierta «?» pone otra capa: %d → %d", antes, n)
	}
}
