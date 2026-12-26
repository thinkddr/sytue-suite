// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// LA HOJA DE «?» (atajos-app.ts de la web): los atajos de Notepads FUERA del editor, en la
// hoja de la suite, que añade al final los de toda la suite (⌘K, «?» y Esc). Son los que
// atiende `atajos` (la `n`, «Ir a», deshacer y rehacer, el diario, Alt+flechas y Esc) y
// la tecla que cada cual le haya dado a un estado de etiqueta, que es suya y sale con su
// nombre. Antes Notepads no declaraba ninguno y «?» no abría nada: `atajos` se queda la
// ranura de runas DESPUÉS de montar la barra de la suite, y con ella su «?». Los del
// editor tienen su hoja (Ctrl/⌘+/, atajos_editor.go).

// GruposDeAtajos son los apartados de la hoja, ya en el idioma de quien lee. Los lee
// también la barra de la suite (`ConAtajosDeApp`), por si es ella la que atiende «?».
func (p *Pantalla) GruposDeAtajos() []ui.GrupoDeAtajos {
	t := func(k string) string { return p.tr.T(k, nil) }
	fila := func(desc string, teclas ...string) ui.AtajoDeTeclado {
		return ui.AtajoDeTeclado{Teclas: teclas, Descripcion: desc}
	}
	grupos := []ui.GrupoDeAtajos{
		{Titulo: t("shortcuts.group.notes"), Atajos: []ui.AtajoDeTeclado{
			fila(t("note.new"), "n"),
			fila(t("quickOpen.title"), ui.AtajoDelSistema("Ctrl+P"), ui.AtajoDelSistema("Ctrl+O")),
			fila(t("nav.back"), "Alt+Shift+←"),
			fila(t("nav.forward"), "Alt+Shift+→"),
			fila(t("shortcuts.moveNote"), "Alt+↑", "Alt+↓", "Alt+←", "Alt+→"),
			fila(t("shortcuts.deselect"), "Esc"),
			fila(t("note.focusMode"), ui.AtajoDelSistema("Ctrl+Shift+F")),
			fila(t("history.undo"), ui.AtajoDelSistema("Ctrl+Z")),
			fila(t("history.redo"), ui.AtajoDelSistema("Ctrl+Y")),
		}},
		{Titulo: t("shortcuts.group.daily"), Atajos: []ui.AtajoDeTeclado{
			fila(t("daily.today"), ui.AtajoDelSistema("Ctrl+D")),
			fila(t("daily.previous"), ui.AtajoDelSistema("Ctrl+Shift+←")),
			fila(t("daily.next"), ui.AtajoDelSistema("Ctrl+Shift+→")),
			fila(t("capture.label"), ui.AtajoDelSistema("Ctrl+K")),
		}},
	}
	// Las teclas de los estados, en el orden de las etiquetas: «1 — Prioridad: Alta».
	var deEstados []ui.AtajoDeTeclado
	for _, tag := range p.etiquetas {
		for _, s := range tag.States {
			if s.Shortcut != "" && s.ID != "" {
				deEstados = append(deEstados, fila(tag.Name+": "+s.Name, s.Shortcut))
			}
		}
	}
	if len(deEstados) > 0 {
		grupos = append(grupos, ui.GrupoDeAtajos{Titulo: t("tags.title"), Atajos: deEstados})
	}
	return grupos
}

// verAtajos abre la hoja sobre la ventana. Con una capa ya delante (un diálogo, la propia
// hoja) la tecla es de esa capa y no se apila otra, como `esAtajoDeApp` en la web.
func (p *Pantalla) verAtajos() {
	if p.win == nil {
		return
	}
	c := p.win.Canvas()
	if c == nil || c.Overlays().Top() != nil {
		return
	}
	ui.MostrarHojaAtajosDeSuite(c, p.tr.Locale(), p.GruposDeAtajos())
}
