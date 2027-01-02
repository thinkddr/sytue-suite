// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path"
	"strings"
	"testing"
)

// libroEspeciales lleva un gráfico de cada tipo que calcula lo que pinta, con sus opciones,
// datos por filas y con fórmulas, uno dinámico, y tres en una hoja sin datos: los leen de las
// otras dos.
const libroEspeciales = `{"active":0,"sheets":[{"name":"Datos 1","cells":{` +
	`"A1":"Mes","B1":"Neto","A2":"Inicio","B2":"100","A3":"Ventas","B3":"40","A4":"Costes","B4":"-25","A5":"Final","B5":"=SUM(B2:B4)",` +
	`"D1":"Nota","D2":"3","D3":"4","D4":"4","D5":"5","D6":"7","D7":"9",` +
	`"F1":"Zona","G1":"Tienda","H1":"Venta","F2":"Norte","G2":"Uno","H2":"10","G3":"Dos","H3":"20","F4":"Sur","G4":"Tres","H4":"15",` +
	`"J1":"Grupo","K1":"Antes","L1":"Ahora","J2":"a","K2":"1","L2":"2","J3":"a","K3":"3","L3":"5","J4":"b","K4":"4","L4":"6","J5":"b","K5":"8","L5":"7",` +
	`"N1":"X","O1":"Y","P1":"Peso","N2":"1","O2":"5","P2":"10","N3":"2","O3":"7","P3":"30",` +
	`"R1":"Día","S1":"Abre","T1":"Máx","U1":"Mín","V1":"Cierra","R2":"lun","S2":"10","T2":"14","U2":"9","V2":"12","R3":"mar","S3":"12","T3":"13","U3":"8","V3":"9",` +
	`"A20":"Paso","B20":"Visitas","C20":"Carro","D20":"Compra","A21":"Total","B21":"900","C21":"300","D21":"90"},` +
	`"charts":[` +
	`{"id":"00000000-0000-4000-8000-000000000001","type":"waterfall","range":"A1:B5","title":"Del inicio al final","x":50,"y":30,"totals":[0,3],"labels":true,"colors":["#0D9488","","#64748B"],"yTitle":"Miles"},` +
	`{"id":"00000000-0000-4000-8000-000000000002","type":"histogram","range":"D1:D7","x":50,"y":300,"bins":4,"legend":"none","xTitle":"Nota","colors":["#7C3AED"]},` +
	`{"id":"00000000-0000-4000-8000-000000000003","type":"histogram","range":"D1:D7","x":50,"y":600,"grid":false},` +
	`{"id":"00000000-0000-4000-8000-000000000004","type":"pareto","range":"A1:B5","x":500,"y":30,"legend":"top","colors":["","#D97706"]},` +
	`{"id":"00000000-0000-4000-8000-000000000005","type":"funnel","range":"A20:D21","byRow":true,"x":500,"y":300,"labels":true},` +
	`{"id":"00000000-0000-4000-8000-000000000006","type":"box","range":"J1:L5","x":500,"y":600,"legend":"right","colors":["","#16A34A"]},` +
	`{"id":"00000000-0000-4000-8000-000000000007","type":"treemap","range":"F1:H4","x":1000,"y":30,"title":"Tiendas","labels":true},` +
	`{"id":"00000000-0000-4000-8000-000000000008","type":"sunburst","range":"F1:H4","x":1000,"y":300,"w":300,"h":300},` +
	`{"id":"00000000-0000-4000-8000-000000000009","type":"bubble","range":"N1:P3","x":1000,"y":650,"labels":true,"xTitle":"X","colors":["#DB2777"]},` +
	`{"id":"00000000-0000-4000-8000-000000000010","type":"stock","range":"R1:V3","x":1500,"y":30,"colors":["#16A34A","#0D9488"]},` +
	`{"id":"00000000-0000-4000-8000-000000000011","type":"stock","range":"R1:U3","x":1500,"y":300,"colors":["#D97706"],"labels":true}]}` +
	`,{"name":"Resumen","cells":{"A1":"Zona","B1":"Suma de Venta","A2":"Norte","B2":"30","A3":"Sur","B3":"15","A4":"Total","B4":"45"},` +
	`"pivots":[{"name":"TablaDinámica1","source":"F1:H4","sourceSheet":"Datos 1","anchor":"A1","range":"A1:B4","rows":[{"field":0}],"cols":[],"values":[{"field":2,"fn":"sum"}]}],` +
	`"charts":[{"id":"00000000-0000-4000-8000-000000000012","type":"bar","range":"A1:B4","pivot":"TablaDinámica1","x":300,"y":30}]}` +
	`,{"name":"Panel","cells":{"A1":"Mal","B1":"Mal","A2":"Mal","B2":"99"},"charts":[` +
	`{"id":"00000000-0000-4000-8000-000000000013","type":"line","range":"A1:B5","x":50,"y":30,"sheet":"Datos 1"},` +
	`{"id":"00000000-0000-4000-8000-000000000014","type":"treemap","range":"F1:H4","x":50,"y":300,"sheet":"Datos 1"},` +
	`{"id":"00000000-0000-4000-8000-000000000015","type":"pie","range":"A1:B4","x":500,"y":30,"pivot":"TablaDinámica1","sheet":"Resumen"}]}]}`

// compararGraficos exige que las hojas de vuelta lleven los mismos gráficos.
func compararGraficos(t *testing.T, antes, despues string) {
	t.Helper()
	a, d := leerObjetos(t, antes), leerObjetos(t, despues)
	for h := range a.Sheets {
		if len(a.Sheets[h].Charts) != len(d.Sheets[h].Charts) {
			t.Fatalf("hoja %d: salen %d gráficos y entraron %d", h, len(d.Sheets[h].Charts), len(a.Sheets[h].Charts))
		}
		for i := range a.Sheets[h].Charts {
			ja, _ := json.Marshal(a.Sheets[h].Charts[i])
			jd, _ := json.Marshal(d.Sheets[h].Charts[i])
			if !bytes.Equal(ja, jd) {
				t.Errorf("el gráfico %d de la hoja %d no vuelve igual:\n  antes:   %s\n  después: %s", i, h, ja, jd)
			}
		}
	}
}

func TestLosGraficosEspecialesVanYVuelven(t *testing.T) {
	t.Parallel()
	s := stateWithContent(t, "doc:sheet", libroEspeciales)
	xlsx, err := buildXlsx(s)
	if err != nil {
		t.Fatal(err)
	}
	if destino := os.Getenv("SYTUE_FICHERO"); destino != "" { // para abrirlos con otro programa
		_ = os.WriteFile(destino+".xlsx", xlsx, 0o600)
	}
	_, vuelta, err := importXlsx(xlsx, nil)
	if err != nil {
		t.Fatal(err)
	}
	compararGraficos(t, libroEspeciales, vuelta)
	if got := formasDe(t, vuelta); got[0] != 4.0 || got[1] != 4.0 || got[2] != 4.0 {
		t.Errorf("las hojas importadas llevan la forma %v", got)
	}
	relacionesEnteras(t, xlsx)

	ods, _, _, err := exportODF(KindSpreadsheet, "Libro", s, nil)
	if err != nil {
		t.Fatal(err)
	}
	if destino := os.Getenv("SYTUE_FICHERO"); destino != "" {
		_ = os.WriteFile(destino+".ods", ods, 0o600)
	}
	if _, vuelta, err = importOds(ods, nil); err != nil {
		t.Fatal(err)
	}
	compararGraficos(t, libroEspeciales, vuelta)
}

// relacionesEnteras comprueba que cada parte es XML, que cada relación apunta a una parte que
// está y que cada parte tiene su tipo: lo que Excel exige para no dar el libro por dañado.
func relacionesEnteras(t *testing.T, paquete []byte) {
	t.Helper()
	files, err := readZip(paquete)
	if err != nil {
		t.Fatal(err)
	}
	tipos := string(files["[Content_Types].xml"])
	for ruta, datos := range files {
		dec := xml.NewDecoder(bytes.NewReader(datos))
		for {
			if _, err := dec.Token(); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				t.Errorf("%s no es XML: %v", ruta, err)
				break
			}
		}
		if !strings.HasSuffix(ruta, ".rels") {
			if strings.HasPrefix(ruta, "xl/charts/") && !strings.Contains(tipos, `"/`+ruta+`"`) {
				t.Errorf("%s no tiene tipo", ruta)
			}
			continue
		}
		parte := path.Join(path.Dir(path.Dir(ruta)), strings.TrimSuffix(path.Base(ruta), ".rels"))
		for id, destino := range parseRels(datos) {
			if _, ok := files[destinoRel(parte, destino)]; !ok {
				t.Errorf("%s: %s apunta a %s, que no está", ruta, id, destino)
			}
		}
	}
}

// TestUnGraficoChartexDeExcel: como los guarda Excel, con los rangos en nombres ocultos del
// libro, el ancho de los intervalos en vez de su número y las series que no pinta marcadas.
func TestUnGraficoChartexDeExcel(t *testing.T) {
	t.Parallel()
	const cab = `<cx:chartSpace xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:cx="http://schemas.microsoft.com/office/drawing/2014/chartex">`
	nombres := nombresDeGrafico([]xlsxDefinedName{
		{Name: "_xlchart.v1.0", Ref: "Hoja1!$A$2:$A$4"},
		{Name: "_xlchart.v1.1", Ref: "Hoja1!$B$1"},
		{Name: "_xlchart.v1.2", Ref: "Hoja1!$B$2:$B$4"},
		{Name: "Ventas", Ref: "Hoja1!$B$2"},
	})
	numeros := `<cx:numDim type="val"><cx:f>_xlchart.v1.2</cx:f><cx:lvl ptCount="3" formatCode="General"><cx:pt idx="0">1</cx:pt><cx:pt idx="1">-6</cx:pt><cx:pt idx="2">11</cx:pt></cx:lvl></cx:numDim>`
	for _, x := range []struct{ nota, cuerpo, quiere string }{
		{
			"cascada",
			`<cx:chartData><cx:data id="0"><cx:strDim type="cat"><cx:f>_xlchart.v1.0</cx:f></cx:strDim>` + numeros + `</cx:data><cx:data id="1">` + numeros + `</cx:data></cx:chartData>` +
				`<cx:chart><cx:title pos="t" align="ctr" overlay="0"/><cx:plotArea><cx:plotAreaRegion>` +
				`<cx:series layoutId="waterfall" uniqueId="{A}"><cx:tx><cx:txData><cx:f>_xlchart.v1.1</cx:f><cx:v>Neto</cx:v></cx:txData></cx:tx>` +
				`<cx:dataPt idx="1"><cx:spPr><a:solidFill><a:srgbClr val="ff0000"/></a:solidFill></cx:spPr></cx:dataPt>` +
				`<cx:dataLabels pos="outEnd"><cx:visibility seriesName="0" categoryName="0" value="1"/></cx:dataLabels><cx:dataId val="0"/>` +
				`<cx:layoutPr><cx:subtotals><cx:idx val="2"/></cx:subtotals></cx:layoutPr></cx:series>` +
				`<cx:series layoutId="waterfall" hidden="1"><cx:dataId val="1"/></cx:series></cx:plotAreaRegion>` +
				`<cx:axis id="0"><cx:catScaling gapWidth="0.5"/><cx:tickLabels/></cx:axis><cx:axis id="1"><cx:valScaling/><cx:majorGridlines/><cx:tickLabels/></cx:axis>` +
				`</cx:plotArea><cx:legend pos="t" align="ctr" overlay="0"/></cx:chart>`,
			`{"id":"","type":"waterfall","range":"A1:B4","legend":"top","labels":true,"colors":["","#FF0000"],"totals":[2],"sheet":"Hoja1"}`,
		},
		{
			"histograma por ancho",
			`<cx:chartData><cx:data id="0">` + numeros + `</cx:data></cx:chartData><cx:chart><cx:plotArea><cx:plotAreaRegion>` +
				`<cx:series layoutId="clusteredColumn"><cx:tx><cx:txData><cx:f>_xlchart.v1.1</cx:f></cx:txData></cx:tx><cx:dataId val="0"/>` +
				`<cx:layoutPr><cx:binning intervalClosed="r"><cx:binSize val="5"/></cx:binning></cx:layoutPr></cx:series></cx:plotAreaRegion>` +
				`<cx:axis id="0"><cx:catScaling gapWidth="0"/></cx:axis><cx:axis id="1"><cx:valScaling/></cx:axis></cx:plotArea></cx:chart>`,
			`{"id":"","type":"histogram","range":"B1:B4","legend":"none","grid":false,"bins":4,"sheet":"Hoja1"}`,
		},
		{
			"un mapa no se sabe pintar",
			`<cx:chartData><cx:data id="0">` + numeros + `</cx:data></cx:chartData><cx:chart><cx:plotArea><cx:plotAreaRegion>` +
				`<cx:series layoutId="regionMap"><cx:dataId val="0"/></cx:series></cx:plotAreaRegion></cx:plotArea></cx:chart>`,
			"",
		},
	} {
		raw := []byte(cab + x.cuerpo + `</cx:chartSpace>`)
		if !esChartex(raw) {
			t.Fatalf("%s: no se reconoce", x.nota)
		}
		g, ok := graficoDeChartex(raw, nombres)
		if ok != (x.quiere != "") {
			t.Fatalf("%s: se lee: %v", x.nota, ok)
		}
		if j, _ := json.Marshal(g); ok && string(j) != x.quiere {
			t.Errorf("%s:\n sale   %s\n quiere %s", x.nota, j, x.quiere)
		}
	}
	if n := nombresDeXlsx([]xlsxDefinedName{{Name: "_xlchart.v1.0", Ref: "Hoja1!$A$2"}, {Name: "Ventas", Ref: "Hoja1!$B$2"}}, []string{"Hoja1"}); len(n) != 1 || n[0].Name != "Ventas" {
		t.Errorf("los nombres que Excel pone para sus gráficos no son del libro: %+v", n)
	}
}

// TestLaHojaDeLosDatosDeUnGrafico: la de los primeros valores, escrita como el libro; lo que
// lee de otra no agranda el rango; y la de otro libro no se confunde con las de este.
func TestLaHojaDeLosDatosDeUnGrafico(t *testing.T) {
	t.Parallel()
	leer := func(series ...serieLeida) sheetChart {
		g := sheetChart{}
		rangoYSentido(&g, series)
		m := &sheetModel{Sheets: []sheetData{{Name: "Panel", Charts: []sheetChart{g}}, {Name: "L'Horta"}}}
		casarGraficos(m)
		return m.Sheets[0].Charts[0]
	}
	for _, x := range []struct {
		que         string
		series      []serieLeida
		rango, hoja string
	}{
		{"la suya", []serieLeida{{Cat: "Panel!$A$2:$A$4", Val: "Panel!$B$2:$B$4"}}, "A2:B4", ""},
		{"otra, con comillas", []serieLeida{{Tx: "'l''horta'!$B$1", Val: "'l''horta'!$B$2:$B$4"}}, "B1:B4", "L'Horta"},
		{"los rótulos en una y los valores en otra", []serieLeida{{Cat: "Panel!$A$90:$A$92", Val: "'L''Horta'!$B$2:$B$4"}}, "B2:B4", "L'Horta"},
		{"la de otro libro", []serieLeida{{Val: "[1]Panel!$B$2:$B$4"}}, "B2:B4", "[1]Panel"},
	} {
		if g := leer(x.series...); g.Range != x.rango || g.Sheet != x.hoja {
			t.Errorf("%s: sale %q de %q y tenía que ser %q de %q", x.que, g.Range, g.Sheet, x.rango, x.hoja)
		}
	}
}

// TestUnGraficoSinDatosNoSale: una parte vacía sería un libro dañado.
func TestUnGraficoSinDatosNoSale(t *testing.T) {
	t.Parallel()
	s := stateWithContent(t, "doc:sheet", `{"active":0,"sheets":[{"name":"H","cells":{"A1":"1"},"charts":[{"id":"g","type":"bar","range":""},{"id":"h","type":"treemap","range":"?"},{"id":"i","type":"bar","range":"A1:B2","sheet":"Ya no está"}]}]}`)
	xlsx, err := buildXlsx(s)
	if err != nil {
		t.Fatal(err)
	}
	relacionesEnteras(t, xlsx)
	files, _ := readZip(xlsx)
	for ruta := range files {
		if strings.HasPrefix(ruta, "xl/charts/") {
			t.Errorf("sale %s", ruta)
		}
	}
}
