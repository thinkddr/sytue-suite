// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestLaVistaDeCadaHojaVaYVuelve: lo inmovilizado, la cuadrícula, los encabezados y la hoja que
// se abre, en los dos formatos.
func TestLaVistaDeCadaHojaVaYVuelve(t *testing.T) {
	hoja := func(n string, p *paneles) sheetData {
		return sheetData{Name: n, Cells: map[string]string{"A1": "1"}, Freeze: p}
	}
	src := sheetModel{Active: 2, Sheets: []sheetData{
		hoja("Los dos", &paneles{Cols: 1, Rows: 3}), hoja("Filas & más", &paneles{Rows: 1}), hoja("Columnas", &paneles{Cols: 2}), hoja("Nada", nil),
	}}
	src.Sheets[3].HideGrid, src.Sheets[3].HideHeadings = true, true
	mj, _ := json.Marshal(src)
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
		if m.Active != 2 || len(m.Lost) != 0 {
			t.Errorf("%s: se abre la hoja %d y falta %v", ext, m.Active, m.Lost)
		}
		for i, h := range m.Sheets {
			if !reflect.DeepEqual(h.Freeze, src.Sheets[i].Freeze) || h.HideGrid != src.Sheets[i].HideGrid || h.HideHeadings != src.Sheets[i].HideHeadings {
				t.Errorf("%s, «%s»: %+v, cuadrícula %v, encabezados %v", ext, h.Name, h.Freeze, h.HideGrid, h.HideHeadings)
			}
		}
	}
}

// TestLosPanelesDeUnaVentanaDividida no son paneles inmovilizados: sus medidas van en puntos.
func TestLosPanelesDeUnaVentanaDividida(t *testing.T) {
	if p := (&panelXlsx{Cols: 2400, Filas: 900, Estado: "split"}).inmovil(); p != nil {
		t.Errorf("%+v", p)
	}
	if p := (&panelXlsx{Filas: 9e9, Estado: "frozen"}).inmovil(); p == nil || p.Rows != maxFilasHoja-1 {
		t.Errorf("fuera de la rejilla: %+v", p)
	}
}

// TestSeDiceLoQueUnLibroTraiaYNoSeGuarda: y solo eso; un gráfico o un segmentador se conservan.
func TestSeDiceLoQueUnLibroTraiaYNoSeGuarda(t *testing.T) {
	base := func(hoja string) map[string]string {
		return map[string]string{
			"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
			"xl/workbook.xml":            `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="H" sheetId="1" r:id="rId1"/></sheets></workbook>`,
			"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
			"xl/worksheets/sheet1.xml":   `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1"><v>42</v></c></row></sheetData>` + hoja + `</worksheet>`,
		}
	}
	con := func(m map[string]string, ruta, texto string) map[string]string {
		m[ruta] = texto
		return m
	}
	const dibujo = `<xdr:wsDr xmlns:xdr="d" xmlns:mc="m">`
	ods := func(tabla string) map[string]string {
		return map[string]string{
			"mimetype":    "application/vnd.oasis.opendocument.spreadsheet",
			"content.xml": `<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0"><office:body><office:spreadsheet><table:table table:name="H"` + tabla + `</table:table></office:spreadsheet></office:body></office:document-content>`,
		}
	}
	for _, c := range []struct {
		nombre, fichero, quiero string
		files                   map[string]string
	}{
		{"nada", "x.xlsx", "", base(`<pageMargins left="0.7"/><pageSetup orientation="portrait" scale="100" paperSize="9"/>`)},
		{"macros", "x.xlsm", "macros", con(base(""), "xl/vbaProject.bin", "x")},
		{"una imagen", "x.xlsx", "images", con(base(""), "xl/drawings/drawing1.xml", dibujo+`<xdr:pic></xdr:pic></xdr:wsDr>`)},
		{"un segmentador no es un dibujo", "x.xlsx", "", con(base(""), "xl/drawings/drawing1.xml",
			dibujo+`<mc:AlternateContent><mc:Choice><xdr:graphicFrame/></mc:Choice><mc:Fallback><xdr:sp></xdr:sp></mc:Fallback></mc:AlternateContent></xdr:wsDr>`)},
		{"apaisado", "x.xlsx", "print", base(`<pageSetup orientation="landscape"/>`)},
		{"área de impresión", "x.xlsx", "print", con(base(""), "xl/workbook.xml", strings.Replace(base("")["xl/workbook.xml"], "</sheets>",
			`</sheets><definedNames><definedName name="_xlnm.Print_Area" localSheetId="0">H!$A$1:$B$2</definedName></definedNames>`, 1))},
		{"ods sin nada", "x.ods", "", ods(`><draw:frame><draw:object /><draw:image/></draw:frame>`)},
		{"ods con todo", "x.ods", "macros images print", con(ods(` table:print-ranges="H.A1:H.B2"><draw:frame><draw:image/></draw:frame>`), "Basic/Standard/Modulo.xml", "<x/>")},
	} {
		res, err := Import(c.fichero, zipStore(t, c.files))
		if err != nil {
			t.Errorf("%s: %v", c.nombre, err)
			continue
		}
		if got := strings.Join(parseSheetModelJSON(t, res.Content).Lost, " "); got != c.quiero {
			t.Errorf("%s: %q, quiero %q", c.nombre, got, c.quiero)
		}
		// Quien lo abre lo mira aquí para no anclarlo al fichero.
		if got := strings.Join(res.Lost, " "); got != c.quiero {
			t.Errorf("%s: el resultado dice %q, quiero %q", c.nombre, got, c.quiero)
		}
	}
}

// TestUnLibroQueCuentaDesde1904: sus fechas valen 1462 días más aquí; sus horas y sus números, lo
// mismo.
func TestUnLibroQueCuentaDesde1904(t *testing.T) {
	const xmlns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	res, err := Import("mac.xlsx", zipStore(t, map[string]string{
		"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"xl/workbook.xml":            `<workbook ` + xmlns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><workbookPr date1904="1"/><sheets><sheet name="H" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`,
		"xl/styles.xml":              `<styleSheet ` + xmlns + `><numFmts><numFmt numFmtId="164" formatCode="yyyy\-mm\-dd\ h:mm"/><numFmt numFmtId="165" formatCode="[h]:mm"/></numFmts><cellXfs><xf numFmtId="0"/><xf numFmtId="14"/><xf numFmtId="164"/><xf numFmtId="165"/></cellXfs></styleSheet>`,
		"xl/worksheets/sheet1.xml":   `<worksheet ` + xmlns + `><sheetData><row r="1"><c r="A1" s="1"><v>43904</v></c><c r="B1" s="2"><v>43904.4375</v></c><c r="C1" s="3"><v>1.5</v></c><c r="D1"><v>43904</v></c><c r="E1" s="1"><f>A1+1</f><v>43905</v></c></row></sheetData></worksheet>`,
	}))
	if err != nil {
		t.Fatal(err)
	}
	c := parseSheetModelJSON(t, res.Content).Sheets[0].Cells
	if got := strings.Join([]string{c["A1"], c["B1"], c["C1"], c["D1"], c["E1"]}, " "); got != "45366 45366.4375 1.5 43904 =A1+1" {
		t.Error(got)
	}
}
