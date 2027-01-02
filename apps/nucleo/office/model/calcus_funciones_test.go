// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// libroConFunciones lleva lo que Calcus guarda desde 2026-12 y tiene equivalente en .xlsx: giro,
// sangría y reducir hasta ajustar, bordes con color y trazo, mensaje de entrada, listas desde un
// rango y desde un nombre, casillas, reglas por la media y por fechas, hojas ocultas, sin
// cuadrícula y sin encabezados, y líneas de tendencia.
const libroConFunciones = `{"active":1,"sheets":[
{"name":"Listas","hidden":true,"cells":{"A1":"Norte","A2":"Sur","A3":"Este"}},
{"name":"Datos","hideGrid":true,"hideHeadings":true,"cells":{
	"A1":"Zona","B1":"Kilos","C1":"Hecho","A2":"Norte","B2":"10","C2":"TRUE","A3":"Sur","B3":"20","C3":"FALSE","A4":"Este","B4":"40"},
"styles":{
	"A1":{"rot":45},"B1":{"rot":-90,"wrap":true},"C1":{"indent":2},"A2":{"shrink":true},
	"B2":{"border":{"t":true,"r":true,"b":true,"l":true,"tc":"#DC2626","ts":"thick","bs":"dashed","rs":"double"}}},
"condFormats":[
	{"range":"B2:B4","kind":"above","fill":"#E2EFDA"},
	{"range":"B2:B4","kind":"below","textColor":"#9C0006"},
	{"range":"D2:D9","kind":"date","value":"last7Days","fill":"#FFF2CC"},
	{"range":"D2:D9","kind":"date","value":"nextMonth","fill":"#DDEBF7"}],
"validations":[
	{"range":"A2:A9","values":["Norte","Sur","Este"],"formula":"=Listas!$A$1:$A$3","strict":true,"promptTitle":"Zona","prompt":"Elige una zona de la lista."},
	{"range":"C2:C9","type":"checkbox","strict":true},
	{"range":"E2:E9","values":["Norte","Sur","Este"],"formula":"=Zonas"}],
"charts":[
	{"id":"0f3c6a1e-2b4d-4c8e-9a1f-5d6e7f8091a2","type":"bar","range":"A1:B4","x":480,"y":24,"trend":"linear"},
	{"id":"1a2b3c4d-5e6f-4a1b-8c2d-3e4f5a6b7c8d","type":"line","range":"A1:B4","x":480,"y":260,"trend":"avg","trendPeriod":3},
	{"id":"2b3c4d5e-6f7a-4b2c-9d3e-4f5a6b7c8d9e","type":"scatter","range":"A1:B4","x":900,"y":24,"trend":"exp"}]}],
"names":[{"name":"Zonas","ref":"Listas!$A$1:$A$3"}]}`

func libroDeVuelta(t *testing.T, modelo string, formato BlobFormat) sheetModel {
	t.Helper()
	data, ext := exportarHoja(t, modelo, formato)
	res, err := Import("x."+ext, data)
	if err != nil {
		t.Fatal(err)
	}
	var m sheetModel
	if err := json.Unmarshal([]byte(res.Content), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLasFuncionesNuevasVanYVuelvenDeXlsx(t *testing.T) {
	t.Parallel()
	var quiero sheetModel
	if err := json.Unmarshal([]byte(libroConFunciones), &quiero); err != nil {
		t.Fatal(err)
	}
	tengo := libroDeVuelta(t, libroConFunciones, FormatOOXML)
	if len(tengo.Sheets) != 2 {
		t.Fatalf("vuelven %d hojas", len(tengo.Sheets))
	}
	q, g := quiero.Sheets[1], tengo.Sheets[1]
	igualFormato(t, "xlsx", q, g)
	if !tengo.Sheets[0].Hidden || g.Hidden || tengo.Active != 1 {
		t.Errorf("hojas ocultas: %v %v, activa %d", tengo.Sheets[0].Hidden, g.Hidden, tengo.Active)
	}
	if !g.HideGrid || !g.HideHeadings || tengo.Sheets[0].HideGrid || tengo.Sheets[0].HideHeadings {
		t.Error("la cuadrícula y los encabezados no vuelven como estaban")
	}
	if !reflect.DeepEqual(q.Charts, g.Charts) {
		a, _ := json.Marshal(g.Charts)
		t.Errorf("gráficos: %s", a)
	}
}

// TestLasFuncionesNuevasEnOds: lo mismo con lo que ODF sabe decir en content.xml. La cuadrícula y
// los encabezados (que en ODF son de la ventana, no de la hoja) no viajan.
func TestLasFuncionesNuevasEnOds(t *testing.T) {
	t.Parallel()
	var quiero sheetModel
	_ = json.Unmarshal([]byte(libroConFunciones), &quiero)
	tengo := libroDeVuelta(t, libroConFunciones, FormatODF)
	igualFormato(t, "ods", quiero.Sheets[1], tengo.Sheets[1])
	if !tengo.Sheets[0].Hidden || tengo.Sheets[1].Hidden || tengo.Active != 1 {
		t.Error("la hoja oculta no vuelve oculta")
	}
}

// TestLoQueEscribeExcel: lo que solo Excel escribe así. Las listas de otra hoja van en una
// extensión, «por encima de la media o igual» y las desviaciones no son del editor y quedan como
// fórmula, y las letras apiladas no son un giro.
func TestLoQueEscribeExcel(t *testing.T) {
	t.Parallel()
	hoja := `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView showGridLines="0" workbookViewId="0"/></sheetViews>
	<sheetData><row r="1"><c r="A1" t="b"><v>1</v></c><c r="B1" s="1"><v>2</v></c><c r="C1" s="2"><v>3</v></c></row></sheetData>
	<conditionalFormatting sqref="B1:B9"><cfRule type="aboveAverage" dxfId="0" priority="1" equalAverage="1"/><cfRule type="aboveAverage" dxfId="0" priority="2" aboveAverage="0" stdDev="2"/></conditionalFormatting>
	<extLst><ext uri="{CCE6A557-97BC-4b89-ADB6-D9C93CAAB3DF}" xmlns:x14="http://schemas.microsoft.com/office/spreadsheetml/2009/9/main"><x14:dataValidations xmlns:xm="http://schemas.microsoft.com/office/excel/2006/main" count="1">
	<x14:dataValidation type="list" allowBlank="1" showErrorMessage="1" prompt="Hola"><x14:formula1><xm:f>Otra!$A$1:$A$2</xm:f></x14:formula1><xm:sqref>D1:D4</xm:sqref></x14:dataValidation></x14:dataValidations></ext></extLst></worksheet>`
	pkg, err := zipPackage(map[string]string{
		"xl/workbook.xml":            `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="H" sheetId="1" r:id="rId1"/><sheet name="Otra" sheetId="2" state="veryHidden" r:id="rId2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Target="worksheets/sheet2.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   hoja,
		"xl/worksheets/sheet2.xml":   `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row><c><v>7</v></c></row><row><c><v>8</v></c></row></sheetData></worksheet>`,
		"xl/styles.xml": `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><cellXfs count="3"><xf/><xf><alignment textRotation="135" indent="40"/></xf><xf><alignment textRotation="255"/></xf></cellXfs>
			<dxfs count="1"><dxf><fill><patternFill><bgColor rgb="FFFF0000"/></patternFill></fill></dxf></dxfs></styleSheet>`,
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import("excel.xlsx", pkg)
	if err != nil {
		t.Fatal(err)
	}
	var m sheetModel
	if err := json.Unmarshal([]byte(res.Content), &m); err != nil {
		t.Fatal(err)
	}
	h := m.Sheets[0]
	if h.Cells["A1"] != "TRUE" || !h.HideGrid || h.HideHeadings || !m.Sheets[1].Hidden {
		t.Errorf("hoja: %+v, oculta %v", h, m.Sheets[1].Hidden)
	}
	if s := h.Styles["B1"]; s.Rot != -45 || s.Indent != maxSangria {
		t.Errorf("B1 = %+v", s)
	}
	if _, hay := h.Styles["C1"]; hay {
		t.Errorf("las letras apiladas no son un giro: %+v", h.Styles["C1"])
	}
	quiero := []dataValidation{{Range: "D1:D4", Values: []string{"7", "8"}, Formula: "=Otra!$A$1:$A$2", Strict: true, Prompt: "Hola"}}
	if !reflect.DeepEqual(h.Validations, quiero) {
		t.Errorf("lista de otra hoja = %+v", h.Validations)
	}
	formulas := []string{h.CondFormats[0].Formula, h.CondFormats[1].Formula}
	if !reflect.DeepEqual(formulas, []string{"=B1>=AVERAGE($B$1:$B$9)", "=B1<AVERAGE($B$1:$B$9)-2*STDEVP($B$1:$B$9)"}) {
		t.Errorf("reglas por la media = %v", formulas)
	}
}

// TestUnLibroSeAbreEnUnaHojaVisible: el .xlsx abre la primera hoja sin ocultar aunque la activa
// sea otra, uno con todas ocultas enseña la primera, y una descarga de lectura no saca las
// ocultas.
func TestUnLibroSeAbreEnUnaHojaVisible(t *testing.T) {
	t.Parallel()
	const doc = `{"active":0,"sheets":[{"name":"Secreta","hidden":true,"cells":{"A1":"confidencial"}},{"name":"Vista","cells":{"A1":"publico"}}]}`
	data, _ := exportarHoja(t, doc, FormatOOXML)
	wb := unzipPart(t, data, "xl/workbook.xml")
	if !strings.Contains(wb, `<workbookView activeTab="1"/>`) || strings.Count(wb, `state="hidden"`) != 1 {
		t.Errorf("libro: %s", wb)
	}
	todas := libroDeVuelta(t, strings.Replace(doc, `{"name":"Vista"`, `{"name":"Vista","hidden":true`, 1), FormatOOXML)
	if todas.Sheets[0].Hidden || !todas.Sheets[1].Hidden {
		t.Errorf("con todas ocultas se tiene que ver la primera: %+v", todas)
	}
	html, _, _, err := Export(KindSpreadsheet, "", stateWithContent(t, "doc:sheet", doc), FormatHTML)
	if err != nil || strings.Contains(string(html), "confidencial") || !strings.Contains(string(html), "publico") {
		t.Errorf("el HTML saca la hoja oculta (%v): %s", err, html)
	}
}

// TestLaEstructuraProtegidaGuardaLasOcultas: con el libro protegido no se puede enseñar una hoja
// oculta escribiendo a la API.
func TestLaEstructuraProtegidaGuardaLasOcultas(t *testing.T) {
	t.Parallel()
	leer := func(s string) *libro {
		l, ok := leerLibro(jsonString(s))
		if !ok {
			t.Fatal("libro ilegible")
		}
		return l
	}
	oculta := leer(`{"protect":{},"sheets":[{"name":"A","cells":{}},{"name":"B","hidden":true,"cells":{}}]}`)
	vista := leer(`{"protect":{},"sheets":[{"name":"A","cells":{}},{"name":"B","cells":{}}]}`)
	if contenidoProtegido(AmbitoLibro, oculta, vista, nil, nil, Subject{}, nil) == nil {
		t.Error("se ha enseñado una hoja oculta de un libro protegido")
	}
	if err := contenidoProtegido(AmbitoLibro, oculta, oculta, nil, nil, Subject{}, nil); err != nil {
		t.Errorf("sin cambios tiene que pasar: %v", err)
	}
}

// TestLosObjetosVuelvenPorLaPuertaDeVerdad: por Import, que lee con presupuesto, y no por
// importXlsx a secas: los minigráficos y las segmentaciones van en una extensión de la hoja.
func TestLosObjetosVuelvenPorLaPuertaDeVerdad(t *testing.T) {
	t.Parallel()
	quiero := hojaDe(t, libroConObjetos)
	data, ext := exportarHoja(t, libroConObjetos, FormatOOXML)
	tengo := importarHoja(t, "x."+ext, data)
	if !reflect.DeepEqual(quiero.Sparklines, tengo.Sparklines) || !reflect.DeepEqual(quiero.Slicers, tengo.Slicers) {
		t.Errorf("minigráficos %+v\nsegmentaciones %+v", tengo.Sparklines, tengo.Slicers)
	}
}
