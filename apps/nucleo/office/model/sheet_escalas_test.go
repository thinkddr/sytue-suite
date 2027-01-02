// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// libroConEscalas: la dinámica «Meses» sobre A1:C5 (enero, febrero y noviembre de 2026, y una
// fila sin fecha), filtrada del 1 de enero al 28 de febrero por su escala de tiempo de meses.
// Lleva además un segmentador de Zona, una escala de años sobre una columna del autofiltro y
// otra sobre Importe, que no es de fechas: esas dos no las sabe hacer Excel.
const libroConEscalas = `{"active":0,"sheets":[{"name":"Datos","cells":{` +
	`"A1":"Fecha","B1":"Zona","C1":"Importe",` +
	`"A2":"46027","B2":"Norte","C2":"10","A3":"46060.75","B3":"Sur","C3":"20","A4":"46340","B4":"Sur","C4":"30","B5":"Este","C5":"40"},` +
	`"formats":{"A2":{"id":"date"},"A3":{"id":"custom","mask":"dd/mm/yyyy hh:mm"},"A4":{"id":"date"}},` +
	`"autofilter":{"row":0,"c1":0,"c2":2,"cond":{"0":{"op":"between","a":"01/01/2026","b":"31/12/2026"}}},` +
	`"pivots":[{"name":"Meses","source":"A1:C5","anchor":"E1","range":"E1:F3","rows":[{"field":1}],"values":[{"field":2,"fn":"sum"}],` +
	`"dateFilters":[{"field":0,"from":46023,"to":46081}]}],` +
	`"slicers":[{"id":"s1","col":0,"pivot":"Meses","dates":"months","x":768,"y":48},{"id":"s2","col":1,"pivot":"Meses","x":960,"y":240},` +
	`{"id":"s3","col":0,"dates":"years","x":96,"y":48},{"id":"s4","col":2,"pivot":"Meses","dates":"days"}]` +
	`}]}`

func pivotesDe(t *testing.T, modelo string) []pivotSpec {
	t.Helper()
	var m sheetModel
	if err := json.Unmarshal([]byte(modelo), &m); err != nil || len(m.Sheets) == 0 {
		t.Fatalf("modelo ilegible: %v", err)
	}
	return m.Sheets[0].Pivots
}

// TestUnaEscalaDeTiempoSaleComoLaDeExcel: la de un campo de fechas de una dinámica, con las
// partes de [MS-XLSX]; las otras, solo en la extensión de Sytue.
func TestUnaEscalaDeTiempoSaleComoLaDeExcel(t *testing.T) {
	t.Parallel()
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", libroConEscalas))
	if err != nil {
		t.Fatal(err)
	}
	partes := zipParts(t, data)
	guardarMuestra(t, "escalas.xlsx", data)
	for parte, quiere := range map[string][]string{
		"xl/workbook.xml": {
			`<definedName name="NativeTimeline_Fecha">#N/A</definedName>`, `<definedName name="Slicer_Zona">#N/A</definedName>`,
			`<x15:timelineCacheRef r:id="rIdTc1"/></x15:timelineCacheRefs></ext></extLst></workbook>`,
		},
		"xl/timelines/timeline1.xml": {
			`<timeline name="Fecha" cache="NativeTimeline_Fecha" caption="Fecha" level="2" selectionLevel="2" scrollPosition="2026-01-01T00:00:00"/></timelines>`,
		},
		"xl/timelineCaches/timelineCache1.xml": {
			`name="NativeTimeline_Fecha" sourceName="Fecha"><pivotTables><pivotTable tabId="1" name="Meses"/></pivotTables>`,
			`pivotCacheId="1" filterType="dateBetween"><selection startDate="2026-01-01T00:00:00" endDate="2026-02-28T00:00:00"/>` +
				`<bounds startDate="2026-01-01T00:00:00" endDate="2027-01-01T00:00:00"/></state>`,
		},
		"xl/pivotCache/pivotCacheDefinition1.xml": {
			`<cacheField name="Fecha" numFmtId="14"><sharedItems containsNonDate="0" containsDate="1" containsString="0" containsBlank="1" ` +
				`minDate="2026-01-05T00:00:00" maxDate="2026-11-14T00:00:00" count="4"><d v="2026-01-05T00:00:00"/><d v="2026-02-07T18:00:00"/>`,
			`<x14:pivotCacheDefinition pivotCacheId="1"/>`,
		},
		"xl/pivotTables/pivotTable1.xml": {
			`<filters count="1"><filter fld="0" type="dateBetween" evalOrder="-1" id="1" name="Fecha">`,
			`<customFilter operator="greaterThanOrEqual" val="46023"/><customFilter operator="lessThanOrEqual" val="46081"/>`,
			`<x15:pivotFilter useWholeDay="1"/>`,
		},
		"xl/worksheets/sheet1.xml": {
			`<x15:timelineRefs><x15:timelineRef r:id="`,
			// La condición de la escala del autofiltro, con los números de serie que lee Excel.
			`<customFilter operator="greaterThanOrEqual" val="46023"/><customFilter operator="lessThanOrEqual" val="46387"/>`,
		},
		"xl/drawings/drawing1.xml": {`Requires="tsle"`, `<tsle:timeslicer xmlns:tsle="` + nsTsle + `" name="Fecha"/>`, `<sle:slicer `},
		"[Content_Types].xml":      {ctEscala, ctEscalaCache, ctSlicerCch},
	} {
		for _, x := range quiere {
			if !strings.Contains(partes[parte], x) {
				t.Errorf("%s no lleva %s:\n%s", parte, x, partes[parte])
			}
		}
	}
	if partes["xl/timelineCaches/timelineCache2.xml"] != "" || strings.Contains(partes["xl/drawings/drawing1.xml"], "Importe") {
		t.Error("sale a Excel una escala que no sabe hacer")
	}
	if strings.Count(partes["xl/workbook.xml"], "<extLst>") != 1 || strings.Count(partes["xl/workbook.xml"], "<definedNames>") != 1 {
		t.Errorf("el libro repite el extLst o los nombres:\n%s", partes["xl/workbook.xml"])
	}
}

// TestUnaEscalaDeTiempoVaYVuelve: por las partes de Excel vuelve la que Excel entiende, con su
// unidad, su sitio y su tramo; con la extensión de Sytue, todas, idénticas y con su marca de
// forma; y en .ods, además, el origen de la dinámica va filtrado para Calc.
func TestUnaEscalaDeTiempoVaYVuelve(t *testing.T) {
	t.Parallel()
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", libroConEscalas))
	if err != nil {
		t.Fatal(err)
	}
	_, modelo, err := importXlsx(sinExtensionSytue(t, data), nil)
	if err != nil {
		t.Fatal(err)
	}
	var escala *sheetSlicer
	todas := segmentadoresDe(t, modelo)
	for i := range todas {
		if todas[i].Dates != "" {
			escala = &todas[i]
		}
	}
	if len(todas) != 2 || escala == nil || escala.Dates != "months" || escala.Pivot != "Meses" || escala.Col != 0 || *escala.X != 768 || *escala.Y != 48 {
		t.Errorf("de las partes de Excel vuelve %+v", todas)
	}
	if strings.Contains(modelo, "NativeTimeline_") {
		t.Error("el NativeTimeline_* vuelve como un nombre del usuario")
	}
	if !strings.Contains(modelo, `"forma":4`) {
		t.Error("el libro importado no lleva la marca de forma")
	}
	quiero := segmentadoresDe(t, libroConEscalas)
	_, modelo, err = importXlsx(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := segmentadoresDe(t, modelo); !reflect.DeepEqual(got, quiero) {
		t.Errorf("con la extensión de Sytue vuelven distintas:\n%+v\n%+v", got, quiero)
	}

	ods, _, _, err := exportODF(KindSpreadsheet, "Ventas", stateWithContent(t, "doc:sheet", libroConEscalas), nil)
	if err != nil {
		t.Fatal(err)
	}
	if c := zipParts(t, ods)["content.xml"]; !strings.Contains(c, `<table:filter><table:filter-and><table:filter-condition table:field-number="0" table:value="46023" table:operator="&gt;=" table:data-type="number"/>`+
		`<table:filter-condition table:field-number="0" table:value="46082" table:operator="&lt;" table:data-type="number"/></table:filter-and></table:filter></table:source-cell-range>`) {
		t.Errorf("el origen no va filtrado en .ods:\n%s", c)
	}
	_, modelo, err = importOds(ods, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := segmentadoresDe(t, modelo); !reflect.DeepEqual(got, quiero) {
		t.Errorf("por .ods vuelven distintas:\n%+v\n%+v", got, quiero)
	}
}

// TestElTramoDeUnaDinamicaDeExcel: una dinámica hecha en Excel (sin la extensión) trae el tramo
// de su filtro de fechas, y las claves de los elementos ocultos que son fechas.
func TestElTramoDeUnaDinamicaDeExcel(t *testing.T) {
	t.Parallel()
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", libroConEscalas))
	if err != nil {
		t.Fatal(err)
	}
	files, err := readZip(data)
	if err != nil {
		t.Fatal(err)
	}
	partes := map[string]string{}
	for k, v := range files {
		partes[k] = strings.ReplaceAll(string(v), pivotExtURI, "{00000000-0000-0000-0000-000000000000}")
	}
	_, modelo, err := importXlsx(zipStore(t, partes), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := pivotesDe(t, modelo)
	if len(got) != 1 || !reflect.DeepEqual(got[0].DateFilters, []pivotDateFilter{{Field: 0, From: 46023, To: 46081}}) {
		t.Errorf("la dinámica vuelve como %+v", got)
	}
	for v, quiero := range map[string]string{"2026-02-07T18:00:00": "46060.75", "1900-02-28T00:00:00": "59", "nada": "nada"} {
		if k := xlsxSharedKey("d", v); k != quiero {
			t.Errorf("la clave de %q es %q, quiero %q", v, k, quiero)
		}
	}
	for _, f := range []filtroDinamicaXML{{Type: "dateNewerThan"}, {Type: "dateBetween"}, {Fld: -1, Type: "dateEqual"}} {
		if l := tramosDeXlsx([]filtroDinamicaXML{f}); l != nil {
			t.Errorf("%+v da %+v", f, l)
		}
	}
}

// TestUnTramoSobreLoQueNoSonFechas: Excel no filtra por fechas una columna que lleva otras cosas,
// así que salen ocultos los elementos de fuera.
func TestUnTramoSobreLoQueNoSonFechas(t *testing.T) {
	t.Parallel()
	libro := strings.Replace(libroConEscalas, `"A4":"46340"`, `"A4":"pendiente"`, 1)
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", libro))
	if err != nil {
		t.Fatal(err)
	}
	tabla := zipParts(t, data)["xl/pivotTables/pivotTable1.xml"]
	if strings.Contains(tabla, "<filters") || !strings.Contains(tabla, `<item x="0"/><item x="1"/><item x="2" h="1"/><item x="3" h="1"/>`) {
		t.Errorf("la dinámica no oculta lo de fuera del tramo:\n%s", tabla)
	}
}
