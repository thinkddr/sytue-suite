// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"regexp"
	"strings"
	"testing"
)

// soloEstructura deja de un HTML importado las secciones, las columnas y el texto.
func soloEstructura(h string) string {
	h = regexp.MustCompile(`<div data-sytue-page.*?</div>|\s*<p[^>]*>|</p>|\n`).ReplaceAllString(h, "")
	h = regexp.MustCompile(`<div data-sytue-hoja.*?</div>`).ReplaceAllString(h, "|")
	h = regexp.MustCompile(`<div class="sytue-cols" data-cols="(\d)"[^>]*>`).ReplaceAllString(h, "[$1 ")
	h = regexp.MustCompile(`<section data-sytue-seccion="([^"]*)">`).ReplaceAllString(h, "{$1 ")
	return strings.NewReplacer("</section>", "}", "</div>", "]").Replace(h)
}

func protegida(id, dentro string) string {
	return `<section data-sytue-seccion="` + id + `" data-sytue-puede="ana luis" data-sytue-grupos="juridico">` + dentro + `</section>`
}

// Una sección protegida va a Word como un control de contenido bloqueado y a ODF como una sección
// protegida, y vuelve en su sitio y con su nombre. Quiénes pueden cambiarla no sale del documento.
func TestSeccionesProtegidasIdaYVuelta(t *testing.T) {
	t.Parallel()
	for nombre, caso := range map[string]struct{ html, quiero, docx string }{
		"en medio":     {html: `<p>a</p>` + protegida("firmas", `<p>b</p><p>c</p>`) + `<p>d</p>`, quiero: `a{firmas bc}d`},
		"al principio": {html: protegida("s1", `<p>b</p>`) + `<p>d</p>`, quiero: `{s1 b}d`},
		"al final":     {html: `<p>a</p>` + protegida("s1", `<p>b</p>`), quiero: `a{s1 b}`},
		"dos seguidas": {html: protegida("s1", `<p>a</p>`) + protegida("s2", `<p>b</p>`), quiero: `{s1 a}{s2 b}`},
		"con una lista": {
			html:   `<p>a</p>` + protegida("s1", `<ul><li>b</li></ul>`) + `<ul><li>c</li></ul>`,
			quiero: `a{s1 <ul><li>b</li></ul>}<ul><li>c</li></ul>`,
		},
		"con una tabla al final": {
			html:   `<p>a</p>` + protegida("s1", `<table><tbody><tr><td>b</td></tr></tbody></table>`),
			quiero: `a{s1 <table><tbody><tr><td>b</td></tr></tbody></table>}`,
		},
		"en una celda no va": {
			html:   `<table><tbody><tr><td>` + protegida("s1", `<p>b</p>`) + `</td></tr></tbody></table><p>c</p>`,
			quiero: `<table><tbody><tr><td>b</td></tr></tbody></table>c`,
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			for _, f := range []struct {
				formato         BlobFormat
				fichero, parte  string
				bloqueo, dentro string
			}{
				{FormatOOXML, "ida.docx", "word/document.xml", `<w:lock w:val="sdtContentLocked"/>`, `w:sdt>`},
				{FormatODF, "ida.odt", "content.xml", `text:protected="true"`, `text:section>`},
			} {
				data, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", caso.html), f.formato)
				if err != nil {
					t.Fatal(err)
				}
				doc := zipParts(t, data)[f.parte]
				noTiene(t, doc, "juridico", "ana luis")
				if hay := strings.Count(doc, f.bloqueo); hay != strings.Count(caso.quiero, "{") {
					t.Errorf("%s: %d secciones bloqueadas en %s", f.fichero, hay, doc)
				}
				res, err := Import(f.fichero, data)
				if err != nil {
					t.Fatal(err)
				}
				if got := regexp.MustCompile(` style="[^"]*"`).ReplaceAllString(soloEstructura(res.Content), ""); got != caso.quiero {
					t.Errorf("%s: vuelve %s\nquería %s", f.fichero, got, caso.quiero)
				}
				if limpio := SanearHTML(res.Content); limpio != res.Content {
					t.Errorf("%s: el saneador cambia lo importado", f.fichero)
				}
			}
		})
	}
}

// Las columnas y las secciones protegidas no forman un árbol en Word: el corte de las columnas va en
// su último párrafo, dentro del control de contenido.
func TestSeccionesProtegidasConColumnas(t *testing.T) {
	t.Parallel()
	for html, quiero := range map[string]string{
		`<p>a</p>` + dosColumnas + protegida("s", `<p>b</p>`) + `</div><p>c</p>`:                      `a[2 {s b}]c`,
		`<p>a</p>` + dosColumnas + `<p>x</p>` + protegida("s", `<p>b</p>`) + `<p>y</p></div><p>c</p>`: `a[2 x{s b}y]c`,
		`<p>a</p>` + protegida("s", `<p>x</p>`+dosColumnas+`<p>b</p></div><p>y</p>`) + `<p>c</p>`:     `a{s x[2 b]y}c`,
		`<p>a</p>` + protegida("s", dosColumnas+`<p>b</p></div><p>y</p>`) + `<p>c</p>`:                `a{s [2 b]y}c`,
		protegida("s", dosColumnas+`<p>b</p></div>`):                                                  `[2 {s b}]`,
		dosColumnas + `<p>b</p>` + protegida("s", `<p>c</p>`) + `</div>`:                              `[2 b{s c}]`,
		protegida("s1", `<p>a</p>`) + dosColumnas + `<p>b</p></div>` + protegida("s2", `<p>c</p>`):    `{s1 a}[2 b]{s2 c}`,
		`<p>a</p>` + protegida("s", `<hr>`+dosColumnas+`<p>b</p></div>`) + `<p>c</p>`:                 `a{s <hr>[2 b]}c`,
	} {
		data, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), FormatOOXML)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("ida.docx", data)
		if err != nil {
			t.Fatal(err)
		}
		if got := soloEstructura(res.Content); got != quiero {
			t.Errorf("de %s\nvuelve %s\nquería %s", soloEstructura(html), got, quiero)
		}
	}
}

// Los controles bloqueados de un documento de Word también cierran su contenido; los que solo no se
// pueden borrar, no.
func TestSeccionesProtegidasDeWord(t *testing.T) {
	t.Parallel()
	sdt := func(bloqueo, dentro string) string {
		if bloqueo != "" {
			bloqueo = `<w:lock w:val="` + bloqueo + `"/>`
		}
		return `<w:sdt><w:sdtPr><w:alias w:val="Cláusula"/><w:tag w:val="clausula 1"/>` + bloqueo + `</w:sdtPr><w:sdtContent>` + dentro + `</w:sdtContent></w:sdt>`
	}
	p := func(s string) string { return `<w:p><w:r><w:t>` + s + `</w:t></w:r></w:p>` }
	cruzada := `<w:p><w:pPr><w:sectPr><w:cols w:num="2"/></w:sectPr></w:pPr><w:r><w:t>b</w:t></w:r></w:p>`
	for cuerpo, quiero := range map[string]string{
		sdt("sdtContentLocked", p("a")) + sdt("contentLocked", p("b")) + sdt("sdtLocked", p("c")) + sdt("", p("d")): `{s a}{s-2 b}cd`,
		sdt("sdtContentLocked", p("a")+sdt("contentLocked", p("b"))+p("c")) + p("d"):                                `{s abc}d`,
		sdt("contentLocked", ""):                               ``,
		p("a") + sdt("contentLocked", cruzada+p("c")) + p("d"): `[2 a{s b}]{s-2 c}d`,
		sdt("contentLocked", sdt("", p("a"))+p("b")) + p("c"):  `{s ab}c`,
	} {
		if got := soloEstructura(importarDocx(t, cuerpo, nil)); got != quiero {
			t.Errorf("entra %s\nquería %s", got, quiero)
		}
	}
}

// El texto de una sección o de un índice de Writer se perdía entero.
func TestOdtLeeSeccionesEIndices(t *testing.T) {
	t.Parallel()
	contenido := xmlHeader + `<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:xlink="http://www.w3.org/1999/xlink"><office:body><office:text>` +
		`<text:p>a</text:p><text:section text:name="Sección1"><text:p>b</text:p><text:section text:name="x" text:protected="true"><text:p>c</text:p></text:section></text:section>` +
		`<text:table-of-content><text:table-of-content-source><text:index-title-template>no</text:index-title-template></text:table-of-content-source><text:index-body><text:index-title><text:p>Índice</text:p></text:index-title><text:p><text:a xlink:href="#marca">d</text:a></text:p></text:index-body></text:table-of-content>` +
		`<text:p>e</text:p></office:text></office:body></office:document-content>`
	data, err := buildODFPackage("application/vnd.oasis.opendocument.text", contenido, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import("x.odt", data)
	if err != nil {
		t.Fatal(err)
	}
	if got, quiero := soloEstructura(res.Content), `ab{s c}Índicede`; got != quiero {
		t.Errorf("entra %s\nquería %s", got, quiero)
	}
}
