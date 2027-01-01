// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// La letra de una parte del texto de una celda va a Excel y a Calc y vuelve igual, también dentro de una
// celda que ya tiene la suya.
func TestTramosDeCeldaIdaYVuelta(t *testing.T) {
	t.Parallel()
	celdas := map[string]string{
		"A1": `uno <b>dos</b> <span style="color: #FF0000;">rojo</span>`,
		"A2": `<b>uno</b> dos <b><i>tres</i></b>`,
		"A3": `<div style="text-align: right;"><b>H<sub>2</sub>O</b></div>`,
		"A4": `<u>raya</u> y <s>tacha</s>`,
		"A5": `  a <span style="font-family: Georgia; font-size: 20pt;">b  c</span>` + "\nd",
		"A6": `'00<b>7</b>`,
		"A7": `en <span style="color: #000000;">negro</span>`,
		"A8": `<b>1</b>2`,
		"A9": `toda igual`,
	}
	celdas["A5"] = celdas["A5"][2:] // los espacios de los extremos no se guardan
	libro, _ := json.Marshal(map[string]any{"active": 0, "sheets": []any{map[string]any{
		"id": "h1", "name": "Datos", "cells": celdas,
		"styles": map[string]any{"A7": map[string]any{"color": "#0000FF", "size": 14}},
	}}})
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		data, _, ext, err := Export(KindSpreadsheet, "x", stateWithContent(t, "doc:sheet", string(libro)), f)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x."+ext, data)
		if err != nil {
			t.Fatal(err)
		}
		var m sheetModel
		if err := json.Unmarshal([]byte(r.Content), &m); err != nil {
			t.Fatal(err)
		}
		for ref, h := range celdas {
			if ref == "A8" { // un número no lleva letra por partes: se queda en 12
				h = "12"
			}
			if m.Sheets[0].Cells[ref] != h {
				t.Errorf("%s, %s: %q, no %q", ext, ref, m.Sheets[0].Cells[ref], h)
			}
		}
		if st := m.Sheets[0].Styles["A7"]; st.Color != "#0000FF" || st.Size != 14 {
			t.Errorf("%s: la letra de A7 es %+v", ext, st)
		}
	}
}

// Las cadenas de Excel: un tramo sin letra lleva la de su celda, y lo que llevan todos es de la celda.
func TestTramosDeUnaCadenaDeExcel(t *testing.T) {
	t.Parallel()
	e := parseXlsxStyles([]byte(`<styleSheet><fonts><font><sz val="11"/><name val="Calibri"/></font>`+
		`<font><b/><u/><sz val="11"/><color rgb="FFFF0000"/><name val="Calibri"/></font></fonts>`+
		`<cellXfs><xf fontId="0"/><xf fontId="1"/></cellXfs></styleSheet>`), nil)
	cadenas := parseSharedStrings([]byte(`<sst><si><t>llana</t></si>`+
		`<si><r><t>rojo</t></r><r><rPr><sz val="11"/><color theme="1"/><rFont val="Calibri"/></rPr><t xml:space="preserve"> negro</t></r></si>`+
		`<si><r><rPr><b/><sz val="20"/><rFont val="Arial"/></rPr><t>a</t></r><r><rPr><sz val="20"/><rFont val="Arial"/></rPr><t>b</t></r></si></sst>`), nil)
	sd, _ := parseWorksheet("H", []byte(`<worksheet><sheetData><row r="1"><c r="A1" s="1" t="s"><v>1</v></c><c r="B1" t="s"><v>2</v></c><c r="C1" t="s"><v>0</v></c></row></sheetData></worksheet>`), cadenas, e, nil)
	for ref, quiero := range map[string]string{
		"A1": `<b><u>rojo</u></b><span style="color: #000000;"> negro</span>`, "B1": `<b>a</b>b`, "C1": "llana",
	} {
		if sd.Cells[ref] != quiero {
			t.Errorf("%s: %q, no %q", ref, sd.Cells[ref], quiero)
		}
	}
	if a, b := sd.Styles["A1"], sd.Styles["B1"]; a.U || a.Color != "#FF0000" || b.Size != 20 || b.Font != "Arial" {
		t.Errorf("A1 %+v, B1 %+v", a, b)
	}
}

// En el PDF y en la descarga HTML, cada trozo va con su letra; lo que no es el texto de la celda, con
// la de la celda.
func TestTramosDeCeldaEnPDFYHTML(t *testing.T) {
	t.Parallel()
	c := pdfdoc.CeldaRejilla{Fragmento: pdfdoc.Fragmento{Texto: "uno dos", Negrita: true, Color: "00FF00"}}
	ts := tramosImpresos(`uno <i><span style="color: #FF0000; font-family: Georgia; font-size: 20pt;">dos</span></i>`, &c, 0.5)
	if len(ts) != 2 || !ts[0].Negrita || ts[0].Color != "00FF00" || !ts[1].Negrita || !ts[1].Cursiva || ts[1].Color != "FF0000" ||
		ts[1].Tam != 10 || ts[1].Familia != pdfdoc.FamiliaRemate {
		t.Errorf("los tramos son %+v", ts)
	}
	if ts := tramosImpresos(`1<b>2</b>`, &pdfdoc.CeldaRejilla{Fragmento: pdfdoc.Fragmento{Texto: "12,00 €"}}, 1); ts != nil {
		t.Errorf("un número con formato sale por trozos: %+v", ts)
	}

	libro := `{"active":0,"sheets":[{"name":"H","cells":{` +
		`"A1":"uno <b>dos</b> <span style=\"color: #FF0000;\">rojo</span>","A2":"H<sub>2</sub>O y m<sup>2</sup>",` +
		`"A3":"una frase larga <b>con negrita</b> que <span style=\"font-size: 20pt;\">ocupa</span> varias líneas",` +
		`"A4":"<b>uno</b> dos muy muy muy muy largo","A5":"<b>uno</b> dos","A6":"Georgia"},` +
		`"styles":{"A3":{"wrap":true},"A4":{"shrink":true},"A5":{"rot":30},"A6":{"font":"Georgia"}},` +
		`"colWidths":{"0":180},"rowHeights":{"2":120,"4":70}}]}`
	pdf, _, _, err := Export(KindSpreadsheet, "x", stateWithContent(t, "doc:sheet", libro), FormatPDF)
	if err != nil {
		t.Fatal(err)
	}
	if ruta := os.Getenv("SYTUE_CAPTURA"); ruta != "" {
		_ = os.WriteFile(ruta, pdf, 0o600)
	}
	if p := textoDePDF(t, pdf); !strings.Contains(p[0], "uno dos rojo") || !strings.Contains(p[0], "H2O y m2") {
		t.Errorf("el PDF dice %q", p[0])
	}
	pagina, _, _, err := Export(KindSpreadsheet, "x", stateWithContent(t, "doc:sheet", libro), FormatHTML)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(pagina), `uno <b>dos</b> <span style="color: #FF0000;">rojo</span>`) {
		t.Errorf("la página es %s", pagina)
	}
}
