// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// libroDeValores lleva una dinámica con cada clase de «mostrar como» con base, un campo ordenado y
// filtrado por valor, y otro con un filtro por valor de dos cifras.
const libroDeValores = `{"active":0,"sheets":[{"name":"Ventas","cells":{` +
	`"A1":"Zona","B1":"Producto","C1":"Fecha","D1":"Importe",` +
	`"A2":"Norte","B2":"Sillas","C2":"45292","D2":"150","A3":"Norte","B3":"Mesas","C3":"45323","D3":"300",` +
	`"A4":"Sur","B4":"Mesas","C4":"45413","D4":"600","A5":"Sur","B5":"Sillas","C5":"45474","D5":"200",` +
	`"A6":"Este","B6":"Sillas","C6":"45658","D6":"100"},` +
	`"formats":{"C2":{"id":"date"},"C3":{"id":"date"},"C4":{"id":"date"},"C5":{"id":"date"},"C6":{"id":"date"}},` +
	`"pivots":[{"name":"T1","source":"A1:D6","anchor":"G1","range":"G1:X9",` +
	`"rows":[{"field":0,"order":"desc","by":1,"hidden":["Este"],"where":{"by":0,"op":"top","n":2}},{"field":1,"where":{"by":1,"op":"between","n":10,"m":500}}],` +
	`"cols":[{"field":2,"date":"months"},{"field":2,"date":"years"}],` +
	`"values":[{"field":3,"fn":"sum"},{"field":3,"fn":"max","show":"diff","base":{"field":0,"item":"Sur"}},` +
	`{"field":3,"fn":"sum","show":"pctOf","base":{"field":2,"date":"years","to":"next"}},` +
	`{"field":3,"fn":"sum","show":"pctDiff","base":{"field":2,"date":"months","item":"m2"}},` +
	`{"field":3,"fn":"sum","show":"running","base":{"field":1}},` +
	`{"field":3,"fn":"sum","show":"pctParent"},{"field":3,"fn":"sum","show":"rankDesc","base":{"field":0}},` +
	`{"field":3,"fn":"sum","show":"index"}]}]}]}`

// deValores comprueba lo que vuelve sin la extensión de Sytue, como si fuera de otro programa.
func deValores(t *testing.T, modelo, filas, valores string) {
	t.Helper()
	p := agrupadas(t, modelo)
	if b, _ := json.Marshal(p.Rows); string(b) != filas {
		t.Errorf("las filas vuelven\n%s y no\n%s", b, filas)
	}
	if b, _ := json.Marshal(p.Values); string(b) != valores {
		t.Errorf("los valores vuelven\n%s y no\n%s", b, valores)
	}
}

func TestLosValoresDeLaDinamicaVanAExcelYVuelven(t *testing.T) {
	t.Parallel()
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", libroDeValores))
	if err != nil {
		t.Fatal(err)
	}
	partes := zipParts(t, data)
	guardarMuestra(t, "dinamica-valores.xlsx", data)
	const parte = "xl/pivotTables/pivotTable1.xml"
	x14 := func(como string) string {
		return ` baseField="0" baseItem="0"><extLst><ext uri="{E15A36E0-9728-4e99-A89B-3F7291B0FE68}" xmlns:x14="http://schemas.microsoft.com/office/spreadsheetml/2009/9/main"><x14:dataField pivotShowAs="` + como + `"/></ext></extLst></dataField>`
	}
	for _, q := range []string{
		`multipleFieldFilters="1"`,
		`axis="axisRow" sortType="descending" measureFilter="1"><items count="4"><item x="0"/><item x="1"/><item x="2" h="1"/><item t="default"/></items>` +
			`<autoSortScope><pivotArea dataOnly="0" outline="0" fieldPosition="0"><references count="1"><reference field="4294967294" count="1" selected="0"><x v="1"/></reference></references></pivotArea></autoSortScope></pivotField>`,
		`subtotal="max" showDataAs="difference" baseField="0" baseItem="1"/>`, // Sur es el segundo
		`showDataAs="percent" baseField="4" baseItem="1048829"/>`,             // los años son un campo más de la caché
		`showDataAs="percentDiff" baseField="2" baseItem="2"/>`,               // febrero, tras el «<inicio» y enero
		`showDataAs="runTotal" baseField="1" baseItem="0"/>`,
		`showDataAs="index" baseField="0" baseItem="0"/>`,
		x14("percentOfParentRow"), x14("rankDescending"),
		`<filters count="2"><filter fld="0" type="count" iMeasureFld="0" evalOrder="-1" id="1"><autoFilter ref="A1"><filterColumn colId="0"><top10 val="2" filterVal="2"/></filterColumn></autoFilter></filter>` +
			`<filter fld="1" type="valueBetween" iMeasureFld="1" evalOrder="-1" id="2"><autoFilter ref="A1"><filterColumn colId="0"><customFilters and="1"><customFilter operator="greaterThanOrEqual" val="10"/><customFilter operator="lessThanOrEqual" val="500"/></customFilters></filterColumn></autoFilter></filter></filters>`,
	} {
		if !strings.Contains(partes[parte], q) {
			t.Errorf("la tabla no lleva %s:\n%s", q, partes[parte])
		}
	}
	if strings.Contains(partes[parte], `showDataAs="percentOfParent`) {
		t.Error("un «mostrar como» de Excel 2010 va en showDataAs, que no lo admite")
	}
	_, modelo, err := importXlsx(conParte(t, data, parte, regexp.MustCompile(`<ext uri="\{8F4C.*</ext>`), ""), nil)
	if err != nil {
		t.Fatal(err)
	}
	deValores(t, modelo,
		`[{"field":0,"order":"desc","by":1,"hidden":["Este"],"where":{"by":0,"op":"top","n":2}},{"field":1,"where":{"by":1,"op":"between","n":10,"m":500}}]`,
		`[{"field":3,"fn":"sum"},{"field":3,"fn":"max","show":"diff","base":{"field":0,"item":"Sur"}},`+
			`{"field":3,"fn":"sum","show":"pctOf","base":{"field":2,"date":"years","to":"next"}},`+
			`{"field":3,"fn":"sum","show":"pctDiff","base":{"field":2,"date":"months","item":"m2"}},`+
			`{"field":3,"fn":"sum","show":"running","base":{"field":1}},`+
			`{"field":3,"fn":"sum","show":"pctParent"},{"field":3,"fn":"sum","show":"rankDesc","base":{"field":0}},`+
			`{"field":3,"fn":"sum","show":"index"}]`)
}

func TestLosValoresDeLaDinamicaVanAOdsYVuelven(t *testing.T) {
	t.Parallel()
	data, _, _, err := exportODF(KindSpreadsheet, "Ventas", stateWithContent(t, "doc:sheet", libroDeValores), nil)
	if err != nil {
		t.Fatal(err)
	}
	guardarMuestra(t, "dinamica-valores.ods", data)
	doc := zipParts(t, data)["content.xml"]
	for _, q := range []string{
		`<table:data-pilot-display-info table:enabled="true" table:data-field="Importe" table:member-count="2" table:display-member-mode="from-top"/>` +
			`<table:data-pilot-sort-info table:sort-mode="data" table:data-field="Importe" table:order="descending"/></table:data-pilot-level>`,
		`<table:data-pilot-field-reference table:field-name="Zona" table:member-type="named" table:member-name="Sur" table:type="member-difference"/>`,
		`<table:data-pilot-field-reference table:field-name="Años" table:member-type="next" table:type="member-percentage"/>`,
		`<table:data-pilot-field-reference table:field-name="Fecha" table:member-type="named" table:member-name="feb" table:type="member-percentage-difference"/>`,
		`<table:data-pilot-field-reference table:field-name="Producto" table:type="running-total"/>`,
	} {
		if !strings.Contains(doc, q) {
			t.Errorf("content.xml no lleva %s", q)
		}
	}
	_, modelo, err := importOds(conParte(t, data, "content.xml", regexp.MustCompile(` sy:pivot="[^"]*"`), ""), nil)
	if err != nil {
		t.Fatal(err)
	}
	// Calc cita los valores por el nombre de su campo: el orden vuelve por el primero que lo usa.
	deValores(t, modelo,
		`[{"field":0,"order":"desc","by":0,"hidden":["Este"],"where":{"by":0,"op":"top","n":2}},{"field":1}]`,
		`[{"field":3,"fn":"sum"},{"field":3,"fn":"max","show":"diff","base":{"field":0,"item":"Sur"}},`+
			`{"field":3,"fn":"sum","show":"pctOf","base":{"field":2,"date":"years","to":"next"}},`+
			`{"field":3,"fn":"sum","show":"pctDiff","base":{"field":2,"date":"months","item":"m2"}},`+
			`{"field":3,"fn":"sum","show":"running","base":{"field":1}},`+
			`{"field":3,"fn":"sum"},{"field":3,"fn":"sum"},{"field":3,"fn":"sum","show":"index"}]`)
}

// TestCadaFiltroPorValorVaYVuelve: los catorce, por su condición de Excel.
func TestCadaFiltroPorValorVaYVuelve(t *testing.T) {
	t.Parallel()
	ops := slices.AppendSeq(slices.Collect(maps.Keys(filtrosTopXlsx)), maps.Keys(filtrosValorXlsx))
	if len(ops) != 14 {
		t.Fatalf("hay %d filtros y no 14", len(ops))
	}
	for _, op := range ops {
		w := `{"by":0,"op":"` + op + `","n":7.5}`
		if len(filtrosValorXlsx[op]) == 3 {
			w = `{"by":0,"op":"` + op + `","n":7.5,"m":90}`
		}
		libro := regexp.MustCompile(`"where":\{"by":0[^}]*\}`).ReplaceAllString(libroDeValores, `"where":`+w)
		data, err := buildXlsx(stateWithContent(t, "doc:sheet", libro))
		if err != nil {
			t.Fatal(err)
		}
		_, modelo, err := importXlsx(conParte(t, data, "xl/pivotTables/pivotTable1.xml", regexp.MustCompile(`<ext uri="\{8F4C.*</ext>`), ""), nil)
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := json.Marshal(agrupadas(t, modelo).Rows[0].Where); string(b) != w {
			t.Errorf("%s vuelve %s", w, b)
		}
	}
}

// TestLoQueNoExisteNoRompeElFichero: una base fuera de la tabla, un elemento que ya no está, y un
// orden y un filtro por un valor que se cae con su columna salen sin citar nada que no exista.
func TestLoQueNoExisteNoRompeElFichero(t *testing.T) {
	t.Parallel()
	libro := strings.NewReplacer(
		`"base":{"field":0,"item":"Sur"}`, `"base":{"field":0,"item":"Oeste"}`,
		`"base":{"field":1}`, `"base":{"field":3}`,
		`"values":[{"field":3,"fn":"sum"},`, `"values":[{"field":9,"fn":"sum"},`,
	).Replace(libroDeValores)
	s := stateWithContent(t, "doc:sheet", libro)
	data, err := buildXlsx(s)
	if err != nil {
		t.Fatal(err)
	}
	tabla := zipParts(t, data)["xl/pivotTables/pivotTable1.xml"]
	for _, q := range []string{
		`<dataFields count="7"><dataField name="Importe " fld="3" subtotal="max" baseField="0" baseItem="0"/>`,
		`<x v="0"/></reference>`,             // el orden iba por el segundo valor, que ahora es el primero
		`<filters count="1"><filter fld="1"`, // el «2 superiores» iba por el que se cae
	} {
		if !strings.Contains(tabla, q) {
			t.Errorf("la tabla no lleva %s:\n%s", q, tabla)
		}
	}
	if strings.Contains(tabla, `runTotal`) || strings.Contains(tabla, `baseItem="-1"`) {
		t.Errorf("cita una base que no está:\n%s", tabla)
	}
	if _, _, _, err := exportODF(KindSpreadsheet, "Ventas", s, nil); err != nil {
		t.Error(err)
	}
}
