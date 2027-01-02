// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// libroDisenado tiene una dinámica en esquema con todo lo del diseño, dos elementos calculados —uno
// cita al otro— y un filtro por fecha.
const libroDisenado = `{"active":0,"sheets":[{"name":"Ventas","cells":{` +
	`"A1":"Zona","B1":"Día","C1":"Importe","A2":"Norte","B2":"46023","C2":"10","A3":"La sur","B3":"46054","C3":"30",` +
	`"A4":"Norte","B4":"46082","C4":"5","A5":"2024","B5":"46054","C5":"20"},` +
	`"formats":{"B2":{"id":"date"},"B3":{"id":"date"},"B4":{"id":"date"},"B5":{"id":"date"}},` +
	`"pivots":[{"name":"Tabla1","source":"A1:C5","anchor":"F1","range":"F1:H12",` +
	`"rows":[{"field":0,"hidden":["c:Mitad"],"calc":[{"name":"Neto","formula":"=Norte-'La sur'"},{"name":"Mitad","formula":"=IFS(Neto>0,'2024',TRUE,Neto*0.5)"}]},` +
	`{"field":1,"when":{"op":"notBetween","a":46030,"b":46040}}],"cols":[],"values":[{"field":2,"fn":"sum"}],` +
	`DISENO}]}]}`

func TestElDisenoDeUnaDinamicaVaAExcelYVuelve(t *testing.T) {
	t.Parallel()
	const diseno = `"layout":"outline","repeat":true,"blank":true,"style":"green","bandRows":true`
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", strings.Replace(libroDisenado, "DISENO", diseno, 1)))
	if err != nil {
		t.Fatal(err)
	}
	partes := zipParts(t, data)
	guardarMuestra(t, "dinamica-disenada.xlsx", data)
	for parte, trozos := range map[string][]string{
		"xl/pivotCache/pivotCacheDefinition1.xml": {
			` containsMixedTypes="1" count="5"><s v="Norte"/><s v="La sur"/><n v="2024"/><s v="Neto" f="1"/><s v="Mitad" f="1"/></sharedItems>`,
			`<d v="2026-01-01T00:00:00"/>`,
			`</cacheFields><calculatedItems count="2"><calculatedItem formula="Zona[Norte]-Zona[&apos;La sur&apos;]"><pivotArea cacheIndex="1" outline="0" fieldPosition="0">` +
				`<references count="1"><reference field="0" count="1"><x v="3"/></reference></references></pivotArea></calculatedItem>`,
			`formula="_xlfn.IFS(Zona[Neto]&gt;0,Zona[&apos;2024&apos;],TRUE,Zona[Neto]*0.5)"`,
		},
		"xl/pivotTables/pivotTable1.xml": {
			`indent="0" compact="0" compactData="0" outline="1"`, `firstDataCol="2"`,
			`<pivotField compact="0" subtotalTop="0" insertBlankRow="1" showAll="0" axis="axisRow" sortType="ascending">` +
				`<items count="6"><item x="0"/><item x="1"/><item x="2"/><item x="3" f="1"/><item x="4" h="1" f="1"/><item t="default"/></items>` +
				`<extLst><ext uri="{2946ED86-A175-432a-8AC1-64E0C546D7DE}" xmlns:x14="http://schemas.microsoft.com/office/spreadsheetml/2009/9/main"><x14:pivotField fillDownLabels="1"/></ext></extLst></pivotField>`,
			`<pivotField compact="0" showAll="0" dataField="1"/>`,
			`<pivotTableStyleInfo name="PivotStyleMedium7" showRowHeaders="1" showColHeaders="1" showRowStripes="1" showColStripes="0" showLastColumn="1"/>`,
			`<filter fld="1" type="dateNotBetween" name="Día" evalOrder="-1" id="1"><autoFilter ref="A1"><filterColumn colId="0"><customFilters>` +
				`<customFilter operator="lessThan" val="46030"/><customFilter operator="greaterThan" val="46040"/></customFilters>`,
		},
	} {
		for _, q := range trozos {
			if !strings.Contains(partes[parte], q) {
				t.Errorf("%s no lleva %s:\n%s", parte, q, partes[parte])
			}
		}
	}
	vuelve := func(data []byte) pivotSpec {
		t.Helper()
		_, modelo, err := importXlsx(sinExtension(t, data, "xl/pivotTables/pivotTable1.xml", `<ext uri="\{8F4C.*?</ext>`), nil)
		if err != nil {
			t.Fatal(err)
		}
		return agrupadas(t, modelo)
	}
	quiero := libroDisenado[strings.Index(libroDisenado, `{"name":"Tabla1"`) : len(libroDisenado)-len(`]}]}`)]
	quiereJSON(t, vuelve(data), strings.Replace(quiero, "DISENO", diseno, 1))

	// Las otras formas: la compacta es la de por defecto de Excel.
	for _, d := range []string{`"layout":"compact","subtotalsTop":true`, `"layout":"compact","bandCols":true,"style":"plain"`, `"blank":true,"repeat":true`} {
		data, err := buildXlsx(stateWithContent(t, "doc:sheet", strings.Replace(libroDisenado, "DISENO", d, 1)))
		if err != nil {
			t.Fatal(err)
		}
		quiereJSON(t, vuelve(data), strings.Replace(quiero, "DISENO", d, 1))
	}
}

// TestLosElementosCalculadosQueExcelNoAdmite no salen en las partes de Excel, que no abriría el
// fichero; la definición de Sytue los lleva.
func TestLosElementosCalculadosQueExcelNoAdmite(t *testing.T) {
	t.Parallel()
	base := strings.Replace(libroDisenado, "DISENO", `"blank":true`, 1)
	for _, x := range [][2]string{
		{`"fn":"sum"}`, `"fn":"avg"}`},
		{`"fn":"sum"}`, `"fn":"sum"},{"field":2,"fn":"max"}`},
		{`"cols":[]`, `"cols":[{"field":2}]`},
		{`"cols":[]`, `"cols":[{"field":0,"groups":[{"name":"G","items":["Norte"]}]}]`},
	} {
		data, err := buildXlsx(stateWithContent(t, "doc:sheet", strings.Replace(base, x[0], x[1], 1)))
		if err != nil {
			t.Fatal(err)
		}
		partes := zipParts(t, data)
		if c := partes["xl/pivotCache/pivotCacheDefinition1.xml"]; strings.Contains(c, "calculatedItem") || strings.Contains(c, `f="1"`) {
			t.Errorf("con %s salen los elementos calculados", x[1])
		}
		if !strings.Contains(partes["xl/pivotTables/pivotTable1.xml"], "La sur") {
			t.Errorf("con %s la definición no los lleva", x[1])
		}
	}
}

// TestLosFiltrosPorFechaDeExcel: los de calendario y los de un día, con lo que cuenta cada uno; «entre»
// es del campo si no lo cita una escala de tiempo.
func TestLosFiltrosPorFechaDeExcel(t *testing.T) {
	t.Parallel()
	campos := `<cacheField name="Día"><sharedItems><d v="2026-01-01T00:00:00"/></sharedItems></cacheField><cacheField name="Importe"><sharedItems/></cacheField>`
	for filtro, quiero := range map[string]analisis.FiltroDeFechas{
		`type="lastMonth"><autoFilter ref="A1"><filterColumn colId="0"><dynamicFilter type="lastMonth" val="46054" maxVal="46082"/>`:                       {Op: "lastMonth"},
		`type="yearToDate"><autoFilter ref="A1"><filterColumn colId="0">`:                                                                                  {Op: "yearToDate"},
		`type="dateOlderThan"><autoFilter ref="A1"><filterColumn colId="0"><customFilters><customFilter operator="lessThan" val="46030"/></customFilters>`: {Op: "before", A: 46030},
		`type="dateEqual"><autoFilter ref="A1"><filterColumn colId="0"><customFilters><customFilter val="46030"/></customFilters>`:                         {Op: "on", A: 46030},
		`type="dateBetween"><autoFilter ref="A1"><filterColumn colId="0"><customFilters and="1"><customFilter operator="lessThanOrEqual" val="46030"/>` +
			`<customFilter operator="greaterThanOrEqual" val="46023"/></customFilters>`: {Op: "between", A: 46023, B: 46030},
	} {
		p := deExcel(t, campos, `<pivotFields count="2"><pivotField axis="axisRow"/><pivotField/></pivotFields><rowFields count="1"><field x="0"/></rowFields>`+
			`<filters count="1"><filter fld="0" evalOrder="-1" id="1" `+filtro+`</filterColumn></autoFilter></filter></filters>`)
		if p.DateFilters != nil || len(p.Rows) != 1 || !reflect.DeepEqual(p.Rows[0].When, &quiero) {
			t.Errorf("%s se lee %+v", filtro, p.Rows)
		}
	}
	hoy := aspecto.SerialDeHoy()
	a, b := analisis.TramoDePeriodo("thisYear", hoy)
	attrs, x := fechaDeFiltroXlsx(analisis.FiltroDeFechas{Op: "thisYear"}, "Día")
	if attrs != ` type="thisYear" name="Día"` || x != `<dynamicFilter type="thisYear" val="`+strconv.Itoa(a)+`" maxVal="`+strconv.Itoa(b+1)+`"/>` {
		t.Errorf("«este año» sale%s %s", attrs, x)
	}
}

// TestUnFiltroPorFechaQueExcelNoDice pasa a elementos ocultos: el de una columna con otras cosas y el
// segundo de un campo.
func TestUnFiltroPorFechaQueExcelNoDice(t *testing.T) {
	t.Parallel()
	cols := [][]pivotItem{
		{{isNum: true, num: 46023, fecha: true}, {isNum: true, num: 46054, fecha: true}},
		{{isNum: true, num: 46023, fecha: true}, {text: "luego"}},
	}
	w := &analisis.FiltroDeFechas{Op: "after", A: 46030}
	p := pivotSpec{Rows: []pivotFieldSpec{{Field: 0, When: w}, {Field: 1, When: w}}, Cols: []pivotFieldSpec{{Field: 0, When: w, Date: "years"}}}
	q := p.conFechas(cols)
	if q.Rows[0].When == nil || q.Rows[0].Hidden != nil || q.Rows[1].When != nil || !reflect.DeepEqual(q.Rows[1].Hidden, []string{"46023", "luego"}) || q.Cols[0].When != nil {
		t.Errorf("queda %+v, %+v y %+v", q.Rows[0], q.Rows[1], q.Cols[0])
	}
	if p.Rows[1].When == nil {
		t.Error("toca la definición del libro")
	}
}

func TestLosEstilosDeDinamicaDeExcel(t *testing.T) {
	t.Parallel()
	for nombre, quiero := range map[string]string{
		"": "", "PivotStyleLight16": "", "MiEstilo": "", "PivotStyleLight1": "plain", "PivotStyleLight8": "plain", "PivotStyleLight17": "amber",
		"PivotStyleMedium1": "slate", "PivotStyleMedium9": "blue", "PivotStyleDark28": "green", "PivotStyleMedium0": "",
	} {
		if e := estiloDinamicaDeXlsx(nombre); e != quiero {
			t.Errorf("%q es %q y no %q", nombre, e, quiero)
		}
	}
	for id, n := range estiloDinamicaXlsx {
		if estiloDinamicaDeXlsx(n) != id {
			t.Errorf("%q no vuelve de %s", id, n)
		}
	}
}

func TestElDisenoDeUnaDinamicaVaAOdsYVuelve(t *testing.T) {
	t.Parallel()
	const diseno = `"layout":"outline","subtotalsTop":true,"repeat":true,"blank":true`
	data, _, _, err := exportODF(KindSpreadsheet, "Ventas", stateWithContent(t, "doc:sheet", strings.Replace(libroDisenado, "DISENO", diseno, 1)), nil)
	if err != nil {
		t.Fatal(err)
	}
	doc := zipParts(t, data)["content.xml"]
	for _, q := range []string{
		`calcext:repeat-item-labels="true"`,
		`<table:data-pilot-layout-info table:layout-mode="outline-subtotals-top" table:add-empty-lines="true"/></table:data-pilot-level>`,
		`<table:filter><table:filter-and><table:filter-or><table:filter-condition table:field-number="1" table:value="46030" table:operator="&lt;" table:data-type="number"/>` +
			`<table:filter-condition table:field-number="1" table:value="46041" table:operator="&gt;=" table:data-type="number"/></table:filter-or></table:filter-and></table:filter>`,
	} {
		if !strings.Contains(doc, q) {
			t.Errorf("content.xml no lleva %s", q)
		}
	}
	_, modelo, err := importOds(sinExtension(t, data, "content.xml", ` sy:pivot="[^"]*"`), nil)
	if err != nil {
		t.Fatal(err)
	}
	// Calc no tiene elementos calculados, y el filtro por fecha se queda en su origen.
	quiereJSON(t, agrupadas(t, modelo), `{"name":"Tabla1","source":"A1:C5","anchor":"F1","range":"F1:H12",`+
		`"rows":[{"field":0},{"field":1}],"cols":[],"values":[{"field":2,"fn":"sum"}],`+diseno+`}`)
}
