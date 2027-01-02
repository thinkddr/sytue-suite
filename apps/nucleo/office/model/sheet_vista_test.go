// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// TestLaVistaDeCadaHojaVaYVuelve: lo inmovilizado, la cuadrícula, los encabezados y la hoja que
// se abre, en los dos formatos.
func TestLaVistaDeCadaHojaVaYVuelve(t *testing.T) {
	t.Parallel()
	hoja := func(n string, p *paneles) sheetData {
		return sheetData{Name: n, Cells: map[string]string{"A1": "1"}, Freeze: p}
	}
	src := sheetModel{Active: 2, Sheets: []sheetData{
		hoja("Los dos", &paneles{Cols: 1, Rows: 3}), hoja("Filas & más", &paneles{Rows: 1}), hoja("Columnas", &paneles{Cols: 2}), hoja("Nada", nil),
	}}
	src.Sheets[3].HideGrid, src.Sheets[3].HideHeadings = true, true
	for _, d := range []analisis.Division{{X: 192, Col: 2, Y: 96, Row: 40}, {X: 300}, {Y: 24, Row: 7}} {
		h := hoja("Partida", nil)
		h.Name += " " + strconv.Itoa(len(src.Sheets))
		h.Split = &d
		src.Sheets = append(src.Sheets, h)
	}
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
			if !reflect.DeepEqual(h.Freeze, src.Sheets[i].Freeze) || !reflect.DeepEqual(h.Split, src.Sheets[i].Split) || h.HideGrid != src.Sheets[i].HideGrid || h.HideHeadings != src.Sheets[i].HideHeadings {
				t.Errorf("%s, «%s»: %+v, partida %+v, cuadrícula %v, encabezados %v", ext, h.Name, h.Freeze, h.Split, h.HideGrid, h.HideHeadings)
			}
		}
	}
}

// TestLasCeldasVigiladasVanYVuelven en .xlsx, sin lo que no es una celda; ODF no tiene dónde.
func TestLasCeldasVigiladasVanYVuelven(t *testing.T) {
	t.Parallel()
	src := sheetModel{Sheets: []sheetData{{
		Name: "H", Cells: map[string]string{"A1": "1"}, Print: &impresionHoja{RowBreaks: []int{3}},
		Watches: []string{"B2", "$A$1", "A1:B2", "B2", "=1"},
	}}}
	mj, _ := json.Marshal(src)
	datos, _, ext, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(mj)), FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import("libro."+ext, datos)
	if err != nil {
		t.Fatal(err)
	}
	h := parseSheetModelJSON(t, res.Content).Sheets[0]
	if !reflect.DeepEqual(h.Watches, []string{"B2", "A1"}) || h.Print == nil || len(h.Print.RowBreaks) != 1 {
		t.Errorf("vuelven %v; impresión %+v", h.Watches, h.Print)
	}
}

// TestElLadoDeLosResumenes va en `outlinePr`, entre el color y la página, y la fila que se marca como
// colapsada es la del resumen. En un eje sin grupos no se dice nada, y ODF no tiene dónde.
func TestElLadoDeLosResumenes(t *testing.T) {
	t.Parallel()
	src := sheetModel{Sheets: []sheetData{{
		Name: "H", TabColor: "#112233", Cells: map[string]string{"A1": "=SUM(A2:A3)", "B1": "1"},
		esquemaHoja: esquemaHoja{
			RowGroups: []sheetGroup{{Start: 1, End: 2, Level: 1, Collapsed: true}},
			ColGroups: []sheetGroup{{Start: 2, End: 3, Level: 1, Collapsed: true}},
			Summary:   &analisis.PosicionResumen{Above: true, Left: true},
		},
	}}}
	for _, x := range []struct {
		formato BlobFormat
		quiere  *analisis.PosicionResumen
	}{{FormatOOXML, src.Sheets[0].Summary}, {FormatODF, nil}} {
		mj, _ := json.Marshal(src)
		datos, _, ext, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(mj)), x.formato)
		if err != nil {
			t.Fatal(err)
		}
		if x.formato == FormatOOXML {
			hoja := unzipPart(t, datos, "xl/worksheets/sheet1.xml")
			for _, trozo := range []string{
				`<sheetPr><tabColor rgb="FF112233"/><outlinePr summaryBelow="0" summaryRight="0"/></sheetPr>`,
				`<row r="1" collapsed="1">`, `<col min="2" max="2" width="13" collapsed="1"/>`,
			} {
				if !strings.Contains(hoja, trozo) {
					t.Errorf("falta %s en %s", trozo, hoja)
				}
			}
		}
		res, err := Import("libro."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		h := parseSheetModelJSON(t, res.Content).Sheets[0]
		if !reflect.DeepEqual(h.RowGroups, src.Sheets[0].RowGroups) || !reflect.DeepEqual(h.ColGroups, src.Sheets[0].ColGroups) ||
			!reflect.DeepEqual(h.Summary, x.quiere) {
			t.Errorf("%s: vuelve %+v, resumen %+v", ext, h.esquemaHoja, h.Summary)
		}
	}
}

// TestLosPanelesDeUnaVentanaDividida no son paneles inmovilizados: sus medidas van en vigésimos de
// punto y cuentan los encabezados. Sin `state`, es dividida; y en Excel no van las dos a la vez.
func TestLosPanelesDeUnaVentanaDividida(t *testing.T) {
	t.Parallel()
	for _, estado := range []string{"split", ""} {
		p := &panelXlsx{Cols: 2400, Filas: 900, Abre: "C5", Estado: estado}
		if p.inmovil() != nil || !reflect.DeepEqual(p.partida(), &analisis.Division{X: 134, Col: 2, Y: 40, Row: 4}) {
			t.Errorf("%q: %+v, %+v", estado, p.inmovil(), p.partida())
		}
	}
	if p := (&panelXlsx{Cols: 1, Abre: "A1", Estado: "frozen"}).partida(); p != nil {
		t.Errorf("inmovilizada: %+v", p)
	}
	sd := sheetData{Freeze: &paneles{Cols: 1}, Split: &analisis.Division{X: 100}}
	if x := vistaHojaXlsx(sd); !strings.Contains(x, `state="frozen"`) || strings.Contains(x, "split") {
		t.Error(x)
	}
	if x := vistaHojaXlsx(sheetData{Split: &analisis.Division{X: 192, Col: 2, Y: 96, Row: 4}}); !strings.Contains(x,
		`<pane xSplit="3270" ySplit="1740" topLeftCell="C5" activePane="bottomRight" state="split"/><selection pane="bottomRight"/>`) {
		t.Error(x)
	}
	if p := (&panelXlsx{Filas: 9e9, Estado: "frozen"}).inmovil(); p == nil || p.Rows != maxFilasHoja-1 {
		t.Errorf("fuera de la rejilla: %+v", p)
	}
}

// TestSeDiceLoQueUnLibroTraiaYNoSeGuarda: y solo eso; un gráfico o un segmentador se conservan.
func TestSeDiceLoQueUnLibroTraiaYNoSeGuarda(t *testing.T) {
	t.Parallel()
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
	dibujo := func(dentro string) map[string]string {
		m := base(`<drawing r:id="rId1" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"/>`)
		m["xl/worksheets/_rels/sheet1.xml.rels"] = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing1.xml"/></Relationships>`
		m["xl/drawings/drawing1.xml"] = `<xdr:wsDr xmlns:xdr="d" xmlns:mc="m"><xdr:oneCellAnchor>` + dentro + `</xdr:oneCellAnchor></xdr:wsDr>`
		return m
	}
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
		{"una imagen que no viene en el fichero", "x.xlsx", "images", dibujo(`<xdr:pic></xdr:pic>`)},
		{"una forma se guarda", "x.xlsx", "", dibujo(`<xdr:sp><xdr:spPr><a:prstGeom xmlns:a="a" prst="rect"/></xdr:spPr></xdr:sp>`)},
		{"un SmartArt", "x.xlsx", "images", dibujo(`<xdr:graphicFrame><d:relIds xmlns:d="http://schemas.openxmlformats.org/drawingml/2006/diagram"/></xdr:graphicFrame>`)},
		{"un segmentador no es un dibujo", "x.xlsx", "", dibujo(
			`<mc:AlternateContent><mc:Choice><xdr:graphicFrame/></mc:Choice><mc:Fallback><xdr:sp></xdr:sp></mc:Fallback></mc:AlternateContent>`)},
		{"apaisado", "x.xlsx", "", base(`<pageSetup orientation="landscape"/>`)},
		{"un salto de página a mano se guarda", "x.xlsx", "", base(`<rowBreaks count="1"><brk id="4" man="1"/></rowBreaks>`)},
		{"área de impresión", "x.xlsx", "", con(base(""), "xl/workbook.xml", strings.Replace(base("")["xl/workbook.xml"], "</sheets>",
			`</sheets><definedNames><definedName name="_xlnm.Print_Area" localSheetId="0">H!$A$1:$B$2</definedName></definedNames>`, 1))},
		{"ods sin nada", "x.ods", "", ods(`>`)},
		{"ods con una forma", "x.ods", "", ods(`><table:shapes><draw:rect/></table:shapes>`)},
		{"ods con todo", "x.ods", "macros images", con(ods(` table:print-ranges="H.A1:H.B2"><style:table-row-properties fo:break-before="page"/><draw:frame><draw:image/></draw:frame>`), "Basic/Standard/Modulo.xml", "<x/>")},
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
	t.Parallel()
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
