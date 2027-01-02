// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// El redactor de Mail escribe a secas, como el `contenteditable` de su web: lo tecleado se
// queda como está, y ni los menús ni los paneles de una nota se abren donde no se ven. En
// Notepads, todo sigue igual.
func TestDeCorreoSeEscribeASecas(t *testing.T) {
	teclear := func(correo bool, lineas ...string) *EditorNota {
		e := NuevoEditorNota(trInterno(t), Leer(""), "")
		e.DeCorreo = correo
		for i, l := range lineas {
			if i > 0 {
				e.zona.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
			}
			for _, r := range l {
				e.zona.TypedRune(r)
			}
		}
		return e
	}
	for _, linea := range []string{"- uno", "* uno", "+ uno", "1. uno", "# uno", "> uno", "[] uno", "``` uno", "---", "/h", ":son"} {
		correo, nota := teclear(true, linea, "dos"), teclear(false, linea, "dos")
		if h := correo.HTML(); !strings.Contains(textoSeguido(correo.doc), linea+"\ndos") || correo.menu != nil {
			t.Errorf("%q, en un correo, queda %q", linea, h)
		}
		if strings.Contains(textoSeguido(nota.doc), linea+"\ndos") && !strings.HasPrefix(linea, ":") {
			t.Errorf("%q, en una nota, ya no se convierte: %q", linea, nota.HTML())
		}
	}
	for _, k := range []fyne.KeyName{fyne.KeyF, fyne.KeyH, fyne.KeySlash, fyne.KeyPeriod} {
		e := teclear(true, "hola")
		e.zona.TypedShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: fyne.KeyModifierShortcutDefault})
		if e.buscador != nil {
			t.Errorf("Ctrl+%s abre el buscador de Notepads, que en un correo no se ve", k)
		}
	}
	if e := teclear(false, "hola"); true {
		e.zona.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault})
		if e.buscador == nil {
			t.Error("Ctrl+F ya no busca en una nota")
		}
	}
}

func textoSeguido(d *Documento) string {
	lineas := make([]string, 0, len(d.Bloques))
	for _, b := range d.Bloques {
		lineas = append(lineas, b.Texto())
	}
	return strings.Join(lineas, "\n")
}

// «Quitar formato» en un correo quita también el enlace (`removeFormat` y `unlink`); en una
// nota, el enlace se queda.
func TestQuitarFormatoDeCorreoQuitaElEnlace(t *testing.T) {
	for _, correo := range []bool{true, false} {
		e := NuevoEditorNota(trInterno(t), Leer(`<p>ver <b><a href="https://sytue.eu">la obra</a></b></p>`), "")
		e.DeCorreo = correo
		e.zona.TypedShortcut(&fyne.ShortcutSelectAll{})
		e.Orden("limpiar", "")
		if h := e.HTML(); strings.Contains(h, "<a ") == correo || strings.Contains(h, "<b>") {
			t.Errorf("correo %v: %q", correo, h)
		}
	}
}
