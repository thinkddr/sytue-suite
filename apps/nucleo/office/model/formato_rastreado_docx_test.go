// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

const marcaDeAda = `data-author="Ada" data-author-id="Ada" data-ts="1759700000000" data-track-color="5"`

// conFormatoAntes es un bloque con un cambio de formato sin aceptar, de Ada.
func conFormatoAntes(etiqueta, atributos, antes, dentro string) string {
	return "<" + etiqueta + atributos + ` data-track-antes="` + escaparAtributo.Replace(antes) + `" ` + marcaDeAda + ">" + dentro + "</" + etiqueta + ">"
}

// soloFormato deja en el documento los cambios de formato que lleva, rechazados o aceptados.
func resolverFormatos(s string, aceptar bool) string {
	raiz := raizCruda(s)
	for _, m := range Marcas(raiz) {
		if ClaseDeMarca(m) == MarcaFormato {
			ResolverMarca(m, aceptar)
		}
	}
	return pintado(raiz)
}

// TestDocxFormatoRastreado: un cambio de formato sin aceptar viaja a Word como sus pPrChange y rPrChange,
// y vuelve; rechazado al volver, el documento es el de antes.
func TestDocxFormatoRastreado(t *testing.T) {
	t.Parallel()
	const autor = `w:author="Ada" w:date="2025-10-05T21:33:20Z"`
	for nombre, c := range map[string]struct {
		html, antes string
		quiero      []string
		sobra       []string
	}{
		"una palabra en negrita": {
			html:   conFormatoAntes("p", "", "<p>Hola a todos</p>", "Hola a <b>todos</b>"),
			antes:  "<p>Hola a todos</p>",
			quiero: []string{`<w:b/><w:bCs/><w:rPrChange `, autor + `><w:rPr></w:rPr></w:rPrChange></w:rPr>`},
			sobra:  []string{"pPrChange"},
		},
		"un párrafo centrado": {
			html:   conFormatoAntes("p", ` style="text-align: center"`, "<p>Uno</p>", "Uno"),
			antes:  "<p>Uno</p>",
			quiero: []string{`<w:jc w:val="center"/><w:pPrChange `, autor + `><w:pPr></w:pPr></w:pPrChange></w:pPr>`},
			sobra:  []string{"rPrChange"},
		},
		"de párrafo a título": {
			html:   conFormatoAntes("h2", "", `<p style="text-align: right">Uno <i>dos</i></p>`, "Uno dos"),
			antes:  `<p style="text-align: right">Uno <i>dos</i></p>`,
			quiero: []string{`<w:pStyle w:val="Heading2"/>`, `<w:pPr><w:jc w:val="right"/></w:pPr></w:pPrChange>`, `<w:rPr><w:i/><w:iCs/></w:rPr></w:rPrChange>`},
		},
		"un elemento de una lista": {
			html:   "<ul>" + conFormatoAntes("li", "", "<li>Uno</li>", "<u>Uno</u>") + "<li>Dos</li></ul>",
			antes:  "<ul><li>Uno</li><li>Dos</li></ul>",
			quiero: []string{`<w:rPrChange `},
			sobra:  []string{"pPrChange"},
		},
		"la sangría del navegador": {
			html:   conFormatoAntes("blockquote", ` style="margin: 0 0 0 40px; border: none; padding: 0px;"`, "<p>Uno</p>", "<p>Uno</p>"),
			antes:  "<p>Uno</p>",
			quiero: []string{`<w:ind w:left="600"/><w:pPrChange `, `><w:pPr></w:pPr></w:pPrChange>`},
			sobra:  []string{"rPrChange"},
		},
		"una celda": {
			html:   "<table><tbody><tr>" + conFormatoAntes("td", "", "<td>Uno</td>", "<b>Uno</b>") + "<td>Dos</td></tr></tbody></table>",
			antes:  "<table><tbody><tr><td>Uno</td><td>Dos</td></tr></tbody></table>",
			quiero: []string{`<w:rPrChange `},
			sobra:  []string{"pPrChange"},
		},
		"con lo escrito y lo borrado desde entonces": {
			html: conFormatoAntes("p", "", "<p>Hola a todos</p>",
				`Hola <b>a <ins data-track="" data-author="Ada" data-ts="1759700000000">casi </ins>to<del data-track="" data-author="Ada" data-ts="1759700000000">dos</del></b>`),
			antes: `<p>Hola a <b><ins>casi </ins></b>to<del>dos</del></p>`,
			quiero: []string{
				`<w:ins `, `<w:t xml:space="preserve">casi </w:t>`, `<w:delText xml:space="preserve">dos</w:delText>`,
				`<w:t xml:space="preserve">Hola </w:t></w:r><w:r><w:rPr><w:b/><w:bCs/><w:rPrChange `,
			},
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			data := exportarDocumento(t, c.html, FormatOOXML)
			doc := zipParts(t, data)["word/document.xml"]
			tieneTodo(t, doc, c.quiero...)
			for _, s := range c.sobra {
				if strings.Contains(doc, s) {
					t.Errorf("sobra %s:\n%s", s, doc)
				}
			}
			res, err := Import("a.docx", data)
			if err != nil {
				t.Fatal(err)
			}
			if n := strings.Count(res.Content, " "+marcaDeAda); strings.Count(res.Content, "data-track-antes") != 1 || n != 1 {
				t.Fatalf("no vuelve con su marca:\n%s", res.Content)
			}
			// Rechazado, es el documento de antes, exportado e importado sin marcas.
			sinCambios, err := Import("b.docx", exportarDocumento(t, c.antes, FormatOOXML))
			if err != nil {
				t.Fatal(err)
			}
			plano := func(s string) string { return soloTextoYFormato(resolverFormatos(s, false)) }
			if hay, quiero := plano(res.Content), plano(sinCambios.Content); hay != quiero && !strings.Contains(c.antes, "<ins>") {
				t.Errorf("rechazado:\n%s\n%s", hay, quiero)
			}
			// Y otra vuelta da lo mismo.
			otra, err := Import("c.docx", exportarDocumento(t, res.Content, FormatOOXML))
			if err != nil || otra.Content != res.Content {
				t.Errorf("otra vuelta (%v):\n%s\n%s", err, otra.Content, res.Content)
			}
		})
	}
}

// soloTextoYFormato quita los finales de línea entre bloques.
func soloTextoYFormato(s string) string { return strings.ReplaceAll(s, "\n", "") }

// TestDocxFormatoDeWord: como los escribe Word, con el estilo y la letra de antes y de dos personas.
func TestDocxFormatoDeWord(t *testing.T) {
	t.Parallel()
	const (
		bea  = `w:id="1" w:author="Bea" w:date="2025-10-05T21:33:20Z"`
		ada  = `w:id="2" w:author="Ada" w:date="2025-10-05T21:33:20Z"`
		bold = `<w:r><w:rPr><w:b/><w:rPrChange ` + ada + `><w:rPr><w:i/></w:rPr></w:rPrChange></w:rPr><w:t>negrita</w:t></w:r>`
	)
	res, err := Import("a.docx", docxDeCuerpo(t,
		`<w:p><w:pPr><w:jc w:val="center"/><w:rPr><w:rPrChange `+ada+`><w:rPr/></w:rPrChange></w:rPr><w:pPrChange `+bea+`><w:pPr><w:spacing w:after="200"/></w:pPr></w:pPrChange></w:pPr>`+
			`<w:r><w:t xml:space="preserve">Una </w:t></w:r>`+bold+`</w:p>`+
			`<w:p><w:r><w:t xml:space="preserve">Dos </w:t></w:r>`+bold+`</w:p>`+
			// Lo que cambia no se pinta: no queda marca.
			`<w:p><w:pPr><w:pPrChange `+bea+`><w:pPr><w:suppressAutoHyphens/></w:pPr></w:pPrChange></w:pPr><w:r><w:t>Tres</w:t></w:r></w:p>`))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(res.Content, "data-track-antes="); n != 2 || !strings.Contains(res.Content, `data-author="Bea"`) {
		t.Fatalf("%d marcas en\n%s", n, res.Content)
	}
	tieneTodo(t, resolverFormatos(res.Content, true), `text-align:center`, `Una <strong>negrita</strong>`, `Dos <strong>negrita</strong>`)
	rechazado := resolverFormatos(res.Content, false)
	tieneTodo(t, rechazado, `margin-bottom:13.33px`, `Una <em>negrita</em>`, `Dos <em>negrita</em>`, "Tres")
	if strings.Contains(rechazado, "center") {
		t.Errorf("sigue centrado:\n%s", rechazado)
	}
}

// TestSangriaDelNavegadorYCitaConParrafos: Chromium sangra metiendo los párrafos en un <blockquote> con
// margen, y una cita puede llevar varios párrafos dentro: ninguno de los dos sale como una cita vacía.
func TestSangriaDelNavegadorYCitaConParrafos(t *testing.T) {
	t.Parallel()
	const bq = `<blockquote style="margin: 0 0 0 40px; border: none; padding: 0px;">`
	for html, sale := range map[string]map[BlobFormat]string{
		bq + `<p>Uno</p><p style="margin-left: 20px">Dos</p></blockquote>`: {
			FormatOOXML: `</div><p style="margin-left:40px">Uno</p><p style="margin-left:60px">Dos</p>`,
			FormatODF:   `</div><p style="margin-left:30pt">Uno</p><p style="margin-left:45pt">Dos</p>`,
			FormatHTML:  `<p>Uno</p><p>Dos</p>`,
		},
		`<blockquote><p>Uno</p><ul><li>Dos</li></ul></blockquote><p>Tres</p>`: {
			FormatOOXML: `</div><blockquote>Uno</blockquote><ul><li>Dos</li></ul><p>Tres</p>`,
			FormatODF:   `</div><blockquote>Uno</blockquote><ul><li>Dos</li></ul><p>Tres</p>`,
			FormatHTML:  `<blockquote>Uno</blockquote><ul><li>Dos</li></ul><p>Tres</p>`,
		},
	} {
		for formato, quiero := range sale {
			ext := map[BlobFormat]string{FormatOOXML: ".docx", FormatODF: ".odt", FormatHTML: ".html"}[formato]
			res, err := Import("a"+ext, exportarDocumento(t, html, formato))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(res.Content, quiero) {
				t.Errorf("%s:\n%s\nquiero\n%s", formato, res.Content, quiero)
			}
		}
	}
}
