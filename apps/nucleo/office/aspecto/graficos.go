// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// # Los gráficos: la ESCENA de `sheets/escena.ts`
//
// La web no dibuja con una librería: calcula una escena —rectángulos, trazos, círculos,
// líneas y textos ya colocados en un viewBox— y la pinta como SVG. Esto es esa misma
// función, línea a línea, y los vectores compartidos exigen que dé la MISMA escena con las
// mismas entradas (los números, los trazos y hasta los rótulos ya formateados). Cómo se
// pinta en Fyne está en `apps/fyne/calcus/graficos_tarjeta.go`; en el papel, en
// `office/model`.
//
// # Los `float64(a*b)` no sobran
//
// En arm64 el compilador de Go funde `a*b + c` en una sola instrucción (FMA) que no
// redondea el producto, y JavaScript nunca lo hace: medido, dos coordenadas salían a
// una centésima de la web (155,22 frente a 155,23). La conversión explícita obliga a
// redondear el producto, que es lo que dice la especificación de Go para evitarlo.

// Las medidas de la web.
const (
	anchoBase, altoBase = 320.0, 180.0
	// PxPorUnidad es `CHART_K`: px de pantalla por unidad del viewBox.
	PxPorUnidad = 278.0 / 320.0
	// AnchoArea y AltoArea son `DEFAULT_PLOT_W/H`.
	AnchoArea = 278.0
	AltoArea  = 278.0 * altoBase / anchoBase
	// anchoLeyendaLado es `LEGEND_SIDE_W` (w-24).
	anchoLeyendaLado = 84.0

	padArr, padDer, padAbj, padIzq = 10.0, 8.0, 20.0, 42.0
	padDer2                        = 34.0 // con eje secundario
	tituloEje                      = 12.0
)

// La paleta: `SERIES_COLORS` y los tonos de `CONTENT_PALETTE`/`HIGHLIGHT_PALETTE`.
var ColoresSerie = []string{"#2563EB", "#DC2626", "#16A34A", "#7C3AED", "#D97706", "#DB2777", "#0D9488"}

const (
	Tinta         = "#0A0A0A"
	Apagado       = "#475569"
	ColorEje      = "#94A3B8"
	papelGrafico  = "#FFFFFF"
	ColorOtros    = "#94A3B8"
	lineaReticula = "#E2E8F0"
)

// Marca es `ChartMark`: una pieza de la escena en unidades del viewBox. Qué campos
// valen depende de K.
type Marca struct {
	K              string // rect, path, circle, line o text
	X, Y, W, H     float64
	D              string
	CX, CY, R      float64
	X1, Y1, X2, Y2 float64
	Fill, Stroke   string
	Op, SW         float64 // 0 = ausente
	Round          bool
	Title          string
	Text           string
	Size           float64
	Anchor         string // start, middle o end
}

// SVG es la marca como la pinta `SceneSvg`, sin el `<title>`. Los textos no: cada app los pone
// con su letra.
func (m Marca) SVG() string {
	atrib := func(nombre string, v float64) string {
		if v == 0 {
			return ""
		}
		return ` ` + nombre + `="` + Num(v) + `"`
	}
	trazo := ""
	if m.Stroke != "" {
		trazo = ` stroke="` + m.Stroke + `"` + atrib("stroke-width", m.SW)
	}
	switch m.K {
	case "rect":
		return `<rect x="` + Num(m.X) + `" y="` + Num(m.Y) + `" width="` + Num(m.W) + `" height="` + Num(m.H) + `" fill="` + m.Fill + `"/>`
	case "circle":
		return `<circle cx="` + Num(m.CX) + `" cy="` + Num(m.CY) + `" r="` + Num(m.R) + `" fill="` + m.Fill + `"` +
			atrib("fill-opacity", m.Op) + trazo + `/>`
	case "line": // las diagonales del radar
		return `<path d="M` + Num(m.X1) + " " + Num(m.Y1) + "L" + Num(m.X2) + " " + Num(m.Y2) +
			`" fill="none" stroke="` + m.Stroke + `" stroke-width="1"/>`
	}
	extra := ` stroke-linejoin="round"`
	if m.Round {
		extra += ` stroke-linecap="round"`
	}
	return `<path d="` + m.D + `" fill="` + m.Fill + `"` + atrib("fill-opacity", m.Op) + trazo + extra + `/>`
}

// Escena es `ChartScene`.
type Escena struct {
	W, H   float64
	Marcas []Marca
}

// ItemLeyenda es `LegendItem`.
type ItemLeyenda struct{ Nombre, Color string }

// Vista es `ChartView`.
type Vista struct {
	Escena  Escena
	Leyenda []ItemLeyenda
	Series  []string
	Vacio   bool
}

// Serie y Datos son `ChartSeries` y `ChartData`.
type Serie struct {
	Nombre  string
	Valores []float64
}

type Datos struct {
	Rotulos []string
	Series  []Serie
}

// datosXY es `ChartXY`.
type datosXY struct {
	X      []float64
	Series []Serie
}

// escalaEje es `Scale`.
type escalaEje struct {
	Min, Max float64
	Marcas   []float64
	// Log es la escala logarítmica (Min es mayor que cero); Fija, que los datos pueden salirse
	// y hay que cortar; Pct, que los valores son tantos por ciento.
	Log, Fija, Pct bool
}

// cent es `px`: al céntimo, con la mitad hacia arriba como `Math.round`.
func cent(n float64) float64 { return numfmt.RedondearJS(float64(n*100)) / 100 }

// Num es `String(n)` para un número ya redondeado al céntimo (sin el −0).
func Num(n float64) string {
	if n == 0 {
		return "0"
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// num es `fmtNum`: con dos decimales como mucho y los separadores de quien lo mira.
func (g Grafico) num(n float64) string { return numGrafico(n, g.region) }

func numGrafico(n float64, r *formula.Region) string {
	if math.IsNaN(n) {
		return "NaN"
	}
	if math.IsInf(n, 0) {
		if n > 0 {
			return "∞"
		}
		return "-∞"
	}
	s := numfmt.NumeroES(n, 2, 0, true, 2)
	if i := strings.IndexByte(s, ','); i >= 0 {
		s = strings.TrimRight(s, "0")
		s = strings.TrimSuffix(s, ",")
	}
	if r != nil {
		s = strings.NewReplacer(".", r.Miles, ",", r.Decimal).Replace(s)
	}
	return s
}

func finito(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }

func mapear[A, B any](xs []A, f func(A) B) []B {
	out := make([]B, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

// recortarRotulo es `clip`: n caracteres como mucho, el último «…».
func recortarRotulo(t string, n int) string {
	r := []rune(t)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return t
}

// orientar es `oriented`: con `porFilas` se traspone el rango.
func orientar(r formula.Rect, get func(c, f int) formula.Value, porFilas bool) (formula.Rect, func(c, f int) formula.Value) {
	if !porFilas {
		return r, get
	}
	return formula.Rect{C1: r.R1, R1: r.C1, C2: r.R2, R2: r.C2}, func(c, f int) formula.Value { return get(f, c) }
}

func esTextoNoVacio(v formula.Value) bool {
	s, ok := v.(string)
	return ok && s != ""
}

func numeroFinito(v formula.Value) (float64, bool) {
	x, ok := v.(float64)
	return x, ok && !math.IsNaN(x) && !math.IsInf(x, 0)
}

// textoCelda es `formatCellValue` sin formato.
func textoCelda(v formula.Value) string { return formula.Display(v) }

// lecturaDatos es el último parámetro de `extractChartData`: lo que cuenta una celda sin
// número y si la primera columna también es de datos.
type lecturaDatos struct {
	vacio      float64
	sinRotulos bool
}

// ExtraerDatos es `extractChartData`. `ver0` es lo que se lee en una celda; nil, su valor.
func ExtraerDatos(r0 formula.Rect, get0 func(c, f int) formula.Value, porFilas bool, ver0 func(c, f int) string) Datos {
	return extraerDatosCon(r0, get0, porFilas, ver0, lecturaDatos{})
}

func extraerDatosCon(r0 formula.Rect, get0 func(c, f int) formula.Value, porFilas bool, ver0 func(c, f int) string, op lecturaDatos) Datos {
	r, get := orientar(r0, get0, porFilas)
	ver := func(c, f int) string {
		if porFilas {
			c, f = f, c
		}
		if ver0 == nil {
			return textoCelda(get0(c, f))
		}
		return ver0(c, f)
	}
	conRotulos := !op.sinRotulos && r.C2 > r.C1
	c1 := r.C1
	if conRotulos {
		c1++
	}
	cab := r.R2 > r.R1
	for c := c1; cab && c <= r.C2; c++ {
		if !esTextoNoVacio(get(c, r.R1)) {
			cab = false
		}
	}
	f1 := r.R1
	if cab {
		f1++
	}
	var d Datos
	for f := f1; f <= r.R2; f++ {
		switch {
		case conRotulos:
			d.Rotulos = append(d.Rotulos, ver(r.C1, f))
		case porFilas:
			d.Rotulos = append(d.Rotulos, formula.NumToCol(f))
		default:
			d.Rotulos = append(d.Rotulos, strconv.Itoa(f+1))
		}
	}
	for c := c1; c <= r.C2; c++ {
		s := Serie{}
		for f := f1; f <= r.R2; f++ {
			x, ok := numeroFinito(get(c, f))
			if !ok {
				x = op.vacio
			}
			s.Valores = append(s.Valores, x)
		}
		switch {
		case cab:
			s.Nombre = ver(c, r.R1)
		case porFilas:
			s.Nombre = strconv.Itoa(c + 1)
		default:
			s.Nombre = formula.NumToCol(c)
		}
		d.Series = append(d.Series, s)
	}
	return d
}

// extraerXY es `extractXY`.
func extraerXY(r0 formula.Rect, get0 func(c, f int) formula.Value, porFilas bool) datosXY {
	r, get := orientar(r0, get0, porFilas)
	cab := r.R2 > r.R1
	for c := r.C1; cab && c <= r.C2; c++ {
		if !esTextoNoVacio(get(c, r.R1)) {
			cab = false
		}
	}
	f1 := r.R1
	if cab {
		f1++
	}
	num := func(c, f int) float64 {
		x, ok := numeroFinito(get(c, f))
		if !ok {
			return math.NaN()
		}
		return x
	}
	var d datosXY
	for f := f1; f <= r.R2; f++ {
		d.X = append(d.X, num(r.C1, f))
	}
	for c := r.C1 + 1; c <= r.C2; c++ {
		s := Serie{}
		for f := f1; f <= r.R2; f++ {
			s.Valores = append(s.Valores, num(c, f))
		}
		switch {
		case cab:
			s.Nombre = textoCelda(get(c, r.R1))
		case porFilas:
			s.Nombre = strconv.Itoa(c + 1)
		default:
			s.Nombre = formula.NumToCol(c)
		}
		d.Series = append(d.Series, s)
	}
	return d
}

// aPrecision es `Number(x.toPrecision(12))`.
func aPrecision(x float64) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'g', 12, 64), 64)
	return v
}

// escalaBonita es `niceTicks`.
func escalaBonita(lo, hi float64) escalaEje {
	if math.IsNaN(lo) || math.IsInf(lo, 0) {
		lo = 0
	}
	if math.IsNaN(hi) || math.IsInf(hi, 0) {
		hi = 0
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo == hi {
		switch {
		case hi > 0:
			lo = 0
		case hi < 0:
			hi = 0
		default:
			hi = 1
		}
	}
	bruto := (hi - lo) / 4
	mag := math.Pow(10, math.Floor(math.Log10(bruto)))
	norm := bruto / mag
	paso := mag
	switch {
	case norm > 5:
		paso = 10 * mag
	case norm > 2:
		paso = 5 * mag
	case norm > 1:
		paso = 2 * mag
	}
	desde := math.Floor(lo/paso) * paso
	n := int(numfmt.RedondearJS((float64(math.Ceil(hi/paso)*paso) - desde) / paso))
	e := escalaEje{}
	for i := 0; i <= n; i++ {
		e.Marcas = append(e.Marcas, aPrecision(desde+float64(float64(i)*paso)))
	}
	e.Min, e.Max = e.Marcas[0], e.Marcas[n]
	return e
}

// proyectar es `project`.
func proyectar(v, lo, hi, a, b float64) float64 {
	if hi == lo {
		return (a + b) / 2
	}
	return a + float64((v-lo)/(hi-lo)*(b-a))
}

// puntoPolar es `polarPoint`.
func puntoPolar(cx, cy, r float64, i, n int, frac float64) (x, y float64) {
	a := -math.Pi/2 + float64(float64(i)/float64(max(1, n))*2*math.Pi)
	return cx + float64(r*frac*math.Cos(a)), cy + float64(r*frac*math.Sin(a))
}

// escalaDe es `scaleOf`.
func escalaDe(vals []float64, cero bool) escalaEje {
	lo, hi := math.Inf(1), math.Inf(-1)
	if cero {
		lo, hi = 0, 0
	}
	for _, v := range vals {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	return escalaBonita(lo, hi)
}

// ColorSerie es `seriesColor`.
func ColorSerie(g Grafico, k int) string {
	if k < len(g.Colors) && g.Colors[k] != "" {
		return g.Colors[k]
	}
	if g.Type == "waterfall" && k == 2 {
		return Apagado // los totales de una cascada no suben ni bajan
	}
	if k < len(ColoresSerie) {
		return ColoresSerie[k]
	}
	return ColorOtros
}

func EsCartesiano(t string) bool { return t == "bar" || t == "line" || t == "area" || t == "combo" }

// Apilable y ConEjes son `STACKABLE_TYPES` y `AXIS_TYPES`.
func Apilable(t string) bool { return t == "bar" || t == "hbar" || t == "area" }

func ConEjes(t string) bool {
	return EsCartesiano(t) || slices.Contains([]string{"hbar", "scatter", "waterfall", "histogram", "pareto", "box", "bubble", "stock"}, t)
}

// LeyendaVisible es `legendVisible`.
func LeyendaVisible(g Grafico, items int) bool { return g.Legend != "none" && items >= 2 }

// tamanoEscena es `sceneSize`.
func tamanoEscena(g Grafico, conLeyenda bool) (w, h float64) {
	ancho, alto := g.Area()
	if conLeyenda && g.Legend == "right" {
		ancho -= anchoLeyendaLado + 1
	}
	return cent(ancho / PxPorUnidad), cent(alto / PxPorUnidad)
}

// marco es `Frame`.
type marcoGrafico struct{ W, H, l, r, t, b float64 }

func (f marcoGrafico) ancho() float64 { return f.W - f.l - f.r }
func (f marcoGrafico) alto() float64  { return f.H - f.t - f.b }

func marcoPara(g Grafico, w, h, padR float64) marcoGrafico {
	f := marcoGrafico{W: w, H: h, l: padIzq, r: padR, t: padArr, b: padAbj}
	if g.YTitle != "" {
		f.t += tituloEje
	}
	if g.XTitle != "" {
		f.b += tituloEje
	}
	return f
}

func (f marcoGrafico) y(e escalaEje, v float64) float64 {
	if e.Log {
		return f.t + float64((1-e.fraccion(v))*f.alto())
	}
	return f.t + float64((e.Max-v)/(e.Max-e.Min)*f.alto())
}

func texto(x, y float64, t string, tam float64, fill, ancla string) Marca {
	return Marca{K: "text", X: x, Y: y, Text: t, Size: tam, Fill: fill, Anchor: ancla}
}

func linea(x1, y1, x2, y2 float64, stroke string) Marca {
	return Marca{K: "line", X1: x1, Y1: y1, X2: x2, Y2: y2, Stroke: stroke}
}

// titulosEje es `axisTitles`.
func titulosEje(g Grafico, f marcoGrafico) []Marca {
	var out []Marca
	if g.YTitle != "" {
		out = append(out, texto(4, 12, recortarRotulo(g.YTitle, 40), 9, Apagado, "start"))
	}
	if g.XTitle != "" {
		out = append(out, texto(cent(f.l+f.ancho()/2), cent(f.H-4), recortarRotulo(g.XTitle, 40), 9, Apagado, "middle"))
	}
	return out
}

// ejeValores es `valueAxis`.
func ejeValores(g Grafico, f marcoGrafico, e escalaEje, ejeY float64, out []Marca) []Marca {
	for _, t := range e.Marcas {
		y := cent(f.y(e, t))
		if g.Grid == nil || *g.Grid {
			out = append(out, linea(f.l, y, f.W-f.r, y, lineaReticula))
		}
		out = append(out, texto(f.l-5, y+3, e.rotulo(t, g), 9, Apagado, "end"))
	}
	y := cent(ejeY)
	return append(out, linea(f.l, y, f.W-f.r, y, ColorEje))
}

// rotulosCategoria es `categoryLabels`.
func rotulosCategoria(rotulos []string, f marcoGrafico, out []Marca) []Marca {
	n := max(1, len(rotulos))
	hueco := f.ancho() / float64(n)
	paso := int(math.Ceil(float64(n) / 6))
	for i, t := range rotulos {
		if i%paso != 0 || t == "" {
			continue
		}
		out = append(out, texto(cent(f.l+float64(hueco*(float64(i)+0.5))), cent(f.t+f.alto()+14), recortarRotulo(t, 9), 9, Apagado, "middle"))
	}
	return out
}

// apilar da, por serie y categoría, la base y la cima de cada tramo (positivos y
// negativos por separado; con `todoArriba`, como el área, todo suma en un sentido).
func apilar(series []Serie, n int, todoArriba bool) (base, cima [][]float64) {
	pos, neg := make([]float64, n), make([]float64, n)
	for _, s := range series {
		b, c := make([]float64, n), make([]float64, n)
		for i, v := range s.Valores {
			acc := neg
			if todoArriba || v >= 0 {
				acc = pos
			}
			b[i] = acc[i]
			acc[i] += v
			c[i] = acc[i]
		}
		base, cima = append(base, b), append(cima, c)
	}
	return base, cima
}

func aplanar(m [][]float64) []float64 {
	var out []float64
	for _, x := range m {
		out = append(out, x...)
	}
	return out
}

func trazo(pts [][2]float64) string {
	var b strings.Builder
	for i, p := range pts {
		if i == 0 {
			b.WriteString("M")
		} else {
			b.WriteString("L")
		}
		b.WriteString(Num(p[0]) + " " + Num(p[1]))
	}
	return b.String()
}

// rayas son los puntos unidos a rayas, como datos de un trazo (`discontinuo` de escena.ts):
// van en la geometría y no en el estilo del trazo porque la escena es la misma en la web.
func rayas(pts [][2]float64) string {
	const raya, hueco = 5.0, 3.0
	if len(pts) == 0 {
		return ""
	}
	x, y := pts[0][0], pts[0][1]
	var d strings.Builder
	punto := func(letra string) { d.WriteString(letra + Num(cent(x)) + " " + Num(cent(y))) }
	punto("M")
	pinta, queda := true, raya
	for _, p := range pts[1:] {
		tramo := math.Sqrt(float64((p[0]-x)*(p[0]-x)) + float64((p[1]-y)*(p[1]-y)))
		for tramo > queda {
			f := queda / tramo
			x += float64((p[0] - x) * f)
			y += float64((p[1] - y) * f)
			tramo -= queda
			letra := "M"
			if pinta {
				letra = "L"
			}
			punto(letra)
			pinta = !pinta
			queda = hueco
			if pinta {
				queda = raya
			}
		}
		x, y = p[0], p[1]
		queda -= tramo
		if pinta {
			punto("L")
		}
	}
	return d.String()
}

// lineaDeTendencia es la de una serie: lo que vale en cada equis de `en`; sin ella, nada.
type lineaDeTendencia struct {
	g      Grafico // con las opciones de esa serie
	en, vs []float64
}

// tendenciasDe es la tendencia de cada serie en sus `n` categorías (categoriasDe).
func tendenciasDe(g Grafico, series []Serie, n int) []lineaDeTendencia {
	out := make([]lineaDeTendencia, len(series))
	for k, s := range series {
		g := g.deSerie(k)
		out[k].g = g
		if g.Trend == "" || !AdmiteTendencia(g.Type, g.Stacked) {
			continue
		}
		xs := make([]float64, len(s.Valores))
		for i := range xs {
			xs[i] = float64(i + 1)
		}
		out[k].en = g.categoriasDe(n)
		out[k].vs = tendencia(xs, s.Valores, g.Trend, g.grano(), out[k].en)
	}
	return out
}

// grano son los puntos de una media móvil o el grado de una polinómica.
func (g Grafico) grano() int {
	if g.Trend == "poly" {
		return g.TrendOrder
	}
	return g.TrendPeriod
}

// rotuloDeEcuacion es la ecuación de la tendencia de una serie, al borde derecho y sobre el final
// de su línea. Con `xs` nil, sus equis son las categorías.
func rotuloDeEcuacion(g Grafico, xs, ys []float64, f marcoGrafico, pts [][2]float64, color string) []Marca {
	if !g.TrendEq || g.Trend == "" || g.Trend == "avg" || len(pts) == 0 {
		return nil
	}
	if xs == nil {
		for i := range ys {
			xs = append(xs, float64(i+1))
		}
	}
	a, ok := ajustar(xs, ys, g.Trend, g.TrendOrder)
	if !ok {
		return nil
	}
	y := min(f.t+f.alto()-3, max(f.t+8, pts[len(pts)-1][1]-6))
	return []Marca{texto(cent(f.W-f.r), cent(y), a.ecuacion(g.Trend, g.region), 8, color, "end")}
}

// trazoCortado es el de unos puntos sin redondear; con límites puestos, solo lo de dentro.
func trazoCortado(tramos [][][2]float64, e escalaEje, f marcoGrafico) string {
	var b strings.Builder
	for _, pts := range tramos {
		if !e.Fija {
			b.WriteString(trazo(redondos(pts)))
			continue
		}
		for _, t := range tramosDentro(pts, 1, f.t, f.t+f.alto()) {
			b.WriteString(trazo(redondos(t)))
		}
	}
	return b.String()
}

func redondos(pts [][2]float64) [][2]float64 {
	return mapear(pts, func(p [2]float64) [2]float64 { return [2]float64{cent(p[0]), cent(p[1])} })
}

// tendenciaCortada son las marcas de una línea de tendencia; con límites puestos, las de los
// trozos que caen dentro. `lado` es el del eje de valores: 1 si va de pie y 0 si va tumbado.
func tendenciaCortada(pts [][2]float64, e escalaEje, lado int, lo, hi float64, color, titulo string, filete bool) []Marca {
	if !e.Fija {
		return marcasDeTendencia(pts, color, titulo, filete)
	}
	var out []Marca
	for _, t := range tramosDentro(pts, lado, lo, hi) {
		out = append(out, marcasDeTendencia(t, color, titulo, filete)...)
	}
	return out
}

// marcasDeTendencia son las de una línea. Sobre barras o áreas lleva un filete de papel
// debajo: del color de su serie, encima de ella no se vería.
func marcasDeTendencia(pts [][2]float64, color, titulo string, filete bool) []Marca {
	if len(pts) < 2 {
		return nil
	}
	linea := Marca{K: "path", D: rayas(pts), Fill: "none", Stroke: color, SW: 2, Title: titulo}
	if !filete {
		return []Marca{linea}
	}
	return []Marca{{K: "path", D: trazo(redondos(pts)), Fill: "none", Stroke: papelGrafico, SW: 4}, linea}
}

// puntosDeTendencia coloca los valores que hay de una tendencia (NaN es que no hay).
func puntosDeTendencia(vs []float64, donde func(i int, v float64) [2]float64) [][2]float64 {
	var pts [][2]float64
	for i, v := range vs {
		if !math.IsNaN(v) {
			pts = append(pts, donde(i, v))
		}
	}
	return pts
}

// cartesiano es `cartesian`.
//
//nolint:gocyclo,gocognit // es el puerto línea a línea de la web; partirlo lo haría divergir
func cartesiano(g Grafico, d Datos, w, h float64, rotulo func(string) string) []Marca {
	modo := g.Type
	var out, rotulos []Marca
	series := d.Series[:min(len(d.Series), len(ColoresSerie))]
	vacias := g.prolongadas(len(series))
	n := max(1, len(d.Rotulos)+vacias)
	apilado := g.Stacked && (modo == "bar" || modo == "area")
	sec := map[int]bool{}
	if !apilado {
		for _, k := range g.SecondaryAxis {
			if k < len(series) {
				sec[k] = true
			}
		}
	}
	conSec := len(sec) > 0 && len(sec) < len(series)
	enSec := func(k int) bool { return conSec && sec[k] }
	padR := padDer
	if conSec {
		padR = padDer2
	}
	f := marcoPara(g, w, h, padR)
	enLinea := map[int]bool{}
	if modo == "combo" {
		for _, k := range g.LineSeries {
			if k < len(series) {
				enLinea[k] = true
			}
		}
		if len(enLinea) == 0 {
			enLinea[len(series)-1] = true
		}
	}
	esLinea := func(k int) bool { return modo == "line" || modo == "area" || (modo == "combo" && enLinea[k]) }
	apiladas := series
	if g.porcentual() {
		apiladas = enPorcentaje(series)
	}
	base, cima := apilar(apiladas, len(d.Rotulos), modo == "area")
	if !apilado {
		cima = nil
		for _, s := range series {
			cima = append(cima, slices.Clone(s.Valores))
		}
	}
	baseCero := modo != "line"
	// La tendencia y las barras de error entran en la escala: si no, se saldrían del gráfico.
	tend, errs := tendenciasDe(g, series, len(d.Rotulos)), erroresPorSerie(g, series)
	var vals []float64
	if apilado {
		vals = append(aplanar(cima), aplanar(base)...)
	} else {
		for k, s := range series {
			if !enSec(k) {
				vals = append(vals, s.Valores...)
				vals = append(vals, tend[k].vs...)
				vals = append(vals, extremosDe(errs[k])...)
			}
		}
	}
	pri := ejeDe(vals, baseCero, g)
	var secE *escalaEje
	if conSec {
		var v2 []float64
		for k, s := range series {
			if enSec(k) {
				v2 = append(v2, s.Valores...)
				v2 = append(v2, tend[k].vs...)
				v2 = append(v2, extremosDe(errs[k])...)
			}
		}
		e := ejeDe(v2, false, Grafico{Type: modo, Min: g.SecMin, Max: g.SecMax, Log: g.SecLog})
		secE = &e
	}
	escK := func(k int) escalaEje {
		if enSec(k) && secE != nil {
			return *secE
		}
		return pri
	}
	ejeY := f.y(pri, pri.Min)
	if baseCero {
		ejeY = f.y(pri, pri.acotar(0))
	}
	out = titulosEje(g, f)
	out = ejeValores(g, f, pri, ejeY, out)

	hueco := f.ancho() / float64(n)
	xc := func(i int) float64 { return f.l + float64(hueco*(float64(i)+0.5)) }
	var barras []int
	for k := range series {
		if !esLinea(k) {
			barras = append(barras, k)
		}
	}
	grupo := hueco * 0.72
	bw := grupo
	if !apilado {
		bw = grupo / float64(max(1, len(barras)))
	}
	puntos := len(d.Rotulos) <= 24
	pista := func(i int, s Serie, v float64) string {
		r := ""
		if i < len(d.Rotulos) {
			r = d.Rotulos[i]
		}
		return r + " — " + s.Nombre + ": " + g.num(v)
	}

	puntosDe := func(vs []float64, e escalaEje) [][2]float64 {
		pts := make([][2]float64, len(vs))
		for i, v := range vs {
			pts[i] = [2]float64{xc(i), f.y(e, v)}
		}
		return pts
	}
	// borde es el de un área: donde se sale de los límites va por el borde del gráfico.
	borde := func(vs []float64, e escalaEje) [][2]float64 {
		pts := puntosDe(vs, e)
		if e.Fija {
			pts = conCortes(pts, 1, f.t, f.t+f.alto())
			for i := range pts {
				pts[i][1] = min(f.t+f.alto(), max(f.t, pts[i][1]))
			}
		}
		return redondos(pts)
	}

	if modo == "area" {
		for k, s := range series {
			e := escK(k)
			suelo := f.y(e, e.Min)
			if baseCero {
				suelo = f.y(e, e.acotar(0))
			}
			bajada := "L" + Num(cent(xc(len(s.Valores)-1))) + " " + Num(cent(suelo)) + "L" + Num(cent(xc(0))) + " " + Num(cent(suelo))
			if apilado {
				var b strings.Builder
				for _, p := range slices.Backward(borde(base[k], e)) {
					b.WriteString("L" + Num(p[0]) + " " + Num(p[1]))
				}
				bajada = b.String()
			}
			out = append(out, Marca{K: "path", D: trazo(borde(cima[k], e)) + bajada + "Z", Fill: ColorSerie(g, k), Op: 0.18})
		}
	}
	for j, k := range barras {
		e := escK(k)
		s := series[k]
		for i, v := range s.Valores {
			if math.IsNaN(v) {
				continue
			}
			y0v, yvv := 0.0, v
			if apilado {
				y0v, yvv = base[k][i], cima[k][i]
			}
			y0, yv := f.y(e, e.acotar(y0v)), f.y(e, e.acotar(yvv))
			x := f.l + float64(float64(i)*hueco) + (hueco-grupo)/2 + 1
			if !apilado {
				x += float64(float64(j) * bw)
			}
			alto := math.Abs(yv - y0)
			out = append(out, Marca{K: "rect", X: cent(x), Y: cent(min(yv, y0)), W: cent(max(1, bw-2)), H: cent(alto), Fill: ColorSerie(g, k), Title: pista(i, s, v)})
			if !g.Labels || v == 0 {
				continue
			}
			cx := cent(x + max(1, bw-2)/2)
			if apilado {
				if alto >= 11 {
					rotulos = append(rotulos, texto(cx, cent((yv+y0)/2+3), g.num(v), 8, papelGrafico, "middle"))
				}
			} else {
				y := max(yv, y0) + 8
				if v >= 0 {
					y = min(yv, y0) - 2
				}
				rotulos = append(rotulos, texto(cx, cent(y), g.num(v), 8, Apagado, "middle"))
			}
		}
	}
	for k, s := range series {
		if !esLinea(k) {
			continue
		}
		e := escK(k)
		col := ColorSerie(g, k)
		pts := puntosDe(cima[k], e)
		out = append(out, Marca{K: "path", D: trazoCortado(conDatos(pts, g.Blanks == "span"), e, f), Fill: "none", Stroke: col, SW: 2, Round: true})
		for i, p := range redondos(pts) {
			if math.IsNaN(cima[k][i]) || !e.dentro(cima[k][i]) {
				continue
			}
			v := 0.0
			if i < len(s.Valores) {
				v = s.Valores[i]
			}
			if puntos {
				out = append(out, Marca{K: "circle", CX: p[0], CY: p[1], R: 2.5, Fill: col, Stroke: papelGrafico, SW: 1, Title: pista(i, s, v)})
			}
			if g.Labels {
				rotulos = append(rotulos, texto(p[0], cent(p[1]-5), g.num(v), 8, Apagado, "middle"))
			}
		}
	}
	for k, t := range tend {
		e := escK(k)
		pts := puntosDeTendencia(t.vs, func(i int, v float64) [2]float64 {
			return [2]float64{f.l + float64(hueco*(t.en[i]-1+0.5)), f.y(e, v)}
		})
		col := ColorSerie(g, k)
		out = append(out, tendenciaCortada(pts, e, 1, f.t, f.t+f.alto(), col, rotulo(series[k].Nombre), !esLinea(k))...)
		rotulos = append(rotulos, rotuloDeEcuacion(t.g, nil, series[k].Valores, f, pts, col)...)
	}
	for k, bs := range errs {
		e, centro := escK(k), xc
		if j := slices.Index(barras, k); j >= 0 {
			centro = func(i int) float64 {
				return f.l + float64(float64(i)*hueco) + (hueco-grupo)/2 + float64(float64(j)*bw) + bw/2
			}
		}
		out = append(out, marcasDeError(bs, e, func(v float64) float64 { return f.y(e, v) }, centro, false)...)
	}
	if secE != nil {
		x := cent(f.W - padDer2)
		out = append(out, linea(x, f.t, x, cent(f.t+f.alto()), ColorEje))
		for _, t := range secE.Marcas {
			out = append(out, texto(cent(x+4), cent(f.y(*secE, t)+3), secE.rotulo(t, g), 9, Apagado, "start"))
		}
	}
	out = rotulosCategoria(slices.Concat(d.Rotulos, make([]string, vacias)), f, out)
	return append(out, rotulos...)
}

// barrasHorizontales es `horizontalBars`.
//
//nolint:gocyclo,gocognit // es el puerto línea a línea de `horizontalBars`; partirlo lo haría divergir
func barrasHorizontales(g Grafico, d Datos, w, h float64, rotulo func(string) string) []Marca {
	var out, rotulos []Marca
	series := d.Series[:min(len(d.Series), len(ColoresSerie))]
	n := max(1, len(d.Rotulos)+g.prolongadas(len(series)))
	f := marcoPara(g, w, h, padDer)
	apiladas := series
	if g.porcentual() {
		apiladas = enPorcentaje(series)
	}
	base, cima := apilar(apiladas, len(d.Rotulos), false)
	tend, errs := tendenciasDe(g, series, len(d.Rotulos)), erroresPorSerie(g, series)
	var vals []float64
	if g.Stacked {
		vals = append(aplanar(cima), aplanar(base)...)
	} else {
		for _, s := range series {
			vals = append(vals, s.Valores...)
		}
		for _, t := range tend {
			vals = append(vals, t.vs...)
		}
		for _, bs := range errs {
			vals = append(vals, extremosDe(bs)...)
		}
	}
	e := ejeDe(vals, true, g)
	xDe := func(v float64) float64 {
		if e.Log {
			return f.l + float64(e.fraccion(v)*f.ancho())
		}
		return proyectar(v, e.Min, e.Max, f.l, f.W-f.r)
	}
	out = titulosEje(g, f)
	for _, t := range e.Marcas {
		x := cent(xDe(t))
		if g.Grid == nil || *g.Grid {
			out = append(out, linea(x, f.t, x, cent(f.t+f.alto()), lineaReticula))
		}
		out = append(out, texto(x, cent(f.t+f.alto()+14), e.rotulo(t, g), 9, Apagado, "middle"))
	}
	x0 := cent(xDe(e.acotar(0)))
	out = append(out, linea(x0, f.t, x0, cent(f.t+f.alto()), ColorEje))
	hueco := f.alto() / float64(n)
	grupo := hueco * 0.72
	bh := grupo
	if !g.Stacked {
		bh = grupo / float64(max(1, len(series)))
	}
	paso := int(math.Ceil(float64(n) / 8))
	for i, t := range d.Rotulos {
		if i%paso != 0 || t == "" {
			continue
		}
		out = append(out, texto(f.l-5, cent(f.t+float64(float64(n-1-i)*hueco)+hueco/2+3), recortarRotulo(t, 9), 9, Apagado, "end"))
	}
	for k, s := range series {
		for i, v := range s.Valores {
			av, bv := 0.0, v
			if g.Stacked {
				av, bv = base[k][i], cima[k][i]
			}
			a, b := xDe(e.acotar(av)), xDe(e.acotar(bv))
			y := f.t + float64(float64(n-1-i)*hueco) + (hueco-grupo)/2 + 1
			if !g.Stacked {
				y += float64(float64(k) * bh)
			}
			hh := max(1, bh-2)
			r := ""
			if i < len(d.Rotulos) {
				r = d.Rotulos[i]
			}
			out = append(out, Marca{
				K: "rect", X: cent(min(a, b)), Y: cent(y), W: cent(math.Abs(b - a)), H: cent(hh), Fill: ColorSerie(g, k),
				Title: r + " — " + s.Nombre + ": " + g.num(v),
			})
			if !g.Labels || v == 0 {
				continue
			}
			if g.Stacked {
				if math.Abs(b-a) >= 18 {
					rotulos = append(rotulos, texto(cent((a+b)/2), cent(y+hh/2+3), g.num(v), 8, papelGrafico, "middle"))
				}
				continue
			}
			x, ancla := max(a, b)+3, "start"
			if v < 0 {
				x, ancla = min(a, b)-3, "end"
			}
			rotulos = append(rotulos, texto(cent(x), cent(y+hh/2+3), g.num(v), 8, Apagado, ancla))
		}
	}
	for k, t := range tend {
		pts := puntosDeTendencia(t.vs, func(i int, v float64) [2]float64 {
			return [2]float64{xDe(v), f.t + float64((float64(n)-t.en[i])*hueco) + hueco/2}
		})
		col := ColorSerie(g, k)
		out = append(out, tendenciaCortada(pts, e, 0, f.l, f.W-f.r, col, rotulo(series[k].Nombre), true)...)
		rotulos = append(rotulos, rotuloDeEcuacion(t.g, nil, series[k].Valores, f, pts, col)...)
	}
	for k, bs := range errs {
		out = append(out, marcasDeError(bs, e, xDe, func(i int) float64 {
			return f.t + float64(float64(n-1-i)*hueco) + (hueco-grupo)/2 + float64(float64(k)*bh) + bh/2
		}, true)...)
	}
	return append(out, rotulos...)
}

// dispersion es `scatter`.
//
//nolint:gocyclo,gocognit // es el puerto línea a línea de `scatter`; partirlo lo haría divergir
func dispersion(g Grafico, xy datosXY, rotulos0 []string, w, h float64, rotulo func(string) string) []Marca {
	var out, rotulos []Marca
	f := marcoPara(g, w, h, padDer)
	ys, xs := xy.Series, xy.X
	if len(ys) == 0 {
		nombre := ""
		if len(rotulos0) > 0 {
			nombre = rotulos0[0]
		}
		ys = []Serie{{Nombre: nombre, Valores: xy.X}}
		xs = make([]float64, len(xy.X))
		for i := range xs {
			xs[i] = float64(i)
		}
	}
	var xf, yf []float64
	for _, v := range xs {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			xf = append(xf, v)
		}
	}
	for _, s := range ys {
		for _, v := range s.Valores {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				yf = append(yf, v)
			}
		}
	}
	x0, x1 := 0.0, 1.0
	if len(xf) > 0 {
		x0, x1 = slices.Min(xf), slices.Max(xf)
	}
	// La recta y la curva se dibujan por 25 puntos de lado a lado; la media móvil, por los suyos.
	pintadas := ys[:min(len(ys), len(ColoresSerie))]
	bordes := []float64{x0, x1}
	tend := make([]lineaDeTendencia, len(pintadas))
	for k, s := range pintadas {
		g := g.deSerie(k)
		tend[k] = lineaDeTendencia{g: g, en: xs}
		if g.Trend == "" {
			continue
		}
		atras, delante := g.Alcance()
		desde, hasta := x0-atras, x1+delante
		if (g.Trend == "log" || g.Trend == "power") && desde <= 0 {
			desde = x0 // hacia atrás no pasa del cero donde hace falta el logaritmo de la equis
		}
		bordes = append(bordes, desde, hasta)
		if g.Trend != "avg" {
			en := make([]float64, 25)
			for i := range en {
				en[i] = desde + float64((hasta-desde)*float64(i))/24
			}
			tend[k].en = en
		}
		tend[k].vs = tendencia(xs, s.Valores, g.Trend, g.grano(), tend[k].en)
		for _, v := range tend[k].vs {
			if finito(v) {
				yf = append(yf, v)
			}
		}
	}
	errs := erroresPorSerie(g, pintadas)
	for _, bs := range errs {
		yf = append(yf, extremosDe(bs)...)
	}
	if len(yf) == 0 {
		yf = []float64{1}
	}
	errsX := make([][]barraDeError, len(pintadas))
	for k := range pintadas {
		if g := g.deSerie(k); g.ErrorsX != "" {
			errsX[k] = g.barrasDe(xs, g.ErrorsX, g.ErrorXValue, g.ErrorXPlus, g.ErrorXMinus, k)
			bordes = append(bordes, extremosDe(errsX[k])...)
		}
	}
	ex, ey := escalaBonita(slices.Min(bordes), slices.Max(bordes)), ejeDe(yf, true, g)
	xDe := func(v float64) float64 { return proyectar(v, ex.Min, ex.Max, f.l, f.W-f.r) }
	out = titulosEje(g, f)
	out = ejeValores(g, f, ey, f.y(ey, ey.Min), out)
	for _, t := range ex.Marcas {
		out = append(out, texto(cent(xDe(t)), cent(f.t+f.alto()+14), g.num(t), 9, Apagado, "middle"))
	}
	for k, s := range pintadas {
		col := ColorSerie(g, k)
		for i, v := range s.Valores {
			if i >= len(xs) || math.IsNaN(xs[i]) || math.IsInf(xs[i], 0) || math.IsNaN(v) || math.IsInf(v, 0) || !ey.dentro(v) {
				continue
			}
			cx, cy := cent(xDe(xs[i])), cent(f.y(ey, v))
			out = append(out, Marca{
				K: "circle", CX: cx, CY: cy, R: 2.6, Fill: col, Op: 0.85,
				Title: s.Nombre + ": (" + g.num(xs[i]) + ", " + g.num(v) + ")",
			})
			if g.Labels {
				rotulos = append(rotulos, texto(cx, cent(cy-5), g.num(v), 8, Apagado, "middle"))
			}
		}
	}
	for k, t := range tend {
		for i := range t.vs {
			if !finito(t.en[i]) {
				t.vs[i] = math.NaN()
			}
		}
		pts := puntosDeTendencia(t.vs, func(i int, v float64) [2]float64 { return [2]float64{xDe(t.en[i]), f.y(ey, v)} })
		col := ColorSerie(g, k)
		out = append(out, tendenciaCortada(pts, ey, 1, f.t, f.t+f.alto(), col, rotulo(ys[k].Nombre), false)...)
		rotulos = append(rotulos, rotuloDeEcuacion(t.g, xs, ys[k].Valores, f, pts, col)...)
	}
	for _, bs := range errs {
		out = append(out, marcasDeError(bs, ey, func(v float64) float64 { return f.y(ey, v) }, func(i int) float64 {
			if i >= len(xs) {
				return math.NaN()
			}
			return xDe(xs[i])
		}, false)...)
	}
	for k, bs := range errsX {
		out = append(out, marcasDeError(bs, ex, xDe, func(i int) float64 {
			if i >= len(ys[k].Valores) || !finito(ys[k].Valores[i]) || !ey.dentro(ys[k].Valores[i]) {
				return math.NaN()
			}
			return f.y(ey, ys[k].Valores[i])
		}, true)...)
	}
	return append(out, rotulos...)
}

// radar es `radar`.
func radar(g Grafico, d Datos, w, h float64) []Marca {
	var out []Marca
	series := d.Series[:min(len(d.Series), len(ColoresSerie))]
	n := len(d.Rotulos)
	tope := 1.0
	for _, s := range series {
		for _, v := range s.Valores {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				tope = max(tope, v)
			}
		}
	}
	cx, cy := w/2, h/2
	r := min(h-padArr-padAbj, h)/2 - 8
	poli := func(frac func(i int) float64) string {
		var b strings.Builder
		for i := range d.Rotulos {
			x, y := puntoPolar(cx, cy, r, i, n, frac(i))
			if i == 0 {
				b.WriteString("M")
			} else {
				b.WriteString("L")
			}
			b.WriteString(Num(cent(x)) + " " + Num(cent(y)))
		}
		return b.String() + "Z"
	}
	for _, fr := range []float64{0.5, 1} {
		out = append(out, Marca{K: "path", D: poli(func(int) float64 { return fr }), Fill: "none", Stroke: lineaReticula, SW: 1})
	}
	for i := range d.Rotulos {
		x, y := puntoPolar(cx, cy, r, i, n, 1)
		out = append(out, linea(cent(cx), cent(cy), cent(x), cent(y), lineaReticula))
	}
	for k, s := range series {
		col := ColorSerie(g, k)
		out = append(out, Marca{K: "path", D: poli(func(i int) float64 {
			v := 0.0
			if i < len(s.Valores) {
				v = s.Valores[i]
			}
			return max(0, v) / tope
		}), Fill: col, Op: 0.14, Stroke: col, SW: 1.5, Round: true, Title: s.Nombre})
	}
	for i, t := range d.Rotulos {
		x, y := puntoPolar(cx, cy, r, i, n, 1.12)
		out = append(out, texto(cent(x), cent(y+3), recortarRotulo(t, 7), 8, Apagado, "middle"))
	}
	return out
}

// porcion es `PiePart`.
type porcion struct {
	Nombre string
	Valor  float64
	Color  string
}

// porciones es `pieParts`.
func porciones(g Grafico, d Datos, otros string) []porcion {
	if len(d.Series) == 0 {
		return nil
	}
	primera := d.Series[0]
	var pos []porcion
	for i, nombre := range d.Rotulos {
		v := 0.0
		if i < len(primera.Valores) {
			v = max(0, primera.Valores[i])
		}
		if v > 0 {
			pos = append(pos, porcion{Nombre: nombre, Valor: v})
		}
	}
	if len(pos) <= len(ColoresSerie) {
		for i := range pos {
			pos[i].Color = ColorSerie(g, i)
		}
		return pos
	}
	cabeza := pos[:len(ColoresSerie)-1]
	resto := 0.0
	for _, p := range pos[len(ColoresSerie)-1:] {
		resto += p.Valor
	}
	out := make([]porcion, 0, len(ColoresSerie))
	for i, p := range cabeza {
		p.Color = ColorSerie(g, i)
		out = append(out, p)
	}
	return append(out, porcion{Nombre: otros, Valor: resto, Color: ColorOtros})
}

// circular es `pie` (y el anillo).
func circular(g Grafico, partes []porcion, w, h float64) []Marca {
	var out, rotulos []Marca
	total := 0.0
	for _, p := range partes {
		total += p.Valor
	}
	cx, cy := w/2, h/2
	r := h/2 - 12
	anillo := g.Type == "donut"
	a := -math.Pi / 2
	for _, p := range partes {
		frac := p.Valor / total
		a1 := a + float64(frac*2*math.Pi)
		titulo := p.Nombre + ": " + g.num(p.Valor) + " (" + g.num(frac*100) + " %)"
		if frac > 0.9995 {
			out = append(out, Marca{K: "circle", CX: cent(cx), CY: cent(cy), R: cent(r), Fill: p.Color, Stroke: papelGrafico, SW: 2, Title: titulo})
		} else {
			grande := "0"
			if frac > 0.5 {
				grande = "1"
			}
			out = append(out, Marca{
				K: "path", Fill: p.Color, Stroke: papelGrafico, SW: 2, Title: titulo,
				D: "M" + Num(cent(cx)) + " " + Num(cent(cy)) + "L" + Num(cent(cx+float64(r*math.Cos(a)))) + " " + Num(cent(cy+float64(r*math.Sin(a)))) +
					"A" + Num(cent(r)) + " " + Num(cent(r)) + " 0 " + grande + " 1 " + Num(cent(cx+float64(r*math.Cos(a1)))) + " " + Num(cent(cy+float64(r*math.Sin(a1)))) + "Z",
			})
		}
		if g.Labels && frac >= 0.05 {
			medio := (a + a1) / 2
			rr := r * 0.62
			if anillo {
				rr = r * 0.79
			}
			rotulos = append(rotulos, texto(cent(cx+float64(rr*math.Cos(medio))), cent(cy+float64(rr*math.Sin(medio))+3), g.num(numfmt.RedondearJS(frac*100))+" %", 8, papelGrafico, "middle"))
		}
		a = a1
	}
	if anillo {
		out = append(out, Marca{K: "circle", CX: cent(cx), CY: cent(cy), R: cent(r * 0.58), Fill: papelGrafico})
	}
	return append(out, rotulos...)
}

// Ver es `chartView`: la escena, la leyenda y los nombres de las series. `ver` es lo
// que se lee en una celda: una fecha de rótulo se ve como en la hoja. `dinamicos` son los
// datos de su tabla dinámica, en lugar de los del rango; nil si no sale de una.
func Ver(g Grafico, get func(c, f int) formula.Value, t Textos, ver func(c, f int) string, dinamicos *Datos) Vista {
	g.region = t.Region
	g.cantidades = func(mas, menos string) cantidades { return cantidadesDe(mas, menos, get, g.ByRow) }
	rotulo := t.Tendencia
	if rotulo == nil {
		rotulo = func(serie string) string { return serie }
	}
	r, ok := formula.ParseRangeRef(g.Range)
	var v Vista
	var d Datos
	if ok {
		r = formula.Rect{C1: min(r.C1, maxColumnas-1), R1: min(r.R1, maxFilas-1), C2: min(r.C2, maxColumnas-1), R2: min(r.R2, maxFilas-1)}
		if dinamicos != nil {
			d = *dinamicos
		} else {
			d = extraerDatosCon(r, get, g.ByRow, ver, g.lectura())
		}
	}
	if especial := especiales[g.Type]; especial != nil {
		return verEspecial(g, especial, fuenteGrafico{d, r, get, ver}, t)
	}
	circ := g.Type == "pie" || g.Type == "donut"
	var partes []porcion
	if circ && ok {
		partes = porciones(g, d, t.Otros)
		for _, p := range partes {
			v.Leyenda = append(v.Leyenda, ItemLeyenda{Nombre: p.Nombre, Color: p.Color})
		}
	} else {
		for k, s := range d.Series[:min(len(d.Series), len(ColoresSerie))] {
			v.Leyenda = append(v.Leyenda, ItemLeyenda{Nombre: s.Nombre, Color: ColorSerie(g, k)})
		}
	}
	for _, s := range d.Series[:min(len(d.Series), len(ColoresSerie))] {
		v.Series = append(v.Series, s.Nombre)
	}
	v.Vacio = !ok || len(d.Rotulos) == 0 || (circ && len(partes) == 0)
	w, h := tamanoEscena(g, LeyendaVisible(g, len(v.Leyenda)))
	v.Escena = Escena{W: w, H: h}
	if v.Vacio {
		return v
	}
	switch {
	case EsCartesiano(g.Type):
		v.Escena.Marcas = cartesiano(g, d, w, h, rotulo)
	case g.Type == "hbar":
		v.Escena.Marcas = barrasHorizontales(g, d, w, h, rotulo)
	case g.Type == "scatter":
		v.Escena.Marcas = dispersion(g, extraerXY(r, get, g.ByRow), d.Rotulos, w, h, rotulo)
	case g.Type == "radar":
		v.Escena.Marcas = radar(g, d, w, h)
	case circ:
		v.Escena.Marcas = circular(g, partes, w, h)
	}
	return v
}

// lectura es cómo se leen sus celdas: la vacía es un hueco si las líneas no bajan a cero.
func (g Grafico) lectura() (op lecturaDatos) {
	if g.Blanks != "" && AdmiteHuecos(g.Type) {
		op.vacio = math.NaN()
	}
	return op
}

// verEspecial es la vista de un tipo de los que calculan lo que pintan.
func verEspecial(g Grafico, especial func(Grafico, fuenteGrafico, Textos) *graficoEspecial, fu fuenteGrafico, t Textos) Vista {
	v := Vista{Vacio: true}
	var p *graficoEspecial
	if len(fu.datos.Rotulos) > 0 && len(fu.datos.Series) > 0 {
		p = especial(g, fu, t)
	}
	if p != nil {
		v.Vacio, v.Series = false, p.nombres
		for k, n := range p.nombres {
			v.Leyenda = append(v.Leyenda, ItemLeyenda{Nombre: n, Color: ColorSerie(g, k)})
		}
	}
	w, h := tamanoEscena(g, LeyendaVisible(g, len(v.Leyenda)))
	v.Escena = Escena{W: w, H: h}
	if p != nil {
		v.Escena.Marcas = p.pintar(w, h)
	}
	return v
}
