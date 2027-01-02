// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"
)

// Una tabla dentro de la celda de otra (y otra dentro de esa), entre texto y con una regla; la
// segunda celda acaba en tabla. La fuente y el tabulador solo los dice la tabla interior.
const tablaEnCelda = `<table><tbody><tr><td><p>Antes</p>` +
	`<table><tbody><tr><td><p style="tab-size:60px">Uno</p></td><td>Dos<table><tbody><tr><td>` +
	`<span style="font-family:Georgia, serif">Hondo</span></td></tr></tbody></table></td></tr></tbody></table>` +
	`<hr><p>Despues</p></td><td>Vecina<table><tbody><tr><td>Cierre</td></tr></tbody></table></td></tr></tbody></table>`

// conTodoElTexto comprueba que el texto de las dos celdas está entero y en orden de lectura. Cada
// celda va por su lado: en un PDF están una junto a otra.
func conTodoElTexto(t *testing.T, donde, texto string) {
	t.Helper()
	enOrden(t, donde, texto, "Antes", "Uno", "Dos", "Hondo", "Despues")
	enOrden(t, donde, texto, "Vecina", "Cierre")
}

// enOrden comprueba que los trozos están en el texto, cada uno detrás del anterior.
func enOrden(t *testing.T, donde, texto string, trozos ...string) {
	t.Helper()
	desde := 0
	for _, trozo := range trozos {
		i := strings.Index(texto[desde:], trozo)
		if i < 0 {
			t.Errorf("%s: falta %q o está fuera de orden en:\n%s", donde, trozo, texto)
			return
		}
		desde += i + len(trozo)
	}
}

func TestTablaDentroDeUnaCeldaEnDocxYOdt(t *testing.T) {
	t.Parallel()
	s := stateWithContent(t, "doc:html", tablaEnCelda)
	for _, c := range []struct {
		formato             BlobFormat
		parte, tabla, regla string
	}{
		{FormatOOXML, "word/document.xml", "<w:tbl>", "<w:pBdr>"},
		{FormatODF, "content.xml", "<table:table ", "fo:border-bottom="},
	} {
		data, _, ext, err := Export(KindDocument, "", s, c.formato)
		if err != nil {
			t.Fatal(err)
		}
		partes := zipParts(t, data)
		xml := partes[c.parte]
		conTodoElTexto(t, ext, xml)
		if n := strings.Count(xml, c.tabla); n != 4 {
			t.Errorf("%s: %d tablas, quiero las 4 como tablas:\n%s", ext, n, xml)
		}
		mustContain(t, ext, xml, c.regla)
		if ext == "docx" {
			if strings.Contains(xml, "</w:tbl></w:tc>") {
				t.Errorf("docx: una celda acaba en tabla y Word exige un párrafo:\n%s", xml)
			}
			mustContain(t, "fuente de la tabla interior", partes["word/fontTable.xml"], `<w:font w:name="Georgia"><w:family w:val="roman"/>`)
			mustContain(t, "tabulador de la tabla interior", partes["word/settings.xml"], `<w:defaultTabStop w:val="900"/>`)
		}

		vuelta, err := Import("vuelta."+ext, data)
		if err != nil {
			t.Fatal(err)
		}
		conTodoElTexto(t, ext+" vuelto a abrir", vuelta.Content)
	}
}

func TestTablaDentroDeUnaCeldaEnPDF(t *testing.T) {
	t.Parallel()
	for nombre, texto := range textoEnPDF(t, tablaEnCelda) {
		conTodoElTexto(t, nombre, texto)
	}
}

// textoEnPDF es el texto de un documento en el PDF simple y en el accesible.
func textoEnPDF(t *testing.T, html string) map[string]string {
	t.Helper()
	s := stateWithContent(t, "doc:html", html)
	simple, _, _, err := Export(KindDocument, "", s, FormatPDF)
	if err != nil {
		t.Fatal(err)
	}
	accesible, _, err := ExportPDFAccesible(KindDocument, "", "es", s)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for nombre, data := range map[string][]byte{"pdf": simple, "pdf accesible": accesible} {
		d, err := LeerPDF(data)
		if err != nil {
			t.Fatal(nombre, err)
		}
		if out[nombre], err = d.TextoPlano(0); err != nil {
			t.Fatal(nombre, err)
		}
	}
	return out
}

// PowerPoint e Impress no llevan una tabla dentro de otra: el texto de la interior queda en la celda,
// tanto si la caja es solo la tabla como si lleva más texto.
func TestTablaDentroDeUnaCeldaEnDiapos(t *testing.T) {
	t.Parallel()
	for _, html := range []string{tablaEnCelda, `<p>Suelto</p>` + tablaEnCelda} {
		modelo, err := json.Marshal(map[string]any{"slides": []map[string]any{{
			"id": "s1", "boxes": []map[string]any{{"id": "b", "x": 5, "y": 5, "w": 90, "h": 90, "kind": "text", "html": html}},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		s := stateWithContent(t, "doc:slides", string(modelo))
		for formato, c := range map[BlobFormat][2]string{
			FormatOOXML: {"ppt/slides/slide1.xml", "<a:tbl>"},
			FormatODF:   {"content.xml", "<table:table "},
		} {
			data, _, ext, err := Export(KindPresentation, "", s, formato)
			if err != nil {
				t.Fatal(err)
			}
			xml := zipParts(t, data)[c[0]]
			conTodoElTexto(t, ext, xml)
			if n := strings.Count(xml, c[1]); n > 1 {
				t.Errorf("%s: %d tablas, una dentro de otra:\n%s", ext, n, xml)
			}
		}
	}
}
