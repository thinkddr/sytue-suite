// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/nombrehoja"
)

// # Los gráficos que calculan lo que pintan, en Excel
//
// Cascada, histograma, Pareto, embudo, cajas y bigotes, rectángulos y proyección solar no
// caben en DrawingML: Office los guarda en `xl/charts/chartExN.xml` (MS-ODRAWXML §2.24), con
// un respaldo para quien no los conoce. El respaldo es aquí el gráfico de siempre que más se
// les parece, con los mismos datos.
//
// Burbujas y cotizaciones sí caben, y van con los demás (export_sheet_objetos.go).

const (
	nsChartex = "http://schemas.microsoft.com/office/drawing/2014/chartex"
	nsCompat  = "http://schemas.openxmlformats.org/markup-compatibility/2006"
	// Las dos versiones de chartex: Excel solo pinta el gráfico si conoce la que se le pide.
	nsChartex1 = "http://schemas.microsoft.com/office/drawing/2015/9/8/chartex"
	nsChartex2 = "http://schemas.microsoft.com/office/drawing/2015/10/21/chartex"
	nsEstiloG  = "http://schemas.microsoft.com/office/drawing/2012/chartStyle"

	relChartex  = "http://schemas.microsoft.com/office/2014/relationships/chartEx"
	relEstiloG  = "http://schemas.microsoft.com/office/2011/relationships/chartStyle"
	relColoresG = "http://schemas.microsoft.com/office/2011/relationships/chartColorStyle"

	ctChartex  = "application/vnd.ms-office.chartex+xml"
	ctEstiloG  = "application/vnd.ms-office.chartstyle+xml"
	ctColoresG = "application/vnd.ms-office.chartcolorstyle+xml"
)

// graficosEx son el `layoutId` de cada tipo y el de siempre que le hace de respaldo.
var graficosEx = map[string]struct{ forma, clasico string }{
	"waterfall": {"waterfall", "bar"},
	"histogram": {"clusteredColumn", "bar"},
	"pareto":    {"clusteredColumn", "bar"},
	"funnel":    {"funnel", "hbar"},
	"box":       {"boxWhisker", "bar"},
	"treemap":   {"treemap", "pie"},
	"sunburst":  {"sunburst", "donut"},
}

// clasico es el gráfico con el tipo que entiende todo el mundo.
func (g sheetChart) clasico() sheetChart {
	if x, ok := graficosEx[g.Type]; ok {
		g.Type, g.Stacked, g.SecondaryAxis, g.LineSeries, g.analisisGrafico = x.clasico, false, nil, nil, analisisGrafico{}
	}
	return g
}

// ---- lo que lee un gráfico ----

// valorCelda es lo que da una celda (fila y columna desde 1) y cómo se ve; nil sin motor.
func (sd sheetData) valorCelda(fila, col int) (formula.Value, string) {
	if sd.calculo == nil || sd.calculo.eng == nil {
		return nil, ""
	}
	c := sd.calculo.valorDe(sd, A1Ref(fila, col))
	return c.valor, c.texto
}

func (sd sheetData) esTextoCelda(fila, col int) bool {
	if sd.calculo != nil && sd.calculo.eng != nil {
		v, _ := sd.valorCelda(fila, col)
		s, ok := v.(string)
		return ok && s != ""
	}
	raw := stripHTML(sd.Cells[A1Ref(fila, col)])
	if raw == "" || strings.HasPrefix(raw, "=") {
		return false
	}
	_, err := strconv.ParseFloat(raw, 64)
	return err != nil
}

// hojaConCalculo da las hojas del libro por su nombre, con su cálculo.
func (m *sheetModel) hojaConCalculo(eng *formula.Engine, hojas []string, odf bool) func(string) (sheetData, bool) {
	return func(nombre string) (sheetData, bool) {
		for i, sd := range m.Sheets {
			if sheetName(m, i) == nombre {
				conTablas := sd
				conTablas.Cells = celdasConTablas(sd, odf)
				sd.calculo = calculoDe(eng, hojas, i, conTablas, m.Sheets[i])
				return sd, true
			}
		}
		return sheetData{}, false
	}
}

// datosDe es la hoja de los datos de un gráfico de esta (`hoja`), con su nombre; false si ya
// no existe.
func (sd sheetData) datosDe(g sheetChart, hoja string) (sheetData, string, bool) {
	if g.Sheet == "" {
		return sd, hoja, true
	}
	if sd.otraHoja == nil {
		return sheetData{}, "", false
	}
	otra, ok := sd.otraHoja(g.Sheet)
	return otra, g.Sheet, ok
}

func girar(r rango) rango { return rango{c1: r.r1, r1: r.c1, c2: r.r2, r2: r.c2} }

// lecturaGrafico son las celdas que lee un gráfico: los rótulos (varias columnas en una
// jerarquía) y las series, como las leen los editores.
func lecturaGrafico(sd sheetData, g sheetChart) (cats *rango, series []serieRef) {
	r, ok := leerRango(g.Range)
	if !ok {
		return nil, nil
	}
	switch g.Type {
	case "treemap", "sunburst", "box":
		cats, series = lecturaPorColumnas(sd, g, r)
	default:
		if g.Pivot != "" {
			if cats, series, ok = lecturaDinamica(sd, g.Pivot); ok {
				break
			}
		}
		cats, series = seriesDeGrafico(r, g.ByRow, sd.esTextoCelda)
	}
	switch {
	case g.Type == "bubble": // de dos en dos: la Y y el tamaño
		var pares []serieRef
		for k := 0; k < len(series); k += 2 {
			s := series[k]
			if k+1 < len(series) {
				s.tamano = &series[k+1].valores
			}
			pares = append(pares, s)
		}
		series = pares
	case g.Type == "stock":
		series = series[:min(len(series), 4)]
	case graficosEx[g.Type].forma != "" && g.Type != "box":
		series = series[:min(len(series), 1)]
	}
	return cats, series[:min(len(series), len(coloresSerie))]
}

// lecturaClasica es la del gráfico de siempre: de una jerarquía, solo el nivel de dentro.
func lecturaClasica(sd sheetData, g sheetChart) (cats *rango, series []serieRef) {
	cats, series = lecturaGrafico(sd, g)
	if cats != nil && graficosEx[g.Type].forma != "" {
		if g.ByRow {
			cats.r1 = cats.r2
		} else {
			cats.c1 = cats.c2
		}
	}
	return cats, series
}

// lecturaPorColumnas es la de los que deciden por lo que hay en cada columna cuáles son
// rótulos: en una jerarquía, las de delante hasta la primera con números; en las cajas, la
// primera si no los tiene.
func lecturaPorColumnas(sd sheetData, g sheetChart, r rango) (cats *rango, series []serieRef) {
	valor := func(f, c int) formula.Value { v, _ := sd.valorCelda(f, c); return v }
	orient := func(x rango) rango { return x }
	if g.ByRow {
		r, orient = girar(r), girar
		valor = func(f, c int) formula.Value { v, _ := sd.valorCelda(c, f); return v }
	}
	conNumeros := func(c int) bool {
		for f := min(r.r1+1, r.r2); f <= r.r2; f++ {
			if _, ok := valor(f, c).(float64); ok {
				return true
			}
		}
		return false
	}
	desde, hasta := r.c1, r.c2
	if g.Type == "box" {
		if r.c2 > r.c1 && !conNumeros(r.c1) {
			desde++
		}
	} else {
		if r.c2 > r.c1 {
			desde++
		}
		for desde < r.c2 && !conNumeros(desde) {
			desde++
		}
		hasta = desde
	}
	f1 := r.r1
	cab := r.r2 > r.r1
	for c := desde; c <= hasta; c++ {
		s, ok := valor(r.r1, c).(string)
		cab = cab && ok && s != ""
	}
	if cab {
		f1++
	}
	if desde > r.c1 {
		x := orient(rango{c1: r.c1, r1: f1, c2: desde - 1, r2: r.r2})
		cats = &x
	}
	for c := desde; c <= hasta; c++ {
		s := serieRef{valores: orient(rango{c1: c, r1: f1, c2: c, r2: r.r2})}
		if cab {
			n := orient(rango{c1: c, r1: r.r1, c2: c, r2: r.r1})
			s.nombre = &n
		}
		series = append(series, s)
	}
	return cats, series
}

// sangria es la de una celda, en base 0: en una tabla dinámica compacta, su nivel.
func (s *sheetData) sangria(c, f int) int { return s.Styles[A1Ref(f+1, c+1)].Indent }

// lecturaDinamica es la de un gráfico dinámico: el cuerpo de su tabla, sin los totales.
func lecturaDinamica(sd sheetData, nombre string) (cats *rango, series []serieRef, ok bool) {
	i := slices.IndexFunc(sd.Pivots, func(p pivotSpec) bool { return p.Name == nombre })
	if i < 0 {
		return nil, nil, false
	}
	var p analisis.Dinamica
	if json.Unmarshal(sd.Pivots[i].raw, &p) != nil {
		return nil, nil, false
	}
	d, ok := analisis.LeerCuerpo(p, func(c, f int) string { _, t := sd.valorCelda(f+1, c+1); return t }, sd.sangria)
	r, ok2 := leerRango(p.Range)
	if !ok || !ok2 || len(d.Filas) == 0 || len(d.Columnas) == 0 {
		return nil, nil, false
	}
	f1, f2 := d.Filas[0]+1, d.Filas[len(d.Filas)-1]+1
	cats = &rango{c1: r.c1, r1: f1, c2: r.c1 + d.Rotuladas - 1, r2: f2}
	// El nombre de una columna es el de cada nivel y, si hace falta, el del valor.
	n1, n2 := d.Cabecera+1, d.Cabecera+len(p.Cols)
	if len(p.Cols) == 0 || len(p.Values) > 1 {
		n2++
	}
	for _, c := range d.Columnas {
		series = append(series, serieRef{
			nombre:  &rango{c1: c + 1, r1: n1, c2: c + 1, r2: n2},
			valores: rango{c1: c + 1, r1: f1, c2: c + 1, r2: f2},
		})
	}
	return cats, series, true
}

// casarGraficos deja cada gráfico leído con el nombre de la hoja de sus datos como lo escribe
// el libro, y sin él si es la suya. El dinámico, además, con el rango de su tabla; el de una
// tabla que no está en esa hoja pasa a ser uno normal, del rango que pintaba.
func casarGraficos(m *sheetModel) {
	nombres := make([]string, len(m.Sheets))
	for i := range nombres {
		nombres[i] = sheetName(m, i)
	}
	for i, sd := range m.Sheets {
		for k := range sd.Charts {
			g, de := &sd.Charts[k], i
			if g.Sheet != "" && g.Sheet != nombres[i] {
				if de = slices.Index(nombres, g.Sheet); de < 0 {
					de = nombrehoja.Gemela(nombres, g.Sheet, -1)
				}
			}
			var suya sheetData // la de un libro ajeno no está
			if de >= 0 {
				suya, g.Sheet = m.Sheets[de], nombres[de]
			}
			if de == i {
				g.Sheet = ""
			}
			if g.Pivot == "" {
				continue
			}
			j := slices.IndexFunc(suya.Pivots, func(p pivotSpec) bool { return p.Name == g.Pivot })
			if j < 0 || suya.Pivots[j].Range == "" {
				g.Pivot = ""
				continue
			}
			g.Range, g.ByRow = suya.Pivots[j].Range, false
		}
	}
}

// necesitaMotor dice si algún gráfico del libro se escribe con los valores de las celdas.
func (m *sheetModel) necesitaMotor() bool {
	return slices.ContainsFunc(m.Sheets, func(sd sheetData) bool {
		return slices.ContainsFunc(sd.Charts, func(g sheetChart) bool { return graficosEx[g.Type].forma != "" || g.Pivot != "" })
	})
}

// ---- hacia Excel ----

// partesChartex añade al paquete el gráfico `n` en chartex, con el estilo y los colores que
// Excel le exige aunque el esquema los dé por opcionales, y devuelve si hacía falta.
func partesChartex(sd sheetData, g sheetChart, hoja string, n int, p *partesObjetos) bool {
	cuerpo := graficoChartex(sd, g, hoja)
	if cuerpo == "" {
		return false
	}
	i := strconv.Itoa(n)
	poner := func(ruta, contenido, tipo string) {
		p.partes[ruta] = contenido
		p.overrides = append(p.overrides, `<Override PartName="/`+ruta+`" ContentType="`+tipo+`"/>`)
	}
	poner("xl/charts/chartEx"+i+".xml", cuerpo, ctChartex)
	poner("xl/charts/style"+i+".xml", estiloGrafico(), ctEstiloG)
	poner("xl/charts/colors"+i+".xml", coloresGrafico, ctColoresG)
	p.partes["xl/charts/_rels/chartEx"+i+".xml.rels"] = xmlHeader + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="` + relEstiloG + `" Target="style` + i + `.xml"/>` +
		`<Relationship Id="rId2" Type="` + relColoresG + `" Target="colors` + i + `.xml"/></Relationships>`
	return true
}

// estiloGrafico es un `cs:chartStyle` con todas las piezas del esquema y ninguna decoración:
// lo que se ve lo dice ya el gráfico.
func estiloGrafico() string {
	var b strings.Builder
	b.WriteString(xmlHeader + `<cs:chartStyle xmlns:cs="` + nsEstiloG + `" xmlns:a="` + nsDrawing + `" id="201">`)
	for _, x := range strings.Fields(`axisTitle categoryAxis chartArea dataLabel dataLabelCallout dataPoint dataPoint3D dataPointLine
		dataPointMarker dataPointMarkerLayout dataPointWireframe dataTable downBar dropLine errorBar floor gridlineMajor gridlineMinor
		hiLoLine leaderLine legend plotArea plotArea3D seriesAxis seriesLine title trendline trendlineLabel upBar valueAxis wall`) {
		if x == "dataPointMarkerLayout" {
			b.WriteString(`<cs:dataPointMarkerLayout symbol="circle" size="5"/>`)
			continue
		}
		b.WriteString(`<cs:` + x + `><cs:lnRef idx="0"/><cs:fillRef idx="0"/><cs:effectRef idx="0"/>` +
			`<cs:fontRef idx="minor"><a:schemeClr val="tx1"/></cs:fontRef></cs:` + x + `>`)
	}
	b.WriteString(`</cs:chartStyle>`)
	return b.String()
}

const coloresGrafico = xmlHeader + `<cs:colorStyle xmlns:cs="` + nsEstiloG + `" xmlns:a="` + nsDrawing + `" meth="cycle" id="10">` +
	`<a:schemeClr val="accent1"/><a:schemeClr val="accent2"/><a:schemeClr val="accent3"/><a:schemeClr val="accent4"/>` +
	`<a:schemeClr val="accent5"/><a:schemeClr val="accent6"/><cs:variation/></cs:colorStyle>`

// marcoChartex es el ancla de un gráfico de chartex: él y, para quien no lo conoce, `respaldo`.
func marcoChartex(g sheetChart, marco func(uri, chart string) string, id, respaldo string) string {
	version, ns := "cx1", nsChartex1
	if g.Type == "funnel" {
		version, ns = "cx2", nsChartex2
	}
	return `<mc:AlternateContent xmlns:mc="` + nsCompat + `"><mc:Choice xmlns:` + version + `="` + ns + `" Requires="` + version + `">` +
		marco(nsChartex, `<cx:chart xmlns:cx="`+nsChartex+`" xmlns:r="`+nsRelX+`" r:id="`+id+`"/>`) +
		`</mc:Choice><mc:Fallback>` + respaldo + `</mc:Fallback></mc:AlternateContent>`
}

// dimension es un `cx:strDim` o un `cx:numDim`: la referencia y lo que hay en ella, que Excel
// pinta antes de calcular. Una de texto con varias columnas lleva una lista por nivel, la de
// dentro la primera.
func dimension(sd sheetData, hoja, tipo string, r rango, porFilas bool) string {
	texto := tipo == "cat"
	etiqueta := "cx:numDim"
	if texto {
		etiqueta = "cx:strDim"
	}
	dir := ""
	x, celda := r, sd.valorCelda
	if porFilas {
		dir = ` dir="row"`
		x, celda = girar(r), func(f, c int) (formula.Value, string) { return sd.valorCelda(c, f) }
	}
	var b strings.Builder
	b.WriteString(`<` + etiqueta + ` type="` + tipo + `"><cx:f` + dir + `>` + xmlEscape(r.absoluto(hoja)) + `</cx:f>`)
	for c := x.c2; c >= x.c1; c-- {
		b.WriteString(`<cx:lvl ptCount="` + strconv.Itoa(x.r2-x.r1+1) + `"`)
		if !texto {
			b.WriteString(` formatCode="General"`)
		}
		b.WriteString(`>`)
		for f := x.r1; f <= x.r2; f++ {
			v, t := celda(f, c)
			if !texto {
				n, ok := v.(float64)
				if !ok {
					continue
				}
				t = strconv.FormatFloat(n, 'f', -1, 64)
			}
			if t != "" {
				b.WriteString(`<cx:pt idx="` + strconv.Itoa(f-x.r1) + `">` + xmlEscape(t) + `</cx:pt>`)
			}
		}
		b.WriteString(`</cx:lvl>`)
	}
	b.WriteString(`</` + etiqueta + `>`)
	return b.String()
}

func rellenoEx(color string) string {
	return `<cx:spPr><a:solidFill><a:srgbClr val="` + strings.ToUpper(strings.TrimPrefix(color, "#")) + `"/></a:solidFill></cx:spPr>`
}

func tituloEx(t, atributos string) string {
	if t == "" {
		return ""
	}
	return `<cx:title` + atributos + `><cx:tx><cx:txData><cx:v>` + xmlEscape(t) + `</cx:v></cx:txData></cx:tx></cx:title>`
}

// graficoChartex es el `cx:chartSpace`; "" si no hay nada que leer.
func graficoChartex(sd sheetData, g sheetChart, hoja string) string {
	cats, refs := lecturaGrafico(sd, g)
	if len(refs) == 0 {
		return ""
	}
	jerarquia := g.Type == "treemap" || g.Type == "sunburst"
	var datos, series strings.Builder
	for k, s := range refs {
		i := strconv.Itoa(k)
		datos.WriteString(`<cx:data id="` + i + `">`)
		if cats != nil && g.Type != "histogram" {
			datos.WriteString(dimension(sd, hoja, "cat", *cats, g.ByRow))
		}
		tipo := "val"
		if jerarquia {
			tipo = "size"
		}
		datos.WriteString(dimension(sd, hoja, tipo, s.valores, g.ByRow) + `</cx:data>`)

		series.WriteString(`<cx:series layoutId="` + graficosEx[g.Type].forma + `">`)
		if s.nombre != nil {
			_, t := sd.valorCelda(s.nombre.r1, s.nombre.c1)
			series.WriteString(`<cx:tx><cx:txData><cx:f>` + xmlEscape(s.nombre.absoluto(hoja)) + `</cx:f><cx:v>` + xmlEscape(t) + `</cx:v></cx:txData></cx:tx>`)
		}
		switch {
		case g.Type == "waterfall": // un color por clase: sube, baja, total
			for j, v := range valoresDe(sd, s.valores) {
				series.WriteString(`<cx:dataPt idx="` + strconv.Itoa(j) + `">` + rellenoEx(g.color(claseCascada(g.Totals, j, v))) + `</cx:dataPt>`)
			}
		case !jerarquia:
			series.WriteString(rellenoEx(g.color(k)))
		}
		if g.Labels || jerarquia { // en una jerarquía el nombre va siempre dentro
			series.WriteString(`<cx:dataLabels><cx:visibility seriesName="0" categoryName="` + bit(jerarquia) + `" value="` + bit(g.Labels) + `"/></cx:dataLabels>`)
		}
		series.WriteString(`<cx:dataId val="` + i + `"/>` + formaEx(g))
		if g.Type == "pareto" {
			series.WriteString(`<cx:axisId val="1"/></cx:series><cx:series layoutId="paretoLine" ownerIdx="0"><cx:spPr><a:ln w="25400"><a:solidFill><a:srgbClr val="` +
				strings.ToUpper(strings.TrimPrefix(g.color(1), "#")) + `"/></a:solidFill></a:ln></cx:spPr><cx:axisId val="2"/>`)
		}
		series.WriteString(`</cx:series>`)
	}
	leyenda := ""
	if g.Legend != "none" {
		pos := map[string]string{"": "b", "bottom": "b", "top": "t", "right": "r"}[g.Legend]
		leyenda = `<cx:legend pos="` + pos + `" align="ctr" overlay="0"/>`
	}
	return xmlHeader + `<cx:chartSpace xmlns:a="` + nsDrawing + `" xmlns:r="` + nsRelX + `" xmlns:cx="` + nsChartex + `">` +
		`<cx:chartData>` + datos.String() + `</cx:chartData><cx:chart>` + tituloEx(g.Title, ` pos="t" align="ctr" overlay="0"`) +
		`<cx:plotArea><cx:plotAreaRegion>` + series.String() + `</cx:plotAreaRegion>` + ejesEx(g) + `</cx:plotArea>` + leyenda +
		`</cx:chart></cx:chartSpace>`
}

// claseCascada es la del punto j, que es su color: 0 sube, 1 baja, 2 es un total.
func claseCascada(totales []int, j int, v float64) int {
	switch {
	case slices.Contains(totales, j):
		return 2
	case v < 0:
		return 1
	}
	return 0
}

func valoresDe(sd sheetData, r rango) []float64 {
	var out []float64
	for f := r.r1; f <= r.r2; f++ {
		for c := r.c1; c <= r.c2; c++ {
			v, _ := sd.valorCelda(f, c)
			n, _ := v.(float64)
			out = append(out, n)
		}
	}
	return out
}

// formaEx es el `cx:layoutPr`: lo que cada tipo tiene de suyo.
func formaEx(g sheetChart) string {
	var x string
	switch g.Type {
	case "waterfall":
		x = `<cx:visibility connectorLines="1"/><cx:subtotals>`
		for _, i := range g.Totals {
			x += `<cx:idx val="` + strconv.Itoa(i) + `"/>`
		}
		x += `</cx:subtotals>`
	case "histogram":
		x = `<cx:binning intervalClosed="r">`
		if g.Bins > 0 {
			x += `<cx:binCount val="` + strconv.Itoa(g.Bins) + `"/>`
		}
		x += `</cx:binning>`
	case "pareto":
		x = `<cx:aggregation/>`
	case "box":
		x = `<cx:visibility meanLine="0" meanMarker="1" nonoutliers="0" outliers="1"/><cx:statistics quartileMethod="exclusive"/>`
	case "treemap":
		x = `<cx:parentLabelLayout val="overlapping"/>`
	default:
		return ""
	}
	return `<cx:layoutPr>` + x + `</cx:layoutPr>`
}

func ejesEx(g sheetChart) string {
	if g.Type == "treemap" || g.Type == "sunburst" {
		return ""
	}
	hueco := map[string]string{"histogram": "0", "pareto": "0.4", "funnel": "0.06", "box": "1"}[g.Type]
	if hueco == "" {
		hueco = "0.5"
	}
	out := `<cx:axis id="0"><cx:catScaling gapWidth="` + hueco + `"/>` + tituloEx(g.XTitle, "") + `<cx:tickLabels/></cx:axis>`
	if g.Type == "funnel" {
		return out
	}
	reticula := ""
	if g.Grid == nil || *g.Grid {
		reticula = `<cx:majorGridlines/>`
	}
	out += `<cx:axis id="1"><cx:valScaling/>` + tituloEx(g.YTitle, "") + reticula + `<cx:tickLabels/></cx:axis>`
	if g.Type == "pareto" {
		out += `<cx:axis id="2"><cx:valScaling max="1" min="0"/><cx:units unit="percentage"/><cx:tickLabels/></cx:axis>`
	}
	return out
}

// ---- desde Excel ----

type textoEx struct {
	V    []string `xml:"tx>txData>v"`
	Rico []string `xml:"tx>rich>p>r>t"`
	Pr   []string `xml:"txPr>p>r>t"`
}

func (t *textoEx) texto() string {
	if t == nil {
		return ""
	}
	for _, partes := range [][]string{t.V, t.Rico, t.Pr} {
		if s := strings.Join(partes, ""); s != "" {
			return s
		}
	}
	return ""
}

type dimensionEx struct {
	F struct {
		Ref string `xml:",chardata"`
		Dir string `xml:"dir,attr"`
	} `xml:"f"`
	Nivel []struct {
		Puntos []struct {
			Idx int    `xml:"idx,attr"`
			V   string `xml:",chardata"`
		} `xml:"pt"`
	} `xml:"lvl"`
}

type datoEx struct {
	ID   string        `xml:"id,attr"`
	Cat  []dimensionEx `xml:"strDim"`
	Nums []dimensionEx `xml:"numDim"`
}

type serieEx struct {
	Forma   string  `xml:"layoutId,attr"`
	Oculta  string  `xml:"hidden,attr"`
	Nombre  string  `xml:"tx>txData>f"`
	Relleno valXlsx `xml:"spPr>solidFill>srgbClr"`
	Linea   valXlsx `xml:"spPr>ln>solidFill>srgbClr"`
	Puntos  []struct {
		Idx     int     `xml:"idx,attr"`
		Relleno valXlsx `xml:"spPr>solidFill>srgbClr"`
	} `xml:"dataPt"`
	Etiquetas *struct {
		Ver *struct {
			Valor string `xml:"value,attr"`
		} `xml:"visibility"`
	} `xml:"dataLabels"`
	Dato       valXlsx `xml:"dataId"`
	Intervalos *struct {
		Cuantos valTexto `xml:"binCount"`
		Ancho   valTexto `xml:"binSize"`
	} `xml:"layoutPr>binning"`
	Totales []valXlsx `xml:"layoutPr>subtotals>idx"`
}

// valTexto es un número que unos escriben en `val` (Office) y otros como texto (el esquema).
type valTexto struct {
	Val   string `xml:"val,attr"`
	Texto string `xml:",chardata"`
}

func (v valTexto) numero() float64 {
	s := v.Val
	if s == "" {
		s = strings.TrimSpace(v.Texto)
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0
	}
	return n
}

// nombresDeGrafico son los `_xlchart.…` que Excel pone en el libro al guardar uno de estos
// gráficos: sus referencias van con ese nombre en vez de con el rango.
func nombresDeGrafico(defs []xlsxDefinedName) map[string]string {
	out := map[string]string{}
	for _, d := range defs {
		if strings.HasPrefix(d.Name, prefijoNombreGrafico) {
			out[d.Name] = strings.TrimSpace(d.Ref)
		}
	}
	return out
}

const prefijoNombreGrafico = "_xlchart."

// esChartex dice si la parte es un gráfico de chartex y no uno de DrawingML.
func esChartex(raw []byte) bool {
	var raiz struct{ XMLName xml.Name }
	return xml.Unmarshal(raw, &raiz) == nil && raiz.XMLName.Space == nsChartex
}

//nolint:gocyclo,gocognit // una rama por cosa que el editor sabe de un gráfico
func graficoDeChartex(raw []byte, nombres map[string]string) (sheetChart, bool) {
	var cs struct {
		Datos   []datoEx  `xml:"chartData>data"`
		Titulo  *textoEx  `xml:"chart>title"`
		Series  []serieEx `xml:"chart>plotArea>plotAreaRegion>series"`
		Leyenda *struct {
			Pos string `xml:"pos,attr"`
		} `xml:"chart>legend"`
		Ejes []struct {
			Cat      *struct{} `xml:"catScaling"`
			Titulo   *textoEx  `xml:"title"`
			Reticula *struct{} `xml:"majorGridlines"`
		} `xml:"chart>plotArea>axis"`
	}
	if xml.Unmarshal(raw, &cs) != nil {
		return sheetChart{}, false
	}
	linea := slices.ContainsFunc(cs.Series, func(s serieEx) bool { return s.Forma == "paretoLine" })
	g := sheetChart{Title: cs.Titulo.texto()}
	var leidas []serieLeida
	for _, s := range cs.Series {
		if verdad(s.Oculta, false) {
			continue
		}
		if s.Forma == "paretoLine" {
			g.Colors = ponerColorEx(g.Colors, 1, s.Linea)
			continue
		}
		tipo := tipoDeForma(s, linea)
		if tipo == "" || g.Type != "" && (tipo != g.Type || tipo != "box") {
			continue // un mapa, o más series de las que se pintan
		}
		g.Type = tipo
		i := slices.IndexFunc(cs.Datos, func(d datoEx) bool { return d.ID == s.Dato.Val })
		if i < 0 || len(cs.Datos[i].Nums) == 0 {
			continue
		}
		ref := func(f string) string {
			f = strings.TrimSpace(f)
			if r, ok := nombres[f]; ok {
				return r
			}
			return f
		}
		nums := cs.Datos[i].Nums[0]
		l := serieLeida{Tx: ref(s.Nombre), Val: ref(nums.F.Ref)}
		if len(cs.Datos[i].Cat) > 0 {
			l.Cat = ref(cs.Datos[i].Cat[0].F.Ref)
		}
		g.ByRow = g.ByRow || nums.F.Dir == "row"
		g.Colors = ponerColorEx(g.Colors, len(leidas), s.Relleno)
		leidas = append(leidas, l)
		if s.Etiquetas != nil && (s.Etiquetas.Ver == nil || verdad(s.Etiquetas.Ver.Valor, false)) {
			g.Labels = true
		}
		completarEx(&g, s, nums)
	}
	porFilas := g.ByRow
	rangoYSentido(&g, leidas)
	g.ByRow = g.ByRow || porFilas
	switch {
	case cs.Leyenda == nil:
		g.Legend = "none"
	case cs.Leyenda.Pos == "t":
		g.Legend = "top"
	case cs.Leyenda.Pos == "r" || cs.Leyenda.Pos == "l":
		g.Legend = "right"
	}
	conValores := false
	for _, e := range cs.Ejes {
		switch {
		case e.Cat != nil:
			g.XTitle = e.Titulo.texto()
		case !conValores: // el segundo de un Pareto es el del porcentaje
			conValores = true
			g.YTitle = e.Titulo.texto()
			if e.Reticula == nil {
				no := false
				g.Grid = &no
			}
		}
	}
	return g, g.Type != "" && g.Range != ""
}

func ponerColorEx(colores []string, k int, c valXlsx) []string {
	if c.Val == "" {
		return colores
	}
	return ponerColor(colores, k, "#"+c.Val)
}

// tipoDeForma es el tipo del editor de un `layoutId`; "" si no lo pinta (un mapa).
func tipoDeForma(s serieEx, linea bool) string {
	if s.Forma == "clusteredColumn" {
		if linea && s.Intervalos == nil {
			return "pareto"
		}
		return "histogram"
	}
	for tipo, x := range graficosEx {
		if x.forma == s.Forma {
			return tipo
		}
	}
	return ""
}

// completarEx lee lo que cada tipo tiene de suyo.
func completarEx(g *sheetChart, s serieEx, nums dimensionEx) {
	valores := map[int]float64{}
	lo, hi := math.Inf(1), math.Inf(-1)
	if len(nums.Nivel) > 0 {
		for _, p := range nums.Nivel[0].Puntos {
			if v, err := strconv.ParseFloat(strings.TrimSpace(p.V), 64); err == nil {
				valores[p.Idx], lo, hi = v, math.Min(lo, v), math.Max(hi, v)
			}
		}
	}
	switch g.Type {
	case "waterfall":
		for _, t := range s.Totales {
			g.Totals = append(g.Totals, t.entero())
		}
		vistos := map[int]bool{}
		for _, p := range s.Puntos {
			if k := claseCascada(g.Totals, p.Idx, valores[p.Idx]); !vistos[k] {
				vistos[k] = true
				g.Colors = ponerColorEx(g.Colors, k, p.Relleno)
			}
		}
	case "histogram":
		if s.Intervalos == nil {
			return
		}
		n := s.Intervalos.Cuantos.numero()
		if ancho := s.Intervalos.Ancho.numero(); n == 0 && ancho > 0 && hi > lo { // aquí se dice cuántos, no su ancho
			n = math.Ceil((hi - lo) / ancho)
		}
		g.Bins = int(math.Min(math.Max(n, 0), maxIntervalos))
	}
}

// maxIntervalos es el tope de un histograma en los editores.
const maxIntervalos = 100
