// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"
)

// Writer mete en table-header-rows las filas de título que se repiten en cada página, y ODF admite
// además table-rows y table-row-group, anidados: todas son filas de la tabla, en su orden.
func TestImportarODTConFilasDeCabecera(t *testing.T) {
	t.Parallel()
	fila := func(a, b string) string {
		return `<table:table-row><table:table-cell><text:p>` + a + `</text:p></table:table-cell>` +
			`<table:table-cell><text:p>` + b + `</text:p></table:table-cell></table:table-row>`
	}
	content := xmlHeader +
		`<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" ` +
		`xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" ` +
		`xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0">` +
		`<office:body><office:text><table:table table:name="Ventas">` +
		`<table:table-header-columns><table:table-column/></table:table-header-columns>` +
		`<table:table-columns><table:table-column/></table:table-columns>` +
		`<table:table-header-rows>` + fila("Zona", "Ventas") + `</table:table-header-rows>` +
		`<table:table-rows>` + fila("Norte", "40") + `<text:soft-page-break/></table:table-rows>` +
		`<table:table-row-group><table:table-row-group>` + fila("Sur", "60") + `</table:table-row-group></table:table-row-group>` +
		fila("Total", "100") +
		`</table:table><text:p>Fin</text:p></office:text></office:body></office:document-content>`
	res, err := Import("ventas.odt", zipStore(t, map[string]string{
		"mimetype":    "application/vnd.oasis.opendocument.text",
		"content.xml": content,
	}))
	if err != nil {
		t.Fatal(err)
	}
	assertBlocksEqual(t, "odt", `<table><tbody><tr><td>Zona</td><td>Ventas</td></tr><tr><td>Norte</td><td>40</td></tr>`+
		`<tr><td>Sur</td><td>60</td></tr><tr><td>Total</td><td>100</td></tr></tbody></table><p>Fin</p>`, res.Content)
}

// Una tabla con título y, en su celda, otra también con título.
const tablaConTitulo = `<table><caption>Ventas <b>2026</b></caption><tbody><tr><td>Norte` +
	`<table><caption>Detalle</caption><tbody><tr><td>Julio</td></tr></tbody></table></td></tr></tbody></table>`

// El título de una tabla sale como un párrafo delante de ella.
func TestTituloDeTabla(t *testing.T) {
	t.Parallel()
	html := `<p>Antes</p>` + tablaConTitulo
	s := stateWithContent(t, "doc:html", html)
	for _, c := range []struct {
		formato      BlobFormat
		parte, tabla string
	}{
		{FormatOOXML, "word/document.xml", "<w:tbl>"},
		{FormatODF, "content.xml", "<table:table "},
	} {
		data, _, ext, err := Export(KindDocument, "", s, c.formato)
		if err != nil {
			t.Fatal(err)
		}
		enOrden(t, ext, zipParts(t, data)[c.parte], "Antes", "Ventas", "2026", c.tabla, "Norte", "Detalle", c.tabla, "Julio")
	}
	for nombre, texto := range textoEnPDF(t, html) {
		enOrden(t, nombre, texto, "Antes", "Ventas", "2026", "Norte", "Detalle", "Julio")
	}
	res, err := Import("ventas.html", []byte(html))
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "html", res.Content, `<p>Antes</p><p>Ventas <strong>2026</strong></p><table>`)
}

// En Diapos, una caja que es solo una tabla sigue siendo una tabla de PowerPoint aunque lleve título.
func TestTituloDeTablaNoAplanaLaDeDiapos(t *testing.T) {
	t.Parallel()
	modelo, err := json.Marshal(map[string]any{"slides": []map[string]any{{
		"id": "s1", "boxes": []map[string]any{{"id": "b", "x": 5, "y": 5, "w": 90, "h": 90, "kind": "text", "html": tablaConTitulo}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	data, _, _, err := Export(KindPresentation, "", stateWithContent(t, "doc:slides", string(modelo)), FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	enOrden(t, "pptx", zipParts(t, data)["ppt/slides/slide1.xml"], "<a:tbl>", "Norte", "Detalle", "Julio")
}

// El encabezado y el pie son un párrafo: el texto de una tabla entra en él, una línea por celda, con
// su formato y su número de página.
func TestTablaEnElEncabezadoYElPie(t *testing.T) {
	t.Parallel()
	s := stateWithContent(t, "doc:html", `<div data-doc-header>Acta<table><caption>Reunión</caption><tbody><tr>`+
		`<td style="font-weight:700">La Vega</td><td>Revisión 3</td></tr></tbody></table></div><p>Cuerpo</p>`+
		`<div data-doc-footer><table><tbody><tr><td>Confidencial</td><td><span data-page-field>Página 1 de 1</span></td></tr></tbody></table></div>`)
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		data, _, ext, err := Export(KindDocument, "", s, formato)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("acta."+ext, data)
		if err != nil {
			t.Fatal(err)
		}
		debeContener(t, ext, res.Content,
			`>Acta<br>Reunión<br><strong>La Vega</strong><br>Revisión 3</div>`, `<p>Cuerpo</p>`,
			`>Confidencial<br><span data-page-field style="white-space:nowrap">Página 1 de 1</span></div>`)
	}
}

// Word y Writer maquetan a menudo el encabezado y el pie con una tabla (el logotipo, el título, la
// página), y Word admite otra en una nota. En el editor son texto en línea: entra una línea por celda.
func TestImportarTablaEnElEncabezadoElPieYLasNotas(t *testing.T) {
	t.Parallel()
	p := func(texto string) string { return `<w:p><w:r><w:t>` + texto + `</w:t></w:r></w:p>` }
	tabla := func(celdas ...string) string {
		return `<w:tbl><w:tr><w:tc>` + strings.Join(celdas, `</w:tc><w:tc>`) + `</w:tc></w:tr></w:tbl><w:p/>`
	}
	docx := importarDocx(t, `<w:p><w:r><w:t>Cuerpo</w:t></w:r><w:r><w:footnoteReference w:id="1"/></w:r></w:p>`+
		`<w:sectPr xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`+
		`<w:headerReference w:type="default" r:id="rId1"/><w:footerReference w:type="default" r:id="rId2"/></w:sectPr>`,
		map[string]string{
			"word/_rels/document.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
				`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/header" Target="header1.xml"/>` +
				`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer" Target="footer1.xml"/>` +
				`</Relationships>`,
			"word/header1.xml": `<w:hdr ` + wNS + `>` + p("Acta") + tabla(p("La Vega"), p("Revisión 3")) + `</w:hdr>`,
			"word/footer1.xml": `<w:ftr ` + wNS + `>` + tabla(p("Confidencial"), `<w:p><w:r><w:t xml:space="preserve">Página </w:t></w:r>`+
				`<w:fldSimple w:instr=" PAGE "><w:r><w:t>2</w:t></w:r></w:fldSimple></w:p>`) + `</w:ftr>`,
			"word/footnotes.xml": `<w:footnotes ` + wNS + `><w:footnote w:id="1">` + p("Fuentes") + tabla(p("Censo")) + `</w:footnote></w:footnotes>`,
		})
	mustContain(t, "nota de docx", docx, `<li id="fn-1" value="1">Fuentes<br>Censo</li>`)

	const ns = `xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" ` +
		`xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" ` +
		`xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" ` +
		`xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"`
	fila := func(a, b string) string {
		return `<table:table><table:table-row><table:table-cell><text:p>` + a + `</text:p></table:table-cell>` +
			`<table:table-cell><text:p>` + b + `</text:p></table:table-cell></table:table-row></table:table>`
	}
	odt, err := Import("acta.odt", zipStore(t, map[string]string{
		"mimetype": "application/vnd.oasis.opendocument.text",
		"content.xml": xmlHeader + `<office:document-content ` + ns + `><office:body><office:text><text:p>Cuerpo</text:p>` +
			`</office:text></office:body></office:document-content>`,
		"styles.xml": xmlHeader + `<office:document-styles ` + ns + `><office:master-styles><style:master-page style:name="Standard">` +
			`<style:header><text:p>Acta</text:p>` + fila("La Vega", "Revisión 3") + `</style:header>` +
			`<style:footer>` + fila("Confidencial", `Página <text:page-number>2</text:page-number>`) + `</style:footer>` +
			`</style:master-page></office:master-styles></office:document-styles>`,
	}))
	if err != nil {
		t.Fatal(err)
	}
	for formato, html := range map[string]string{"docx": docx, "odt": odt.Content} {
		debeContener(t, formato, html, `>Acta<br>La Vega<br>Revisión 3</div>`,
			`>Confidencial<br><span data-page-field style="white-space:nowrap">Página 1</span></div>`)
	}
}
