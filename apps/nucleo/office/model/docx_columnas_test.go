// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"regexp"
	"strings"
	"testing"
)

const dosColumnas = `<div class="sytue-cols" data-cols="2" style="column-count: 2; column-gap: 2em;">`

// Un documento a dos columnas salía a una y sin aviso.
func TestDocxColumnasIdaYVuelta(t *testing.T) {
	t.Parallel()
	pie := `<div data-doc-footer style="` + docFooterStyle + `">Pie <span data-page-field="lower-roman 3" style="white-space:nowrap">iii</span></div>`
	for nombre, caso := range map[string]struct {
		html      string
		secciones int
		cols      string // las de cada sección, en orden
	}{
		"en medio":        {`<p>uno</p>` + dosColumnas + `<p>dos</p><p>tres</p></div><p>cuatro</p>`, 3, "1 2 1"},
		"al principio":    {dosColumnas + `<p>dos</p></div><p>cuatro</p>`, 2, "2 1"},
		"al final":        {`<p>uno</p>` + dosColumnas + `<p>dos</p></div>`, 2, "1 2"},
		"todo":            {dosColumnas + `<p>dos</p></div>`, 1, "2"},
		"tras una tabla":  {`<table><tbody><tr><td>a</td></tr></tbody></table>` + dosColumnas + `<p>dos</p></div><p>fin</p>`, 3, "1 2 1"},
		"una tras otra":   {dosColumnas + `<p>a</p></div>` + strings.ReplaceAll(dosColumnas, "2;", "3;") + `<p>b</p></div><p>c</p>`, 3, "2 2 1"},
		"sin columnas":    {`<p>uno</p>`, 1, "1"},
		"columnas a una":  {`<p>a</p>` + strings.ReplaceAll(dosColumnas, "2", "1") + `<p>b</p></div><p>c</p>`, 1, "1"},
		"dentro de tabla": {`<table><tbody><tr><td>` + dosColumnas + `<p>a</p></div></td></tr></tbody></table><p>c</p>`, 1, "1"},
	} {
		t.Run(nombre, func(t *testing.T) {
			data, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", caso.html+pie), FormatOOXML)
			if err != nil {
				t.Fatal(err)
			}
			doc := zipParts(t, data)["word/document.xml"]
			var cols []string
			for i, s := range reSeccion.FindAllString(doc, -1) {
				n := "1"
				if m := regexp.MustCompile(`w:cols w:num="(\d)"`).FindStringSubmatch(s); m != nil {
					n = m[1]
				}
				cols = append(cols, n)
				if (i > 0) != strings.Contains(s, `<w:type w:val="continuous"/>`) || (i == 0) != strings.Contains(s, "footerReference") ||
					(i == 0) != strings.Contains(s, `w:start="3"`) || !strings.Contains(s, `w:fmt="lowerRoman"`) {
					t.Errorf("sección %d: %s", i, s)
				}
			}
			if len(cols) != caso.secciones || strings.Join(cols, " ") != caso.cols {
				t.Errorf("secciones %v, quería %s\n%s", cols, caso.cols, doc)
			}
			res, err := Import("ida.docx", data)
			if err != nil {
				t.Fatal(err)
			}
			// Vuelven las mismas columnas, y el pie y su numeración, que solo van en la primera sección.
			if got, quiero := strings.Count(res.Content, "sytue-cols"), strings.Count(caso.cols, "2"); got != quiero {
				t.Errorf("vuelven %d bloques de columnas, quería %d: %s", got, quiero, res.Content)
			}
			tieneTodo(t, res.Content, `data-page-field="lower-roman 3"`)
		})
	}
}

// Lo de Word: cada sección con sus columnas, y las que pasan de tres se quedan en tres.
func TestDocxImportaColumnas(t *testing.T) {
	t.Parallel()
	p := func(texto, sect string) string {
		if sect != "" {
			sect = `<w:pPr><w:sectPr>` + sect + `</w:sectPr></w:pPr>`
		}
		return `<w:p>` + sect + `<w:r><w:t>` + texto + `</w:t></w:r></w:p>`
	}
	h := importarDocx(t, p("uno", `<w:cols w:space="720"/>`)+p("dos", "")+
		p("tres", `<w:type w:val="continuous"/><w:cols w:num="5" w:space="720"/>`)+p("cuatro", "")+
		`<w:sectPr><w:type w:val="continuous"/><w:cols w:space="720" w:num="2"/></w:sectPr>`, nil)
	tres := strings.NewReplacer(`"2"`, `"3"`, "count: 2;", "count: 3;").Replace(dosColumnas)
	limpio := regexp.MustCompile(`<div data-sytue-page.*?</div>|\s*<p[^>]*>|</p>|\n`).ReplaceAllString(h, "")
	if quiero := `uno` + tres + `dostres</div>` + dosColumnas + `cuatro</div>`; limpio != quiero {
		t.Errorf("ha entrado %s\nquería     %s", limpio, quiero)
	}
}

// En un .odt las columnas se quedaban en una y su texto, si el fichero era de Writer, se perdía.
func TestOdtColumnasIdaYVuelta(t *testing.T) {
	t.Parallel()
	tres := strings.ReplaceAll(strings.ReplaceAll(dosColumnas, `"2"`, `"3"`), "2;", "3;")
	for html, quiero := range map[string]string{
		`<p>a</p>` + dosColumnas + `<p>b</p><p>c</p></div><p>d</p>`:                               `a[2 bc]d`,
		dosColumnas + `<p>b</p></div>`:                                                            `[2 b]`,
		dosColumnas + `<p>a</p></div>` + tres + `<p>b</p></div>` + dosColumnas + `<p>c</p></div>`: `[2 a][3 b][2 c]`,
		`<table><tbody><tr><td>` + dosColumnas + `<p>a</p></div></td></tr></tbody></table>`:       `<table><tbody><tr><td>a</td></tr></tbody></table>`,
		`<p>a</p>` + protegida("s", `<p>x</p>`+dosColumnas+`<p>b</p></div>`) + `<p>c</p>`:         `a{s x[2 b]}c`,
		`<p>a</p>` + dosColumnas + protegida("s", `<p>b</p>`) + `<p>y</p></div>`:                  `a[2 {s b}y]`,
	} {
		data, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), FormatODF)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("ida.odt", data)
		if err != nil {
			t.Fatal(err)
		}
		if got := soloEstructura(res.Content); got != quiero {
			t.Errorf("de %s\nvuelve %s\nquería %s", soloEstructura(html), got, quiero)
		}
		if n := strings.Count(zipParts(t, data)["content.xml"], `style:family="section"`); strings.Contains(quiero, "[3") && n != 2 {
			t.Errorf("%d estilos de columnas, quería uno por número de columnas", n)
		}
	}
}

// Lo de Writer: unas columnas de sección con su estilo, y las de toda la página.
func TestOdtImportaColumnas(t *testing.T) {
	t.Parallel()
	importar := func(estilos, cuerpo, columnasPagina string) string {
		const ns = `xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0"`
		data, err := buildODFPackage("application/vnd.oasis.opendocument.text",
			xmlHeader+`<office:document-content `+ns+`><office:automatic-styles>`+estilos+`</office:automatic-styles><office:body><office:text>`+cuerpo+`</office:text></office:body></office:document-content>`,
			xmlHeader+`<office:document-styles `+ns+`><office:automatic-styles><style:page-layout style:name="Mpm2"/><style:page-layout style:name="Mpm1"><style:page-layout-properties fo:page-width="21cm">`+
				columnasPagina+`</style:page-layout-properties></style:page-layout></office:automatic-styles><office:master-styles><style:master-page style:name="Standard" style:page-layout-name="Mpm1"/></office:master-styles></office:document-styles>`, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("x.odt", data)
		if err != nil {
			t.Fatal(err)
		}
		return soloEstructura(res.Content)
	}
	const (
		columnas = `<style:columns fo:column-count="4" fo:column-gap="0.5cm"><style:column style:rel-width="1*"/></style:columns>`
		sect     = `<style:style style:name="Sect1" style:family="section"><style:section-properties>` + columnas + `</style:section-properties></style:style>`
		cuerpo   = `<text:p>a</text:p><text:section text:style-name="Sect1" text:name="S"><text:p>b</text:p><text:section text:style-name="Sect1" text:name="T"><text:p>c</text:p></text:section></text:section><text:p>d</text:p>`
	)
	for _, c := range [][4]string{
		{sect, cuerpo, "", "a[3 bc]d"},
		{"", cuerpo, columnas, "[3 abcd]"},
		{sect, cuerpo, columnas, "a[3 bc]d"},
		{"", cuerpo, "", "abcd"},
	} {
		if got := importar(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("entra %s, quería %s", got, c[3])
		}
	}
}
