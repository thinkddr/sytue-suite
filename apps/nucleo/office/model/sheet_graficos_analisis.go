// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"reflect"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// # El eje, la tendencia y las barras de error de un gráfico, en Excel y en Calc
//
// Cómo se calculan y se pintan está en office/aspecto; aquí, cómo se escriben y se leen. Las dos
// oficinas ponen la tendencia y las barras de error en cada serie, y el editor, en el gráfico o en
// una serie suelta: al volver van en el gráfico si todas llevan lo mismo.

// analisisSerie son la tendencia y las barras de error: las del gráfico o las de una serie.
type analisisSerie aspecto.Analisis

// analisisGrafico son esos campos de un gráfico, con los nombres del editor.
type analisisGrafico struct {
	// Percent reparte cada categoría de un apilado al 100 %.
	Percent bool `json:"percent,omitempty"`
	// Min y Max son los límites del eje de valores (el principal), y Log, su escala.
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	Log bool     `json:"log,omitempty"`
	// Los del eje secundario.
	SecMin *float64 `json:"secMin,omitempty"` //nolint:tagliatelle // el nombre lo fija el editor
	SecMax *float64 `json:"secMax,omitempty"` //nolint:tagliatelle // el nombre lo fija el editor
	SecLog bool     `json:"secLog,omitempty"` //nolint:tagliatelle // el nombre lo fija el editor
	analisisSerie
	// SeriesAnalysis son las de las series que no llevan las del gráfico, por su puesto: nil son las
	// del gráfico, y vacías, ninguna.
	SeriesAnalysis []*analisisSerie `json:"seriesAnalysis,omitempty"` //nolint:tagliatelle // el nombre lo fija el editor
	// Blanks es uno de aspecto.Huecos: lo que hace una línea en una celda sin número.
	Blanks string `json:"blanks,omitempty"`
}

var (
	tendenciasXlsx = map[string]string{
		"linear": "linear", "avg": "movingAvg", "exp": "exp", "log": "log", "power": "power", "poly": "poly",
	}
	tendenciasODS = map[string]string{
		"linear": "linear", "avg": "moving-average", "exp": "exponential", "log": "logarithmic", "power": "power", "poly": "polynomial",
	}
	erroresXlsx = map[string]string{"stderr": "stdErr", "percent": "percentage", "stdev": "stdDev", "fixed": "fixedVal", "custom": "cust"}
	huecosODS   = map[string]string{"": "use-zero", "gap": "leave-gap", "span": "ignore"}
	erroresODS  = map[string]string{
		"stderr": "standard-error", "percent": "percentage", "stdev": "standard-deviation", "fixed": "constant", "custom": "cell-range",
	}
)

// queDa es la clave que lleva ese valor; "" si ninguna.
func queDa(m map[string]string, valor string) string {
	for k, v := range m {
		if v == valor && valor != "" {
			return k
		}
	}
	return ""
}

// puntosDe y gradoDe son los de una media móvil y una polinómica, entre sus topes.
func puntosDe(n int) int { return min(max(n, aspecto.MinPeriodo), aspecto.MaxPeriodo) }

func gradoDe(n int) int { return min(max(n, aspecto.MinGrado), aspecto.MaxGrado) }

// porcentual, conLimites y conAnalisis dicen qué admite el gráfico, con las reglas del editor.
func (g sheetChart) porcentual() bool { return g.Stacked && g.Percent && aspecto.Apilable(g.Type) }

func (g sheetChart) conLimites() bool {
	return aspecto.Grafico{Type: g.Type, Stacked: g.Stacked, Percent: g.Percent}.AdmiteLimites()
}

func (g sheetChart) conAnalisis() bool {
	return aspecto.AdmiteTendencia(g.Type, g.Stacked && aspecto.Apilable(g.Type))
}

// limites son los del eje de valores que se pueden escribir, y si es logarítmico: con los del
// documento sin repasar, un mínimo por encima del máximo o un cero en la escala logarítmica son un
// fichero dañado. `sec` pide los del secundario.
func (g sheetChart) limites(sec bool) (lo, hi *float64, enLog bool) {
	if !g.conLimites() {
		return nil, nil, false
	}
	lo, hi, enLog = g.Min, g.Max, g.Log
	if sec {
		lo, hi, enLog = g.SecMin, g.SecMax, g.SecLog
	}
	vale := func(p *float64) *float64 {
		if p == nil || enLog && *p <= 0 {
			return nil
		}
		return p
	}
	lo, hi = vale(lo), vale(hi)
	if lo != nil && hi != nil && *hi <= *lo {
		hi = nil
	}
	return lo, hi, enLog
}

// barrasGrafico son unas barras de error: las de pie o las horizontales.
type barrasGrafico struct {
	tipo       string
	cantidad   *float64
	mas, menos string
}

// serie es el gráfico con la tendencia y las barras de error de la serie `k`.
func (g sheetChart) serie(k int) sheetChart {
	if k < len(g.SeriesAnalysis) && g.SeriesAnalysis[k] != nil {
		g.analisisSerie = *g.SeriesAnalysis[k]
	}
	return g
}

func (a analisisSerie) barras(x bool) barrasGrafico {
	if x {
		return barrasGrafico{a.ErrorsX, a.ErrorXValue, a.ErrorXPlus, a.ErrorXMinus}
	}
	return barrasGrafico{a.Errors, a.ErrorValue, a.ErrorPlus, a.ErrorMinus}
}

func (a *analisisSerie) ponBarras(x bool, b barrasGrafico) {
	if x {
		a.ErrorsX, a.ErrorXValue, a.ErrorXPlus, a.ErrorXMinus = b.tipo, b.cantidad, b.mas, b.menos
		return
	}
	a.Errors, a.ErrorValue, a.ErrorPlus, a.ErrorMinus = b.tipo, b.cantidad, b.mas, b.menos
}

// numero es la cantidad de unas barras de error, o la de siempre.
func (b barrasGrafico) numero() string {
	if b.cantidad != nil && *b.cantidad > 0 {
		return numeroXML(*b.cantidad)
	}
	return numeroXML(aspecto.ErrorPorDefecto(b.tipo))
}

// rangosDe son los de la serie `k` en unas de valores propios: su columna, o su fila si las series
// van por ellas. nil por el lado que no tiene.
func (b barrasGrafico) rangosDe(k int, porFilas bool) (mas, menos *rango) {
	leer := func(ref string) *rango {
		r, ok := leerRango(ref)
		switch {
		case !ok:
			return nil
		case r.r1 == r.r2: // uno solo para todas
		case porFilas && r.c1 != r.c2:
			r.r1 = min(r.r1+k, r.r2)
			r.r2 = r.r1
		default:
			r.c1 = min(r.c1+k, r.c2)
			r.c2 = r.c1
		}
		return &r
	}
	return leer(b.mas), leer(b.menos)
}

// hayBarras dice si se pueden escribir: las de valores propios necesitan un rango.
func (g sheetChart) hayBarras(x bool) (barrasGrafico, bool) {
	b := g.barras(x)
	mas, menos := b.rangosDe(0, g.ByRow)
	return b, erroresXlsx[b.tipo] != "" && g.conAnalisis() && (!x || g.Type == "scatter") && (b.tipo != "custom" || mas != nil || menos != nil)
}

// ---- xlsx ----

// escalaDeEjeXlsx es el `c:scaling` de un eje de valores, con su orden (CT_Scaling).
func escalaDeEjeXlsx(g sheetChart, sec bool) string {
	lo, hi, enLog := g.limites(sec)
	out := `<c:scaling>`
	if enLog {
		out += `<c:logBase val="10"/>`
	}
	out += `<c:orientation val="minMax"/>`
	if hi != nil {
		out += `<c:max val="` + numeroXML(*hi) + `"/>`
	}
	if lo != nil {
		out += `<c:min val="` + numeroXML(*lo) + `"/>`
	}
	return out + `</c:scaling>`
}

// tendenciaXlsx es la línea de tendencia de una serie, discontinua y de su color, como la del
// editor. El circular, el radar y lo apilado no la admiten.
func tendenciaXlsx(g sheetChart, k int) string {
	g = g.serie(k)
	tipo := tendenciasXlsx[g.Trend]
	if tipo == "" || !g.conAnalisis() {
		return ""
	}
	grano := ""
	switch g.Trend {
	case "avg":
		grano = `<c:period val="` + strconv.Itoa(puntosDe(g.TrendPeriod)) + `"/>`
	case "poly":
		grano = `<c:order val="` + strconv.Itoa(gradoDe(g.TrendOrder)) + `"/>`
	}
	atras, delante := g.alcance()
	if delante > 0 {
		grano += `<c:forward val="` + numeroXML(delante) + `"/>`
	}
	if atras > 0 {
		grano += `<c:backward val="` + numeroXML(atras) + `"/>`
	}
	eq := bit(g.TrendEq && g.Trend != "avg")
	return `<c:trendline><c:spPr><a:ln w="19050"><a:solidFill><a:srgbClr val="` + strings.ToUpper(strings.TrimPrefix(g.color(k), "#")) +
		`"/></a:solidFill><a:prstDash val="dash"/></a:ln></c:spPr><c:trendlineType val="` + tipo + `"/>` + grano +
		`<c:dispRSqr val="` + eq + `"/><c:dispEq val="` + eq + `"/></c:trendline>`
}

// alcance es lo que se prolonga la tendencia que se escribe, con los topes del editor.
func (g sheetChart) alcance() (atras, delante float64) {
	return aspecto.Grafico{Type: g.Type, Stacked: g.Stacked, Analisis: aspecto.Analisis{
		Trend: g.Trend, TrendForward: max(0, g.TrendForward), TrendBackward: max(0, g.TrendBackward),
	}}.Alcance()
}

// erroresDeSerieXlsx son las barras de error de la serie `k`, que van detrás de su tendencia: las
// horizontales y las de pie. La dirección no se dice en las barras, que solo tienen una.
func erroresDeSerieXlsx(g sheetChart, forma string, k int, hoja string) string {
	g = g.serie(k)
	out := ""
	for _, x := range []bool{true, false} {
		b, ok := g.hayBarras(x)
		if !ok {
			continue
		}
		dir := `<c:errDir val="y"/>`
		if x {
			dir = `<c:errDir val="x"/>`
		}
		if forma == "bar" || forma == "hbar" {
			dir = ""
		}
		lados, cantidad := "both", ""
		switch b.tipo {
		case "stderr":
		case "custom":
			mas, menos := b.rangosDe(k, g.ByRow)
			parte := func(nombre string, r *rango) string {
				if r == nil {
					return ""
				}
				return `<c:` + nombre + `><c:numRef><c:f>` + xmlEscape(r.absoluto(hoja)) + `</c:f></c:numRef></c:` + nombre + `>`
			}
			cantidad = parte("plus", mas) + parte("minus", menos)
			if menos == nil {
				lados = "plus"
			}
			if mas == nil {
				lados = "minus"
			}
		default:
			cantidad = `<c:val val="` + b.numero() + `"/>`
		}
		out += `<c:errBars>` + dir + `<c:errBarType val="` + lados + `"/><c:errValType val="` + erroresXlsx[b.tipo] + `"/><c:noEndCap val="0"/>` + cantidad +
			`<c:spPr><a:ln w="9525"><a:solidFill><a:srgbClr val="475569"/></a:solidFill></a:ln></c:spPr></c:errBars>`
	}
	return out
}

type tendenciaLeida struct {
	Delante valXlsx `xml:"forward"`
	Atras   valXlsx `xml:"backward"`
	Tipo    valXlsx `xml:"trendlineType"`
	Periodo valXlsx `xml:"period"`
	Grado   valXlsx `xml:"order"`
	Eq      valXlsx `xml:"dispEq"`
	R2      valXlsx `xml:"dispRSqr"`
}

type erroresLeidos struct {
	Dir  valXlsx `xml:"errDir"`
	Tipo valXlsx `xml:"errValType"`
	Val  valXlsx `xml:"val"`
	// Lados es a qué lado van: `both`, `plus` o `minus`.
	Lados valXlsx `xml:"errBarType"`
	Mas   string  `xml:"plus>numRef>f"`
	Menos string  `xml:"minus>numRef>f"`
}

type escalaLeida struct {
	Log valXlsx `xml:"logBase"`
	Min valXlsx `xml:"min"`
	Max valXlsx `xml:"max"`
}

func (v valXlsx) si() bool { return v.Val == "1" || v.Val == "true" }

// numero es su valor; nil si no lo trae.
func (v valXlsx) numero() *float64 {
	n, err := strconv.ParseFloat(v.Val, 64)
	if err != nil {
		return nil
	}
	return &n
}

// serieAnalizada es lo que lleva una serie de un fichero, con las citas de sus barras de valores
// propios: de pie y horizontales, hacia arriba y hacia abajo.
type serieAnalizada struct {
	analisisSerie
	citas [2][2]string
}

// deXlsx toma lo que lleva una serie de Excel. De unas barras con valores propios que no vienen de la
// hoja (`numLit`) no se puede guardar nada.
func (a *serieAnalizada) deXlsx(s serieLeida) {
	if s.Tend != nil {
		a.ponTendencia(queDa(tendenciasXlsx, s.Tend.Tipo.Val), s.Tend.Periodo.entero(), s.Tend.Grado.entero(), s.Tend.Eq.si() || s.Tend.R2.si())
		a.prolongar(s.Tend.Delante, s.Tend.Atras)
	}
	for _, e := range s.Errores {
		if e.Lados.Val == "plus" {
			e.Menos = ""
		}
		if e.Lados.Val == "minus" {
			e.Mas = ""
		}
		x := e.Dir.Val == "x"
		a.ponErrores(x, queDa(erroresXlsx, e.Tipo.Val), e.Val.numero())
		if e.Tipo.Val == "cust" {
			a.citar(x, e.Mas, e.Menos)
		}
	}
}

func (a *serieAnalizada) citar(x bool, mas, menos string) {
	i := 0
	if x {
		i = 1
	}
	a.citas[i] = [2]string{mas, menos}
}

// analizar guarda lo de cada serie: en el gráfico si todas llevan lo mismo, y si no, cada una lo
// suyo. `leer` da el rango de una cita de la hoja de los datos.
func (g *sheetChart) analizar(series []serieAnalizada, leer func(ref string) (rango, bool)) {
	suyas := make([]analisisSerie, min(len(series), len(coloresSerie)))
	for k := range suyas {
		s := &series[k]
		for i, x := range []bool{false, true} {
			b := s.barras(x)
			if b.tipo != "custom" {
				continue
			}
			for lado, ref := range map[*string]string{&b.mas: s.citas[i][0], &b.menos: s.citas[i][1]} {
				if r, ok := leer(ref); ok {
					*lado = r.a1()
				}
			}
			if b.mas+b.menos == "" {
				b = barrasGrafico{}
			}
			s.ponBarras(x, b)
		}
		suyas[k] = s.analisisSerie
	}
	if g.enComun(suyas) {
		return
	}
	for k, a := range suyas {
		if a != (analisisSerie{}) {
			g.SeriesAnalysis = append(g.SeriesAnalysis, make([]*analisisSerie, k-len(g.SeriesAnalysis)+1)...)
			g.SeriesAnalysis[k] = &a
		}
	}
}

// enComun pone en el gráfico lo que llevan todas esas series, y dice si es lo mismo. Los rangos de
// valores propios van juntos en uno si cada serie tiene el suyo al lado del anterior.
func (g *sheetChart) enComun(series []analisisSerie) bool {
	if len(series) == 0 {
		return true
	}
	comun, ultima := series[0], series[len(series)-1]
	for _, x := range []bool{false, true} {
		b, u := comun.barras(x), ultima.barras(x)
		b.mas, b.menos = hasta(b.mas, u.mas), hasta(b.menos, u.menos)
		comun.ponBarras(x, b)
	}
	for k, s := range series {
		suya := comun
		for _, x := range []bool{false, true} {
			b := comun.barras(x)
			mas, menos := b.rangosDe(k, g.ByRow)
			b.mas, b.menos = "", ""
			if mas != nil {
				b.mas = mas.a1()
			}
			if menos != nil {
				b.menos = menos.a1()
			}
			suya.ponBarras(x, b)
		}
		if !reflect.DeepEqual(suya, s) {
			return false
		}
	}
	g.analisisSerie = comun
	return true
}

// hasta es el rango que va de uno a otro; "" si falta alguno.
func hasta(a, b string) string {
	r, ok1 := leerRango(a)
	u, ok2 := leerRango(b)
	if !ok1 || !ok2 {
		return ""
	}
	return rango{c1: r.c1, r1: r.r1, c2: max(r.c2, u.c2), r2: max(r.r2, u.r2)}.a1()
}

// prolongar pone lo que se prolonga la tendencia, si se acaba de poner y no es una media móvil.
func (a *analisisSerie) prolongar(delante, atras valXlsx) {
	if a.Trend == "" || a.Trend == "avg" || a.TrendForward+a.TrendBackward > 0 {
		return
	}
	if n := delante.numero(); n != nil && *n > 0 {
		a.TrendForward = *n
	}
	if n := atras.numero(); n != nil && *n > 0 {
		a.TrendBackward = *n
	}
}

func (a *analisisSerie) ponTendencia(tipo string, periodo, grado int, eq bool) {
	if a.Trend != "" || tipo == "" {
		return
	}
	a.Trend, a.TrendEq = tipo, eq && tipo != "avg"
	switch tipo {
	case "avg":
		a.TrendPeriod = puntosDe(periodo)
	case "poly":
		a.TrendOrder = gradoDe(grado)
	}
}

func (a *analisisSerie) ponErrores(x bool, tipo string, cantidad *float64) {
	if a.barras(x).tipo != "" || tipo == "" {
		return
	}
	b := barrasGrafico{tipo: tipo}
	if aspecto.ConCantidad(tipo) && cantidad != nil && *cantidad > 0 && *cantidad != aspecto.ErrorPorDefecto(tipo) {
		b.cantidad = cantidad
	}
	a.ponBarras(x, b)
}

// huecosXlsx es el `c:dispBlanksAs`. Los que no tienen líneas dicen lo que Excel por defecto.
func (g sheetChart) huecosXlsx() string {
	if aspecto.AdmiteHuecos(g.Type) {
		return cmp.Or(g.Blanks, "zero")
	}
	return "gap"
}

// ajustarAlTipo quita lo que ese gráfico no admite, que en Excel puede venir igual.
func (g *sheetChart) ajustarAlTipo() {
	g.Percent = g.porcentual()
	g.Min, g.Max, g.Log = g.limites(false)
	g.SecMin, g.SecMax, g.SecLog = g.limites(true)
	if len(g.SecondaryAxis) == 0 {
		g.SecMin, g.SecMax, g.SecLog = nil, nil, false
	}
	if !g.conAnalisis() {
		g.analisisSerie, g.SeriesAnalysis = analisisSerie{}, nil
	}
	for _, a := range append([]*analisisSerie{&g.analisisSerie}, g.SeriesAnalysis...) {
		if a == nil {
			continue
		}
		s := *g
		s.analisisSerie = *a
		a.TrendBackward, a.TrendForward = s.alcance()
		if g.Type != "scatter" {
			a.ponBarras(true, barrasGrafico{})
		}
	}
	if !aspecto.AdmiteHuecos(g.Type) {
		g.Blanks = ""
	}
}

// ---- ods ----

// estiloGraficoODS es un estilo de gráfico; atributoODS, uno de sus atributos.
func estiloGraficoODS(nombre, props, pintura string) string {
	return `<style:style style:name="` + nombre + `" style:family="chart"><style:chart-properties` + props + `/>` + pintura + `</style:style>`
}

func atributoODS(nombre, valor string) string { return ` chart:` + nombre + `="` + valor + `"` }

// estilosODS son los de la tendencia y las barras de error de un gráfico, sin repetir.
type estilosODS struct {
	xml     strings.Builder
	nombres map[string]string
}

// de es el nombre del estilo con esas propiedades: `nombre`, o con un número detrás si ya hay otro.
func (e *estilosODS) de(nombre, props, pintura string) string {
	if ya := e.nombres[props]; ya != "" {
		return ya
	}
	if e.nombres == nil {
		e.nombres = map[string]string{}
	}
	if n := len(e.nombres); n > 0 {
		nombre += strconv.Itoa(n)
	}
	e.nombres[props] = nombre
	e.xml.WriteString(estiloGraficoODS(nombre, props, pintura))
	return nombre
}

// estilosAnalisisODS son los estilos de los ejes de valores, de la tendencia y de las barras de
// error de `n` series, y `dentro`, lo que va en cada una.
func estilosAnalisisODS(g sheetChart, n int, hoja string) (estilos string, dentro []string) {
	estilos = estiloEjeODS(g, "ey", false)
	if len(g.SecondaryAxis) > 0 {
		estilos += estiloEjeODS(g, "ey2", true)
	}
	dentro = make([]string, n)
	var est estilosODS
	for k := range dentro {
		s := g.serie(k)
		if s.conAnalisis() {
			dentro[k] = tendenciaODS(s, &est)
		}
		for _, x := range []bool{true, false} {
			if b, ok := s.hayBarras(x); ok {
				dentro[k] += b.enODS(x, k, g.ByRow, hoja, &est)
			}
		}
	}
	return estilos + est.xml.String(), dentro
}

// estiloEjeODS es el de un eje de valores, con sus límites.
func estiloEjeODS(g sheetChart, nombre string, sec bool) string {
	lo, hi, enLog := g.limites(sec)
	eje := atributoODS("display-label", "true")
	if enLog {
		eje += atributoODS("logarithmic", "true")
	}
	if lo != nil {
		eje += atributoODS("minimum", numeroXML(*lo))
	}
	if hi != nil {
		eje += atributoODS("maximum", numeroXML(*hi))
	}
	return estiloGraficoODS(nombre, eje, "")
}

// tendenciaODS es la línea de tendencia que va dentro de una serie.
func tendenciaODS(g sheetChart, est *estilosODS) string {
	tipo := tendenciasODS[g.Trend]
	if tipo == "" {
		return ""
	}
	props := atributoODS("regression-type", tipo)
	switch g.Trend {
	case "avg":
		props += atributoODS("regression-period", strconv.Itoa(puntosDe(g.TrendPeriod)))
	case "poly":
		props += atributoODS("regression-max-degree", strconv.Itoa(gradoDe(g.TrendOrder)))
	}
	atras, delante := g.alcance()
	if delante > 0 {
		props += atributoODS("regression-extrapolate-forward", numeroXML(delante))
	}
	if atras > 0 {
		props += atributoODS("regression-extrapolate-backward", numeroXML(atras))
	}
	nombre := est.de("tend", props, `<style:graphic-properties draw:stroke="solid" svg:stroke-width="0.05cm"/>`)
	curva := `<chart:regression-curve chart:style-name="` + nombre + `">`
	if g.TrendEq && g.Trend != "avg" {
		curva += `<chart:equation chart:display-equation="true" chart:display-r-square="true"/>`
	}
	return curva + `</chart:regression-curve>`
}

// enODS son esas barras de error dentro de la serie `k`.
func (b barrasGrafico) enODS(x bool, k int, porFilas bool, hoja string, est *estilosODS) string {
	dim := "y"
	if x {
		dim = "x"
	}
	props := atributoODS("error-category", erroresODS[b.tipo])
	if b.tipo == "custom" {
		mas, menos := b.rangosDe(k, porFilas)
		for i, r := range []*rango{menos, mas} {
			lado := []string{"error-lower", "error-upper"}[i]
			props += atributoODS(lado+"-indicator", strconv.FormatBool(r != nil))
			if r != nil {
				props += atributoODS(lado+"-range", xmlEscape(r.refODS(hoja)))
			}
		}
	} else {
		props += atributoODS("error-lower-indicator", "true") + atributoODS("error-upper-indicator", "true")
	}
	switch b.tipo {
	case "percent":
		props += atributoODS("error-percentage", b.numero())
	case "fixed":
		props += atributoODS("error-lower-limit", b.numero()) + atributoODS("error-upper-limit", b.numero())
	}
	nombre := est.de("err"+dim, props, `<style:graphic-properties draw:stroke="solid" svg:stroke-color="#475569"/>`)
	return `<chart:error-indicator chart:style-name="` + nombre + `" chart:dimension="` + dim + `"/>`
}

// propsAnalisisODS son las de un estilo de Calc que tocan a esto.
type propsAnalisisODS struct {
	Porcentaje string `xml:"percentage,attr"`
	Vacias     string `xml:"treat-empty-cells,attr"`
	Min        string `xml:"minimum,attr"`
	Max        string `xml:"maximum,attr"`
	Log        string `xml:"logarithmic,attr"`
	Tendencia  string `xml:"regression-type,attr"`
	Periodo    string `xml:"regression-period,attr"`
	Grado      string `xml:"regression-max-degree,attr"`
	Error      string `xml:"error-category,attr"`
	ErrorPct   string `xml:"error-percentage,attr"`
	ErrorAlto  string `xml:"error-upper-limit,attr"`
	ErrorMas   string `xml:"error-upper-range,attr"`
	ErrorMenos string `xml:"error-lower-range,attr"`
	ConMas     string `xml:"error-upper-indicator,attr"`
	ConMenos   string `xml:"error-lower-indicator,attr"`
	Delante    string `xml:"regression-extrapolate-forward,attr"`
	Atras      string `xml:"regression-extrapolate-backward,attr"`
}

// analisisSerieODS es lo que lleva dentro una serie de Calc.
type analisisSerieODS struct {
	Tendencias []struct {
		Estilo   string `xml:"style-name,attr"`
		Ecuacion struct {
			Eq string `xml:"display-equation,attr"`
			R2 string `xml:"display-r-square,attr"`
		} `xml:"equation"`
	} `xml:"regression-curve"`
	Errores []struct {
		Estilo string `xml:"style-name,attr"`
		Dim    string `xml:"dimension,attr"`
	} `xml:"error-indicator"`
}

// deODS es deXlsx con lo de Calc.
func (a *serieAnalizada) deODS(s analisisSerieODS, props func(estilo string) propsAnalisisODS) {
	for _, t := range s.Tendencias {
		p := props(t.Estilo)
		periodo, _ := strconv.Atoi(p.Periodo)
		grado, _ := strconv.Atoi(p.Grado)
		a.ponTendencia(queDa(tendenciasODS, p.Tendencia), periodo, grado, t.Ecuacion.Eq == "true" || t.Ecuacion.R2 == "true")
		a.prolongar(valXlsx{p.Delante}, valXlsx{p.Atras})
	}
	for _, e := range s.Errores {
		p, x := props(e.Estilo), e.Dim == "x"
		a.ponErrores(x, queDa(erroresODS, p.Error), valXlsx{cmp.Or(p.ErrorPct, p.ErrorAlto)}.numero())
		if p.Error != "cell-range" {
			continue
		}
		if p.ConMas == "false" {
			p.ErrorMas = ""
		}
		if p.ConMenos == "false" {
			p.ErrorMenos = ""
		}
		a.citar(x, p.ErrorMas, p.ErrorMenos)
	}
}
