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

const libroConAnalisis = `{"kind":"sheet","active":0,"sheets":[{"name":"Datos","rows":12,"cols":8,
"cells":{"A1":"Mes","B1":"Ventas","C1":"Costes","A2":"1","B2":"10","C2":"4","A3":"2","B3":"100","C3":"9","A4":"3","B4":"1000","C4":"30","A5":"4","B5":"400","C5":"12"},
"charts":[
	{"id":"0f3c6a1e-2b4d-4c8e-9a1f-5d6e7f8091a2","type":"bar","range":"A1:C5","x":480,"y":24,"stacked":true,"percent":true},
	{"id":"1a2b3c4d-5e6f-4a1b-8c2d-3e4f5a6b7c8d","type":"line","range":"A1:C5","x":480,"y":260,"min":1,"max":5000,"log":true,"trend":"poly","trendOrder":3,"trendEq":true},
	{"id":"2b3c4d5e-6f7a-4b2c-9d3e-4f5a6b7c8d9e","type":"scatter","range":"A1:C5","x":900,"y":24,"min":-5.5,"trend":"log","errors":"fixed","errorValue":12.5},
	{"id":"3c4d5e6f-7a8b-4c2d-9e3f-4a5b6c7d8e9f","type":"bar","range":"A1:C5","x":900,"y":260,"trend":"power","trendEq":true,"errors":"percent"},
	{"id":"4d5e6f7a-8b9c-4d2e-9f3a-4b5c6d7e8f9a","type":"hbar","range":"A1:C5","x":480,"y":500,"max":2000,"trend":"avg","trendPeriod":3,"errors":"stdev","errorValue":2},
	{"id":"5e6f7a8b-9c0d-4e2f-9a3b-4c5d6e7f8a9b","type":"area","range":"A1:C5","x":900,"y":500,"stacked":true,"percent":true},
	{"id":"6f7a8b9c-0d1e-4f2a-9b3c-4d5e6f7a8b9c","type":"combo","range":"A1:C5","x":1300,"y":24,"lineSeries":[1],"secondaryAxis":[1],"min":0,"max":1500,"errors":"stderr","blanks":"span"},
	{"id":"7a8b9c0d-1e2f-4a3b-8c4d-5e6f7a8b9c0d","type":"line","range":"A1:C5","x":1300,"y":260,"blanks":"gap"},
	{"id":"8b9c0d1e-2f3a-4b4c-9d5e-6f7a8b9c0d1e","type":"combo","range":"A1:C5","x":40,"y":500,"lineSeries":[1],"secondaryAxis":[1],"secMin":1,"secMax":100,"secLog":true},
	{"id":"9c0d1e2f-3a4b-4c5d-8e6f-7a8b9c0d1e2f","type":"line","range":"A1:C5","x":40,"y":760,"trend":"linear","trendForward":2.5,"trendBackward":0.5,"errors":"custom","errorPlus":"D2:E5","errorMinus":"F2"},
	{"id":"0d1e2f3a-4b5c-4d6e-9f7a-8b9c0d1e2f3a","type":"scatter","range":"A1:C5","x":480,"y":760,"trend":"exp","trendForward":3,"errors":"stderr","errorsX":"custom","errorXPlus":"D2:D5"},
	{"id":"1e2f3a4b-5c6d-4e7f-8a8b-9c0d1e2f3a4b","type":"scatter","range":"A1:C5","x":900,"y":760,"errorsX":"fixed","errorXValue":0.25},
	{"id":"2f3a4b5c-6d7e-4f8a-9b9c-0d1e2f3a4b5c","type":"bar","range":"A1:C3","x":1300,"y":760,"byRow":true,"errors":"custom","errorMinus":"D2:E3"},
	{"id":"3a4b5c6d-7e8f-4a9b-8c0d-1e2f3a4b5c6d","type":"line","range":"A1:C5","x":40,"y":1000,"seriesAnalysis":[null,{"trend":"poly","trendOrder":3,"trendEq":true,"trendForward":1.5,"errors":"percent","errorValue":8}]},
	{"id":"4b5c6d7e-8f9a-4b0c-9d1e-2f3a4b5c6d7e","type":"bar","range":"A1:C5","x":480,"y":1000,"seriesAnalysis":[{"trend":"linear","errors":"custom","errorPlus":"D2:D5"},{"trend":"linear","errors":"custom","errorPlus":"F2:F5","errorMinus":"E2"}]},
	{"id":"5c6d7e8f-9a0b-4c1d-8e2f-3a4b5c6d7e8f","type":"scatter","range":"A1:C5","x":900,"y":1000,"seriesAnalysis":[{"errorsX":"fixed","errorXValue":0.5},{"trend":"avg","trendPeriod":3,"errors":"stderr"}]},
	{"id":"6d7e8f9a-0b1c-4d2e-9f3a-4b5c6d7e8f9a","type":"bar","range":"A1:C3","x":1300,"y":1000,"byRow":true,"seriesAnalysis":[{"errors":"custom","errorMinus":"D2:E2"}]}]}]}`

// TestElAnalisisDeUnGraficoVaYVuelve: límites, escala logarítmica, reparto al 100 %, tendencias,
// barras de error y huecos salen a Excel y a Calc y vuelven como estaban.
func TestElAnalisisDeUnGraficoVaYVuelve(t *testing.T) {
	t.Parallel()
	var quiero sheetModel
	if err := json.Unmarshal([]byte(libroConAnalisis), &quiero); err != nil {
		t.Fatal(err)
	}
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		tengo := libroDeVuelta(t, libroConAnalisis, formato).Sheets[0].Charts
		if len(tengo) != len(quiero.Sheets[0].Charts) {
			t.Fatalf("%s: vuelven %d gráficos", formato, len(tengo))
		}
		for i, q := range quiero.Sheets[0].Charts {
			g := tengo[i]
			if formato == FormatODF {
				q.ID, g.ID = "", "" // en Calc no hay dónde llevarlo
			}
			if !reflect.DeepEqual(q, g) {
				a, _ := json.Marshal(g)
				b, _ := json.Marshal(q)
				t.Errorf("%s, gráfico %d:\n  %s\n  debe ser\n  %s", formato, i, a, b)
			}
		}
	}
}

// TestElAnalisisDeUnGraficoComoLoEscribeOffice: el orden de los elementos, que en un fichero de
// Excel no es libre, y qué queda cuando LibreOffice ha tirado nuestro atributo.
func TestElAnalisisDeUnGraficoComoLoEscribeOffice(t *testing.T) {
	t.Parallel()
	var m sheetModel
	if err := json.Unmarshal([]byte(libroConAnalisis), &m); err != nil {
		t.Fatal(err)
	}
	sd := m.Sheets[0]
	contiene := func(que, x string, quiero ...string) {
		t.Helper()
		for _, s := range quiero {
			if !strings.Contains(x, s) {
				t.Errorf("%s: falta %s", que, s)
			}
		}
	}
	xlsx := func(i int) string { return graficoXlsx(sd, sd.Charts[i], sd.Name) }
	contiene("apilado al 100 %", xlsx(0), `<c:grouping val="percentStacked"/>`, `<c:overlap val="100"/>`)
	contiene("logarítmico", xlsx(1), `<c:scaling><c:logBase val="10"/><c:orientation val="minMax"/><c:max val="5000"/><c:min val="1"/></c:scaling>`,
		`<c:trendlineType val="poly"/><c:order val="3"/><c:dispRSqr val="1"/><c:dispEq val="1"/></c:trendline><c:cat>`)
	contiene("dispersión", xlsx(2), `</c:trendline><c:errBars><c:errDir val="y"/><c:errBarType val="both"/><c:errValType val="fixedVal"/><c:noEndCap val="0"/><c:val val="12.5"/>`, `</c:errBars><c:xVal>`)
	if x := xlsx(3); strings.Contains(x, "errDir") || !strings.Contains(x, `<c:errValType val="percentage"/><c:noEndCap val="0"/><c:val val="5"/>`) {
		t.Error("las barras no dicen la dirección del error, y sí su cantidad aunque sea la de siempre")
	}
	if n := strings.Count(xlsx(6), `<c:max val="1500"/>`); n != 1 {
		t.Errorf("los límites son solo del eje principal, y salen %d veces", n)
	}

	contiene("eje secundario", xlsx(8), `<c:axId val="5004"/><c:scaling><c:logBase val="10"/><c:orientation val="minMax"/><c:max val="100"/><c:min val="1"/></c:scaling>`)
	contiene("prolongada", xlsx(9), `<c:trendlineType val="linear"/><c:forward val="2.5"/><c:backward val="0.5"/><c:dispRSqr val="0"/>`)
	contiene("con valores propios", xlsx(9),
		`<c:errValType val="cust"/><c:noEndCap val="0"/><c:plus><c:numRef><c:f>Datos!$D$2:$D$5</c:f></c:numRef></c:plus><c:minus><c:numRef><c:f>Datos!$F$2</c:f></c:numRef></c:minus>`,
		`<c:plus><c:numRef><c:f>Datos!$E$2:$E$5</c:f></c:numRef></c:plus>`)
	contiene("las dos direcciones", xlsx(10),
		`<c:errBars><c:errDir val="x"/><c:errBarType val="plus"/><c:errValType val="cust"/>`, `</c:errBars><c:errBars><c:errDir val="y"/><c:errBarType val="both"/><c:errValType val="stdErr"/>`)
	contiene("por filas", xlsx(12), `<c:errBarType val="minus"/><c:errValType val="cust"/><c:noEndCap val="0"/><c:minus><c:numRef><c:f>Datos!$D$3:$E$3</c:f>`)

	contiene("sin huecos", xlsx(1), `<c:dispBlanksAs val="zero"/>`)
	contiene("unidos", xlsx(6), `<c:dispBlanksAs val="span"/>`)
	contiene("con huecos", xlsx(7), `<c:dispBlanksAs val="gap"/>`)

	propio := regexp.MustCompile(` sytue:chart="[^"]*"`)
	for i, q := range sd.Charts {
		g, ok := graficoDeODS([]byte(propio.ReplaceAllString(graficoODS(sd, q, sd.Name), "")))
		if !ok {
			t.Fatalf("gráfico %d: no se lee de Calc", i)
		}
		if q.Errors == "stdev" {
			q.ErrorValue = nil // Calc no dice cuántas desviaciones
		}
		if !reflect.DeepEqual(g.analisisGrafico, q.analisisGrafico) {
			t.Errorf("gráfico %d, sin lo nuestro: %+v; debe ser %+v", i, g.analisisGrafico, q.analisisGrafico)
		}
	}
}

// TestUnAnalisisDanadoNoSaleAExcel: con unos límites imposibles Excel daría el libro por dañado.
func TestUnAnalisisDanadoNoSaleAExcel(t *testing.T) {
	t.Parallel()
	cero, diez, cinco := 0.0, 10.0, 5.0
	for _, x := range []struct {
		g      sheetChart
		quiero string
	}{
		{sheetChart{Type: "bar", analisisGrafico: analisisGrafico{Min: &diez, Max: &cinco}}, `<c:orientation val="minMax"/><c:min val="10"/>`},
		{sheetChart{Type: "bar", analisisGrafico: analisisGrafico{Min: &cero, Log: true}}, `<c:logBase val="10"/><c:orientation val="minMax"/>`},
		{sheetChart{Type: "bar", Stacked: true, analisisGrafico: analisisGrafico{Min: &cinco, Percent: true}}, `<c:orientation val="minMax"/>`},
		{sheetChart{Type: "radar", analisisGrafico: analisisGrafico{Min: &cinco, Log: true}}, `<c:orientation val="minMax"/>`},
	} {
		if s := escalaDeEjeXlsx(x.g, false); s != `<c:scaling>`+x.quiero+`</c:scaling>` {
			t.Errorf("escala = %s; debe ser %s", s, x.quiero)
		}
	}
}

// TestElAnalisisDeCadaSerieEnLosFicheros: cada serie sale con lo suyo, y la que no dice nada, con lo
// del gráfico; al volver, lo que llevan todas es del gráfico.
func TestElAnalisisDeCadaSerieEnLosFicheros(t *testing.T) {
	t.Parallel()
	sd := sheetData{Name: "Datos", Charts: []sheetChart{{
		ID: "9f8e7d6c-5b4a-4938-8271-60f1e2d3c4b5", Type: "line", Range: "A1:D5",
		analisisGrafico: analisisGrafico{
			analisisSerie:  analisisSerie{Trend: "linear", Errors: "stderr"},
			SeriesAnalysis: []*analisisSerie{nil, {Trend: "exp"}, {}},
		},
	}}}
	g := sd.Charts[0]
	xlsx, ods := graficoXlsx(sd, g, sd.Name), graficoODS(sd, g, sd.Name)
	for _, x := range []struct {
		que, doc, busca string
		veces           int
	}{
		{"tendencias en Excel", xlsx, "<c:trendline>", 2},
		{"exponencial en Excel", xlsx, `<c:trendlineType val="exp"/>`, 1},
		{"errores en Excel", xlsx, "<c:errBars>", 1},
		{"tendencias en Calc", ods, "<chart:regression-curve ", 2},
		{"exponencial en Calc", ods, `chart:regression-type="exponential"`, 1},
		{"errores en Calc", ods, "<chart:error-indicator ", 1},
	} {
		if n := strings.Count(x.doc, x.busca); n != x.veces {
			t.Errorf("%s: %d; deben ser %d", x.que, n, x.veces)
		}
	}
	vuelve, ok := graficoDeODS([]byte(regexp.MustCompile(` sytue:chart="[^"]*"`).ReplaceAllString(ods, "")))
	quiero := []*analisisSerie{{Trend: "linear", Errors: "stderr"}, {Trend: "exp"}}
	if !ok || vuelve.Trend != "" || !reflect.DeepEqual(vuelve.SeriesAnalysis, quiero) {
		a, _ := json.Marshal(vuelve)
		t.Errorf("vuelve %s", a)
	}
}

// TestLasBarrasDeErrorDeUnExcelAjeno: las de otra hoja o con los números dentro del gráfico no
// tienen dónde guardarse, y las de series que no van seguidas se quedan en cada una.
func TestLasBarrasDeErrorDeUnExcelAjeno(t *testing.T) {
	t.Parallel()
	propias := func(rango string) *analisisSerie { return &analisisSerie{Errors: "custom", ErrorPlus: rango} }
	for _, x := range []struct {
		refs     []string
		porFilas bool
		quiero   analisisGrafico
	}{
		{[]string{"Datos!$D$2:$D$5", "Datos!$E$2:$E$5"}, false, analisisGrafico{analisisSerie: *propias("D2:E5")}},
		{[]string{"Datos!$D$2:$D$5", "Datos!$D$2:$D$5"}, false, analisisGrafico{analisisSerie: *propias("D2:D5")}},
		{[]string{"Datos!$D$2:$D$5", "Datos!$H$2:$H$5"}, false, analisisGrafico{SeriesAnalysis: []*analisisSerie{propias("D2:D5"), propias("H2:H5")}}},
		{[]string{"Datos!$D$2", "Datos!$D$3"}, false, analisisGrafico{SeriesAnalysis: []*analisisSerie{propias("D2"), propias("D3")}}},
		{[]string{"Datos!$D$2:$F$2", "Datos!$D$3:$F$3"}, true, analisisGrafico{analisisSerie: *propias("D2:F3")}},
		{[]string{"Datos!$D$2:$D$5", ""}, false, analisisGrafico{SeriesAnalysis: []*analisisSerie{propias("D2:D5")}}},
		{[]string{"", "Datos!$D$2:$D$5"}, false, analisisGrafico{SeriesAnalysis: []*analisisSerie{nil, propias("D2:D5")}}},
		{[]string{"Otra!$D$2:$D$5"}, false, analisisGrafico{}},
		{[]string{""}, false, analisisGrafico{}},
	} {
		g := sheetChart{Type: "bar", ByRow: x.porFilas}
		series := make([]serieAnalizada, len(x.refs))
		for k, r := range x.refs {
			series[k].deXlsx(serieLeida{Errores: []erroresLeidos{{Tipo: valXlsx{"cust"}, Lados: valXlsx{"both"}, Mas: r}}})
		}
		g.analizar(series, func(ref string) (rango, bool) {
			if hojaDeRef(ref) != "Datos" {
				return rango{}, false
			}
			return leerRango(sinHoja(ref))
		})
		if !reflect.DeepEqual(g.analisisGrafico, x.quiero) {
			a, _ := json.Marshal(g.analisisGrafico)
			b, _ := json.Marshal(x.quiero)
			t.Errorf("%v = %s; debe ser %s", x.refs, a, b)
		}
	}
}
