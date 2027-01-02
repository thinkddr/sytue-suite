// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// textoDePDF son las palabras de cada página.
func textoDePDF(t *testing.T, data []byte) []string {
	t.Helper()
	d, err := LeerPDF(data)
	if err != nil {
		t.Fatal(err)
	}
	paginas, err := pdf.TextoPorPaginaPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	return paginas
}

func impresa(t *testing.T, sd sheetData) []byte {
	t.Helper()
	return impresoLibro(t, sd)
}

func impresoLibro(t *testing.T, hojas ...sheetData) []byte {
	t.Helper()
	raw, err := json.Marshal(sheetModel{Sheets: hojas})
	if err != nil {
		t.Fatal(err)
	}
	data, _, err := ExportPDFAccesible(KindSpreadsheet, "Libro", "es", stateWithContent(t, "doc:sheet", string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// tablaLarga tiene una cabecera y filas y columnas numeradas: «f12c3».
func tablaLarga(filas, cols int) sheetData {
	sd := sheetData{Name: "Datos", Cells: map[string]string{}}
	for f := 1; f <= filas; f++ {
		for c := 1; c <= cols; c++ {
			sd.Cells[A1Ref(f, c)] = fmt.Sprintf("f%dc%d", f, c)
		}
	}
	return sd
}

// TestImprimirReparteLaHojaEnPaginas: sin decir nada se ajusta a lo ancho; a tamaño real se
// parte hacia abajo y luego hacia la derecha; y con las páginas pedidas, cabe en ellas.
func TestImprimirReparteLaHojaEnPaginas(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre  string
		p       *impresionHoja
		paginas int
	}{
		{"de serie, a lo ancho", nil, 2},
		{"a tamaño real", &impresionHoja{analisis.Impresion{Scale: 100}}, 9},
		{"en una página", &impresionHoja{analisis.Impresion{FitW: 1, FitH: 1}}, 1},
		{"dos de ancho y una de alto", &impresionHoja{analisis.Impresion{FitW: 2, FitH: 1}}, 1},
		{"solo un área", &impresionHoja{analisis.Impresion{Area: "B2:C5"}}, 1},
		{"dos áreas", &impresionHoja{analisis.Impresion{Area: "A1:B2,D1:E2"}}, 2},
		{"columnas enteras", &impresionHoja{analisis.Impresion{Area: "A:B", Scale: 100}}, 3},
	} {
		sd := tablaLarga(100, 15)
		sd.Print = c.p
		if got := len(textoDePDF(t, impresa(t, sd))); got != c.paginas {
			t.Errorf("%s: %d páginas, quiero %d", c.nombre, got, c.paginas)
		}
	}
}

// TestImprimirRepiteLosTitulos: en cada página, pero etiquetados una sola vez.
func TestImprimirRepiteLosTitulos(t *testing.T) {
	t.Parallel()
	sd := tablaLarga(100, 15)
	sd.Print = &impresionHoja{analisis.Impresion{Scale: 100, Rows: "1:1", Cols: "A:A"}}
	data := impresa(t, sd)
	paginas := textoDePDF(t, data)
	for i, p := range paginas {
		if !strings.Contains(p, "f1c1 ") && !strings.Contains(p, "f1c1\n") {
			t.Errorf("la página %d no lleva la esquina de los títulos: %.80s", i+1, p)
		}
	}
	d, err := LeerPDF(data)
	if err != nil {
		t.Fatal(err)
	}
	if inf := d.ComprobarArchivo(); !inf.CumplePDFUA {
		t.Errorf("la hoja impresa no es un PDF accesible: %+v", inf)
	}
	if n := strings.Count(string(data), "/S /TH"); n != 15+99 {
		t.Errorf("%d celdas de título, quiero una por columna y una por fila", n)
	}
	// Un área que empieza más abajo también los lleva.
	sd.Print = &impresionHoja{analisis.Impresion{Rows: "1:1", Area: "B40:C45"}}
	if p := textoDePDF(t, impresa(t, sd)); len(p) != 1 || !strings.Contains(p[0], "f1c2") || strings.Contains(p[0], "f1c1") || strings.Contains(p[0], "f39c2") {
		t.Errorf("títulos fuera del área: %q", p)
	}
}

// TestLoOcultoNoSeImprime: ni a mano, ni en un grupo contraído, ni por el filtro.
func TestLoOcultoNoSeImprime(t *testing.T) {
	t.Parallel()
	sd := tablaLarga(8, 3)
	if err := json.Unmarshal([]byte(`{"hiddenRows":[{"start":1,"end":1}],"hiddenCols":[{"start":1,"end":1}],`+
		`"rowGroups":[{"start":3,"end":3,"level":1,"collapsed":true}],"autofilter":{"row":4,"c1":0,"c2":0,"excl":{"0":["f7c1"]}}}`), &sd); err != nil {
		t.Fatal(err)
	}
	p := textoDePDF(t, impresa(t, sd))[0]
	for _, no := range []string{"f2c1", "f1c2", "f4c1", "f7c1"} {
		if strings.Contains(p, no) {
			t.Errorf("se imprime %s, que está oculto: %s", no, p)
		}
	}
	if !strings.Contains(p, "f8c3") {
		t.Errorf("falta lo visible: %s", p)
	}
}

// TestLaImpresionVaYVuelve: lo que se configura llega a Excel y a Calc en su sitio y se lee igual.
func TestLaImpresionVaYVuelve(t *testing.T) {
	t.Parallel()
	casos := []*analisis.Impresion{
		{Area: "A1:C40", Rows: "1:2", Cols: "A:A", Landscape: true, Paper: "A3", FitW: 2, FitH: 3, Margins: []float64{12.7, 6.4, 12.7, 6.4}},
		{Area: "A1:B2,D4:E9", Scale: 80},
		{Rows: "2:3", Scale: 100, Paper: "letter"},
		{Landscape: true},
		{Area: "B:C", FitH: 1},
		{RowBreaks: []int{3, 4, 9, 40}, ColBreaks: []int{2, 5, 9}},
		{Rows: "1:2", Cols: "A:A", RowBreaks: []int{2, 5}, ColBreaks: []int{2}, Scale: 70},
		{HeaderFooter: encabezadoDePrueba(), Margins: []float64{30, 18, 25.4, 18}, RowBreaks: []int{4}},
		{HeaderFooter: &analisis.EncabezadoHoja{}, Scale: 100}, // en blanco, que no es lo de serie
		{HeaderFooter: &analisis.EncabezadoHoja{CabeceraPie: analisis.CabeceraPie{Header: analisis.Zonas{1: "&A"}, Footer: analisis.Zonas{1: "&P"}}}},
	}
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		for i, p := range casos {
			sd := tablaLarga(12, 5)
			sd.Name, sd.Print = "Año 1, d'or", &impresionHoja{*p}
			raw, err := json.Marshal(sheetModel{Sheets: []sheetData{{Name: "Otra", Cells: map[string]string{"A1": "x"}}, sd}})
			if err != nil {
				t.Fatal(err)
			}
			data, _, ext, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(raw)), f)
			if err != nil {
				t.Fatal(err)
			}
			res, err := Import("libro."+ext, data)
			if err != nil {
				t.Fatal(err)
			}
			m := parseSheetModelJSON(t, res.Content)
			if m.Sheets[0].Print != nil || !reflect.DeepEqual(m.Sheets[1].Print, &impresionHoja{*p}) {
				t.Errorf("%s, caso %d: %+v, quiero %+v (y la otra hoja, %+v)", ext, i, m.Sheets[1].Print, p, m.Sheets[0].Print)
			}
			if len(m.Lost) > 0 || len(m.Names) > 0 || len(m.Sheets[1].Cells) != 60 {
				t.Errorf("%s, caso %d: perdido %v, nombres %v, %d celdas", ext, i, m.Lost, m.Names, len(m.Sheets[1].Cells))
			}
		}
	}
}

// TestLaImpresionEnExcel: los elementos van en el orden del esquema y con los nombres reservados.
func TestLaImpresionEnExcel(t *testing.T) {
	t.Parallel()
	sd := tablaLarga(3, 3)
	sd.TabColor, sd.Merges = "#FF0000", []string{"A1:B1"}
	sd.Print = &impresionHoja{analisis.Impresion{Area: "A1:C3", Rows: "1:1", Cols: "A:B", RowBreaks: []int{3}, ColBreaks: []int{2, 3}}}
	raw, _ := json.Marshal(sheetModel{Sheets: []sheetData{sd}})
	data, _, _, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(raw)), FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	hoja := parteDeZip(t, data, "xl/worksheets/sheet1.xml")
	mustContain(t, "sheetPr", hoja, `<sheetPr><tabColor rgb="FFFF0000"/><pageSetUpPr fitToPage="1"/></sheetPr>`)
	mustContain(t, "página", hoja, `</mergeCells><pageMargins left="0.709" right="0.709" top="0.748" bottom="0.748" header="0.3" footer="0.3"/><pageSetup paperSize="9" fitToWidth="1" fitToHeight="0"/>`+
		`<rowBreaks count="1" manualBreakCount="1"><brk id="2" max="16383" man="1"/></rowBreaks>`+
		`<colBreaks count="2" manualBreakCount="2"><brk id="1" max="1048575" man="1"/><brk id="2" max="1048575" man="1"/></colBreaks></worksheet>`)
	mustContain(t, "nombres", parteDeZip(t, data, "xl/workbook.xml"),
		`<definedNames><definedName name="_xlnm.Print_Area" localSheetId="0">Datos!$A$1:$C$3</definedName>`+
			`<definedName name="_xlnm.Print_Titles" localSheetId="0">Datos!$A:$B,Datos!$1:$1</definedName></definedNames>`)
}

// TestLosSaltosDeOtrosProgramas: de Excel valen los puestos a mano, no los que calculó él; de Calc,
// los de una fila repetida son uno por fila, y `break-before` solo cuenta si es `page`.
func TestLosSaltosDeOtrosProgramas(t *testing.T) {
	t.Parallel()
	const xmlns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	xlsx := zipStore(t, map[string]string{
		"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"xl/workbook.xml":            `<workbook ` + xmlns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="H" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml": `<worksheet ` + xmlns + `><sheetData><row r="1"><c r="A1"><v>1</v></c></row></sheetData>` +
			`<rowBreaks count="3" manualBreakCount="2"><brk id="4" max="16383" man="1"/><brk id="7"/><brk id="0" man="1"/><brk id="9" man="true"/></rowBreaks><colBreaks count="1"><brk id="2" man="1"/></colBreaks></worksheet>`,
	})
	ods := zipStore(t, map[string]string{
		"mimetype": "application/vnd.oasis.opendocument.spreadsheet",
		"content.xml": `<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"><office:automatic-styles>` +
			`<style:style style:name="r1" style:family="table-row"><style:table-row-properties fo:break-before="page"/></style:style>` +
			`<style:style style:name="r2" style:family="table-row"><style:table-row-properties fo:break-before="auto"/></style:style>` +
			`<style:style style:name="c1" style:family="table-column"><style:table-column-properties fo:break-before="page"/></style:style></office:automatic-styles>` +
			`<office:body><office:spreadsheet><table:table table:name="H"><table:table-column table:number-columns-repeated="2"/><table:table-column table:style-name="c1"/>` +
			`<table:table-row table:style-name="r2" table:number-rows-repeated="4"><table:table-cell/></table:table-row><table:table-row table:style-name="r1" table:number-rows-repeated="2"><table:table-cell/></table:table-row>` +
			`<table:table-row><table:table-cell office:value-type="string"><text:p>x</text:p></table:table-cell></table:table-row></table:table></office:spreadsheet></office:body></office:document-content>`,
	})
	for _, c := range []struct {
		fichero     string
		data        []byte
		filas, cols []int
	}{{"x.xlsx", xlsx, []int{5, 10}, []int{3}}, {"x.ods", ods, []int{5, 6}, []int{3}}} {
		res, err := Import(c.fichero, c.data)
		if err != nil {
			t.Fatal(c.fichero, err)
		}
		if p := parseSheetModelJSON(t, res.Content).Sheets[0].Print; p == nil || !reflect.DeepEqual(p.RowBreaks, c.filas) || !reflect.DeepEqual(p.ColBreaks, c.cols) {
			t.Errorf("%s: %+v, quiero %v y %v", c.fichero, p, c.filas, c.cols)
		}
	}
}

// TestUnaImpresionRaraNoRompe: lo que no se entiende se deja; unos márgenes que se comen el
// papel son los de serie.
func TestUnaImpresionRaraNoRompe(t *testing.T) {
	t.Parallel()
	sd := tablaLarga(2, 2)
	sd.Print = &impresionHoja{analisis.Impresion{Paper: "A5", Margins: []float64{100, 100, 100, 100}, Scale: 9999, Rows: "1:1048576"}}
	if n := len(textoDePDF(t, impresa(t, sd))); n == 0 || n > 4 {
		t.Errorf("%d páginas", n)
	}
	if got := rangosSinHoja(`'Año 1, d''or'!$A$1:$C$3,Datos!$E:$F,#REF!`); !reflect.DeepEqual(got, []string{"A1:C3", "E:F"}) {
		t.Errorf("rangos de Excel: %v", got)
	}
	if got := rangosSinHoja(`'Año 1. a'.A1:'Año 1. a'.C3 $Datos.$E$2:.$F$9`); !reflect.DeepEqual(got, []string{"A1:C3", "E2:F9"}) {
		t.Errorf("rangos de Calc: %v", got)
	}
}

// TestCapturaDeImpresion deja en SYTUE_CAPTURAS el papel de una hoja con todo su formato.
func TestCapturaDeImpresion(t *testing.T) {
	t.Parallel()
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	sd := sheetData{Name: "Presupuesto", Cells: map[string]string{
		"A1": "<b>Presupuesto de la reforma de la segunda planta</b>",
		"A3": "<b>Concepto</b>", "B3": "<b>Unidades</b>", "C3": "<b>Precio</b>", "D3": "<b>Total</b>", "E3": "<b>Notas</b>",
	}, Styles: map[string]cellStyle{"A1": {Size: 16}}, ColWidths: map[string]float64{"0": 190, "4": 220}, RowHeights: map[string]float64{"0": 34}, Formats: map[string]numFmtSpec{}}
	dos := 2
	for c := 1; c <= 5; c++ {
		sd.Styles[A1Ref(3, c)] = cellStyle{Fill: "#0F766E", Color: "#FFFFFF", Border: &cellBorder{B: true, BS: "medium"}}
	}
	for f := 4; f <= 70; f++ {
		n := strconv.Itoa(f)
		sd.Cells["A"+n], sd.Cells["B"+n], sd.Cells["C"+n], sd.Cells["D"+n] = "Partida "+n, strconv.Itoa(f%7+1), strconv.Itoa(f*13), "=B"+n+"*C"+n
		sd.Formats["C"+n], sd.Formats["D"+n] = numFmtSpec{ID: "currency", Decimals: &dos}, numFmtSpec{ID: "currency", Decimals: &dos}
	}
	sd.Cells["E4"] = "Pendiente de confirmar con el proveedor antes de Navidad"
	sd.Styles["E4"] = cellStyle{Wrap: true, Valign: "top", Color: "#B91C1C"}
	sd.RowHeights["3"] = 44
	sd.Cells["A6"] = "Una partida con un nombre muy largo que se corta donde empieza la siguiente"
	sd.Merges = []string{"A1:E1"}
	for nombre, p := range map[string]*impresionHoja{
		"serie": nil, "titulos": {analisis.Impresion{Rows: "3:3"}}, "apaisado": {analisis.Impresion{Landscape: true, Rows: "3:3", Margins: []float64{12, 8, 12, 8}}}, "real": {analisis.Impresion{Scale: 100, Rows: "3:3", Cols: "A:A"}},
	} {
		sd.Print = p
		capturar(t, impresa(t, sd), "papel-"+nombre, 3)
	}
}

// capturar deja las primeras páginas de un PDF como PNG en SYTUE_CAPTURAS, para mirarlas.
func capturar(t *testing.T, data []byte, nombre string, paginas int) {
	t.Helper()
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		return
	}
	d, err := LeerPDF(data)
	if err != nil {
		t.Fatal(err)
	}
	for i := range min(d.NumPaginas(), paginas) {
		img, err := d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: 1.2})
		if err != nil {
			t.Fatal(err)
		}
		out := image.NewRGBA(img.Bounds())
		draw.Draw(out, out.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
		draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Over)
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d.png", nombre, i+1))) //nolint:gosec // la ruta la pone quien lanza el test
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, out); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
	}
}
