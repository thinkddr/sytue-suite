// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// validacionesDe importa un .xlsx de una hoja con esas validaciones y da las que lee.
func validacionesDe(t *testing.T, dv, cf string) sheetData {
	t.Helper()
	const xmlns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	res, err := Import("v.xlsx", zipStore(t, map[string]string{
		"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"xl/workbook.xml":            `<workbook ` + xmlns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="H" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`,
		"xl/styles.xml":              `<styleSheet ` + xmlns + `><dxfs><dxf><fill><patternFill patternType="solid"><bgColor rgb="FFFF0000"/></patternFill></fill></dxf></dxfs></styleSheet>`,
		"xl/worksheets/sheet1.xml":   `<worksheet ` + xmlns + `><sheetData><row r="1"><c r="A1"><v>42</v></c></row></sheetData>` + cf + `<dataValidations>` + dv + `</dataValidations></worksheet>`,
	}))
	if err != nil {
		t.Fatal(err)
	}
	return parseSheetModelJSON(t, res.Content).Sheets[0]
}

// TestLasValidacionesQueSeCalculan: una lista que sale de una fórmula —el desplegable que depende
// de otro— y un criterio que compara con una celda, con TODAY() o con una hora no se pierden.
func TestLasValidacionesQueSeCalculan(t *testing.T) {
	t.Parallel()
	var got []string
	for _, v := range validacionesDe(t, `<dataValidation type="list" sqref="F1:F3"><formula1>INDIRECT($A1)</formula1></dataValidation>`+
		`<dataValidation type="custom" sqref="B2:B3 C5:C6"><formula1>B1&gt;$A$1</formula1></dataValidation>`+
		`<dataValidation type="whole" operator="greaterThan" sqref="G1 H5"><formula1>A1</formula1></dataValidation>`+
		`<dataValidation type="time" sqref="H1"><formula1>0.375</formula1><formula2>0.75</formula2></dataValidation>`+
		`<dataValidation type="date" operator="greaterThanOrEqual" sqref="I1"><formula1>TODAY()</formula1></dataValidation>`+
		`<dataValidation type="textLength" operator="notBetween" sqref="J1"><formula1>$A$1</formula1><formula2>9</formula2></dataValidation>`+
		`<dataValidation type="decimal" operator="lessThan" sqref="K1"><formula1>2.5</formula1></dataValidation>`, "").Validations {
		got = append(got, v.Range+" "+v.Type+v.Op+v.Formula+v.A)
	}
	quiero := []string{
		"F1:F3 =INDIRECT($A1)", "B2:B3 formula=B1>$A$1", "C5:C6 formula=C4>$A$1",
		"G1 formula=AND(ISNUMBER(G1),INT(G1)=G1,G1>A1)", "H5 formula=AND(ISNUMBER(H5),INT(H5)=H5,H5>B5)",
		"H1 formula=AND(ISNUMBER(H1),H1>=0.375,H1<=0.75)", "I1 formula=AND(ISNUMBER(I1),I1>=TODAY())",
		"J1 formula=AND(OR(LEN(J1)<$A$1,LEN(J1)>9))", "K1 numberlt2,5",
	}
	if !reflect.DeepEqual(got, quiero) {
		t.Errorf("%s\nquiero\n%s", strings.Join(got, "\n"), strings.Join(quiero, "\n"))
	}
	for c, quiere := range map[string]string{
		"of:cell-content-is-in-list(INDIRECT([.$A1]))":                       "=INDIRECT($A3)",
		"of:cell-content-is-time() and cell-content-is-between(0.375;[.A1])": "=AND(ISNUMBER(C3),C3>=0.375,C3<=B3)",
		"of:cell-content-text-length()<[.$A$1]":                              "=AND(LEN(C3)<$A$1)",
		"of:is-true-formula([.B2]>1)":                                        "=C4>1",
	} {
		v, ok := validacionDeODS(c, "$H.B1")
		v = v.en(2, 2)
		if got := cmp.Or(v.Formula, "="+v.listaDe); !ok || got != quiere {
			t.Errorf("%s: %s %v", c, got, ok)
		}
	}
}

// TestUnaReglaDeVariosTramos cuenta sus referencias relativas desde la primera celda del primero.
func TestUnaReglaDeVariosTramos(t *testing.T) {
	t.Parallel()
	h := validacionesDe(t, "", `<conditionalFormatting sqref="B2:B3 C5"><cfRule type="expression" dxfId="0" priority="1"><formula>B1&gt;0</formula></cfRule></conditionalFormatting>`)
	if len(h.CondFormats) != 2 || h.CondFormats[0].Formula != "=B1>0" || h.CondFormats[1].Formula != "=C4>0" {
		t.Errorf("%+v", h.CondFormats)
	}
}

// TestUnaListaQueNoCabeEnLaValidacion sale entera, en una hoja oculta: cortada, Excel rechazaría
// valores que aquí valen.
func TestUnaListaQueNoCabeEnLaValidacion(t *testing.T) {
	t.Parallel()
	larga := make([]string, 0, 60)
	for i := range cap(larga) {
		larga = append(larga, "Provincia "+strconv.Itoa(i))
	}
	listas := [][]string{{"a", "b"}, larga, {"Pérez, Ana", "=1", "7"}}
	hoja := sheetData{Name: "Listas", Cells: map[string]string{"A1": "1"}}
	for i, vs := range listas {
		hoja.Validations = append(hoja.Validations, dataValidation{Range: "B" + strconv.Itoa(i+1), Values: vs, Strict: true})
	}
	mj, _ := json.Marshal(sheetModel{Sheets: []sheetData{hoja}})
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		datos, _, ext, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(mj)), f)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("libro."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		m := parseSheetModelJSON(t, res.Content)
		if ext == "xlsx" && (len(m.Sheets) != 2 || !m.Sheets[1].Hidden) || ext == "ods" && len(m.Sheets) != 1 {
			t.Errorf("%s: %d hojas", ext, len(m.Sheets))
		}
		for i, v := range m.Sheets[0].Validations {
			if !reflect.DeepEqual(v.Values, listas[i]) {
				t.Errorf("%s, %s: %q", ext, v.Range, v.Values)
			}
		}
	}
}

// TestErrorTitleYSuperindiceIdaYVuelta comprueba el título del mensaje de error de una
// validación y el superíndice de celda en .xlsx y .ods, y que ambos suben la marca `forma` a 3.
func TestErrorTitleYSuperindiceIdaYVuelta(t *testing.T) {
	t.Parallel()
	hoja := sheetData{
		Name:  "Datos",
		Cells: map[string]string{"A1": "m2", "B1": "10"},
		formatoHoja: formatoHoja{
			Styles: map[string]cellStyle{"A1": {Sup: true}},
			Validations: []dataValidation{{
				Range: "B1:B5", Type: "number", Op: "gt", A: "0",
				ErrorTitle: "Importe inválido", Error: "Debe ser mayor que cero", Strict: true,
			}},
		},
	}
	mj, err := json.Marshal(sheetModel{Sheets: []sheetData{hoja}})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		datos, _, ext, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(mj)), f)
		if err != nil {
			t.Fatal(err)
		}
		if ext == "xlsx" {
			if s := parteDeZip(t, datos, "xl/styles.xml"); !strings.Contains(s, `<vertAlign val="superscript"/>`) {
				t.Errorf("xlsx sin vertAlign superscript: %s", s)
			}
			if sh := parteDeZip(t, datos, "xl/worksheets/sheet1.xml"); !strings.Contains(sh, `errorTitle="Importe inválido"`) {
				t.Errorf("xlsx sin errorTitle: %s", sh)
			}
		} else {
			c := parteDeZip(t, datos, "content.xml")
			if !strings.Contains(c, `style:text-position="super 58%"`) {
				t.Errorf("ods sin text-position super: %s", c)
			}
			if !strings.Contains(c, `table:title="Importe inválido"`) {
				t.Errorf("ods sin table:title en error-message: %s", c)
			}
		}
		res, err := Import("libro."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		m := parseSheetModelJSON(t, res.Content)
		if !m.Sheets[0].Styles["A1"].Sup {
			t.Errorf("%s: superíndice perdido en A1: %+v", ext, m.Sheets[0].Styles["A1"])
		}
		if len(m.Sheets[0].Validations) != 1 || m.Sheets[0].Validations[0].ErrorTitle != "Importe inválido" ||
			m.Sheets[0].Validations[0].Error != "Debe ser mayor que cero" {
			t.Errorf("%s: validación vuelta = %+v", ext, m.Sheets[0].Validations)
		}
		if m.Sheets[0].Forma != 3 {
			t.Errorf("%s: forma = %d, quiero 3", ext, m.Sheets[0].Forma)
		}
	}
}

// TestSubrayadosDeCeldaIdaYVuelta: en .xlsx vuelven los tres; en .ods, que no distingue los de
// contabilidad, el doble vuelve doble y el otro, simple. Y suben la marca `forma`.
func TestSubrayadosDeCeldaIdaYVuelta(t *testing.T) {
	t.Parallel()
	hoja := sheetData{Name: "Datos", Cells: map[string]string{}, formatoHoja: formatoHoja{Styles: map[string]cellStyle{}}}
	for i, ul := range append([]string{""}, subrayadosDeCelda...) {
		ref := "A" + strconv.Itoa(i+1)
		hoja.Cells[ref], hoja.Styles[ref] = "x", cellStyle{U: true, UL: ul}
	}
	mj, err := json.Marshal(sheetModel{Sheets: []sheetData{hoja}})
	if err != nil {
		t.Fatal(err)
	}
	for f, quiero := range map[BlobFormat][4]string{
		FormatOOXML: {"", "double", "singleAccounting", "doubleAccounting"},
		FormatODF:   {"", "double", "", "double"},
	} {
		datos, _, ext, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(mj)), f)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("libro."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		h := parseSheetModelJSON(t, res.Content).Sheets[0]
		for i, ul := range quiero {
			if e := h.Styles["A"+strconv.Itoa(i+1)]; !e.U || e.UL != ul {
				t.Errorf("%s: A%d vuelve %+v y era %q", ext, i+1, e, ul)
			}
		}
		if h.Forma != FormaHoja {
			t.Errorf("%s: forma %d", ext, h.Forma)
		}
	}
}

// TestSubindiceIdaYVuelta, en .xlsx y en .ods: sube la marca `forma` a la de los campos nuevos.
func TestSubindiceIdaYVuelta(t *testing.T) {
	t.Parallel()
	hoja := sheetData{Name: "Datos", Cells: map[string]string{"A1": "CO2"}, formatoHoja: formatoHoja{Styles: map[string]cellStyle{"A1": {Sub: true}}}}
	mj, err := json.Marshal(sheetModel{Sheets: []sheetData{hoja}})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		datos, _, ext, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(mj)), f)
		if err != nil {
			t.Fatal(err)
		}
		parte, quiero := "xl/styles.xml", `<vertAlign val="subscript"/>`
		if f == FormatODF {
			parte, quiero = "content.xml", `style:text-position="sub 58%"`
		}
		if x := parteDeZip(t, datos, parte); !strings.Contains(x, quiero) {
			t.Errorf("%s sin %s", ext, quiero)
		}
		res, err := Import("libro."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		h := parseSheetModelJSON(t, res.Content).Sheets[0]
		if e := h.Styles["A1"]; !e.Sub || e.Sup || h.Forma != FormaHoja {
			t.Errorf("%s: vuelve %+v con forma %d", ext, e, h.Forma)
		}
	}
}
