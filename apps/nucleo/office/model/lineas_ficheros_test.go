// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// docConLineas es un documento con un párrafo por sección (o los que se digan) y los números de línea de
// cada una.
func docConLineas(secciones ...[2]string) string {
	var b strings.Builder
	for i, s := range secciones {
		p := paginaSerie()
		p.lineas = numeracion.LeerLineas(s[0])
		if i == 0 {
			b.WriteString(`<div data-sytue-page=""` + p.medidas() + ` contenteditable="false" aria-hidden="true"></div>`)
		} else {
			b.WriteString(marcaHoja(saltoPagina, p.medidas(), -1))
		}
		b.WriteString(s[1])
	}
	return b.String()
}

// lineasDeVuelta son las de cada sección de un HTML, separadas por «|».
func lineasDeVuelta(html string) string {
	marcas := regexp.MustCompile(`<div data-sytue-(?:page|hoja)=[^>]*>`).FindAllString(html, -1)
	out := make([]string, 0, len(marcas))
	for _, m := range marcas {
		l := regexp.MustCompile(`data-lineas="([^"]*)"`).FindStringSubmatch(m)
		if l == nil {
			l = []string{"", ""}
		}
		out = append(out, l[1])
	}
	return strings.Join(out, "|")
}

// TestLosNumerosDeLineaVanYVuelven: los de cada sección, el párrafo que no los lleva y lo que se escribe.
func TestLosNumerosDeLineaVanYVuelven(t *testing.T) {
	t.Parallel()
	const a, sin = `<p>a</p>`, `<p style="--sytue-lineas:no">sin</p>`
	for nombre, c := range map[string]struct {
		html      string
		docx, odt []string // lo que se escribe
		enODF     string   // las de vuelta de un .odt, si no son las mismas
	}{
		"seguidos": {
			docConLineas([2]string{"seguida 1 1", a}),
			[]string{`<w:lnNumType w:countBy="1" w:restart="continuous"/>`},
			[]string{`<text:linenumbering-configuration text:number-lines="true" text:increment="1" text:restart-on-page="false"`},
			"",
		},
		"en cada página, de cinco en cinco, y un párrafo sin ellos": {
			docConLineas([2]string{"pagina 5 1", a + sin + a}),
			[]string{`<w:lnNumType w:countBy="5" w:restart="newPage"/>`, `<w:suppressLineNumbers/>`},
			[]string{`text:increment="5" text:restart-on-page="true"`, `text:number-lines="false"`},
			"",
		},
		"desde el diez, y el primero no los lleva": {
			docConLineas([2]string{"seguida 1 10", sin + a + a}),
			[]string{`w:countBy="1" w:start="9" w:restart="continuous"`},
			[]string{`text:number-lines="true" text:line-number="10"`},
			"",
		},
		"solo la segunda": {
			docConLineas([2]string{"", a + `<h2>t</h2><ul><li>b</li></ul>`}, [2]string{"seguida 2 1", a}),
			[]string{`<w:lnNumType w:countBy="2" w:restart="continuous"/>`},
			[]string{`text:increment="2"`},
			"",
		},
		"todas menos la segunda": {
			docConLineas([2]string{"seguida 1 1", a}, [2]string{"", a + a}, [2]string{"seguida 1 1", a}), nil, nil, "",
		},
		"cada una, los suyos": {
			docConLineas([2]string{"seccion 1 1", a}, [2]string{"seccion 1 1", a + a}, [2]string{"seccion 1 7", a}),
			[]string{`w:start="6" w:restart="newSection"`},
			[]string{`text:line-number="1"`, `text:line-number="7"`},
			"seguida 1 1|seccion 1 1|seccion 1 7", // en la primera es lo mismo
		},
		"cada una, de tantas en tantas": {
			docConLineas([2]string{"seguida 5 1", a}, [2]string{"pagina 2 1", a}), nil, nil,
			"seguida 5 1|seguida 5 1", // en ODF son los del documento
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			for _, f := range formatosConHojas {
				partes, vuelta := idaYVuelta(t, c.html, f)
				escrito, quiero, lineas := partes["word/document.xml"], c.docx, lineasDeVuelta(c.html)
				if f == FormatODF {
					escrito, quiero = partes["styles.xml"]+partes["content.xml"], c.odt
					if c.enODF != "" {
						lineas = c.enODF
					}
				}
				for _, q := range quiero {
					if !strings.Contains(escrito, q) {
						t.Errorf("%s: falta %s", f, q)
					}
				}
				if got := lineasDeVuelta(vuelta); got != lineas {
					t.Errorf("%s: vuelven %q y no %q\n%s", f, got, lineas, vuelta)
				}
				if got, quiero := strings.Count(vuelta, numeracion.PropSinLineas), strings.Count(c.html, numeracion.PropSinLineas); got != quiero {
					t.Errorf("%s: vuelven %d párrafos sin números, y no %d\n%s", f, got, quiero, vuelta)
				}
				if _, otra := idaYVuelta(t, vuelta, f); otra != vuelta {
					t.Errorf("%s: a la segunda cambia:\n%s\n%s", f, vuelta, otra)
				}
			}
		})
	}
}

// TestLoQueNoCuentaNoCuentaEnODF: una raya, un cuadro y un salto de página no son renglones de Docus, y en
// ODF son párrafos.
func TestLoQueNoCuentaNoCuentaEnODF(t *testing.T) {
	t.Parallel()
	html := docConLineas([2]string{"seguida 1 4", `<hr><div data-marco="" style="float:left;width:100px;"><p>dentro</p></div>` + htmlSaltoPagina + htmlSaltoPagina + `<p>a</p>`})
	partes, vuelta := idaYVuelta(t, html, FormatODF)
	estilos := map[string]string{}
	for _, m := range regexp.MustCompile(`<style:style style:name="([^"]+)" style:family="paragraph".*?</style:style>`).FindAllStringSubmatch(partes["content.xml"], -1) {
		estilos[m[1]] = m[0]
	}
	cuentan := 0
	for _, m := range regexp.MustCompile(`<text:p text:style-name="([^"]+)"`).FindAllStringSubmatch(partes["content.xml"], -1) {
		if !strings.Contains(estilos[m[1]], `text:number-lines="false"`) {
			cuentan++
		}
	}
	if cuentan != 2 || strings.Count(partes["content.xml"], `text:line-number="4"`) != 1 { // el del cuadro no cuenta: lo dice la configuración
		t.Errorf("cuentan %d\n%s", cuentan, partes["content.xml"])
	}
	if lineasDeVuelta(vuelta) != "seguida 1 4" || strings.Contains(vuelta, numeracion.PropSinLineas) {
		t.Errorf("vuelve %s", vuelta)
	}
}

// TestLosNumerosDeLineaDeWord: lo que no dice es lo de Word, y el estilo de un párrafo también los quita.
func TestLosNumerosDeLineaDeWord(t *testing.T) {
	t.Parallel()
	for x, quiero := range map[string]string{
		`<lnNumType countBy="1"/>`:                                   "pagina 1 1",
		`<lnNumType countBy="3" start="0" restart="newSection"/>`:    "seccion 3 1",
		`<lnNumType countBy="200" start="40000" restart="newPage"/>`: "pagina 100 32767",
		`<lnNumType start="3" restart="continuous"/>`:                "",
		`<lnNumType countBy="0"/>`:                                   "",
		`<lnNumType countBy="-2" start="-9"/>`:                       "",
	} {
		dec := xml.NewDecoder(strings.NewReader(x))
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		if got := lineasDeDocx(tok.(xml.StartElement)).Valor(); got != quiero {
			t.Errorf("%s: %q y no %q", x, got, quiero)
		}
	}
	html := docConLineas([2]string{"seccion 1 5", `<p>a</p>` + dosColumnas + `<p>b</p></div><p>c</p>`})
	partes, _ := idaYVuelta(t, html, FormatOOXML)
	if n := strings.Count(partes["word/document.xml"], `w:restart="newSection"`); n != 1 {
		t.Errorf("la cuenta empieza %d veces en una sección con columnas\n%s", n, partes["word/document.xml"])
	}
}
