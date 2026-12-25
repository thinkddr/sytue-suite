// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !ios && !js && !wasm && !windows

package portapapeles

// nombreHTML: X11 y Wayland usan el tipo MIME, y en macOS la biblioteca lo pone como
// `public.html`.
const nombreHTML = "text/html"

// aHTMLDelSistema deja el fragmento como lo leen los demás programas. La cabecera dice la
// codificación: sin ella, los de macOS y LibreOffice leen los acentos como Latin-1.
func aHTMLDelSistema(html string) []byte {
	return []byte(`<meta charset="utf-8">` + html)
}
