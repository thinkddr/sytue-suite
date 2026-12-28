// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// LA HOJA DE ATAJOS DEL EDITOR (Ctrl/⌘ + /): la `ui.MostrarHojaAtajos` de la suite con lo
// que el cuerpo de una nota entiende, en los cinco apartados de `atajosDelEditor` de la web
// —formato, bloques, lo que se inserta tecleando, el Markdown al escribir y las
// herramientas—. Es de escritorio: en un teléfono no hay teclado físico al que
// enseñárselos, y el botón no sale en la barra.
//
// Y los que solo tiene el editor de notas, no el redactor de Mail que lo reutiliza
// (`SinAsa`): el formato que no es negrita, cursiva ni subrayado, mover el bloque y su menú.

// gruposAtajosEditor son los apartados de la hoja, ya en el idioma de quien lee.
func (e *EditorNota) gruposAtajosEditor() []ui.GrupoDeAtajos {
	t := func(k string) string { return e.tr.T(k, nil) }
	fila := func(desc string, teclas ...string) ui.AtajoDeTeclado {
		return ui.AtajoDeTeclado{Teclas: teclas, Descripcion: desc}
	}
	conCtrl := ui.AtajoDelSistema
	return []ui.GrupoDeAtajos{
		{Titulo: t("editor.shortcutsFormat"), Atajos: []ui.AtajoDeTeclado{
			fila(t("editor.bold"), conCtrl("Ctrl+B")),
			fila(t("editor.italic"), conCtrl("Ctrl+I")),
			fila(t("editor.underline"), conCtrl("Ctrl+U")),
			fila(t("editor.strike"), conCtrl("Ctrl+Shift+X")),
			fila(t("editor.inlineCode"), conCtrl("Ctrl+E")),
			fila(t("editor.highlight"), conCtrl("Ctrl+Shift+H")),
			fila(t("editor.linkTool"), conCtrl("Ctrl+K")),
			fila(t("editor.clearFormat"), conCtrl(`Ctrl+\`)),
		}},
		{Titulo: t("editor.shortcutsBlocks"), Atajos: []ui.AtajoDeTeclado{
			fila(t("editor.paragraph"), conCtrl("Ctrl+Alt+0")),
			fila(t("editor.h1")+" … "+t("editor.h6"), conCtrl("Ctrl+Alt+1"), conCtrl("Ctrl+Alt+6")),
			fila(t("editor.indent"), "Tab"),
			fila(t("editor.outdent"), conCtrl("Shift+Tab")),
			fila(t("editor.foldList"), conCtrl("Ctrl+.")),
			fila(t("editor.moveUp")+" / "+t("editor.moveDown"), "Alt+Shift+↑", "Alt+Shift+↓"),
			fila(t("editor.blockMenu"), "Shift+F10"),
		}},
		{Titulo: t("editor.insert"), Atajos: []ui.AtajoDeTeclado{
			fila(t("editor.slashMenu"), "/"),
			fila(t("editor.linkNote"), "[["),
			fila(t("editor.mention"), "@"),
			fila(t("editor.emoji"), ":"),
			fila(t("editor.calculate"), "="),
		}},
		{Titulo: t("editor.shortcutsMarkdown"), Atajos: []ui.AtajoDeTeclado{
			fila(t("editor.heading1")+" … "+t("editor.heading3"), "#", "##", "###"),
			fila(t("editor.bulletList"), "-", "*"),
			fila(t("editor.numberedList"), "1."),
			fila(t("editor.taskList"), "[]"),
			fila(t("editor.quote"), ">"),
			fila(t("editor.codeBlock"), "```"),
			fila(t("editor.divider"), "---"),
			fila(t("editor.bold"), "**x**"),
			fila(t("editor.italic"), "*x*", "_x_"),
			fila(t("editor.inlineCode"), "`x`"),
			fila(t("editor.strike"), "~~x~~"),
		}},
		{Titulo: t("editor.shortcutsTools"), Atajos: []ui.AtajoDeTeclado{
			fila(t("editor.undo"), conCtrl("Ctrl+Z")),
			fila(t("editor.redo"), conCtrl("Ctrl+Y")),
			fila(t("editor.find"), conCtrl("Ctrl+F")),
			fila(t("editor.replace"), conCtrl("Ctrl+H")),
			fila(t("editor.pasteAsText"), conCtrl("Ctrl+Shift+V")),
			fila(t("editor.saveAndClose"), conCtrl("Ctrl+Enter")),
			fila(t("editor.shortcuts"), conCtrl("Ctrl+/")),
		}},
	}
}

// atajoDeFormato es tachado, código, resaltado y quitar formato. Dice si era uno.
func (e *EditorNota) atajoDeFormato(x *desktop.CustomShortcut) bool {
	if e.SinAsa || x.Modifier&fyne.KeyModifierShortcutDefault == 0 || x.Modifier&fyne.KeyModifierAlt != 0 {
		return false
	}
	var orden string
	switch conMayus := x.Modifier&fyne.KeyModifierShift != 0; {
	case conMayus && x.KeyName == fyne.KeyX:
		orden = "s"
	case conMayus && x.KeyName == fyne.KeyH:
		orden = "mark"
	case !conMayus && x.KeyName == fyne.KeyE:
		orden = "code"
	case !conMayus && x.KeyName == fyne.KeyBackslash:
		orden = "limpiar"
	default:
		return false
	}
	e.Orden(orden, "")
	return true
}

// subirBajarBloque es Alt+Mayús+↑/↓: el bloque del cursor sube o baja, con el cursor
// dentro. Dice si era eso.
func (e *EditorNota) subirBajarBloque(x *desktop.CustomShortcut) bool {
	if e.SinAsa || x.Modifier != fyne.KeyModifierAlt|fyne.KeyModifierShift ||
		x.KeyName != fyne.KeyUp && x.KeyName != fyne.KeyDown || len(e.doc.Bloques) == 0 {
		return false
	}
	paso := 1
	if x.KeyName == fyne.KeyUp {
		paso = -1
	}
	i, j := e.doc.unidad(e.cur.B)
	if paso < 0 && i == 0 && e.doc.cajaFuera(i) == nil || paso > 0 && j == len(e.doc.Bloques) && e.doc.cajaFuera(i) == nil {
		return true // ya está en la punta: ni un paso de deshacer
	}
	e.hacer(func() { e.cur = e.doc.moverUnidad(e.cur, paso); e.ancla = e.cur })
	return true
}

// menuConTeclado es Mayús+F10: el menú del bloque, para quien no usa el ratón. En una celda
// no es lo del bloque: sus acciones están en la barra de tabla.
func (e *EditorNota) menuConTeclado() {
	if !e.shift || e.SinAsa || e.enTabla() || len(e.doc.Bloques) == 0 {
		return
	}
	// Con el menú abierto las teclas son suyas: el Mayús que se suelta ya no llega aquí.
	e.shift = false
	e.menuDeBloque(e.anclaCursor())
}

// verAtajos abre la hoja sobre la ventana del editor.
func (e *EditorNota) verAtajos() {
	c := fyne.CurrentApp().Driver().CanvasForObject(e.zona)
	if c == nil {
		return
	}
	// El diálogo devuelve el foco a quien lo tenía, que es el cuerpo: se sigue
	// escribiendo donde se estaba.
	ui.MostrarHojaAtajos(c, e.tr.T("editor.shortcuts", nil), e.tr.T("ui.close", nil), e.gruposAtajosEditor())
}
