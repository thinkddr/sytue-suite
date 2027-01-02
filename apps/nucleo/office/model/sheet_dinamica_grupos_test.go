// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// libroAgrupado tiene una dinámica por años y meses de una misma columna y por intervalos de
// otra, con ocultos de cada clase, un campo repetido y una segmentación de los años.
const libroAgrupado = `{"active":0,"sheets":[{"name":"Ventas","cells":{` +
	`"A1":"Fecha","B1":"Edad","C1":"Importe",` +
	`"A2":"45976","B2":"7","C2":"10","A3":"46032","B3":"15","C3":"20","A4":"46056.5","B4":"28","C4":"30","A5":"46204","B5":"41","C5":"40"},` +
	`"formats":{"A2":{"id":"date"},"A3":{"id":"date"},"A4":{"id":"date"},"A5":{"id":"date"}},` +
	`"pivots":[{"name":"Tabla1","source":"A1:C5","anchor":"E1","range":"E1:J12",` +
	`"rows":[{"field":0,"date":"years","hidden":["y2025"]},{"field":0,"date":"months","order":"desc","hidden":["m7"]}],` +
	`"cols":[{"field":1,"bin":{"start":10,"end":40,"step":10},"hidden":["<","b2"]}],` +
	`"values":[{"field":2,"fn":"sum"}]}],` +
	`"slicers":[{"id":"s1","col":0,"pivot":"Tabla1"}]}]}`

// agrupadas son las dinámicas de un modelo importado, sin lo que solo dice la extensión.
func agrupadas(t *testing.T, modelo string) pivotSpec {
	t.Helper()
	b, _ := json.Marshal(dinamicasDe(t, modelo))
	var ps []pivotSpec
	if err := json.Unmarshal(b, &ps); err != nil || len(ps) != 1 {
		t.Fatalf("vuelven %d dinámicas (%v): %s", len(ps), err, b)
	}
	ps[0].raw = nil
	return ps[0]
}

func TestLasAgrupacionesVanAExcelYVuelven(t *testing.T) {
	t.Parallel()
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", libroAgrupado))
	if err != nil {
		t.Fatal(err)
	}
	partes := zipParts(t, data)
	guardarMuestra(t, "dinamica-agrupada.xlsx", data)
	for parte, trozos := range map[string][]string{
		"xl/pivotCache/pivotCacheDefinition1.xml": {
			`<cacheFields count="4">`,
			`<cacheField name="Fecha" numFmtId="14"><sharedItems containsSemiMixedTypes="0"`,
			`<fieldGroup par="3" base="0"><rangePr groupBy="months" startDate="2025-11-15T00:00:00" endDate="2026-07-02T00:00:00"/><groupItems count="14"><s v="&lt;15/11/2025"/><s v="ene"/>`,
			`<fieldGroup base="1"><rangePr autoStart="0" autoEnd="0" startNum="10" endNum="40" groupInterval="10"/><groupItems count="5"><s v="&lt;10"/><s v="10-19"/><s v="20-29"/><s v="30-40"/><s v="&gt;40"/></groupItems>`,
			`<cacheField name="Años" numFmtId="0" databaseField="0"><fieldGroup base="0"><rangePr groupBy="years" startDate="2025-11-15T00:00:00" endDate="2026-07-02T00:00:00"/><groupItems count="4"><s v="&lt;15/11/2025"/><s v="2025"/><s v="2026"/><s v="&gt;02/07/2026"/></groupItems>`,
		},
		"xl/pivotTables/pivotTable1.xml": {
			`<pivotFields count="4">`, `<rowFields count="2"><field x="3"/><field x="0"/></rowFields>`, `<colFields count="1"><field x="1"/></colFields>`,
			`axis="axisRow" sortType="descending"><items count="15"><item x="0"/>`, `<item x="7" h="1"/>`,
			`axis="axisCol" sortType="ascending"><items count="6"><item x="0" h="1"/><item x="1"/><item x="2"/><item x="3" h="1"/>`,
		},
		"xl/slicerCaches/slicerCache1.xml": {`sourceName="Años"`, `<i x="0" s="1" nd="1"/><i x="1"/><i x="2" s="1"/><i x="3" s="1" nd="1"/>`},
	} {
		for _, q := range trozos {
			if !strings.Contains(partes[parte], q) {
				t.Errorf("%s no lleva %s:\n%s", parte, q, partes[parte])
			}
		}
	}

	// Sin la extensión de Sytue, como si la hubiera escrito Excel.
	files, err := readZip(data)
	if err != nil {
		t.Fatal(err)
	}
	sin := map[string]string{}
	for k, v := range files {
		sin[k] = string(v)
	}
	sin["xl/pivotTables/pivotTable1.xml"] = regexp.MustCompile(`<extLst>.*</extLst>`).ReplaceAllString(sin["xl/pivotTables/pivotTable1.xml"], "")
	otro, err := zipPackage(sin)
	if err != nil {
		t.Fatal(err)
	}
	_, modelo, err := importXlsx(otro, nil)
	if err != nil {
		t.Fatal(err)
	}
	comprobarAgrupada(t, agrupadas(t, modelo))
}

func TestLasAgrupacionesVanAOdsYVuelven(t *testing.T) {
	t.Parallel()
	data, _, _, err := exportODF(KindSpreadsheet, "Ventas", stateWithContent(t, "doc:sheet", libroAgrupado), nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := readZip(data)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(files["content.xml"])
	for _, q := range []string{
		`table:source-field-name="Años" table:orientation="row"`,
		`<table:data-pilot-groups table:source-field-name="Fecha" table:date-start="auto" table:date-end="auto" table:step="1" table:grouped-by="years"/>`,
		`<table:data-pilot-groups table:date-start="auto" table:date-end="auto" table:step="1" table:grouped-by="months"/>`,
		`<table:data-pilot-groups table:start="10" table:end="40" table:step="10"/>`,
		`table:order="descending"`,
	} {
		if !strings.Contains(doc, q) {
			t.Errorf("content.xml no lleva %s", q)
		}
	}
	sin := map[string]string{}
	for k, v := range files {
		sin[k] = string(v)
	}
	sin["content.xml"] = regexp.MustCompile(` sy:pivot="[^"]*"`).ReplaceAllString(doc, "")
	otro, err := zipPackage(sin)
	if err != nil {
		t.Fatal(err)
	}
	_, modelo, err := importOds(otro, nil)
	if err != nil {
		t.Fatal(err)
	}
	comprobarAgrupada(t, agrupadas(t, modelo))
}

func comprobarAgrupada(t *testing.T, p pivotSpec) {
	t.Helper()
	filas := []pivotFieldSpec{{Field: 0, Date: "years", Hidden: []string{"y2025"}}, {Field: 0, Date: "months", Order: "desc", Hidden: []string{"m7"}}}
	columnas := []pivotFieldSpec{{Field: 1, Bin: &pivotBin{Start: 10, End: 40, Step: 10}, Hidden: []string{"<", "b2"}}}
	if !reflect.DeepEqual(p.Rows, filas) || !reflect.DeepEqual(p.Cols, columnas) || len(p.Values) != 1 || p.Values[0].Field != 2 {
		b, _ := json.Marshal(p)
		t.Errorf("vuelve distinta: %s", b)
	}
}
