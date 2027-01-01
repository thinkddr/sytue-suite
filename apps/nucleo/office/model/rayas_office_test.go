// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// Las seis rayas, con color y sin él, y el tachado doble vuelven igual de Word, de PowerPoint y de ODF, y
// lo de al lado se queda como estaba.
func TestLasRayasVanYVuelven(t *testing.T) {
	t.Parallel()
	for _, clase := range efectos.Rayas {
		for _, color := range []string{"", "DC2626"} {
			raya, _ := efectos.Raya{Color: color}.ConOrden(clase)
			fuente := `<p>uno <u` + atributoStyle(raya.CSS()) + `>dos</u> <s>tres</s> <s style="text-decoration-style: double;">cuatro</s> <u>cinco</u></p>`
			pasa := func(donde, html string) {
				vistos := 0
				for _, r := range parseHTMLDoc(html, true).blocks[0].para.runs {
					quiero := xrun{}
					switch r.text {
					case "dos":
						quiero.u, quiero.raya = true, raya
					case "tres":
						quiero.strike = true
					case "cuatro":
						quiero.strike, quiero.tachadoDoble = true, true
					case "cinco":
						quiero.u = true
					default:
						continue
					}
					vistos++
					if r.u != quiero.u || r.raya != quiero.raya || r.strike != quiero.strike || r.tachadoDoble != quiero.tachadoDoble {
						t.Errorf("%s %s %s: «%s» vuelve %v %v %v %v", donde, clase, color, r.text, r.u, r.raya, r.strike, r.tachadoDoble)
					}
				}
				if vistos != 4 {
					t.Errorf("%s %s: %s", donde, clase, html)
				}
			}
			for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
				_, vuelta := idaYVuelta(t, fuente, f)
				pasa("documento "+string(f), vuelta)

				html, _ := json.Marshal(fuente)
				modelo := `{"slides":[{"boxes":[{"x":10,"y":10,"w":50,"h":50,"html":` + string(html) + `}]}]}`
				data, _, ext, err := Export(KindPresentation, "x", stateWithContent(t, "doc:slides", modelo), f)
				if err != nil {
					t.Fatal(err)
				}
				pasa(ext, reimportar(t, "x."+ext, data).Slides[0].Boxes[0].HTML)
			}
		}
	}
}

// Las de Office que el editor no tiene van a la que más se parece.
func TestLasRayasDeOtros(t *testing.T) {
	t.Parallel()
	for v, quiero := range map[string]string{
		"single": "", "words": "", "sng": "", "double": "double", "dbl": "double", "thick": "thick", "heavy": "thick",
		"dotted": "dotted", "dottedHeavy": "dotted", "dash": "dashed", "dashedHeavy": "dashed", "dashLong": "dashed",
		"dashLongHeavy": "dashed", "dotDash": "dashed", "dashDotHeavy": "dashed", "dotDotDash": "dashed",
		"dashDotDotHeavy": "dashed", "wave": "wavy", "wavyHeavy": "wavy", "wavyDouble": "wavy", "wavy": "wavy", "wavyDbl": "wavy",
	} {
		if got := claseDeRayaOOXML(v); got != quiero {
			t.Errorf("%s: %q, y es %q", v, got, quiero)
		}
	}
	html := importarDocx(t, `<w:p><w:r><w:rPr><w:u w:val="wave" w:themeColor="accent1"/></w:rPr><w:t>x</w:t></w:r></w:p>`, map[string]string{"word/theme/theme1.xml": temaDePrueba})
	if quiero := `<u style="text-decoration-style: wavy; text-decoration-color: #4472C4;">x</u>`; !strings.Contains(html, quiero) {
		t.Errorf("vuelve %s, y es %s", html, quiero)
	}
}
