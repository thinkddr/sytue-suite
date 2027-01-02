// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"cmp"
	"crypto/rand"
	"fmt"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// # Los minigráficos y los gráficos de una hoja
//
// Son los `Sparkline` y `ChartSpec` de `types.ts`, con los saneados de `sheets/format.ts`: lo
// que la web descartaría al cargar, aquí también, y lo que se guarda sale con las mismas
// claves y sin los valores por defecto.

// maxColumnas y maxFilas son los topes de la rejilla, los de Excel.
const (
	maxColumnas = 16384
	maxFilas    = 1048576
	// maxSeries son las series con un color, una tendencia o unas barras de error suyas.
	maxSeries = 26
)

// Minigrafico es `Sparkline`: un gráfico diminuto dentro de la celda anfitriona.
type Minigrafico struct {
	Cell  string `json:"cell"`
	Range string `json:"range"`
	Type  string `json:"type"` // line, column o winloss
	Color string `json:"color,omitempty"`
}

// TiposMinigrafico son `SPARK_TYPES` con la clave de su rótulo (`SPARK_TYPE_OPTIONS`).
var TiposMinigrafico = []struct{ Valor, Clave string }{
	{"line", "spark.kind.line"}, {"column", "spark.kind.column"}, {"winloss", "spark.kind.winloss"},
}

// ColoresMinigrafico son `SPARK_COLORS`: azul, verde, rojo y ámbar de SERIE.
var ColoresMinigrafico = []string{"#2563EB", "#16A34A", "#DC2626", "#D97706"}

// MinigraficoCrudo es un minigráfico tal y como llega.
type MinigraficoCrudo struct {
	Cell, Range, Type, Color any
}

// Sanear es `sanitizeSparkline`.
func (m MinigraficoCrudo) Sanear() (Minigrafico, bool) {
	celda, ok1 := m.Cell.(string)
	rango, ok2 := m.Range.(string)
	tipo, ok3 := m.Type.(string)
	if !ok1 || !ok2 || !ok3 || !RangoValido(celda) || !RangoValido(rango) ||
		!slices.ContainsFunc(TiposMinigrafico, func(t struct{ Valor, Clave string }) bool { return t.Valor == tipo }) {
		return Minigrafico{}, false
	}
	out := Minigrafico{Cell: celda, Range: rango, Type: tipo}
	if c, ok := m.Color.(string); ok && reHex.MatchString(c) {
		out.Color = c
	}
	return out, true
}

func RangoValido(s string) bool {
	_, ok := formula.ParseRangeRef(s)
	return ok
}

// Analisis es `ChartAnalysis`: la tendencia y las barras de error, las de todo el gráfico o las de
// una serie.
type Analisis struct {
	// La línea de tendencia de cada serie, una de Tendencias (tendencia.go): TrendPeriod son los
	// puntos de la media móvil y TrendOrder el grado de la polinómica (2 si faltan); TrendEq
	// escribe su ecuación y su R².
	Trend       string `json:"trend,omitempty"`
	TrendPeriod int    `json:"trendPeriod,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	TrendOrder  int    `json:"trendOrder,omitempty"`  //nolint:tagliatelle // el nombre lo fija la web
	TrendEq     bool   `json:"trendEq,omitempty"`     //nolint:tagliatelle // el nombre lo fija la web
	// Cuánto se prolonga más allá de sus datos, en unidades del eje X (Alcance).
	TrendForward  float64 `json:"trendForward,omitempty"`  //nolint:tagliatelle // el nombre lo fija la web
	TrendBackward float64 `json:"trendBackward,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// Las barras de error de cada serie, una de Errores (errores.go), y su cantidad; las de valores
	// propios llevan los rangos de lo que miden hacia arriba y hacia abajo.
	Errors     string   `json:"errors,omitempty"`
	ErrorValue *float64 `json:"errorValue,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	ErrorPlus  string   `json:"errorPlus,omitempty"`  //nolint:tagliatelle // el nombre lo fija la web
	ErrorMinus string   `json:"errorMinus,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// Las horizontales, solo de la dispersión.
	ErrorsX     string   `json:"errorsX,omitempty"`     //nolint:tagliatelle // el nombre lo fija la web
	ErrorXValue *float64 `json:"errorXValue,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	ErrorXPlus  string   `json:"errorXPlus,omitempty"`  //nolint:tagliatelle // el nombre lo fija la web
	ErrorXMinus string   `json:"errorXMinus,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
}

// Grafico es `ChartSpec`: un gráfico que flota sobre la rejilla.
type Grafico struct {
	ID    string   `json:"id"`
	Type  string   `json:"type"`
	Range string   `json:"range"`
	Title string   `json:"title,omitempty"`
	X     *float64 `json:"x,omitempty"`
	Y     *float64 `json:"y,omitempty"`
	// El contrato es el SheetData de la web, que va en camelCase.
	LineSeries    []int `json:"lineSeries,omitempty"`    //nolint:tagliatelle // el nombre lo fija la web
	SecondaryAxis []int `json:"secondaryAxis,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// El tamaño del ÁREA del gráfico en px; nil es el de por defecto (278 × 156,375).
	W *float64 `json:"w,omitempty"`
	H *float64 `json:"h,omitempty"`
	// Las series por filas, apilado, leyenda, etiquetas de datos, retícula, títulos de
	// los ejes y colores por serie. Lo ausente es lo de siempre.
	ByRow   bool `json:"byRow,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Stacked bool `json:"stacked,omitempty"`
	// Percent reparte cada categoría al 100 % (solo con Stacked).
	Percent bool     `json:"percent,omitempty"`
	Legend  string   `json:"legend,omitempty"`
	Labels  bool     `json:"labels,omitempty"`
	Grid    *bool    `json:"grid,omitempty"`
	XTitle  string   `json:"xTitle,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	YTitle  string   `json:"yTitle,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Colors  []string `json:"colors,omitempty"`
	// Los límites del eje de valores (el principal) y su escala logarítmica (eje.go).
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	Log bool     `json:"log,omitempty"`
	// Los del eje secundario.
	SecMin *float64 `json:"secMin,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	SecMax *float64 `json:"secMax,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	SecLog bool     `json:"secLog,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Analisis
	// SeriesAnalysis son las de las series que no llevan las del gráfico, por su puesto: nil son las
	// del gráfico, y vacías, ninguna (deSerie).
	SeriesAnalysis []*Analisis `json:"seriesAnalysis,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// Líneas y combinados: lo que hace la línea donde falta un número, uno de Huecos; "" baja a cero.
	Blanks string `json:"blanks,omitempty"`
	// Solo la cascada: las categorías (desde 0) que son un total.
	Totals []int `json:"totals,omitempty"`
	// Solo el histograma: cuántos intervalos; 0, los que salgan.
	Bins int `json:"bins,omitempty"`
	// Gráfico dinámico: la tabla dinámica de esa hoja cuyos datos pinta, sin sus totales.
	Pivot string `json:"pivot,omitempty"`
	// La hoja de los datos (Range y Pivot) si no es la del gráfico.
	Sheet string `json:"sheet,omitempty"`

	// region es la de quien lo mira mientras se pinta (Textos.Region).
	region *formula.Region
	// cantidades lee de la hoja las de unas barras de valores propios.
	cantidades func(mas, menos string) cantidades
}

// DeHoja dice si sus datos están en la hoja `datos`, estando el gráfico en `suya`.
func (g Grafico) DeHoja(suya, datos string) bool { return cmp.Or(g.Sheet, suya) == datos }

// Posicion es `left`/`top`: 96 y 48 si el gráfico no dice.
func (g Grafico) Posicion() (x, y float64) { return o(g.X, 96), o(g.Y, 48) }

// Area es el tamaño del área del gráfico, sin su tarjeta, en px de la hoja.
func (g Grafico) Area() (w, h float64) { return o(g.W, AnchoArea), o(g.H, AltoArea) }

func o(p *float64, falta float64) float64 {
	if p == nil {
		return falta
	}
	return *p
}

// TiposGrafico son `CHART_TYPES`, en el orden del selector de la cinta
// (`CHART_TYPE_OPTIONS`), con su clave.
var TiposGrafico = []struct{ Valor, Clave string }{
	{"bar", "chart.kind.bar"},
	{"hbar", "chart.kind.hbar"},
	{"line", "chart.kind.line"},
	{"area", "chart.kind.area"},
	{"combo", "chart.kind.combo"},
	{"pie", "chart.kind.pie"},
	{"donut", "chart.kind.doughnut"},
	{"scatter", "chart.kind.scatter"},
	{"radar", "chart.kind.radar"},
	{"waterfall", "chart.type.waterfall"},
	{"histogram", "chart.type.histogram"},
	{"pareto", "chart.type.pareto"},
	{"funnel", "chart.type.funnel"},
	{"box", "chart.type.box"},
	{"treemap", "chart.type.treemap"},
	{"sunburst", "chart.type.sunburst"},
	{"bubble", "chart.type.bubble"},
	{"stock", "chart.type.stock"},
}

// TiposGraficoDinamico son `PIVOT_CHART_TYPES`: los que salen de rótulos y series, que son
// los que puede pintar un gráfico dinámico.
var TiposGraficoDinamico = []string{"bar", "hbar", "line", "area", "combo", "pie", "donut", "radar"}

func tipoGraficoValido(t string) bool {
	return slices.ContainsFunc(TiposGrafico, func(x struct{ Valor, Clave string }) bool { return x.Valor == t })
}

// TopePosicion es `CHART_POS_MAX`: el x o el y más lejano de una tarjeta.
const TopePosicion = 100_000

// TamanoMinGrafico y TamanoMaxGrafico son `CHART_SIZE_MIN/MAX`: los topes del área.
const (
	TamanoMinGrafico = 120
	TamanoMaxGrafico = 1400
)

// GraficoCrudo es un gráfico tal y como llega.
type GraficoCrudo struct {
	ID, Type, Range, Title, X, Y, W, H any
	LineSeries                         any `json:"lineSeries"`    //nolint:tagliatelle // el nombre lo fija la web
	SecondaryAxis                      any `json:"secondaryAxis"` //nolint:tagliatelle // el nombre lo fija la web
	ByRow                              any `json:"byRow"`         //nolint:tagliatelle // el nombre lo fija la web
	Stacked, Legend, Labels, Grid      any
	XTitle                             any `json:"xTitle"` //nolint:tagliatelle // el nombre lo fija la web
	YTitle                             any `json:"yTitle"` //nolint:tagliatelle // el nombre lo fija la web
	Colors                             any
	AnalisisCrudo
	SeriesAnalysis                 any `json:"seriesAnalysis"` //nolint:tagliatelle // el nombre lo fija la web
	Percent, Min, Max, Log, Blanks any
	SecMin                         any `json:"secMin"` //nolint:tagliatelle // el nombre lo fija la web
	SecMax                         any `json:"secMax"` //nolint:tagliatelle // el nombre lo fija la web
	SecLog                         any `json:"secLog"` //nolint:tagliatelle // el nombre lo fija la web
	Totals, Bins, Pivot, Sheet     any
}

// AnalisisCrudo son la tendencia y las barras de error tal y como llegan.
type AnalisisCrudo struct {
	Trend, Errors any
	TrendPeriod   any `json:"trendPeriod"`   //nolint:tagliatelle // el nombre lo fija la web
	TrendOrder    any `json:"trendOrder"`    //nolint:tagliatelle // el nombre lo fija la web
	TrendEq       any `json:"trendEq"`       //nolint:tagliatelle // el nombre lo fija la web
	TrendForward  any `json:"trendForward"`  //nolint:tagliatelle // el nombre lo fija la web
	TrendBackward any `json:"trendBackward"` //nolint:tagliatelle // el nombre lo fija la web
	ErrorValue    any `json:"errorValue"`    //nolint:tagliatelle // el nombre lo fija la web
	ErrorPlus     any `json:"errorPlus"`     //nolint:tagliatelle // el nombre lo fija la web
	ErrorMinus    any `json:"errorMinus"`    //nolint:tagliatelle // el nombre lo fija la web
	ErrorsX       any `json:"errorsX"`       //nolint:tagliatelle // el nombre lo fija la web
	ErrorXValue   any `json:"errorXValue"`   //nolint:tagliatelle // el nombre lo fija la web
	ErrorXPlus    any `json:"errorXPlus"`    //nolint:tagliatelle // el nombre lo fija la web
	ErrorXMinus   any `json:"errorXMinus"`   //nolint:tagliatelle // el nombre lo fija la web
}

// Sanear es `sanitizeChartSpec`: un id que falta se inventa, como hace la web con los
// documentos editados a mano.
//
//nolint:gocyclo // un caso por opción de un gráfico
func (g GraficoCrudo) Sanear() (Grafico, bool) {
	tipo, ok1 := g.Type.(string)
	rango, ok2 := g.Range.(string)
	if !ok1 || !ok2 || !tipoGraficoValido(tipo) || !RangoValido(rango) {
		return Grafico{}, false
	}
	out := Grafico{Type: tipo, Range: rango}
	if id, ok := g.ID.(string); ok && id != "" {
		out.ID = id
	} else {
		out.ID = NuevoID()
	}
	if t, ok := g.Title.(string); ok && t != "" {
		out.Title = t
	}
	out.X, out.Y = posicion(g.X), posicion(g.Y)
	out.LineSeries, out.SecondaryAxis = indicesSerie(g.LineSeries), indicesSerie(g.SecondaryAxis)
	out.W, out.H = tamanoGrafico(g.W), tamanoGrafico(g.H)
	out.ByRow, out.Stacked, out.Labels = g.ByRow == true, g.Stacked == true, g.Labels == true
	if l, ok := g.Legend.(string); ok && (l == "top" || l == "right" || l == "none") {
		out.Legend = l
	}
	if b, ok := g.Grid.(bool); ok && !b {
		out.Grid = &b
	}
	out.XTitle, out.YTitle = tituloDeEje(g.XTitle), tituloDeEje(g.YTitle)
	out.Colors = coloresDeSerie(g.Colors)
	g.sanearAnalisis(&out)
	if tipo == "waterfall" {
		out.Totals = indicesSerie(g.Totals)
	}
	if n, ok := g.Bins.(float64); ok && tipo == "histogram" && finito(n) {
		out.Bins = int(min(MaxIntervalos, max(1, math.Trunc(n))))
	}
	if p, ok := g.Pivot.(string); ok && slices.Contains(TiposGraficoDinamico, tipo) {
		out.Pivot = p
	}
	out.Sheet, _ = g.Sheet.(string)
	return out, true
}

// numeroQue es un número finito que cumple `vale`; nil si no.
func numeroQue(v any, vale func(float64) bool) *float64 {
	n, ok := v.(float64)
	if !ok || !finito(n) || !vale(n) {
		return nil
	}
	return &n
}

// limitesDeEje es `cleanAxisLimits`: dos límites que no dejan nada en medio no valen, ni en la
// logarítmica uno que no sea positivo.
func limitesDeEje(lo, hi, enLog any) (minimo, maximo *float64, logaritmica bool) {
	logaritmica = enLog == true
	minimo = numeroQue(lo, func(n float64) bool { return !logaritmica || n > 0 })
	maximo = numeroQue(hi, func(n float64) bool { return (!logaritmica || n > 0) && (minimo == nil || n > *minimo) })
	return minimo, maximo, logaritmica
}

// erroresSanos es `cleanChartErrors`: las de valores propios necesitan el rango de algún lado.
func erroresSanos(tipo, cantidad, mas, menos any) (clase string, valor *float64, arriba, abajo string) {
	clase, _ = tipo.(string)
	if !slices.Contains(Errores, clase) {
		return "", nil, "", ""
	}
	if clase != "custom" {
		if ConCantidad(clase) {
			valor = numeroQue(cantidad, func(n float64) bool { return n > 0 })
		}
		return clase, valor, "", ""
	}
	rango := func(v any) string {
		if s, ok := v.(string); ok && RangoValido(s) {
			return s
		}
		return ""
	}
	if arriba, abajo = rango(mas), rango(menos); arriba+abajo == "" {
		clase = ""
	}
	return clase, nil, arriba, abajo
}

// maxProlongar es lo más que se prolonga una tendencia: con fechas en las equis son días.
const maxProlongar = 1_000_000

// sanearAnalisis es `cleanChartAnalysis`: los ejes de valores, la tendencia, las barras de error y
// los huecos.
func (g GraficoCrudo) sanearAnalisis(out *Grafico) {
	out.Percent = out.Stacked && g.Percent == true
	out.Min, out.Max, out.Log = limitesDeEje(g.Min, g.Max, g.Log)
	if out.SecondaryAxis != nil {
		out.SecMin, out.SecMax, out.SecLog = limitesDeEje(g.SecMin, g.SecMax, g.SecLog)
	}
	out.Analisis = g.sanear(out.Type)
	out.SeriesAnalysis = analisisDeSeries(g.SeriesAnalysis, out.Type)
	out.Blanks = g.huecos(out.Type)
}

// analisisDeSeries es `cleanSeriesAnalysis`: las de cada serie que lleva las suyas, 26 como mucho,
// sin los huecos del final.
func analisisDeSeries(v any, tipo string) []*Analisis {
	lista, _ := v.([]any)
	var out []*Analisis
	for k, x := range lista[:min(len(lista), maxSeries)] {
		m, ok := x.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, make([]*Analisis, k-len(out)+1)...)
		a := AnalisisCrudo{
			Trend: m["trend"], TrendPeriod: m["trendPeriod"], TrendOrder: m["trendOrder"], TrendEq: m["trendEq"],
			TrendForward: m["trendForward"], TrendBackward: m["trendBackward"],
			Errors: m["errors"], ErrorValue: m["errorValue"], ErrorPlus: m["errorPlus"], ErrorMinus: m["errorMinus"],
			ErrorsX: m["errorsX"], ErrorXValue: m["errorXValue"], ErrorXPlus: m["errorXPlus"], ErrorXMinus: m["errorXMinus"],
		}.sanear(tipo)
		out[k] = &a
	}
	return out
}

// sanear es `cleanAnalysis`.
func (g AnalisisCrudo) sanear(tipo string) (out Analisis) {
	entero := func(v any, lo, hi float64) int {
		if n := numeroQue(v, finito); n != nil {
			return int(min(hi, max(lo, math.Trunc(*n))))
		}
		return 0
	}
	if t, ok := g.Trend.(string); ok && slices.Contains(Tendencias, t) {
		out.Trend, out.TrendEq = t, t != "avg" && g.TrendEq == true
		switch t {
		case "avg":
			out.TrendPeriod = entero(g.TrendPeriod, MinPeriodo, MaxPeriodo)
		case "poly":
			out.TrendOrder = entero(g.TrendOrder, MinGrado, MaxGrado)
		}
		if t != "avg" {
			positivo := func(v any) float64 {
				return min(maxProlongar, o(numeroQue(v, func(n float64) bool { return n > 0 }), 0))
			}
			out.TrendForward, out.TrendBackward = positivo(g.TrendForward), positivo(g.TrendBackward)
		}
	}
	out.Errors, out.ErrorValue, out.ErrorPlus, out.ErrorMinus = erroresSanos(g.Errors, g.ErrorValue, g.ErrorPlus, g.ErrorMinus)
	if tipo == "scatter" {
		out.ErrorsX, out.ErrorXValue, out.ErrorXPlus, out.ErrorXMinus = erroresSanos(g.ErrorsX, g.ErrorXValue, g.ErrorXPlus, g.ErrorXMinus)
	}
	return out
}

func (g GraficoCrudo) huecos(tipo string) string {
	if b, ok := g.Blanks.(string); ok && AdmiteHuecos(tipo) && slices.Contains(Huecos, b) {
		return b
	}
	return ""
}

// tamanoGrafico es `clampChartSize` de un número finito; nil si no lo es.
func tamanoGrafico(v any) *float64 {
	x, ok := v.(float64)
	if !ok || math.IsNaN(x) || math.IsInf(x, 0) {
		return nil
	}
	t := min(TamanoMaxGrafico, max(TamanoMinGrafico, numfmt.RedondearJS(x)))
	return &t
}

// tituloDeEje es `cleanAxisTitle`: recortado a 80 caracteres; "" si no queda nada.
func tituloDeEje(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	r := []rune(Recortar(s))
	return string(r[:min(len(r), 80)])
}

// coloresDeSerie es `cleanSeriesColors`: #RRGGBB o "" por serie, 26 como mucho, sin
// los vacíos del final.
func coloresDeSerie(v any) []string {
	lista, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, min(len(lista), maxSeries))
	for _, x := range lista[:min(len(lista), maxSeries)] {
		c, _ := x.(string)
		if !reHex.MatchString(c) {
			c = ""
		}
		out = append(out, c)
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// posicion es `clampChartPos` de un número finito; nil si no lo es.
func posicion(v any) *float64 {
	x, ok := v.(float64)
	if !ok || !finito(x) {
		return nil
	}
	p := min(TopePosicion, max(0, numfmt.RedondearJS(x)))
	return &p
}

// indicesSerie es `cleanSeriesIdx`: enteros de 0 a maxColumnas-1, sin repetir y en
// orden; nil si no queda ninguno.
func indicesSerie(v any) []int {
	lista, ok := v.([]any)
	if !ok {
		return nil
	}
	var out []int
	for _, x := range lista {
		n, ok := x.(float64)
		if ok && n == math.Trunc(n) && n >= 0 && n < maxColumnas && !slices.Contains(out, int(n)) {
			out = append(out, int(n))
		}
	}
	slices.Sort(out)
	return out
}

// NuevoID es `crypto.randomUUID()`: un UUID de versión 4.
func NuevoID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
