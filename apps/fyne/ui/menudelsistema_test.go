// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// TestElMenuDelSistemaHablaTodosLosIdiomas: ninguna entrada sale con su clave, vacía o sin el
// nombre de la app. VISTO EN ROJO sin pasarle el nombre: «Acerca de {app}».
func TestElMenuDelSistemaHablaTodosLosIdiomas(t *testing.T) {
	for _, l := range i18n.Locales {
		tr, err := i18n.New(l, i18n.Common())
		if err != nil {
			t.Fatal(err)
		}
		textos := textosDelMenu(MenuDeLaApp{T: tr, Nombre: "Sytue Mail", Atajos: func() {}})
		if len(textos) != len(escritorio.TextosDelMenu) {
			t.Errorf("%s: %d textos de %d", l, len(textos), len(escritorio.TextosDelMenu))
		}
		for k, x := range textos {
			if x == "" || strings.ContainsAny(x, "{}") || strings.HasPrefix(x, "shell.") || strings.HasPrefix(x, "ui.") {
				t.Errorf("%s: %q dice %q", l, k, x)
			}
		}
		if !strings.Contains(textos["terminate:"], "Sytue Mail") {
			t.Errorf("%s: salir dice %q", l, textos["terminate:"])
		}
		if _, hay := textosDelMenu(MenuDeLaApp{T: tr})["atajos"]; hay {
			t.Errorf("%s: sin hoja de atajos, Ayuda sale igual", l)
		}
	}
}

// TestEdicionDelMenuLlegaUnaVez: a lo enfocado, y solo a él; sin nada enfocado, al atajo que
// la app puso en el lienzo. VISTO EN ROJO mandándolo además al lienzo, y con Rehacer sin
// traducir a ⇧⌘Z cuando no hay foco.
func TestEdicionDelMenuLlegaUnaVez(t *testing.T) {
	a := fyne.CurrentApp()
	campo := widget.NewEntry()
	lienzo := software.NewCanvas() // el de la ventana de pruebas no reparte atajos
	lienzo.SetContent(campo)
	var enLienzo []string
	for _, s := range []fyne.Shortcut{
		&fyne.ShortcutPaste{}, &fyne.ShortcutRedo{},
		&desktop.CustomShortcut{KeyName: fyne.KeyZ, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift},
	} {
		lienzo.AddShortcut(s, func(s fyne.Shortcut) { enLienzo = append(enLienzo, s.ShortcutName()) })
	}

	lienzo.Focus(campo)
	a.Clipboard().SetContent("hola")
	darEdicion(escritorio.OrdenPegar, lienzo)
	if campo.Text != "hola" || len(enLienzo) != 0 {
		t.Errorf("pegar deja %q, y al lienzo llega %v", campo.Text, enLienzo)
	}
	darEdicion(escritorio.OrdenDeshacer, lienzo)
	darEdicion(escritorio.OrdenRehacer, lienzo)
	if campo.Text != "hola" || len(enLienzo) != 0 {
		t.Errorf("deshacer y rehacer dejan %q, y al lienzo llega %v", campo.Text, enLienzo)
	}
	// Un campo apagado se copia, y nada más.
	darEdicion(escritorio.OrdenSeleccionar, lienzo)
	campo.Disable()
	darEdicion(escritorio.OrdenCortar, lienzo)
	a.Clipboard().SetContent("")
	darEdicion(escritorio.OrdenCopiar, lienzo)
	if campo.Text != "hola" || a.Clipboard().Content() != "hola" {
		t.Errorf("apagado: queda %q y se copia %q", campo.Text, a.Clipboard().Content())
	}

	lienzo.Unfocus()
	darEdicion(escritorio.OrdenRehacer, lienzo)
	darEdicion(escritorio.OrdenPegar, lienzo)
	if len(enLienzo) != 2 || enLienzo[0] == "Redo" || enLienzo[1] != "Paste" {
		t.Errorf("sin nada enfocado, al lienzo llega %v", enLienzo)
	}
}

// TestElMenuNoTocaLaVentanaDesdeUnPanel: con el foco en un panel del sistema, «Pegar» es suyo
// y no puede escribir en la ventana de debajo. VISTO EN ROJO buscando la ventana sin mirar
// cuál tiene el teclado.
func TestElMenuNoTocaLaVentanaDesdeUnPanel(t *testing.T) {
	a, campo := fyne.CurrentApp(), widget.NewEntry()
	w := test.NewTempWindow(t, campo)
	w.Canvas().Focus(campo)
	a.Clipboard().SetContent("hola")
	if ventanaConTeclado(0xbeef) != nil || ventanaConTeclado(0) != nil {
		t.Error("el panel pasa por una ventana de la app")
	}
	MenuDeLaApp{}.hacer(escritorio.OrdenPegar, 0xbeef)
	if campo.Text != "" {
		t.Errorf("se ha pegado %q", campo.Text)
	}
}
