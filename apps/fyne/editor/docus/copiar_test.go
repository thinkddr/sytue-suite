// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// TestCopiarYPegarConservaElFormato: copiar lleva el formato y el texto, cortar además lo
// quita, y pegarlo en otro documento de Docus deja lo mismo. VISTO EN ROJO copiando solo el
// texto.
func TestCopiarYPegarConservaElFormato(t *testing.T) {
	var html, texto string
	f := folioCon(t, "<p>Uno <b>dos</b> tres</p><p>Cuatro</p>")
	f.PonerHTML = func(h, s string) error { html, texto = h, s; return nil }

	f.pag.TypedShortcut(&fyne.ShortcutCopy{})
	if html != "" || texto != "" {
		t.Errorf("sin seleccionar nada se copia %q", html)
	}
	f.mover(punto{0, 4}, false)
	f.mover(punto{0, 7}, true)
	f.pag.TypedShortcut(&fyne.ShortcutCopy{})
	if html != "<b>dos</b>" || texto != "dos" {
		t.Errorf("se copia %q y %q", html, texto)
	}
	f.mover(punto{0, 4}, false)
	f.mover(punto{1, 3}, true)
	f.pag.TypedShortcut(&fyne.ShortcutCut{})
	if html != "<p><b>dos</b> tres</p><p>Cua</p>" || texto != "dos tres\nCua" {
		t.Errorf("se corta %q y %q", html, texto)
	}
	if h := f.Serializar(); h != "<p>Uno\u00a0tro</p>" && h != "<p>Uno&nbsp;tro</p>" && h != "<p>Uno tro</p>" {
		t.Errorf("cortar deja %s", h)
	}

	// Volver a pegarlo donde estaba deja lo que había, no cuatro párrafos.
	conPortapapeles(f, html, texto, nil)
	f.pag.TypedShortcut(&fyne.ShortcutPaste{})
	if s := f.doc.Bloques(); len(s) != 2 || strings.ReplaceAll(s[0].Texto(), "\u00a0", " ") != "Uno dos tres" || s[1].Texto() != "Cuatro" {
		t.Errorf("cortar y pegar en el sitio deja %s", f.Serializar())
	}

	f.mover(punto{0, 0}, false)
	f.mover(punto{1, 6}, true)
	f.pag.TypedShortcut(&fyne.ShortcutCopy{})
	otro := folioCon(t, "<p>Antes</p>")
	conPortapapeles(otro, "<p>Uno <b>dos</b></p><p>Cuatro</p>", texto, nil)
	otro.mover(punto{0, 5}, false)
	otro.pag.TypedShortcut(&fyne.ShortcutPaste{})
	if h := otro.Serializar(); h != "<p>Antes</p><p>Uno <b>dos</b></p><p>Cuatro</p>" {
		t.Errorf("se pega %s", h)
	}
}
