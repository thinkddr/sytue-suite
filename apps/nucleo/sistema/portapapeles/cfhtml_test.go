// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package portapapeles

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Lo que se copia es lo que se pega, byte a byte, con acentos y emojis: los desplazamientos
// son bytes y no letras. VISTO EN ROJO contándolos en runas.
func TestElCFHTMLVaYVuelve(t *testing.T) {
	for _, html := range []string{
		"<b>hola</b>",
		"<p>Año nuevo — «ñandú» 🚲👩‍👩‍👧</p>",
		`<table><tr><td>&lt;script&gt;</td><td>50 %d</td></tr></table>`,
		strings.Repeat("ñ", 100_000),
	} {
		b := ACFHTML(html)
		des := map[string]int{}
		for _, m := range regexp.MustCompile(`(?m)^(\w+):(-?\d{10})\r$`).FindAllSubmatch(b[:min(len(b), 200)], -1) {
			des[string(m[1])], _ = strconv.Atoi(string(m[2]))
		}
		if len(des) != 4 {
			t.Fatalf("faltan desplazamientos: %q", b[:min(len(b), 200)])
		}
		if s := string(b[des["StartFragment"]:des["EndFragment"]]); s != html {
			t.Errorf("el fragmento es %.80q y no %.80q", s, html)
		}
		if !bytes.HasPrefix(b[des["StartHTML"]:], []byte("<html>")) || !bytes.HasSuffix(b[:des["EndHTML"]], []byte("</html>")) || des["EndHTML"] != len(b) {
			t.Errorf("el documento no va de punta a punta: %v de %d", des, len(b))
		}
		// Y es lo que lee la propia suite, con su documento alrededor.
		s := DeCFHTML(b)
		_, s, _ = strings.Cut(s, "<!--StartFragment-->")
		if s, _, _ = strings.Cut(s, "<!--EndFragment-->"); s != html {
			t.Errorf("DeCFHTML lee %.80q", s)
		}
	}
	if ACFHTML("") != nil {
		t.Error("sin HTML se copia una cabecera vacía")
	}
}
