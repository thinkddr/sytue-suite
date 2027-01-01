// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"regexp"
	"strings"
	"testing"
)

var (
	reAtributosDeBloque = regexp.MustCompile(`<(/?)(p|ul|li|table|td|h1)\b[^>]*>`)
	reDePagina          = regexp.MustCompile(`<div data-sytue-page[^>]*></div>`)
	reDeHoja            = regexp.MustCompile(`<div data-sytue-hoja[^>]*></div>`)
)

// perfilDeSaltos es el documento con «|» en cada salto y «§» en cada marca de sección: lo que importa
// es qué hay en cada página.
func perfilDeSaltos(html string) string {
	html = strings.ReplaceAll(html, htmlSaltoPagina, "|")
	html = reDePagina.ReplaceAllString(reDeHoja.ReplaceAllString(html, "§"), "")
	html = reAtributosDeBloque.ReplaceAllString(html, "<$1$2>")
	html = strings.NewReplacer("<tbody>", "", "</tbody>", "", "<tr>", "", "</tr>", "", "<br>", "", "\n", "",
		"<b>", "", "</b>", "", "<strong>", "", "</strong>", "").Replace(html)
	return html
}

// TestLosSaltosDePaginaVanYVuelven a Word y a OpenDocument, estén donde estén, sin añadir párrafos ni
// páginas; y lo que ha vuelto una vez ya no cambia.
func TestLosSaltosDePaginaVanYVuelven(t *testing.T) {
	t.Parallel()
	const s = htmlSaltoPagina
	const tabla = `<table><tbody><tr><td>a</td></tr></tbody></table>`
	casos := map[string]string{
		"en medio":           `<p>uno</p>` + s + `<p>dos</p>`,
		"al principio":       s + `<p>uno</p>`,
		"al final":           `<p>uno</p>` + s,
		"seguidos":           `<p>uno</p>` + s + s + `<p>dos</p>`,
		"tres y al final":    `<p>uno</p>` + s + s + s,
		"ante un título":     `<p>uno</p>` + s + `<h1>dos</h1>`,
		"ante una lista":     `<p>uno</p>` + s + `<ul><li>dos</li></ul>`,
		"tras una lista":     `<ul><li>uno</li></ul>` + s + `<p>dos</p>`,
		"ante una tabla":     `<p>uno</p>` + s + tabla + `<p>dos</p>`,
		"tras una tabla":     `<p>uno</p>` + tabla + s + `<p>dos</p>`,
		"con párrafo vacío":  `<p>uno</p><p></p>` + s + `<p></p><p>dos</p>`,
		"con dos secciones":  `<p>uno</p>` + s + `<p>dos</p>` + hojaDePrueba("nextPage", "") + `<p>tres</p>` + s + `<p>cuatro</p>`,
		"tras la sección":    `<p>uno</p>` + hojaDePrueba("nextPage", "") + s + `<p>dos</p>`,
		"en varias páginas":  strings.Repeat(`<p>uno</p>`+s, 5) + `<p>fin</p>`,
		"ante una con salto": `<p>uno</p>` + s + `<p><b>dos</b> y más</p>` + s + `<h1>tres</h1>`,
	}
	for _, f := range formatosConHojas {
		for nombre, html := range casos {
			t.Run(string(f)+"/"+nombre, func(t *testing.T) {
				_, vuelta := idaYVuelta(t, html, f)
				if hay, quiero := perfilDeSaltos(vuelta), perfilDeSaltos(html); hay != quiero {
					t.Errorf("vuelve\n%s\ny era\n%s", hay, quiero)
				}
				if _, otra := idaYVuelta(t, vuelta, f); otra != vuelta {
					t.Errorf("a la segunda cambia:\n%s\n%s", vuelta, otra)
				}
			})
		}
	}
}

// Una sección ya empieza página: el salto que lleva justo delante sobraría, y daría una en blanco.
func TestUnSaltoAntesDeUnaSeccionNoDejaUnaPaginaEnBlanco(t *testing.T) {
	t.Parallel()
	html := `<p>uno</p>` + htmlSaltoPagina + hojaDePrueba("nextPage", "") + `<p>dos</p>`
	for _, f := range formatosConHojas {
		if _, vuelta := idaYVuelta(t, html, f); strings.Contains(vuelta, htmlSaltoPagina) || !strings.Contains(vuelta, "uno") || !strings.Contains(vuelta, "dos") {
			t.Errorf("%s: %s", f, vuelta)
		}
	}
}

// Los de un documento de Word: dentro de un párrafo y el que no lo es. El pageBreakBefore no es uno: es
// del párrafo (reparto_paginas.go).
func TestLosSaltosDePaginaDeWord(t *testing.T) {
	t.Parallel()
	const br = `<w:r><w:br w:type="page"/></w:r>`
	r := func(s string) string { return `<w:r><w:t xml:space="preserve">` + s + `</w:t></w:r>` }
	for nombre, c := range map[string]struct{ cuerpo, quiero string }{
		"parte su párrafo":       {`<w:p>` + r("a") + br + r("b") + `</w:p>`, "<p>a</p>|<p>b</p>"},
		"al final del párrafo":   {`<w:p>` + r("a") + br + `</w:p><w:p>` + r("b") + `</w:p>`, "<p>a</p>|<p>b</p>"},
		"al empezar el párrafo":  {`<w:p>` + r("a") + `</w:p><w:p>` + br + r("b") + `</w:p>`, "<p>a</p>|<p>b</p>"},
		"uno solo":               {`<w:p>` + r("a") + `</w:p><w:p>` + br + `</w:p><w:p>` + r("b") + `</w:p>`, "<p>a</p>|<p>b</p>"},
		"pageBreakBefore":        {`<w:p>` + r("a") + `</w:p><w:p><w:pPr><w:pageBreakBefore/></w:pPr>` + r("b") + `</w:p>`, "<p>a</p><p>b</p>"},
		"pageBreakBefore a cero": {`<w:p>` + r("a") + `</w:p><w:p><w:pPr><w:pageBreakBefore w:val="0"/></w:pPr>` + r("b") + `</w:p>`, "<p>a</p><p>b</p>"},
		"el primero ya empieza":  {`<w:p><w:pPr><w:pageBreakBefore/></w:pPr>` + r("a") + `</w:p>`, "<p>a</p>"},
		"el salto y el de antes": {`<w:p>` + r("a") + br + `</w:p><w:p><w:pPr><w:pageBreakBefore/></w:pPr>` + r("b") + `</w:p>`, "<p>a</p>|<p>b</p>"},
		"de columna y de línea":  {`<w:p>` + r("a") + `<w:r><w:br w:type="column"/><w:br/></w:r>` + r("b") + `</w:p>`, "<p>ab</p>"},
	} {
		t.Run(nombre, func(t *testing.T) {
			res, err := Import("w.docx", docxDeCuerpo(t, c.cuerpo))
			if err != nil {
				t.Fatal(err)
			}
			if hay := perfilDeSaltos(res.Content); hay != c.quiero {
				t.Errorf("sale %s y era %s", hay, c.quiero)
			}
		})
	}
}

// En un cuadro de texto o en una celda no hay páginas que saltar: no se escribe ni aparece nada.
func TestUnSaltoDentroDeUnaCeldaNoSaleDeElla(t *testing.T) {
	t.Parallel()
	for _, html := range []string{
		`<table><tbody><tr><td><p>a</p>` + htmlSaltoPagina + `<p>b</p></td></tr></tbody></table><p>c</p>`,
		cuadroHTML(cuadroDeSerie, `<p>a</p>`+htmlSaltoPagina+`<p>b</p>`) + `<p>c</p>`,
	} {
		for _, f := range formatosConHojas {
			_, vuelta := idaYVuelta(t, html, f)
			if strings.Contains(vuelta, "data-page-break") {
				t.Errorf("%s: %s", f, vuelta)
			}
			for _, x := range []string{"a", "b", "c"} {
				mustContain(t, string(f), vuelta, x)
			}
		}
	}
}

func docxDeCuerpo(t *testing.T, cuerpo string) []byte {
	t.Helper()
	return zipDe(t, map[string][]byte{
		"[Content_Types].xml": []byte(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`),
		"_rels/.rels":         []byte(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="r1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`),
		"word/document.xml":   []byte(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` + cuerpo + `</w:body></w:document>`),
	})
}
