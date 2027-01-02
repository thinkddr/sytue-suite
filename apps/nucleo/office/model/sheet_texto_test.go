// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package model

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// parteDeZip es una parte del paquete exportado.
func parteDeZip(t *testing.T, data []byte, nombre string) string {
	t.Helper()
	files, err := readZip(data)
	if err != nil {
		t.Fatal(err)
	}
	return string(files[nombre])
}

func libroConCeldas(t *testing.T, cells map[string]string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"active": 0, "sheets": []any{map[string]any{"name": "H", "cells": cells}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Un texto es un texto al ir y al volver, aunque parezca un número, una fecha o una fórmula, y
// con todos sus espacios y saltos de línea. Se comprueba lo que queda en la celda y, donde se
// nota, con qué tipo sale en el fichero.
func TestElTextoDeUnaCeldaVaYVuelve(t *testing.T) {
	t.Parallel()
	cells := map[string]string{
		"A1": "'007", "A2": "'1.5", "A3": "'=nota", "A4": "'TRUE", "A5": "''7",
		"A6": "'90s", "A7": "  dos  espacios  ", "A8": "una\ndos\n\ncuatro", "A9": "O'Brien &amp; «Co» &lt;x&gt;",
		"B1": "NaN", "B2": "Infinity", "B3": "0x1p4", "B4": "1_000", "B5": "_x0041_", "B6": "1234567890123456789",
		"B7": "tab\taquí", "B8": "=",
	}
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		data, ext := exportarHoja(t, libroConCeldas(t, cells), f)
		vuelta := importarHoja(t, "t."+ext, data)
		for ref, quiero := range cells {
			switch ref {
			case "B6": // no cabe en un número: vuelve como texto, con todas sus cifras
				quiero = "'" + quiero
			case "B8":
				quiero = "'="
			}
			if tengo := vuelta.Cells[ref]; tengo != quiero {
				t.Errorf("%s %s: %q y no %q", ext, ref, tengo, quiero)
			}
		}
	}
	// Un `<br>` del editor es un salto de línea, también para Excel, que solo lo enseña si la
	// celda ajusta el texto.
	data, _ := exportarHoja(t, libroConCeldas(t, map[string]string{"A1": "a<br>b"}), FormatOOXML)
	if x := parteDeZip(t, data, "xl/worksheets/sheet1.xml"); !strings.Contains(x, "a\nb</t>") {
		t.Errorf("el salto de línea se pierde: %s", x)
	}
	if x := parteDeZip(t, data, "xl/styles.xml"); !strings.Contains(x, `wrapText="1"`) {
		t.Error("el salto de línea no se vería en Excel")
	}
}

// Lo que se ve en un número y él no sabe decir sale en su formato: el «%» de «5%», que como
// texto no sumaba, y los ceros de «007».
func TestLosNumerosSalenComoNumeros(t *testing.T) {
	t.Parallel()
	data, ext := exportarHoja(t, libroConCeldas(t, map[string]string{"A1": "5%", "A2": "12.5%", "A3": "007", "A4": "+3", "A5": " 7 "}), FormatOOXML)
	hoja := parteDeZip(t, data, "xl/worksheets/sheet1.xml")
	for _, quiero := range []string{`<v>0.05</v>`, `<v>0.125</v>`, `<v>7</v>`, `<v>3</v>`} {
		if !strings.Contains(hoja, quiero) {
			t.Errorf("falta %s en %s", quiero, hoja)
		}
	}
	if strings.Contains(hoja, "inlineStr") {
		t.Errorf("algún número sale como texto: %s", hoja)
	}
	if s := parteDeZip(t, data, "xl/styles.xml"); !strings.Contains(s, `formatCode="000"`) || !strings.Contains(s, `formatCode="0.0%"`) {
		t.Errorf("faltan los formatos: %s", s)
	}
	_ = ext
}

// Un carácter de control pegado de otro programa no puede ir en un XML ni escapado: con él,
// Office da el fichero por dañado.
func TestUnCaracterDeControlNoRompeElFichero(t *testing.T) {
	t.Parallel()
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		data, ext := exportarHoja(t, libroConCeldas(t, map[string]string{"A1": "a\x0bb\x00c￿"}), f)
		if s := importarHoja(t, "c."+ext, data).Cells["A1"]; s != "abc" {
			t.Errorf("%s: %q", ext, s)
		}
	}
}

// libroXlsxDe es un .xlsx mínimo con esa hoja y esas cadenas, para lo que escriben otros.
func libroXlsxDe(t *testing.T, hoja, cadenas string, otras map[string]string) []byte {
	t.Helper()
	files := map[string]string{
		"[Content_Types].xml": `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="xml" ContentType="application/xml"/><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/></Types>`,
		"_rels/.rels":         `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="r1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":     `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="H" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings" Target="sharedStrings.xml"/><Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` + hoja + `</worksheet>`,
		"xl/sharedStrings.xml":     `<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` + cadenas + `</sst>`,
	}
	for k, v := range otras {
		files[k] = v
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for k, v := range files {
		w, err := z.Create(k)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(v)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Los tipos de celda de un .xlsx: un código de texto no se vuelve número, un error escrito a
// mano es un error, una fecha ISO es una fecha y los escapes `_xHHHH_` se deshacen.
func TestLosTiposDeCeldaDeUnXlsx(t *testing.T) {
	t.Parallel()
	data := libroXlsxDe(t, `<sheetData><row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c>`+
		`<c r="D1" t="str"><v>1.50</v></c><c r="E1" t="e"><v>#N/A</v></c><c r="F1" t="d"><v>2024-03-15T12:00:00Z</v></c>`+
		`<c r="G1" t="inlineStr"><is><t>TRUE</t></is></c><c r="H1"><v>7</v></c></row></sheetData>`,
		`<si><t>08001</t></si><si><t xml:space="preserve"> a_x000D_
b_x005F_x0041_ </t></si><si><r><t>=</t></r><r><t>1+1</t></r></si>`, nil)
	tengo := importarHoja(t, "t.xlsx", data).Cells
	for ref, quiero := range map[string]string{
		"A1": "'08001", "B1": " a\nb_x0041_ ", "C1": "'=1+1", "D1": "'1.50", "E1": "=#N/A", "F1": "45366.5", "G1": "'TRUE", "H1": "7",
	} {
		if tengo[ref] != quiero {
			t.Errorf("%s: %q y no %q", ref, tengo[ref], quiero)
		}
	}
}

// Los espacios y los saltos de una celda de ODF van en elementos aparte.
func TestLosEspaciosDeUnaCeldaDeOds(t *testing.T) {
	t.Parallel()
	data, _ := exportarHoja(t, libroConCeldas(t, map[string]string{"A1": "marca"}), FormatODF)
	files, err := readZip(data)
	if err != nil {
		t.Fatal(err)
	}
	x := strings.Replace(string(files["content.xml"]), "<text:p>marca</text:p>",
		"<text:p>a<text:s text:c=\"3\"/>b<text:tab/>c<text:line-break/>d\n e</text:p><text:p/><text:p>f<text:s/></text:p>", 1)
	partes := map[string]string{}
	for k, v := range files {
		partes[k] = string(v)
	}
	partes["content.xml"] = x
	z, err := zipPackage(partes)
	if err != nil {
		t.Fatal(err)
	}
	if s := importarHoja(t, "e.ods", z).Cells["A1"]; s != "a   b\tc\nd  e\n\nf " {
		t.Errorf("%q", s)
	}
}
