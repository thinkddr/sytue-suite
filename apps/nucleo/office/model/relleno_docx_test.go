// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

// El aire entre un párrafo y su borde o su fondo va y vuelve de Word, que lo dice en cada borde. Uno que
// solo tiene fondo lleva un borde de su color, que a la vuelta no es del documento.
func TestElRellenoDeUnParrafoVaAWord(t *testing.T) {
	t.Parallel()
	for html, quiere := range map[string][2]string{
		`<p style="padding: 4px 8px; border: 1px solid #475569;">uno</p>`: {
			`<w:left w:val="single" w:sz="6" w:space="6" w:color="475569"/>`, `padding:4px 8px">uno</p>`,
		},
		`<p style="border-bottom: 1px solid #475569; padding: 4px 0px;">uno</p>`: {
			`<w:pBdr><w:bottom w:val="single" w:sz="6" w:space="3" w:color="475569"/></w:pBdr>`, `<p style="border-bottom:1px solid #475569;padding:0 0 4px 0">uno</p>`,
		},
		`<p style="background-color: #FFFF00; padding: 4px 8px;">uno</p>`: {
			`<w:top w:val="single" w:sz="2" w:space="3" w:color="FFFF00"/>`, `<p style="background-color:#FFFF00;padding:4px 8px">uno</p>`,
		},
		`<p style="background-color: #FFFF00;">uno</p>`: {`w:fill="FFFF00"`, `<p style="background-color:#FFFF00">uno</p>`},
	} {
		partes, vuelta := idaYVuelta(t, html, FormatOOXML)
		if !strings.Contains(partes["word/document.xml"], quiere[0]) {
			t.Errorf("%s\n  no lleva %s:\n%s", html, quiere[0], partes["word/document.xml"])
		}
		if !strings.Contains(vuelta, quiere[1]) {
			t.Errorf("%s\n  no vuelve con %s:\n%s", html, quiere[1], vuelta)
		}
	}
}
