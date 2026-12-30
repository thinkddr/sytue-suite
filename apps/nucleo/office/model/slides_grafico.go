// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"maps"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
	"git.sytue.eu/sytue/one/apps/nucleo/office/graficos"
)

// Gráficos de Diapos en `.pptx` (`c:chart`, ECMA-376 §21.2), de ida y de vuelta: columnas,
// barras, líneas, áreas, circular y anillo, con su título, su leyenda, sus valores y sus
// colores. Los datos van dos veces, como en PowerPoint: escritos en el gráfico, que es lo que
// se pinta, y en un libro incrustado, que es el que abre «Editar datos».

// slideChart es el `SlideChart` de la web.
type slideChart struct {
	Type string     `json:"type"`
	Grid [][]string `json:"grid"`
	// Variant, si casa con el tipo, es barh (bar), area (line) o doughnut (pie).
	Variant string   `json:"variant,omitempty"`
	Title   string   `json:"title,omitempty"`
	Legend  string   `json:"legend,omitempty"`
	Labels  bool     `json:"labels,omitempty"`
	Colors  []string `json:"colors,omitempty"`
}

// figura es el mismo gráfico como lo pintan la escena y las figuras de Docus.
func (g *slideChart) figura() *figuras.Grafico {
	return &figuras.Grafico{
		Tipo: g.Type, Rejilla: g.Grid, Variante: g.Variant, Titulo: g.Title, Leyenda: g.Legend, Etiquetas: &g.Labels, Colores: g.Colors,
	}
}

func graficoDeFigura(g *figuras.Grafico) *slideChart {
	return &slideChart{Type: g.Tipo, Grid: g.Rejilla, Variant: g.Variante, Title: g.Titulo, Legend: g.Leyenda, Labels: g.ConEtiquetas(), Colors: g.Colores}
}

// coloresDeSerie son los de serie de un gráfico, por su puesto (CHART_SERIES de la web).
var coloresDeSerie = [7]string{"2563EB", "DC2626", "16A34A", "7C3AED", "D97706", "DB2777", "0D9488"}

// clase es el gráfico que se pinta: su variante si casa con su tipo; si no, el tipo.
func (g *slideChart) clase() string {
	if map[string]string{"barh": "bar", "area": "line", "doughnut": "pie"}[g.Variant] == g.Type && g.Variant != "" {
		return g.Variant
	}
	return g.Type
}

func (g *slideChart) color(k int) string {
	if k < len(g.Colors) {
		if c := g.Colors[k]; len(c) == 7 && c[0] == '#' && isHex(c[1:]) {
			return strings.ToUpper(c[1:])
		}
	}
	return coloresDeSerie[k%len(coloresDeSerie)]
}

func tituloGrafico(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	return string(r[:min(len(r), 120)])
}

const (
	nsGrafico      = "http://schemas.openxmlformats.org/drawingml/2006/chart"
	relIncrustado  = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/package"
	tipoGrafico    = "application/vnd.openxmlformats-officedocument.drawingml.chart+xml"
	tipoLibro      = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	tipoLibroXML   = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	tipoHojaXML    = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"
	maxFilasImport = 500 // por encima, los datos de un gráfico entran como tabla
)

// grafico escribe una caja de gráfico: su marco, su parte `c:chart` y su libro. Sin datos que
// pintar no sale nada, como en el editor.
func (pb *pptxBuild) grafico(id int, box slideBox, rels *relSet) string {
	if box.Chart == nil {
		return ""
	}
	n := strconv.Itoa(pb.chartN + 1)
	partes, ok := partesDeGrafico(box.Chart, acotar(box.H/100*float64(pb.h)/emuPorPunto*0.06, 7, 11), n, "ppt/")
	if !ok {
		return ""
	}
	pb.chartN++
	maps.Copy(pb.media, partes)
	pb.types["xlsx"] = tipoLibro
	if pb.partes == nil {
		pb.partes = map[string]string{}
	}
	pb.partes["ppt/charts/chart"+n+".xml"] = tipoGrafico
	rid := rels.add(relGrafico, "../charts/chart"+n+".xml", "")
	return pb.marcoDML(id, "Chart", box, rels) + `<a:graphicData uri="` + nsGrafico + `"><c:chart xmlns:c="` + nsGrafico +
		`" r:id="` + rid + `"/></a:graphicData></a:graphic></p:graphicFrame>`
}

// partesDeGrafico son la parte `c:chart` número n de un paquete de Office, su libro y la relación
// entre los dos; false si no hay datos que pintar.
func partesDeGrafico(g *slideChart, letra float64, n, carpeta string) (map[string][]byte, bool) {
	rotulos, series := graficos.Datos(g.Grid)
	series = series[:min(len(series), len(coloresDeSerie))]
	if len(rotulos) == 0 || len(series) == 0 {
		return nil, false
	}
	libro, err := libroDeGrafico(rotulos, series)
	if err != nil {
		return nil, false
	}
	rels := &relSet{}
	incrustado := rels.add(relIncrustado, "../embeddings/Microsoft_Excel_Sheet"+n+".xlsx", "")
	return map[string][]byte{
		carpeta + "embeddings/Microsoft_Excel_Sheet" + n + ".xlsx": libro,
		carpeta + "charts/chart" + n + ".xml":                      []byte(graficoXML(g, rotulos, series, letra, incrustado)),
		carpeta + "charts/_rels/chart" + n + ".xml.rels":           []byte(rels.xml()),
	}, true
}

func numeroXML(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// graficoXML es la parte `c:chartSpace`.
func graficoXML(g *slideChart, rotulos []string, series []graficos.Serie, letra float64, libro string) string {
	clase := g.clase()
	redondo := g.Type == "pie"
	if redondo {
		series = series[:1]
	}
	pt := func(v float64) string { return strconv.Itoa(int(math.Round(v * 100))) }
	texto := func(tag string, sz float64) string {
		return `<c:` + tag + `><a:bodyPr/><a:lstStyle/><a:p><a:pPr><a:defRPr sz="` + pt(sz) +
			`"><a:solidFill><a:schemeClr val="tx1"/></a:solidFill></a:defRPr></a:pPr><a:endParaRPr lang="es-ES"/></a:p></c:` + tag + `>`
	}
	var b strings.Builder
	b.WriteString(xmlHeader + `<c:chartSpace xmlns:c="` + nsGrafico + `" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
		`xmlns:r="` + nsRelaciones + `"><c:roundedCorners val="0"/><c:chart>`)
	if t := tituloGrafico(g.Title); t != "" {
		b.WriteString(`<c:title><c:tx><c:rich><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang="es-ES" sz="` + pt(letra*1.35) + `" b="0"/><a:t>` +
			xmlEscape(t) + `</a:t></a:r></a:p></c:rich></c:tx><c:overlay val="0"/></c:title><c:autoTitleDeleted val="0"/>`)
	} else {
		b.WriteString(`<c:autoTitleDeleted val="1"/>`)
	}
	b.WriteString(`<c:plotArea><c:layout/>`)
	tag := map[string]string{"line": "lineChart", "area": "areaChart", "pie": "pieChart", "doughnut": "doughnutChart"}[clase]
	tag = cmp.Or(tag, "barChart")
	b.WriteString(`<c:` + tag + `>`)
	switch tag {
	case "barChart":
		dir := "col"
		if clase == "barh" {
			dir = "bar"
		}
		b.WriteString(`<c:barDir val="` + dir + `"/><c:grouping val="clustered"/><c:varyColors val="0"/>`)
	case "lineChart", "areaChart":
		b.WriteString(`<c:grouping val="standard"/><c:varyColors val="0"/>`)
	default:
		b.WriteString(`<c:varyColors val="1"/>`)
	}
	for k, s := range series {
		b.WriteString(serieXML(g, clase, tag, k, s, rotulos))
	}
	switch tag {
	case "barChart":
		b.WriteString(`<c:gapWidth val="40"/><c:axId val="111"/><c:axId val="222"/>`)
	case "lineChart":
		b.WriteString(`<c:marker val="0"/><c:axId val="111"/><c:axId val="222"/>`)
	case "areaChart":
		b.WriteString(`<c:axId val="111"/><c:axId val="222"/>`)
	case "pieChart":
		b.WriteString(`<c:firstSliceAng val="0"/>`)
	case "doughnutChart":
		b.WriteString(`<c:firstSliceAng val="0"/><c:holeSize val="58"/>`)
	}
	b.WriteString(`</c:` + tag + `>`)
	if !redondo {
		cat, val := "b", "l"
		if clase == "barh" {
			cat, val = "l", "b"
		}
		linea := func(hex string) string {
			return `<a:ln w="9525"><a:solidFill><a:srgbClr val="` + hex + `"/></a:solidFill></a:ln>`
		}
		b.WriteString(`<c:catAx><c:axId val="111"/><c:scaling><c:orientation val="minMax"/></c:scaling><c:delete val="0"/><c:axPos val="` + cat +
			`"/><c:numFmt formatCode="General" sourceLinked="0"/><c:majorTickMark val="none"/><c:minorTickMark val="none"/><c:tickLblPos val="low"/>` +
			`<c:spPr>` + linea("94A3B8") + `</c:spPr><c:crossAx val="222"/><c:crosses val="autoZero"/><c:auto val="0"/><c:lblAlgn val="ctr"/>` +
			`<c:lblOffset val="100"/><c:noMultiLvlLbl val="1"/></c:catAx>` +
			`<c:valAx><c:axId val="222"/><c:scaling><c:orientation val="minMax"/></c:scaling><c:delete val="0"/><c:axPos val="` + val +
			`"/><c:majorGridlines><c:spPr>` + linea("E2E8F0") + `</c:spPr></c:majorGridlines><c:numFmt formatCode="General" sourceLinked="0"/>` +
			`<c:majorTickMark val="none"/><c:minorTickMark val="none"/><c:tickLblPos val="nextTo"/><c:spPr><a:ln><a:noFill/></a:ln></c:spPr>` +
			`<c:crossAx val="111"/><c:crosses val="autoZero"/><c:crossBetween val="between"/></c:valAx>`)
	}
	b.WriteString(`</c:plotArea>`)
	if pos := map[string]string{"bottom": "b", "right": "r"}[g.Legend]; pos != "" {
		b.WriteString(`<c:legend><c:legendPos val="` + pos + `"/><c:overlay val="0"/></c:legend>`)
	}
	b.WriteString(`<c:plotVisOnly val="1"/><c:dispBlanksAs val="gap"/></c:chart>` + texto("txPr", letra) +
		`<c:externalData r:id="` + libro + `"><c:autoUpdate val="0"/></c:externalData></c:chartSpace>`)
	return b.String()
}

// serieXML es una `c:ser`: su nombre, su color, sus valores escritos y los datos, con la
// referencia al libro incrustado.
func serieXML(g *slideChart, clase, tag string, k int, s graficos.Serie, rotulos []string) string {
	col := columnaHoja(k + 1)
	ultima := strconv.Itoa(len(rotulos) + 1)
	ks := strconv.Itoa(k)
	relleno := func(hex, alfa string) string {
		if alfa != "" {
			return `<a:solidFill><a:srgbClr val="` + hex + `"><a:alpha val="` + alfa + `"/></a:srgbClr></a:solidFill>`
		}
		return `<a:solidFill><a:srgbClr val="` + hex + `"/></a:solidFill>`
	}
	var b strings.Builder
	b.WriteString(`<c:ser><c:idx val="` + ks + `"/><c:order val="` + ks + `"/><c:tx><c:strRef><c:f>Sheet1!$` + col + `$1</c:f><c:strCache>` +
		`<c:ptCount val="1"/><c:pt idx="0"><c:v>` + xmlEscape(s.Nombre) + `</c:v></c:pt></c:strCache></c:strRef></c:tx>`)
	switch tag {
	case "lineChart":
		b.WriteString(`<c:spPr><a:ln w="25400" cap="rnd">` + relleno(g.color(k), "") + `<a:round/></a:ln></c:spPr><c:marker><c:symbol val="none"/></c:marker>`)
	case "areaChart":
		b.WriteString(`<c:spPr>` + relleno(g.color(k), "25000") + `<a:ln w="25400">` + relleno(g.color(k), "") + `</a:ln></c:spPr>`)
	case "barChart":
		b.WriteString(`<c:spPr>` + relleno(g.color(k), "") + `</c:spPr><c:invertIfNegative val="0"/>`)
	default: // cada porción, su color
		for i := range rotulos {
			b.WriteString(`<c:dPt><c:idx val="` + strconv.Itoa(i) + `"/><c:bubble3D val="0"/><c:spPr>` + relleno(g.color(i), "") +
				`<a:ln w="19050">` + relleno("FFFFFF", "") + `</a:ln></c:spPr></c:dPt>`)
		}
	}
	if g.Labels {
		pos, valor, por := "", "1", "0"
		switch clase {
		case "bar", "barh":
			pos = `<c:dLblPos val="outEnd"/>`
		case "line":
			pos = `<c:dLblPos val="t"/>`
		case "pie", "doughnut":
			valor, por = "0", "1"
		}
		b.WriteString(`<c:dLbls><c:spPr><a:noFill/><a:ln><a:noFill/></a:ln></c:spPr>` + pos + `<c:showLegendKey val="0"/><c:showVal val="` + valor +
			`"/><c:showCatName val="0"/><c:showSerName val="0"/><c:showPercent val="` + por + `"/><c:showBubbleSize val="0"/></c:dLbls>`)
	}
	total := `<c:ptCount val="` + strconv.Itoa(len(rotulos)) + `"/>`
	b.WriteString(`<c:cat><c:strRef><c:f>Sheet1!$A$2:$A$` + ultima + `</c:f><c:strCache>` + total)
	for i, r := range rotulos {
		b.WriteString(`<c:pt idx="` + strconv.Itoa(i) + `"><c:v>` + xmlEscape(r) + `</c:v></c:pt>`)
	}
	b.WriteString(`</c:strCache></c:strRef></c:cat><c:val><c:numRef><c:f>Sheet1!$` + col + `$2:$` + col + `$` + ultima +
		`</c:f><c:numCache><c:formatCode>General</c:formatCode>` + total)
	for i, v := range s.Valores {
		b.WriteString(`<c:pt idx="` + strconv.Itoa(i) + `"><c:v>` + numeroXML(v) + `</c:v></c:pt>`)
	}
	b.WriteString(`</c:numCache></c:numRef></c:val>`)
	if tag == "lineChart" {
		b.WriteString(`<c:smooth val="0"/>`)
	}
	b.WriteString(`</c:ser>`)
	return b.String()
}

// columnaHoja es la letra de una columna (0 = A); un gráfico no pasa de ocho.
func columnaHoja(c int) string { return "ABCDEFGH"[c : c+1] }

// libroDeGrafico es el libro que abre PowerPoint con «Editar datos»: los rótulos en la primera
// columna y una serie en cada una de las demás.
func libroDeGrafico(rotulos []string, series []graficos.Serie) ([]byte, error) {
	texto := func(ref, v string) string {
		return `<c r="` + ref + `" t="inlineStr"><is><t xml:space="preserve">` + xmlEscape(v) + `</t></is></c>`
	}
	var h strings.Builder
	h.WriteString(`<row r="1">`)
	for k, s := range series {
		h.WriteString(texto(columnaHoja(k+1)+"1", s.Nombre))
	}
	h.WriteString(`</row>`)
	for i, r := range rotulos {
		n := strconv.Itoa(i + 2)
		h.WriteString(`<row r="` + n + `">` + texto("A"+n, r))
		for k, s := range series {
			if i < len(s.Valores) {
				h.WriteString(`<c r="` + columnaHoja(k+1) + n + `"><v>` + numeroXML(s.Valores[i]) + `</v></c>`)
			}
		}
		h.WriteString(`</row>`)
	}
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	raiz, libro := &relSet{}, &relSet{}
	raiz.add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument", "xl/workbook.xml", "")
	hoja := libro.add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet", "worksheets/sheet1.xml", "")
	return zipPackageBytes(map[string][]byte{
		"[Content_Types].xml": []byte(xmlHeader + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="` + tipoLibroXML + `"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="` + tipoHojaXML + `"/></Types>`),
		"_rels/.rels": []byte(raiz.xml()),
		"xl/workbook.xml": []byte(xmlHeader + `<workbook ` + ns + ` xmlns:r="` + nsRelaciones + `"><sheets><sheet name="Sheet1" sheetId="1" r:id="` +
			hoja + `"/></sheets></workbook>`),
		"xl/_rels/workbook.xml.rels": []byte(libro.xml()),
		"xl/worksheets/sheet1.xml":   []byte(xmlHeader + `<worksheet ` + ns + `><sheetData>` + h.String() + `</sheetData></worksheet>`),
	})
}

// --- Leer ---

// clasesDeGrafico son los gráficos del formato que el editor sabe pintar.
var clasesDeGrafico = map[string]slideChart{
	"barChart": {Type: "bar"}, "bar3DChart": {Type: "bar"},
	"lineChart": {Type: "line"}, "line3DChart": {Type: "line"},
	"areaChart": {Type: "line", Variant: "area"}, "area3DChart": {Type: "line", Variant: "area"},
	"pieChart": {Type: "pie"}, "pie3DChart": {Type: "pie"},
	"doughnutChart": {Type: "pie", Variant: "doughnut"},
}

// graficoDePPTX lee una parte `c:chart` como gráfico del editor; nil si no se puede sin perder
// nada (de dispersión, combinado, con una serie que se llama como un número: la rejilla del
// editor la tomaría por un dato…), y entonces entra como tabla, con todos sus valores.
func (p *pptxDec) graficoDePPTX(raw []byte) *slideChart {
	var root xnode
	if len(raw) == 0 || xml.Unmarshal(raw, &root) != nil {
		return nil
	}
	ch := root.kid("chart")
	if ch == nil || ch.kid("plotArea") == nil {
		return nil
	}
	plot, g, ok := unicoGrafico(ch.kid("plotArea"))
	if !ok || !p.leerSeries(&g, plot) {
		return nil
	}
	if d := plot.kid("barDir"); d != nil && d.attr("val") == "bar" {
		g.Variant = "barh"
	}
	if t := ch.kid("title"); t != nil {
		g.Title = tituloGrafico(textoNodoChart(t))
		if g.Title == "" && len(g.Grid[0]) == 2 {
			g.Title = tituloGrafico(g.Grid[0][1]) // el título automático es el nombre de su serie
		}
	}
	if l := ch.kid("legend"); l != nil {
		g.Legend = "right"
		if pos := l.kid("legendPos"); pos != nil && (pos.attr("val") == "b" || pos.attr("val") == "t") {
			g.Legend = "bottom"
		}
	}
	plot.each("dLbls", func(d *xnode) {
		for _, n := range []string{"showVal", "showPercent"} {
			if v := d.kid(n); v != nil && (v.attr("val") == "" || verdadero(v.attr("val"))) {
				g.Labels = true
			}
		}
	})
	return &g
}

// unicoGrafico es el gráfico de un área de trazado, si es uno solo y el editor lo sabe pintar.
func unicoGrafico(area *xnode) (plot *xnode, g slideChart, ok bool) {
	for i := range area.Kids {
		k := &area.Kids[i]
		if !strings.HasSuffix(k.XMLName.Local, "Chart") {
			continue
		}
		clase, sabe := clasesDeGrafico[k.XMLName.Local]
		if !sabe || plot != nil {
			return nil, g, false
		}
		plot, g = k, clase
	}
	return plot, g, plot != nil
}

// serieDePPTX es una serie de un fichero, con sus valores ya como los escribe el editor.
type serieDePPTX struct {
	nombre  string
	rotulos []string
	valores []string
}

func leerSerieDePPTX(ser *xnode, k int) (s serieDePPTX, ok bool) {
	s.nombre = cmp.Or(textoNodoChart(ser.kid("tx")), "Serie "+strconv.Itoa(k+1))
	if _, _, num := graficos.Celda(s.nombre); num {
		return s, false
	}
	s.rotulos, s.valores = puntosPorIndice(ser.kid("cat")), puntosPorIndice(ser.kid("val"))
	for j, v := range s.valores {
		if v == "" {
			continue
		}
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return s, false
		}
		s.valores[j] = strings.Replace(numeroXML(n), ".", ",", 1)
	}
	return s, true
}

// leerSeries pone en el gráfico la rejilla y los colores de las series de `plot`.
func (p *pptxDec) leerSeries(g *slideChart, plot *xnode) bool {
	var series []serieDePPTX
	var rotulos []string
	filas := 0
	for i := range plot.Kids {
		ser := &plot.Kids[i]
		if ser.XMLName.Local != "ser" {
			continue
		}
		s, ok := leerSerieDePPTX(ser, len(series))
		if !ok {
			return false
		}
		if len(s.rotulos) > len(rotulos) {
			rotulos = s.rotulos
		}
		filas = max(filas, len(s.rotulos), len(s.valores))
		g.Colors = append(g.Colors, p.colorDeSerie(ser, len(series)))
		series = append(series, s)
	}
	if len(series) == 0 || len(series) > len(coloresDeSerie) || filas == 0 || filas > maxFilasImport {
		return false
	}
	en := func(v []string, r int) string {
		if r < len(v) {
			return v[r]
		}
		return ""
	}
	cab := []string{""}
	for _, s := range series {
		cab = append(cab, s.nombre)
	}
	g.Grid = [][]string{cab}
	for r := range filas {
		fila := []string{en(rotulos, r)}
		if len(rotulos) == 0 {
			fila[0] = strconv.Itoa(r + 1)
		}
		for _, s := range series {
			fila = append(fila, en(s.valores, r))
		}
		g.Grid = append(g.Grid, fila)
	}
	if g.Type == "pie" {
		g.Colors = p.coloresDePorciones(plot.kid("ser"), filas)
	}
	g.sinColoresDeSerie()
	return true
}

// sinColoresDeSerie quita del final los colores que no dicen nada («» es el de su puesto).
func (g *slideChart) sinColoresDeSerie() {
	for len(g.Colors) > 0 && g.Colors[len(g.Colors)-1] == "" {
		g.Colors = g.Colors[:len(g.Colors)-1]
	}
	if len(g.Colors) == 0 {
		g.Colors = nil
	}
}

// colorDeSerie es el color que el fichero da a una serie («#RRGGBB»); "" si no lo dice o es el
// que ya le toca.
func (p *pptxDec) colorDeSerie(n *xnode, k int) string {
	pr := n.kid("spPr")
	if pr == nil {
		return ""
	}
	relleno := pr.kid("solidFill")
	if ln := pr.kid("ln"); relleno == nil && ln != nil {
		relleno = ln.kid("solidFill")
	}
	if relleno == nil {
		return ""
	}
	c, ok := p.colorDeNodo(relleno)
	if !ok || c.hex() == coloresDeSerie[k%len(coloresDeSerie)] {
		return ""
	}
	return "#" + c.hex()
}

func (p *pptxDec) coloresDePorciones(ser *xnode, filas int) []string {
	out := make([]string, filas)
	for i := range ser.Kids {
		d := &ser.Kids[i]
		if d.XMLName.Local != "dPt" || d.kid("idx") == nil {
			continue
		}
		if k := atoiDefault(d.kid("idx").attr("val"), -1); k >= 0 && k < filas {
			out[k] = p.colorDeSerie(d, k)
		}
	}
	return out
}

// puntosPorIndice son los valores de una `c:cat` o una `c:val`, cada uno en su sitio: un punto
// que falta deja su hueco.
func puntosPorIndice(n *xnode) []string {
	if n == nil {
		return nil
	}
	var out []string
	n.each("pt", func(pt *xnode) {
		k := atoiDefault(pt.attr("idx"), len(out))
		if k < 0 || k > maxFilasImport {
			return
		}
		for len(out) <= k {
			out = append(out, "")
		}
		if v := pt.kid("v"); v != nil {
			out[k] = strings.TrimSpace(v.Text)
		}
	})
	return out
}
