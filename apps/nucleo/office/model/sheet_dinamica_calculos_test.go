// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// libroCalculado tiene una dinámica con las zonas en grupos hechos a mano, dos filtros por rótulo,
// y tres campos calculados, uno de ellos sin sentido.
const libroCalculado = `{"active":0,"sheets":[{"name":"Ventas","cells":{` +
	`"A1":"Zona","B1":"Precio total","C1":"Q1","D1":"Año",` +
	`"A2":"Norte","B2":"10","C2":"2","D2":"2025","A3":"Sur","B3":"20","C3":"4","D3":"2026",` +
	`"A4":"Este","B4":"30","C4":"5","D4":"2025","A5":"Oeste","B5":"40","C5":"8","D5":"2026"},` +
	`"pivots":[{"name":"Tabla1","source":"A1:D5","anchor":"F1","range":"F1:K12",` +
	`"rows":[{"field":0,"groups":[{"name":"Costa","items":["Norte","Este"]}],"hidden":["Oeste"],"by":2},{"field":0,"text":{"op":"notContains","v":"a*b"}}],` +
	`"cols":[{"field":3,"text":{"op":"begins","v":"20"}}],` +
	`"values":[{"field":0,"fn":"sum","formula":"='Precio total'/Nada","name":"Mal"},` +
	`{"field":1,"fn":"sum","show":"diff","base":{"field":0,"group":true,"item":"g:Costa"}},` +
	`{"field":0,"fn":"sum","formula":"=IFS('Precio total'>10,'Precio total'/Q1)","name":"Medio"},` +
	`{"field":0,"fn":"sum","formula":"='Precio total'*0.21"}]}]}]}`

// sinExtension rehace un paquete quitando de una parte lo que solo entiende Sytue.
func sinExtension(t *testing.T, data []byte, parte, quitar string) []byte {
	t.Helper()
	files, err := readZip(data)
	if err != nil {
		t.Fatal(err)
	}
	sin := map[string]string{}
	for k, v := range files {
		sin[k] = string(v)
	}
	sin[parte] = regexp.MustCompile(quitar).ReplaceAllString(sin[parte], "")
	otro, err := zipPackage(sin)
	if err != nil {
		t.Fatal(err)
	}
	return otro
}

// quiereJSON compara la definición con la que se espera.
func quiereJSON(t *testing.T, p pivotSpec, quiero string) {
	t.Helper()
	b, _ := json.Marshal(p)
	var a, q any
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(quiero), &q); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, q) {
		t.Errorf("vuelve distinta:\n%s\nen vez de\n%s", b, quiero)
	}
}

func TestLosCalculosYLosGruposAManoVanAExcelYVuelven(t *testing.T) {
	t.Parallel()
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", libroCalculado))
	if err != nil {
		t.Fatal(err)
	}
	partes := zipParts(t, data)
	guardarMuestra(t, "dinamica-calculada.xlsx", data)
	for parte, trozos := range map[string][]string{
		"xl/pivotCache/pivotCacheDefinition1.xml": {
			`<cacheFields count="7">`,
			`<s v="Norte"/><s v="Sur"/><s v="Este"/><s v="Oeste"/></sharedItems><fieldGroup par="4"/></cacheField>`,
			`<cacheField name="Zona2" numFmtId="0" databaseField="0"><fieldGroup base="0"><discretePr count="4"><x v="0"/><x v="1"/><x v="0"/><x v="2"/></discretePr>` +
				`<groupItems count="3"><s v="Costa"/><s v="Sur"/><s v="Oeste"/></groupItems></fieldGroup></cacheField>`,
			`<cacheField name="Medio" numFmtId="0" formula="_xlfn.IFS(&apos;Precio total&apos;&gt;10,&apos;Precio total&apos;/&apos;Q1&apos;)" databaseField="0"/>`,
			`<cacheField name="Campo" numFmtId="0" formula="&apos;Precio total&apos;*0.21" databaseField="0"/>`,
		},
		"xl/pivotTables/pivotTable1.xml": {
			`multipleFieldFilters="0"`,
			`<rowFields count="2"><field x="4"/><field x="0"/></rowFields>`,
			`<items count="4"><item x="0"/><item x="1"/><item x="2" h="1"/><item t="default"/></items>`,
			`<pivotField compact="0" outline="0" showAll="0" dataField="1" dragToRow="0" dragToCol="0" dragToPage="0" defaultSubtotal="0"/>`,
			`<dataFields count="3"><dataField name="Precio total " fld="1" showDataAs="difference" baseField="4" baseItem="0"/><dataField name="Medio " fld="5"`,
			`<dataField name="Campo " fld="6"`,
			`<filter fld="0" type="captionNotContains" stringValue1="a~*b" evalOrder="-1" id="1"><autoFilter ref="A1"><filterColumn colId="0"><customFilters><customFilter operator="notEqual" val="*a~*b*"/></customFilters>`,
			`<filter fld="3" type="captionBeginsWith" stringValue1="20" evalOrder="-1" id="2"><autoFilter ref="A1"><filterColumn colId="0"><customFilters><customFilter val="20*"/></customFilters>`,
		},
	} {
		for _, q := range trozos {
			if !strings.Contains(partes[parte], q) {
				t.Errorf("%s no lleva %s:\n%s", parte, q, partes[parte])
			}
		}
	}

	_, modelo, err := importXlsx(sinExtension(t, data, "xl/pivotTables/pivotTable1.xml", `<extLst>.*</extLst>`), nil)
	if err != nil {
		t.Fatal(err)
	}
	quiereJSON(t, agrupadas(t, modelo), `{"name":"Tabla1","source":"A1:D5","anchor":"F1","range":"F1:K12",`+
		`"rows":[{"field":0,"groups":[{"name":"Costa","items":["Norte","Este"]}],"hidden":["Oeste"],"by":1},{"field":0,"text":{"op":"notContains","v":"a*b"}}],`+
		`"cols":[{"field":3,"text":{"op":"begins","v":"20"}}],`+
		`"values":[{"field":1,"fn":"sum","show":"diff","base":{"field":0,"group":true,"item":"g:Costa"}},`+
		`{"field":0,"fn":"sum","formula":"=IFS('Precio total'>10,'Precio total'/Q1)","name":"Medio"},`+
		`{"field":0,"fn":"sum","formula":"='Precio total'*0.21","name":"Campo"}]}`)
}

func TestLosGruposAManoVanAOdsYVuelven(t *testing.T) {
	t.Parallel()
	data, _, _, err := exportODF(KindSpreadsheet, "Ventas", stateWithContent(t, "doc:sheet", libroCalculado), nil)
	if err != nil {
		t.Fatal(err)
	}
	doc := zipParts(t, data)["content.xml"]
	for _, q := range []string{
		`table:source-field-name="Zona2" table:orientation="row"`,
		`<table:data-pilot-groups table:source-field-name="Zona"><table:data-pilot-group table:name="Costa"><table:data-pilot-group-member table:name="Norte"/>` +
			`<table:data-pilot-group-member table:name="Este"/></table:data-pilot-group></table:data-pilot-groups>`,
		`table:member-type="named" table:member-name="Costa"`,
	} {
		if !strings.Contains(doc, q) {
			t.Errorf("content.xml no lleva %s", q)
		}
	}
	if n := strings.Count(doc, `table:orientation="data"`); n != 1 {
		t.Errorf("salen %d valores: Calc no tiene campos calculados", n)
	}
	_, modelo, err := importOds(sinExtension(t, data, "content.xml", ` sy:pivot="[^"]*"`), nil)
	if err != nil {
		t.Fatal(err)
	}
	// Lo que no tiene Calc no vuelve: ni los calculados ni el orden por uno de ellos.
	quiereJSON(t, agrupadas(t, modelo), `{"name":"Tabla1","source":"A1:D5","anchor":"F1","range":"F1:K12",`+
		`"rows":[{"field":0,"groups":[{"name":"Costa","items":["Norte","Este"]}],"hidden":["Oeste"]},{"field":0}],"cols":[{"field":3}],`+
		`"values":[{"field":1,"fn":"sum","show":"diff","base":{"field":0,"group":true,"item":"g:Costa"}}]}`)
}

// TestUnFiltroPorRotuloSonOcultosEnCalc: los elementos que no pasan el filtro van como ocultos, con
// los grupos por su nombre; las fechas se dejan.
func TestUnFiltroPorRotuloSonOcultosEnCalc(t *testing.T) {
	t.Parallel()
	texto := func(l ...string) (out []pivotItem) {
		for _, s := range l {
			out = append(out, pivotItem{text: s})
		}
		return out
	}
	cols := [][]pivotItem{texto("Norte", "Sur", "Este", "Sur"), {{isNum: true, num: 46000, fecha: true}}}
	filtro := &analisis.FiltroDeRotulo{Op: "ends", V: "TE"}
	p := pivotSpec{
		Rows: []pivotFieldSpec{{Field: 0, Text: filtro, Hidden: []string{"Este"}}, {Field: 1, Text: filtro}},
		Cols: []pivotFieldSpec{{Field: 0, Text: filtro, Groups: []analisis.GrupoDinamica{{Name: "Costa", Items: []string{"Norte", "Sur"}}}}},
	}
	q := p.rotulosOcultos(cols)
	if !reflect.DeepEqual(q.Rows[0].Hidden, []string{"Este", "Sur"}) || q.Rows[1].Hidden != nil || !reflect.DeepEqual(q.Cols[0].Hidden, []string{"g:Costa"}) {
		t.Errorf("ocultan %q, %q y %q", q.Rows[0].Hidden, q.Rows[1].Hidden, q.Cols[0].Hidden)
	}
	if len(p.Rows[0].Hidden) != 1 {
		t.Error("toca la definición del libro")
	}
}

// deExcel es la dinámica de un .xlsx cuya caché y cuya tabla son esas.
func deExcel(t *testing.T, campos, tabla string) pivotSpec {
	t.Helper()
	data, err := buildXlsx(stateWithContent(t, "doc:sheet", libroAgrupado))
	if err != nil {
		t.Fatal(err)
	}
	partes := zipParts(t, data)
	cache := "xl/pivotCache/pivotCacheDefinition1.xml"
	i, j := strings.Index(partes[cache], "<cacheFields"), strings.Index(partes[cache], "</cacheFields>")
	partes[cache] = partes[cache][:i] + "<cacheFields>" + campos + partes[cache][j:]
	partes["xl/pivotTables/pivotTable1.xml"] = `<pivotTableDefinition xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" name="T" cacheId="1"><location ref="E1:F3"/>` +
		tabla + `</pivotTableDefinition>`
	otro, err := zipPackage(partes)
	if err != nil {
		t.Fatal(err)
	}
	_, modelo, err := importXlsx(otro, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := agrupadas(t, modelo)
	p.Source, p.Anchor, p.Range = "", "", ""
	return p
}

// TestUnaDinamicaDeExcelConCalculosYGrupos: un campo calculado que cita a otro lo lleva dentro, un
// grupo de grupos junta sus elementos con el nombre que le dieron, y lo que no se entiende se deja
// fuera sin descolocar los demás campos.
func TestUnaDinamicaDeExcelConCalculosYGrupos(t *testing.T) {
	t.Parallel()
	p := deExcel(t, `<cacheField name="Zona"><sharedItems><s v="N"/><s v="S"/><s v="E"/><s v="O"/></sharedItems><fieldGroup par="1"/></cacheField>`+
		`<cacheField name="Zona2" databaseField="0"><fieldGroup par="2" base="0"><discretePr count="4"><x v="0"/><x v="0"/><x v="1"/><x v="2"/></discretePr>`+
		`<groupItems count="3"><s v="Grupo1"/><s v="E"/><s v="O"/></groupItems></fieldGroup></cacheField>`+
		`<cacheField name="Zona3" databaseField="0"><fieldGroup base="1"><discretePr count="3"><x v="0"/><x v="0"/><x v="1"/></discretePr>`+
		`<groupItems count="2"><s v="Grupo2"/><s v="O"/></groupItems></fieldGroup></cacheField>`+
		`<cacheField name="Margen" formula="Importe*0.2" databaseField="0"/>`+
		`<cacheField name="Doble" formula="Margen *2+Importe" databaseField="0"/>`+
		`<cacheField name="Vuelta" formula="Vuelta2+1" databaseField="0"/><cacheField name="Vuelta2" formula="Vuelta+1" databaseField="0"/>`+
		`<cacheField name="Importe"><sharedItems/></cacheField>`,
		`<pivotFields count="8"><pivotField/><pivotField/><pivotField axis="axisRow"><items count="2"><item n="Todo" x="0"/><item h="1" x="1"/></items></pivotField></pivotFields>`+
			`<rowFields count="2"><field x="2"/><field x="0"/></rowFields>`+
			`<dataFields count="3"><dataField name="Suma de Vuelta" fld="5"/><dataField name="Suma de Doble" fld="4"/><dataField name="Suma de Importe" fld="7"/></dataFields>`+
			`<filters count="3"><filter fld="2" type="captionEqual" stringValue1="to*"/><filter fld="0" type="captionBeginsWith" stringValue1="a?b"/><filter fld="0" type="captionGreaterThan" stringValue1="a"/></filters>`)
	quiereJSON(t, p, `{"name":"T","source":"","anchor":"","rows":[`+
		`{"field":0,"groups":[{"name":"Todo","items":["N","S","E"]}],"hidden":["O"],"text":{"op":"begins","v":"to"}},{"field":0}],"cols":[],`+
		`"values":[{"field":0,"fn":"sum","formula":"=(Importe*0.2) *2+Importe","name":"Suma de Doble"},{"field":1,"fn":"sum","name":"Suma de Importe"}],`+
		`"layout":"compact","subtotalsTop":true}`) // lo que Excel no dice es que sí
}

// TestUnaCacheQueCreceNoSeCome: unos campos calculados que se citan muchas veces unos a otros no
// llegan a una fórmula enorme, y un grupo que se cita a sí mismo no cuelga.
func TestUnaCacheQueCreceNoSeCome(t *testing.T) {
	t.Parallel()
	c := xlsxCacheXML{}
	if err := json.Unmarshal([]byte(`{"Fields":[{"Name":"A","Formula":"B`+strings.Repeat("+B", 4000)+`","Database":"0"},{"Name":"B","Formula":"C`+
		strings.Repeat("+C", 4000)+`","Database":"0"},{"Name":"C"}]}`), &c); err != nil {
		t.Fatal(err)
	}
	if got := c.calculos(); len(got) != 1 || len(got[1]) != 8002 {
		t.Errorf("se resuelven %d fórmulas", len(got))
	}
	cero := 0
	c = xlsxCacheXML{}
	if err := json.Unmarshal([]byte(`{"Fields":[{"Name":"A"}]}`), &c); err != nil {
		t.Fatal(err)
	}
	c.Fields[0].Group.Base = &cero
	c.Fields[0].Group.Discretos = append(c.Fields[0].Group.Discretos, struct {
		V int `xml:"v,attr"`
	}{0})
	if _, ok := c.campoDe(0, nil); ok {
		t.Error("un grupo que se cita a sí mismo se da por bueno")
	}
}
