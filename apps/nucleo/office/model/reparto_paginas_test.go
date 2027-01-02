// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

// TestElRepartoDeUnParrafoVaYVuelve: lo que se dice de él en «Líneas y saltos de página» sale igual de un
// .docx y de un .odt, y se escribe con lo suyo de cada uno.
func TestElRepartoDeUnParrafoVaYVuelve(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ css, etiqueta, docx, odt string }{
		{"break-after:avoid", "p", `<w:keepNext/>`, `fo:keep-with-next="always"`},
		{"break-inside:avoid", "p", `<w:keepLines/>`, `fo:keep-together="always"`},
		{"break-before:page", "p", `<w:pageBreakBefore/>`, `fo:break-before="page"`},
		{"orphans:1;widows:1", "p", `<w:widowControl w:val="0"/>`, `fo:orphans="1" fo:widows="1"`},
		{"break-after:auto", "h2", `<w:keepNext w:val="0"/>`, `fo:keep-with-next="auto"`},
		{"break-after:avoid;break-inside:avoid;break-before:page", "h1", `<w:keepNext/><w:keepLines/><w:pageBreakBefore/>`, `fo:keep-together="always"`},
	} {
		html := `<p>antes</p><` + c.etiqueta + ` style="` + c.css + `">El párrafo</` + c.etiqueta + `>`
		for f, quiero := range map[BlobFormat]string{FormatOOXML: c.docx, FormatODF: c.odt} {
			partes, vuelta := idaYVuelta(t, html, f)
			if !strings.Contains(partes[map[BlobFormat]string{FormatOOXML: "word/document.xml", FormatODF: "content.xml"}[f]], quiero) {
				t.Errorf("%s %s: falta %s", f, c.css, quiero)
			}
			espera := []string{`style="` + c.css + `"`}
			switch {
			case c.etiqueta == "h1": // un título ya va con lo que le sigue y no se parte
				espera = []string{`break-before:page`}
				if strings.Contains(vuelta, "avoid") {
					t.Errorf("%s: %s", f, vuelta)
				}
				if f == FormatODF {
					espera = []string{htmlSaltoPagina}
				}
			case f == FormatODF && strings.HasPrefix(c.css, "break-before"):
				espera = []string{htmlSaltoPagina} // en ODF no se distinguen
			}
			for _, e := range espera {
				if !strings.Contains(vuelta, e) {
					t.Errorf("%s %s: vuelve %s", f, c.css, vuelta)
				}
			}
		}
	}
}

// TestElRepartoDeWord: lo que dice el estilo lo quita el párrafo, y lo de siempre no se escribe.
func TestElRepartoDeWord(t *testing.T) {
	t.Parallel()
	r := `<w:r><w:t>a</w:t></w:r>`
	for cuerpo, quiero := range map[string]string{
		`<w:p><w:pPr><w:keepNext/><w:keepLines/><w:widowControl w:val="0"/></w:pPr>` + r + `</w:p>`:  `<p style="break-after:avoid;break-inside:avoid;orphans:1;widows:1">a</p>`,
		`<w:p><w:pPr><w:keepNext w:val="0"/><w:widowControl/></w:pPr>` + r + `</w:p>`:                `<p>a</p>`,
		`<w:p><w:pPr><w:pStyle w:val="Heading1"/><w:keepNext/><w:keepLines/></w:pPr>` + r + `</w:p>`: `<h1>a</h1>`,
		`<w:p><w:pPr><w:pStyle w:val="Heading1"/><w:keepNext w:val="0"/></w:pPr>` + r + `</w:p>`:     `<h1 style="break-after:auto">a</h1>`,
		`<w:p>` + r + `</w:p><w:p><w:pPr><w:pageBreakBefore/></w:pPr>` + r + `</w:p>`:                `<p>a</p><p style="break-before:page">a</p>`,
	} {
		res, err := Import("w.docx", docxDeCuerpo(t, cuerpo))
		if err != nil {
			t.Fatal(err)
		}
		if hay := soloTextoYFormato(res.Content); !strings.HasSuffix(hay, quiero) {
			t.Errorf("sale %s y era %s", hay, quiero)
		}
	}
}

// TestUnEstiloPropioConSuReparto: el párrafo que lo lleva lo quita si dice lo contrario.
func TestUnEstiloPropioConSuReparto(t *testing.T) {
	t.Parallel()
	es := EstilosPropios{{ID: "aviso", Nombre: "Aviso", Tipo: DeParrafo, CSS: "break-after: avoid; break-inside: avoid"}}
	if hay := es.resto("aviso", "break-inside: avoid"); hay != "break-after: auto;" {
		t.Errorf("queda %q", hay)
	}
	if hay := formatoDocx(es[0].CSS, true, false, ""); hay != `<w:pPr><w:keepNext/><w:keepLines/></w:pPr>` {
		t.Errorf("sale %s", hay)
	}
	if hay := formatoDocx("break-after: auto", true, true, "0"); hay != `<w:pPr><w:keepNext w:val="0"/><w:outlineLvl w:val="0"/></w:pPr>` {
		t.Errorf("sale %s", hay)
	}
}
