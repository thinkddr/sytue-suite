// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// La TABLA DINÁMICA: el puerto de `sheets/pivot.ts` de la web, con sus mismos vectores
// (testdata/dinamica.json). Recibe el origen —los VALORES ya calculados, con la fila de
// encabezados— y la definición, y devuelve la rejilla que se escribe en la hoja, celda
// a celda. El diseño, el orden de los elementos y los subtotales están explicados en
// el fichero de la web; aquí se sigue paso a paso.

// DefDinamica es `PivotDef`. Los nombres JSON son los del documento de la web.
type DefDinamica struct {
	Rows    []CampoDinamica `json:"rows"`
	Cols    []CampoDinamica `json:"cols"`
	Values  []ValorDinamica `json:"values"`
	Filters []CampoDinamica `json:"filters,omitempty"`
	// HiddenFilters filtran sin estar en la tabla: los de una segmentación de un campo
	// que no va en filtros, filas ni columnas. Solo cuentan sus Hidden, y el de un campo
	// que está en la tabla duerme.
	HiddenFilters []CampoDinamica `json:"hiddenFilters,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// DateFilters son los tramos de una escala de tiempo: cuentan los registros cuya fecha
	// en el origen cae dentro, esté o no el campo en la tabla y lo agrupe como lo agrupe.
	DateFilters []TramoDinamica `json:"dateFilters,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	GrandRows   *bool           `json:"grandRows,omitempty"`   //nolint:tagliatelle // el nombre lo fija la web
	GrandCols   *bool           `json:"grandCols,omitempty"`   //nolint:tagliatelle // el nombre lo fija la web
	Subtotals   *bool           `json:"subtotals,omitempty"`
	// SubtotalsTop pone los subtotales de las filas en la que abre el grupo. En el diseño
	// tabular no hay tal fila y no cuenta.
	SubtotalsTop bool `json:"subtotalsTop,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// Layout es el diseño de las filas: "compact", "outline" (esquema) o, vacío, el tabular.
	Layout string `json:"layout,omitempty"`
	Repeat bool   `json:"repeat,omitempty"` // los rótulos de fuera, en cada fila y columna
	Blank  bool   `json:"blank,omitempty"`  // una fila en blanco tras cada grupo
	// Style son los colores de la tabla, uno de EstilosDinamica; vacío = sin colores.
	Style    string `json:"style,omitempty"`
	BandRows bool   `json:"bandRows,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	BandCols bool   `json:"bandCols,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
}

// TramoDinamica es `PivotDateFilter`: días enteros, los dos incluidos, en números de serie.
type TramoDinamica struct {
	Field int `json:"field"`
	From  int `json:"from"`
	To    int `json:"to"`
}

// UltimoSerial es el del 31 de diciembre de 9999, el último día que hay.
const UltimoSerial = 2_958_465

// EsSerial dice si un número vale como fecha: `esFecha` de la web.
func EsSerial(v any) (float64, bool) {
	n, ok := v.(float64)
	return n, ok && n >= 1 && math.Floor(n) <= UltimoSerial
}

// tiene dice si el valor es una fecha de dentro del tramo.
func (t TramoDinamica) tiene(v formula.Value) bool {
	n, ok := v.(float64)
	return ok && n >= float64(t.From) && math.Floor(n) <= float64(t.To)
}

// CampoDinamica es `PivotFieldRef`.
type CampoDinamica struct {
	Field int `json:"field"`
	// Groups son los grupos hechos a mano; lo que no está en ninguno se queda como es. No van
	// con Date ni con Bin.
	Groups []GrupoDinamica `json:"groups,omitempty"`
	Date   string          `json:"date,omitempty"`
	Bin    *Intervalo      `json:"bin,omitempty"`
	Order  string          `json:"order,omitempty"`
	// By ordena por lo que da ese valor en el total de cada elemento, no por el elemento.
	By     *int            `json:"by,omitempty"`
	Hidden []string        `json:"hidden,omitempty"`
	Where  *FiltroPorValor `json:"where,omitempty"`
	// Text solo cuenta en filas y columnas, como los dos de abajo.
	Text *FiltroDeRotulo `json:"text,omitempty"`
	When *FiltroDeFechas `json:"when,omitempty"`
	// Calc son los elementos calculados; no van con un campo que se agrupa.
	Calc []ElementoCalculado `json:"calc,omitempty"`
}

// ElementoCalculado es `PivotCalcItem`: su nombre y la fórmula sobre los otros elementos del
// campo («=Norte+Sur»).
type ElementoCalculado struct {
	Name    string `json:"name"`
	Formula string `json:"formula"`
}

// FiltroDeFechas es `PivotWhen`: mira la fecha del origen, no su agrupación. Op es uno de
// FiltrosDeFechas; A y B, los días con los que compara, si los pide.
type FiltroDeFechas struct {
	Op string `json:"op"`
	A  int    `json:"a,omitempty"`
	B  int    `json:"b,omitempty"`
}

// Pasa es `pasaFecha`: lo que no es una fecha solo pasa los que niegan.
func (f *FiltroDeFechas) Pasa(v formula.Value, hoy int) bool {
	niega := f.Op == "notOn" || f.Op == "notBetween"
	n, ok := v.(float64)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		return niega
	}
	dia, a, b := math.Floor(n), float64(f.A), float64(f.B)
	switch f.Op {
	case "on":
		return dia == a
	case "notOn":
		return dia != a
	case "before":
		return dia < a
	case "beforeOn":
		return dia <= a
	case "after":
		return dia > a
	case "afterOn":
		return dia >= a
	case "between", "notBetween":
		return (dia >= min(a, b) && dia <= max(a, b)) != niega
	}
	desde, hasta := TramoDePeriodo(f.Op, hoy)
	return dia >= float64(desde) && dia <= float64(hasta)
}

// GrupoDinamica es `PivotGroup`: un nombre y las claves de los elementos que junta.
type GrupoDinamica struct {
	Name  string   `json:"name"`
	Items []string `json:"items"`
}

// FiltroDeRotulo es el `text` de `PivotFieldRef`: qué elementos se quedan por cómo se leen,
// sin mirar las mayúsculas. Op es una de FiltrosDeRotulo.
type FiltroDeRotulo struct {
	Op string `json:"op"`
	V  string `json:"v"`
}

// Pasa es `pasaTexto`.
func (f *FiltroDeRotulo) Pasa(rotulo string) bool {
	a, b := strings.ToLower(rotulo), strings.ToLower(f.V)
	switch f.Op {
	case "is":
		return a == b
	case "isNot":
		return a != b
	case "begins":
		return strings.HasPrefix(a, b)
	case "notBegins":
		return !strings.HasPrefix(a, b)
	case "ends":
		return strings.HasSuffix(a, b)
	case "notEnds":
		return !strings.HasSuffix(a, b)
	case "contains":
		return strings.Contains(a, b)
	}
	return !strings.Contains(a, b)
}

// FiltroPorValor es `PivotWhere`: qué elementos se quedan según lo que da el valor `By` en
// cada uno, dentro de su grupo. M es el segundo límite de «entre».
type FiltroPorValor struct {
	By int      `json:"by"`
	Op string   `json:"op"`
	N  float64  `json:"n"`
	M  *float64 `json:"m,omitempty"`
}

// BaseDinamica es `PivotBase`: contra qué se calcula un «mostrar como». Item es la clave de
// un elemento; sin él, el de al lado: el siguiente con To == "next" y, si no, el anterior.
type BaseDinamica struct {
	Field int     `json:"field"`
	Date  string  `json:"date,omitempty"`
	Group bool    `json:"group,omitempty"` // el campo es el de los grupos hechos a mano
	Item  *string `json:"item,omitempty"`
	To    string  `json:"to,omitempty"`
}

// Intervalo es la agrupación de números: desde `Start`, hasta `End`, de `Step` en `Step`.
type Intervalo struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Step  float64 `json:"step"`
}

// ValorDinamica es `PivotValueRef`. El formato de número se guarda tal cual: lo aplica
// quien escribe la tabla. Con Formula es un campo calculado (ver dinamica_calculo.go) y ni
// Field ni Fn cuentan.
type ValorDinamica struct {
	Field   int    `json:"field"`
	Fn      string `json:"fn"`
	Formula string `json:"formula,omitempty"`
	Show    string `json:"show,omitempty"`
	// Base solo va con un Show de MostrarConBase.
	Base *BaseDinamica `json:"base,omitempty"`
	Name string        `json:"name,omitempty"`
	Fmt  any           `json:"fmt,omitempty"`
}

// RotulosDinamica es `PivotLabels`.
type RotulosDinamica struct {
	Blank, Grand, All, Multiple string
	TotalOf                     func(item string) string
	ValueName                   func(fn, campo string) string
	Quarter, Month              func(n int) string
	Day                         func(serie float64) string
	Show                        func(v formula.Value, campo int) string
	// RowLabels encabeza la columna de rótulos del diseño compacto, y Today es el día de hoy, en
	// número de serie: desde él cuentan los filtros de fechas.
	RowLabels string
	Today     int
}

// FormatoCasilla es `PivotCell.fmt`: el de una columna del origen, el de un campo de
// valor o el de porcentaje. -1 en los dos índices si no lleva.
type FormatoCasilla struct {
	Campo, Valor int
	Pct          bool
}

// CasillaDinamica es `PivotCell`: su valor (float64, string o bool), la negrita, la sangría
// del rótulo en el diseño compacto y el formato.
type CasillaDinamica struct {
	V       any
	Negrita bool
	Sangria int
	Fmt     *FormatoCasilla
}

// ---- elementos ----

type elemento struct {
	clave  string
	rango  int
	num    float64
	texto  string
	rotulo any
	crudo  bool
}

var (
	ordenEsMu sync.Mutex
	ordenEs   = collate.New(language.Spanish, collate.Numeric)
	epoca     = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
)

// CompararTexto es `Intl.Collator('es', {numeric: true}).compare`.
func CompararTexto(a, b string) int {
	ordenEsMu.Lock()
	defer ordenEsMu.Unlock()
	return ordenEs.CompareString(a, b)
}

func esVacio(v formula.Value) bool {
	s, ok := v.(string)
	return ok && s == ""
}

// enGrupo es el grupo hecho a mano en el que está un elemento, o él mismo si no está en ninguno.
func (c CampoDinamica) enGrupo(e elemento) elemento {
	for _, g := range c.Groups {
		if slices.Contains(g.Items, e.clave) {
			return elemento{clave: "g:" + g.Name, rango: 1, texto: g.Name, rotulo: g.Name}
		}
	}
	return e
}

func elementoDe(v formula.Value, ref CampoDinamica, r RotulosDinamica) elemento {
	if len(ref.Groups) > 0 {
		return ref.enGrupo(elementoDe(v, CampoDinamica{Field: ref.Field}, r))
	}
	if n, ok := v.(float64); ok && !math.IsNaN(n) && !math.IsInf(n, 0) {
		if ref.Date != "" {
			t := epoca.AddDate(0, 0, int(math.Floor(n)))
			y, m := t.Year(), int(t.Month())
			switch ref.Date {
			case "years":
				return elemento{clave: "y" + strconv.Itoa(y), num: float64(y), rotulo: strconv.Itoa(y)}
			case "quarters":
				q := (m + 2) / 3
				return elemento{clave: "q" + strconv.Itoa(q), num: float64(q), rotulo: r.Quarter(q)}
			case "months":
				return elemento{clave: "m" + strconv.Itoa(m), num: float64(m), rotulo: r.Month(m)}
			default:
				d := math.Floor(n)
				return elemento{clave: "d" + formula.FormatNumber(d), num: d, rotulo: r.Day(d)}
			}
		}
		if b := ref.Bin; b != nil && b.Step > 0 {
			// Como en Excel y Calc, el final ENTRA: lo que pasa de él va a «>final».
			switch {
			case n < b.Start:
				return elemento{clave: "<", num: math.Inf(-1), rotulo: "<" + formula.FormatNumber(b.Start)}
			case n > b.End:
				return elemento{clave: ">", num: math.Inf(1), rotulo: ">" + formula.FormatNumber(b.End)}
			}
			i := math.Floor((n - b.Start) / b.Step)
			lo := b.Start + i*b.Step
			hi := lo + b.Step
			if b.Start == math.Trunc(b.Start) && b.Step == math.Trunc(b.Step) {
				hi--
			}
			hi = min(hi, b.End)
			return elemento{clave: "b" + formula.FormatNumber(i), num: lo, rotulo: formula.FormatNumber(lo) + "-" + formula.FormatNumber(hi)}
		}
		return elemento{clave: formula.FormatNumber(n), num: n, rotulo: n, crudo: true}
	}
	switch x := v.(type) {
	case formula.Error:
		return elemento{clave: string(x), rango: 3, texto: string(x), rotulo: string(x)}
	case bool:
		e := elemento{clave: "FALSE", rango: 2, rotulo: x}
		if x {
			e.clave, e.num = "TRUE", 1
		}
		return e
	case string:
		if x != "" {
			return elemento{clave: x, rango: 1, texto: x, rotulo: x}
		}
	}
	return elemento{clave: "", rango: 4, rotulo: r.Blank}
}

// leido es `rotuloDe`: el rótulo de un elemento como se lee, con el formato de su columna si es
// del origen.
func (e *elemento) leido(campo int, r RotulosDinamica) string {
	if s, ok := e.rotulo.(string); ok {
		return s
	}
	if !e.crudo {
		campo = -1
	}
	return r.Show(e.rotulo, campo)
}

// compararElementos es `compareItems`.
func compararElementos(a, b elemento, desc bool) int {
	switch va, vb := a.rango == 4, b.rango == 4; {
	case va && vb:
		return 0
	case va:
		return 1
	case vb:
		return -1
	}
	c := a.rango - b.rango
	if c == 0 {
		switch {
		case a.num < b.num:
			c = -1
		case a.num > b.num:
			c = 1
		default:
			c = CompararTexto(a.texto, b.texto)
		}
	}
	if desc {
		return -c
	}
	return c
}

// ---- árbol ----

type nodoD struct {
	el     *elemento
	camino string
	prof   int
	hijos  map[string]*nodoD
	// orden son los hijos en el orden en que aparecen, y luego ordenados: con el mapa de
	// Go solo, dos elementos que el colador diera por iguales saldrían al azar.
	orden []*nodoD
	pos   int // su sitio entre sus hermanos, ya ordenados
}

const sep = "\x01"

func nuevoNodo(el *elemento, padre *nodoD) *nodoD {
	n := &nodoD{el: el, hijos: map[string]*nodoD{}}
	if padre != nil {
		n.prof = padre.prof + 1
		n.camino = el.clave
		if padre.prof > 0 {
			n.camino = padre.camino + sep + el.clave
		}
	}
	return n
}

func insertar(raiz *nodoD, els []elemento) {
	n := raiz
	for i := range els {
		h, ok := n.hijos[els[i].clave]
		if !ok {
			h = nuevoNodo(&els[i], n)
			n.hijos[els[i].clave] = h
			n.orden = append(n.orden, h)
		}
		n = h
	}
}

// ordenarArbol es `sortTree`: cada nivel, por sus elementos o por lo que `total` da en cada
// uno. Lo que no es un número va al final, y los empates, por el elemento.
func ordenarArbol(n *nodoD, refs []CampoDinamica, total func(n *nodoD, by int) any) {
	if n.prof >= len(refs) {
		return
	}
	desc, by := refs[n.prof].Order == "desc", refs[n.prof].By
	vale := map[*nodoD]any{}
	if by != nil {
		for _, h := range n.orden {
			vale[h] = total(h, *by)
		}
	}
	slices.SortStableFunc(n.orden, func(a, b *nodoD) int {
		if by == nil {
			return compararElementos(*a.el, *b.el, desc)
		}
		x, xn := vale[a].(float64)
		y, yn := vale[b].(float64)
		switch {
		case xn && !yn:
			return -1
		case yn && !xn:
			return 1
		case x != y && (x < y) != desc:
			return -1
		case x != y:
			return 1
		}
		return compararElementos(*a.el, *b.el, false)
	})
	for i, h := range n.orden {
		h.pos = i
		ordenarArbol(h, refs, total)
	}
}

// hueco es `Slot`: una fila o columna de la tabla. El tipo es un elemento ("leaf"), la que abre
// un grupo ("head", sin cifras, o "top", con su subtotal), la que lo cierra con él ("sub"), la de
// en blanco ("blank") o el total general ("grand").
type hueco struct {
	tipo  string
	nodo  *nodoD
	linea []*nodoD
}

// disenoD es `Diseno`: `abre`, cada grupo con una fila suya delante.
type disenoD struct{ subtotales, total, abre, arriba, blanco bool }

func huecosDe(raiz *nodoD, niveles int, o disenoD) []hueco {
	if niveles == 0 {
		return []hueco{{tipo: "grand", nodo: raiz}}
	}
	abre, arriba := "head", o.abre && o.arriba && o.subtotales
	if arriba {
		abre = "top"
	}
	var out []hueco
	var andar func(n *nodoD, linea []*nodoD)
	andar = func(n *nodoD, linea []*nodoD) {
		for _, h := range n.orden {
			l := append(slices.Clone(linea), h)
			if h.prof == niveles {
				out = append(out, hueco{tipo: "leaf", nodo: h, linea: l})
				continue
			}
			if o.abre {
				out = append(out, hueco{tipo: abre, nodo: h, linea: l})
			}
			andar(h, l)
			if o.subtotales && !arriba {
				out = append(out, hueco{tipo: "sub", nodo: h, linea: l})
			}
			if o.blanco && out[len(out)-1].tipo != "blank" {
				out = append(out, hueco{tipo: "blank", nodo: raiz})
			}
		}
	}
	andar(raiz, nil)
	if n := len(out); o.total {
		out = append(out, hueco{tipo: "grand", nodo: raiz})
	} else if n > 0 && out[n-1].tipo == "blank" {
		out = out[:n-1]
	}
	return out
}

// primeroEn es `firstAt`: `previa` es la línea de la fila o columna de antes.
func primeroEn(previa, actual []*nodoD, d int) bool {
	return len(previa) <= d || previa[d] != actual[d]
}

// ---- resumen ----

type acumulado struct {
	registros, llenos int
	nums              []float64
	err               string
	// mas es lo que ponen los elementos calculados: cada uno, ya resumido.
	mas []float64
}

func (t *acumulado) anotar(x formula.Value) {
	t.registros++
	if !esVacio(x) {
		t.llenos++
	}
	switch y := x.(type) {
	case float64:
		if !math.IsNaN(y) && !math.IsInf(y, 0) {
			t.nums = append(t.nums, y)
		}
	case formula.Error:
		if t.err == "" {
			t.err = string(y)
		}
	}
}

// grupoPorValor son los elementos de un grupo, en el orden en que aparecen, con lo suyo.
type grupoPorValor struct {
	claves []string
	acs    map[string][]*acumulado
}

// condicion es la comparación de un filtro por valor; nil si es de los N superiores o inferiores.
func (w *FiltroPorValor) condicion() func(v float64) bool {
	m := w.N
	if w.M != nil {
		m = *w.M
	}
	lo, hi := min(w.N, m), max(w.N, m)
	return map[string]func(v float64) bool{
		"gt":         func(v float64) bool { return v > w.N },
		"ge":         func(v float64) bool { return v >= w.N },
		"lt":         func(v float64) bool { return v < w.N },
		"le":         func(v float64) bool { return v <= w.N },
		"eq":         func(v float64) bool { return v == w.N },
		"ne":         func(v float64) bool { return v != w.N },
		"between":    func(v float64) bool { return v >= lo && v <= hi },
		"notBetween": func(v float64) bool { return v < lo || v > hi },
	}[w.Op]
}

// pasan es `pasan` de la web: los elementos del grupo que pasan el filtro. Lo que no es un
// número no pasa, y en los N superiores entran los empatados con el último, como en Excel.
func (g *grupoPorValor) pasan(w FiltroPorValor, da func([]*acumulado) any) map[string]bool {
	type par struct {
		k string
		v float64
	}
	var todos []par
	for _, k := range g.claves {
		if v, ok := da(g.acs[k]).(float64); ok {
			todos = append(todos, par{k, v})
		}
	}
	out := map[string]bool{}
	if cumple := w.condicion(); cumple != nil {
		for _, x := range todos {
			out[x.k] = cumple(x.v)
		}
		return out
	}
	arriba := strings.HasPrefix(w.Op, "top")
	slices.SortStableFunc(todos, func(a, b par) int {
		if arriba {
			a, b = b, a
		}
		return cmp.Compare(a.v, b.v)
	})
	hasta := int(min(w.N, float64(len(todos))))
	if w.Op != "top" && w.Op != "bottom" {
		meta := w.N
		if strings.HasSuffix(w.Op, "Pct") {
			total := 0.0
			for _, x := range todos {
				total += x.v
			}
			meta = float64(total*w.N) / 100
		}
		hasta = 0
		for s := 0.0; hasta < len(todos) && (hasta == 0 || s < meta); hasta++ {
			s += todos[hasta].v
		}
	}
	for hasta > 0 && hasta < len(todos) && todos[hasta].v == todos[hasta-1].v {
		hasta++
	}
	for _, x := range todos[:hasta] {
		out[x.k] = true
	}
	return out
}

// conCalculados es el resumen con elementos calculados: se juntan sus resultados con los de los
// registros. Un promedio o una varianza no se pueden juntar así, y Excel tampoco los admite.
func (t *acumulado) conCalculados(fn string) any {
	nums := t.nums
	switch {
	case slices.Contains(FuncionesSinCalculo, fn):
		return "#N/A"
	case fn == "count":
		fn, nums = "sum", []float64{float64(t.llenos)}
	case fn == "countNums":
		fn, nums = "sum", []float64{float64(len(t.nums))}
	}
	return resumir(&acumulado{registros: 1, nums: slices.Concat(nums, t.mas)}, fn)
}

func resumir(a *acumulado, fn string) any {
	if a == nil || a.registros == 0 && a.mas == nil {
		return nil
	}
	if a.err != "" {
		return a.err
	}
	if a.mas != nil {
		return a.conCalculados(fn)
	}
	n := a.nums
	suma := func() float64 {
		s := 0.0
		for _, x := range n {
			s += x
		}
		return s
	}
	switch fn {
	case "count":
		return float64(a.llenos)
	case "countNums":
		return float64(len(n))
	case "avg":
		if len(n) == 0 {
			return "#DIV/0!"
		}
		return suma() / float64(len(n))
	case "max", "min":
		if len(n) == 0 {
			return 0.0
		}
		if fn == "max" {
			return slices.Max(n)
		}
		return slices.Min(n)
	case "product":
		if len(n) == 0 {
			return 0.0
		}
		p := 1.0
		for _, x := range n {
			p *= x
		}
		return p
	case "stdev", "stdevp", "var", "varp":
		return dispersion(n, fn)
	}
	return suma()
}

// dispersion es la varianza o la desviación, muestral (stdev, var) o poblacional.
func dispersion(n []float64, fn string) any {
	muestral := fn == "stdev" || fn == "var"
	minimo := 1
	if muestral {
		minimo = 2
	}
	if len(n) < minimo {
		return "#DIV/0!"
	}
	s := 0.0
	for _, x := range n {
		s += x
	}
	media := s / float64(len(n))
	q := 0.0
	for _, x := range n {
		q += (x - media) * (x - media)
	}
	div := float64(len(n))
	if muestral {
		div--
	}
	v := q / div
	if fn == "stdev" || fn == "stdevp" {
		return math.Sqrt(v)
	}
	return v
}

// ConValores es `conValores`: la definición con los valores que dice orden (sus sitios de
// ahora). El orden y el filtro por valor de un campo siguen al suyo, y se van con él.
func (d DefDinamica) ConValores(orden []int) DefDinamica {
	campos := func(l []CampoDinamica) []CampoDinamica {
		out := slices.Clone(l)
		for i := range out {
			by, w := out[i].By, out[i].Where
			out[i].By, out[i].Where = nil, nil
			if by != nil {
				if k := slices.Index(orden, *by); k >= 0 {
					out[i].By = &k
				}
			}
			if w != nil {
				if k := slices.Index(orden, w.By); k >= 0 {
					x := *w
					x.By = k
					out[i].Where = &x
				}
			}
		}
		return out
	}
	valores := make([]ValorDinamica, 0, len(orden))
	for _, i := range orden {
		if i >= 0 && i < len(d.Values) {
			valores = append(valores, d.Values[i])
		}
	}
	d.Rows, d.Cols, d.Values = campos(d.Rows), campos(d.Cols), valores
	return d
}

// ---- la tabla ----

// Nombre es `pivotValueName`: su nombre, «Suma de Ventas» o, si es calculado y no lo
// tiene, su fórmula.
func (v ValorDinamica) Nombre(r RotulosDinamica, campo func(int) string) string {
	switch {
	case v.Name != "":
		return v.Name
	case v.Formula != "":
		return v.Formula
	}
	return r.ValueName(v.Fn, campo(v.Field))
}

// Vale dice si el valor cuenta con un origen de ese ancho: los calculados y los que están.
func (v ValorDinamica) Vale(ancho int) bool {
	return v.Formula != "" || v.Field >= 0 && v.Field < ancho
}

// CalcularDinamica es `computePivotTable`.
func CalcularDinamica(rejilla [][]formula.Value, def DefDinamica, r RotulosDinamica) [][]*CasillaDinamica {
	return montarDinamica(rejilla, def, r).out
}

// DetalleDinamica es `pivotDetail`: los registros que resume la casilla de la fila f y la
// columna c de la tabla, como filas de la rejilla. false si ahí no hay un valor.
func DetalleDinamica(rejilla [][]formula.Value, def DefDinamica, r RotulosDinamica, f, c int) ([]int, bool) {
	m := montarDinamica(rejilla, def, r)
	if f < 0 || f >= len(m.out) || c < 0 || c >= len(m.out[f]) || m.out[f][c] == nil {
		return nil, false
	}
	return m.detalle(f, c)
}

// montajeDinamica es la tabla y lo que se le puede preguntar a una casilla: sus registros y de
// qué elemento es su rótulo.
type montajeDinamica struct {
	out      [][]*CasillaDinamica
	detalle  func(f, c int) ([]int, bool)
	elemento func(f, c int) (ElementoDinamica, bool)
}

// montarDinamica es `montar`.
//
//nolint:gocyclo,cyclop,gocognit // es `montar` paso a paso: partirla distinto que allí es perder el hilo al compararlas
func montarDinamica(rejilla [][]formula.Value, def DefDinamica, r RotulosDinamica) montajeDinamica {
	var cabecera []formula.Value
	if len(rejilla) > 0 {
		cabecera = rejilla[0]
	}
	ancho := len(cabecera)
	validos := func(cs []CampoDinamica) []CampoDinamica {
		var out []CampoDinamica
		for _, c := range cs {
			if c.Field >= 0 && c.Field < ancho {
				out = append(out, c)
			}
		}
		return out
	}
	var valores []ValorDinamica
	sitios := make([]int, len(def.Values)) // el de cada valor de la definición; -1 si no vale
	for i, v := range def.Values {
		sitios[i] = -1
		if v.Vale(ancho) {
			sitios[i] = len(valores)
			valores = append(valores, v)
		}
	}
	valor := func(by int) int {
		if by < 0 || by >= len(sitios) {
			return -1
		}
		return sitios[by]
	}
	enEje := func(cs []CampoDinamica) []CampoDinamica {
		out := validos(cs)
		for i, c := range out {
			if c.By == nil {
				continue
			}
			out[i].By = nil
			if v := valor(*c.By); v >= 0 {
				out[i].By = &v
			}
		}
		return out
	}
	filas, cols, filtros := enEje(def.Rows), enEje(def.Cols), validos(def.Filters)
	ejes := slices.Concat(filas, cols)
	subtotales := def.Subtotals == nil || *def.Subtotals
	nombre := func(f int) string { return r.Show(cabecera[f], -1) }
	celda := func(fila []formula.Value, f int) formula.Value {
		if f < len(fila) {
			return fila[f]
		}
		return ""
	}

	// Cada registro es su fila en la rejilla, que es lo que devuelve el detalle.
	var cuerpo []int
	for i := 1; i < len(rejilla); i++ {
		if slices.ContainsFunc(rejilla[i], func(v formula.Value) bool { return !esVacio(v) }) {
			cuerpo = append(cuerpo, i)
		}
	}
	var ocultan []CampoDinamica
	enTabla := func(c CampoDinamica) bool {
		return slices.ContainsFunc(slices.Concat(filtros, ejes), func(x CampoDinamica) bool { return x.Field == c.Field })
	}
	// El filtro oculto de un campo que está en la tabla duerme: manda el de la tabla.
	sueltos := slices.DeleteFunc(validos(def.HiddenFilters), enTabla)
	// Los elementos ocultos de filas y columnas se quitan después: siguen contando para uno
	// calculado.
	for _, c := range slices.Concat(filtros, sueltos) {
		if len(c.Hidden) > 0 {
			ocultan = append(ocultan, c)
		}
	}
	fuera := func(fila []formula.Value) bool {
		return slices.ContainsFunc(def.DateFilters, func(t TramoDinamica) bool {
			return t.Field >= 0 && t.Field < ancho && !t.tiene(celda(fila, t.Field))
		}) || slices.ContainsFunc(ejes, func(c CampoDinamica) bool {
			return c.When != nil && !c.When.Pasa(celda(fila, c.Field), r.Today)
		})
	}
	lector := nuevoLector(valores, cabecera, nombre)
	var guardados []*hojaD
	for _, i := range cuerpo {
		fila := rejilla[i]
		if fuera(fila) || slices.ContainsFunc(ocultan, func(c CampoDinamica) bool {
			return slices.Contains(c.Hidden, elementoDe(celda(fila, c.Field), c, r).clave)
		}) {
			continue
		}
		h := &hojaD{els: make([]elemento, len(ejes)), registro: i}
		for d, ref := range ejes {
			h.els[d] = elementoDe(celda(fila, ref.Field), ref, r)
		}
		guardados = append(guardados, h)
	}
	anotar := func(a []*acumulado, h *hojaD) {
		if h.mas != nil {
			lector.sumar(a, h.mas)
			return
		}
		lector.anotar(a, func(f int) formula.Value { return celda(rejilla[h.registro], f) })
	}
	for d, ref := range ejes {
		for _, c := range ref.Calc {
			citables := make([]string, 0, len(cuerpo))
			for _, i := range cuerpo {
				citables = append(citables, elementoDe(celda(rejilla[i], ref.Field), ref, r).clave)
			}
			guardados = append(guardados, lector.calculadas(guardados, d, c, citables, anotar)...)
		}
	}
	guardados = slices.DeleteFunc(guardados, func(h *hojaD) bool {
		for d, ref := range ejes {
			e := &h.els[d]
			if slices.Contains(ref.Hidden, e.clave) || ref.Text != nil && !ref.Text.Pasa(e.leido(ref.Field, r)) {
				return true
			}
		}
		return false
	})
	// Los filtros por valor, de fuera adentro: cada uno mira lo que dejó el anterior, y cada
	// grupo del campo de fuera decide sobre los suyos.
	for k, eje := range [][]CampoDinamica{filas, cols} {
		for d, ref := range eje {
			if ref.Where == nil || valor(ref.Where.By) < 0 {
				continue
			}
			v := valor(ref.Where.By)
			grupos := map[string]*grupoPorValor{}
			sitio := func(h *hojaD) (string, string) {
				k := h.claves(k*len(filas), d+1)
				return strings.Join(k[:d], sep), k[d]
			}
			for _, h := range guardados {
				g, k := sitio(h)
				if grupos[g] == nil {
					grupos[g] = &grupoPorValor{acs: map[string][]*acumulado{}}
				}
				m := grupos[g]
				if m.acs[k] == nil {
					m.claves, m.acs[k] = append(m.claves, k), lector.nuevos()
				}
				anotar(m.acs[k], h)
			}
			quedan := map[string]map[string]bool{}
			for g, m := range grupos {
				quedan[g] = m.pasan(*ref.Where, func(l []*acumulado) any { return lector.resumen(l, v) })
			}
			guardados = slices.DeleteFunc(guardados, func(h *hojaD) bool {
				g, k := sitio(h)
				return !quedan[g][k]
			})
		}
	}

	raizF, raizC := nuevoNodo(nil, nil), nuevoNodo(nil, nil)
	acs := map[string][]*acumulado{}
	acc := func(k string) []*acumulado {
		a, ok := acs[k]
		if !ok {
			a = lector.nuevos()
			acs[k] = a
		}
		return a
	}
	unir := func(els []elemento) string {
		cs := make([]string, len(els))
		for i, e := range els {
			cs[i] = e.clave
		}
		return strings.Join(cs, sep)
	}
	for _, h := range guardados {
		fi, ci := h.els[:len(filas)], h.els[len(filas):]
		insertar(raizF, fi)
		insertar(raizC, ci)
		for a := 0; a <= len(fi); a++ {
			rk := strconv.Itoa(a) + sep + unir(fi[:a])
			for b := 0; b <= len(ci); b++ {
				anotar(acc(rk+sep+sep+strconv.Itoa(b)+sep+unir(ci[:b])), h)
			}
		}
	}
	claveDe := func(n *nodoD) string { return strconv.Itoa(n.prof) + sep + n.camino }
	lee := func(rk, ck string, i int) any {
		return lector.resumen(acs[rk+sep+sep+ck], i)
	}
	crudo := func(rs, cs *nodoD, i int) any { return lee(claveDe(rs), claveDe(cs), i) }
	ordenarArbol(raizF, filas, func(n *nodoD, by int) any { return crudo(n, raizC, by) })
	ordenarArbol(raizC, cols, func(n *nodoD, by int) any { return crudo(raizF, n, by) })

	huecosF := huecosDe(raizF, len(filas), disenoD{
		subtotales: subtotales, total: def.GrandRows == nil || *def.GrandRows,
		abre: def.Layout != "", arriba: def.SubtotalsTop, blanco: def.Blank,
	})
	huecosC := huecosDe(raizC, len(cols), disenoD{subtotales: subtotales, total: def.GrandCols == nil || *def.GrandCols})

	familias := map[string]*familiaDinamica{}
	// contraBase es la casilla contra su campo base (MostrarConBase). nil = vacía.
	contraBase := func(rs, cs hueco, i int) any {
		b, show := valores[i].Base, valores[i].Show
		es := func(c CampoDinamica) bool { return b != nil && b.Es(c) }
		d, enFila := slices.IndexFunc(filas, es), true
		linea, raiz, enfrente := rs.linea, raizF, claveDe(cs.nodo)
		if d < 0 {
			d, enFila = slices.IndexFunc(cols, es), false
			linea, raiz, enfrente = cs.linea, raizC, claveDe(rs.nodo)
		}
		if d < 0 {
			if crudo(rs.nodo, cs.nodo, i) == nil {
				return nil
			}
			return "#N/A"
		}
		if len(linea) <= d {
			return nil // un total por encima del campo base
		}
		propio := make([]string, len(linea))
		for j, n := range linea {
			propio[j] = n.el.clave
		}
		con := func(k string) []string {
			out := slices.Clone(propio)
			out[d] = k
			return out
		}
		en := func(k []string) any {
			clave := strconv.Itoa(len(k)) + sep + strings.Join(k, sep)
			if enFila {
				return lee(clave, enfrente, i)
			}
			return lee(enfrente, clave, i)
		}
		v := en(propio)
		if _, esTexto := v.(string); esTexto {
			return v
		}
		if show == "pctParentOf" {
			if v == nil {
				return nil
			}
			return parteDe(v, en(propio[:d+1]))
		}
		nodo, hermanos := linea[d], raiz.orden
		if d > 0 {
			hermanos = linea[d-1].orden
		}
		de := func(h *nodoD) any { return en(con(h.el.clave)) }
		if slices.Contains(MostrarConElemento, show) {
			return comparar(show, v, nodo, b.refEntre(hermanos, nodo), b.Item != nil, de)
		}
		clave := strings.Join([]string{strconv.Itoa(i), strconv.Itoa(d), strings.Join(con(""), sep), enfrente}, sep+sep)
		f := familias[clave]
		if f == nil {
			f = nuevaFamilia(hermanos, de)
			familias[clave] = f
		}
		return f.muestra(show, nodo.pos, v)
	}
	padreDe := func(h hueco, raiz *nodoD) *nodoD {
		if len(h.linea) < 2 {
			return raiz
		}
		return h.linea[len(h.linea)-2]
	}
	mostrado := func(rs, cs hueco, i int) *CasillaDinamica {
		if rs.tipo == "head" || rs.tipo == "blank" {
			return nil
		}
		mos := valores[i].Show
		conBase := slices.Contains(MostrarConBase, mos)
		v := crudo(rs.nodo, cs.nodo, i)
		if conBase {
			v = contraBase(rs, cs, i)
		}
		if v == nil {
			return nil
		}
		pct, propio := &FormatoCasilla{Campo: -1, Valor: -1, Pct: true}, &FormatoCasilla{Campo: -1, Valor: i}
		// Sin campos en columnas, la única columna de valores no es un total.
		cas := &CasillaDinamica{V: v, Negrita: rs.tipo != "leaf" || (cs.tipo != "leaf" && len(cols) > 0), Fmt: propio}
		x, esNum := v.(float64)
		switch {
		case mos == "rankAsc" || mos == "rankDesc":
			cas.Fmt = nil
			return cas
		case conBase:
			if strings.HasPrefix(mos, "pct") {
				cas.Fmt = pct
			}
			return cas
		case mos == "" || mos == "normal" || !esNum:
			return cas
		}
		total, fila, columna := crudo(raizF, raizC, i), crudo(rs.nodo, raizC, i), crudo(raizF, cs.nodo, i)
		var base any
		switch mos {
		case "index":
			t, ok1 := total.(float64)
			a, ok2 := fila.(float64)
			b, ok3 := columna.(float64)
			if abajo := float64(a * b); ok1 && ok2 && ok3 && abajo != 0 {
				cas.V = float64(x*t) / abajo
			} else {
				cas.V = "#DIV/0!"
			}
			return cas
		case "pctGrand":
			base = total
		case "pctCol":
			base = columna
		case "pctRow":
			base = fila
		case "pctParentCol":
			base = crudo(rs.nodo, padreDe(cs, raizC), i)
		default:
			base = crudo(padreDe(rs, raizF), cs.nodo, i)
		}
		cas.Fmt = pct
		if b, ok := base.(float64); ok && b != 0 {
			cas.V = x / b
		} else {
			cas.V = "#DIV/0!"
		}
		return cas
	}

	var out [][]*CasillaDinamica
	compacto := def.Layout == "compact"
	repite := def.Repeat && !compacto // en el compacto no hay columnas que rellenar
	l := max(len(filas), 1)
	if compacto {
		l = 1
	}
	nv := len(valores)
	colsValor := 0
	if nv > 0 {
		colsValor = len(huecosC) * nv
	}
	w := l + colsValor
	if len(filtros) > 0 {
		w = max(w, 2)
	}
	vacia := func() []*CasillaDinamica { return make([]*CasillaDinamica, w) }
	rotuloDe := func(e *elemento, campo int, negrita bool) *CasillaDinamica {
		c := &CasillaDinamica{V: e.rotulo, Negrita: negrita}
		if e.crudo {
			c.Fmt = &FormatoCasilla{Campo: campo, Valor: -1}
		}
		return c
	}
	nombreValor := func(i int) string { return valores[i].Nombre(r, nombre) }
	fuerte := func(s string) *CasillaDinamica { return &CasillaDinamica{V: s, Negrita: true} }

	// Filtros del informe.
	if len(filtros) > 0 {
		for _, ref := range filtros {
			linea := vacia()
			linea[0] = &CasillaDinamica{V: nombre(ref.Field)}
			vistos := map[string]bool{}
			var visibles []elemento
			for _, i := range cuerpo {
				e := elementoDe(celda(rejilla[i], ref.Field), ref, r)
				if !vistos[e.clave] {
					vistos[e.clave] = true
					if !slices.Contains(ref.Hidden, e.clave) {
						visibles = append(visibles, e)
					}
				}
			}
			switch {
			case len(ref.Hidden) == 0:
				linea[1] = &CasillaDinamica{V: r.All}
			case len(visibles) == 1:
				linea[1] = rotuloDe(&visibles[0], ref.Field, false)
			default:
				linea[1] = &CasillaDinamica{V: r.Multiple}
			}
			out = append(out, linea)
		}
		out = append(out, vacia())
	}

	// Encabezado.
	cabeza := len(out)
	nombresFila := func(linea []*CasillaDinamica) {
		if compacto && len(filas) > 0 {
			linea[0] = fuerte(r.RowLabels)
			return
		}
		for i, ref := range filas {
			linea[i] = fuerte(nombre(ref.Field))
		}
	}
	if len(cols) == 0 {
		linea := vacia()
		nombresFila(linea)
		for i := range nv {
			linea[l+i] = fuerte(nombreValor(i))
		}
		out = append(out, linea)
	} else {
		for d := range cols {
			linea := vacia()
			var antes []*nodoD
			if d == 0 && nv == 1 {
				linea[0] = fuerte(nombreValor(0))
			}
			for s, cs := range huecosC {
				x := l + s*nv
				switch {
				case nv == 0:
				case cs.tipo == "grand":
					if d == 0 {
						linea[x] = fuerte(r.Grand)
					}
				case cs.tipo == "sub" && cs.nodo.prof == d+1:
					linea[x] = fuerte(r.TotalOf(cs.nodo.el.leido(cols[d].Field, r)))
				case d < len(cs.linea) && (repite || primeroEn(antes, cs.linea, d)):
					linea[x] = rotuloDe(cs.linea[d].el, cols[d].Field, true)
				}
				antes = cs.linea
			}
			out = append(out, linea)
		}
		linea := vacia()
		nombresFila(linea)
		if nv > 1 {
			for s := range huecosC {
				for i := range nv {
					linea[l+s*nv+i] = fuerte(nombreValor(i))
				}
			}
		}
		out = append(out, linea)
	}

	// Cuerpo.
	arriba := len(out)
	var antes []*nodoD
	for _, rs := range huecosF {
		linea := vacia()
		if rs.tipo == "grand" {
			linea[0] = fuerte(r.Grand)
		}
		for d, n := range rs.linea {
			ultimo, campo, k := d == len(rs.linea)-1, filas[d].Field, d
			if compacto {
				k = 0
			}
			switch {
			case ultimo && rs.tipo == "sub":
				linea[k] = fuerte(r.TotalOf(n.el.leido(campo, r)))
			case ultimo || !compacto && (repite || primeroEn(antes, rs.linea, d)):
				linea[k] = rotuloDe(n.el, campo, ultimo && rs.tipo != "leaf")
			}
			if compacto && ultimo {
				linea[0].Sangria = d
			}
		}
		if rs.tipo != "blank" {
			antes = rs.linea
		}
		for s, cs := range huecosC {
			for i := range nv {
				linea[l+s*nv+i] = mostrado(rs, cs, i)
			}
		}
		out = append(out, linea)
	}

	detalle := func(f, c int) ([]int, bool) {
		if f < arriba || f >= arriba+len(huecosF) || nv == 0 || c < l || c >= l+colsValor {
			return nil, false
		}
		dentro := func(x *hojaD, desde int, h hueco) bool {
			for d, k := range x.claves(desde, len(h.linea)) {
				if k != h.linea[d].el.clave {
					return false
				}
			}
			return true
		}
		var suyos []int
		for _, x := range guardados {
			if x.mas == nil && dentro(x, 0, huecosF[f-arriba]) && dentro(x, len(filas), huecosC[(c-l)/nv]) {
				suyos = append(suyos, x.registro)
			}
		}
		// Lo que solo sale de un elemento calculado no tiene registros que enseñar.
		return suyos, len(suyos) > 0
	}
	elemento := func(f, c int) (ElementoDinamica, bool) {
		e, d, s := ElementoDinamica{Eje: "rows"}, c, f-arriba
		huecos, campos := huecosF, def.Rows
		if c >= l {
			e.Eje, d, huecos, campos, s = "cols", f-cabeza, huecosC, def.Cols, -1
			if nv > 0 {
				s = (c - l) / nv
			}
		}
		if c < 0 || d < 0 || s < 0 || s >= len(huecos) {
			return e, false
		}
		// En la fila de un grupo —la que lo abre o la de su subtotal— el rótulo es el suyo.
		linea := huecos[s].linea
		if compacto && c < l {
			d = len(linea) - 1
		}
		if d < 0 || d >= len(linea) || huecos[s].tipo != "leaf" && d != len(linea)-1 {
			return e, false
		}
		e.Clave = linea[d].el.clave
		for i, x := range campos { // el de `d`, contando solo los que están en el origen
			if x.Field < 0 || x.Field >= ancho {
				continue
			}
			if d == 0 {
				e.I = i
				// Un elemento calculado no se agrupa.
				return e, len(x.Calc) == 0 || !strings.HasPrefix(e.Clave, "c:")
			}
			d--
		}
		return e, false
	}
	return montajeDinamica{out, detalle, elemento}
}

// ---- mostrar como, contra un campo base ----

// parteDe es `parte`: v entre su base, con el error que toque si no se puede.
func parteDe(v, base any) any {
	b, ok := base.(float64)
	switch {
	case base == nil:
		return "#NULL!"
	case !ok:
		return base
	case b == 0:
		return "#DIV/0!"
	}
	x, _ := v.(float64)
	return x / b
}

// Es dice si la base es ese campo de filas o de columnas, con su misma agrupación.
func (b *BaseDinamica) Es(c CampoDinamica) bool {
	x := c.Base()
	return b.Field == x.Field && b.Date == x.Date && b.Group == x.Group
}

// refEntre es el elemento con el que se compara: el de Item o el de al lado. nil si no hay.
func (b *BaseDinamica) refEntre(hermanos []*nodoD, nodo *nodoD) *nodoD {
	i := nodo.pos - 1
	switch {
	case b.Item != nil:
		i = slices.IndexFunc(hermanos, func(h *nodoD) bool { return h.el.clave == *b.Item })
	case b.To == "next":
		i = nodo.pos + 1
	}
	if i < 0 || i >= len(hermanos) {
		return nil
	}
	return hermanos[i]
}

// comparar es «% de», «diferencia de» y «% de la diferencia de». Lo que no tiene dato cuenta
// como cero, salvo de divisor.
func comparar(show string, v any, nodo, ref *nodoD, fijo bool, de func(*nodoD) any) any {
	if ref == nil && fijo {
		if v == nil {
			return nil
		}
		return "#N/A"
	}
	if ref == nil || ref == nodo {
		if show == "pctOf" && v != nil {
			return 1.0
		}
		return nil
	}
	base := de(ref)
	if v == nil && base == nil {
		return nil
	}
	x, _ := v.(float64)
	if show == "pctOf" {
		return parteDe(x, base)
	}
	if s, esTexto := base.(string); esTexto {
		return s
	}
	y, _ := base.(float64)
	if show == "diff" {
		return x - y
	}
	return parteDe(x-y, base)
}

// familiaDinamica es `Familia`: el acumulado de los elementos del campo base en la línea de
// una casilla, y el puesto de cada valor (los empatados comparten el suyo).
type familiaDinamica struct {
	acumulado []any
	puestos   []float64
}

func nuevaFamilia(hermanos []*nodoD, de func(*nodoD) any) *familiaDinamica {
	f := &familiaDinamica{acumulado: make([]any, len(hermanos))}
	var suma any
	for i, h := range hermanos {
		_, roto := suma.(string)
		switch v := de(h).(type) {
		case string:
			if !roto {
				suma = v
			}
		case float64:
			f.puestos = append(f.puestos, v)
			if s, _ := suma.(float64); !roto {
				suma = s + v
			}
		}
		f.acumulado[i] = suma
	}
	slices.Sort(f.puestos)
	f.puestos = slices.Compact(f.puestos)
	return f
}

// muestra es el total acumulado, su porcentaje o el puesto del elemento de ese sitio.
func (f *familiaDinamica) muestra(show string, pos int, v any) any {
	s := f.acumulado[pos]
	switch show {
	case "running":
		return s
	case "pctRunning":
		if _, ok := s.(float64); !ok {
			return s
		}
		return parteDe(s, f.acumulado[len(f.acumulado)-1])
	}
	x, ok := v.(float64)
	if !ok {
		return nil
	}
	p, _ := slices.BinarySearch(f.puestos, x)
	if show == "rankDesc" {
		p = len(f.puestos) - 1 - p
	}
	return float64(p + 1)
}

// ---- lo que se guarda en la hoja ----

// Dinamica es `SheetPivot`: una tabla dinámica de la hoja, con de dónde lee y dónde
// escribe. Las listas van siempre, aunque estén vacías: la web las escribe así.
type Dinamica struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	SourceSheet string `json:"sourceSheet,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Anchor      string `json:"anchor"`
	Range       string `json:"range,omitempty"`
	DefDinamica
}

// Las opciones que se entienden, como PIVOT_FNS, PIVOT_SHOWS, PIVOT_WHERE_OPS y PIVOT_DATES.
// MostrarConBase son los que se calculan sobre un campo base (PIVOT_SHOWS_BASE) y
// MostrarConElemento, los que además comparan con uno de sus elementos (PIVOT_SHOWS_ITEM).
var (
	FuncionesDinamica = []string{"sum", "count", "avg", "max", "min", "product", "countNums", "stdev", "stdevp", "var", "varp"}
	MostrarDinamica   = []string{
		"normal", "pctGrand", "pctCol", "pctRow", "pctParent", "pctParentCol", "pctParentOf",
		"pctOf", "diff", "pctDiff", "running", "pctRunning", "rankAsc", "rankDesc", "index",
	}
	MostrarConBase     = []string{"pctParentOf", "pctOf", "diff", "pctDiff", "running", "pctRunning", "rankAsc", "rankDesc"}
	MostrarConElemento = []string{"pctOf", "diff", "pctDiff"}
	// FuncionesSinCalculo no se pueden calcular con un elemento calculado en la tabla.
	FuncionesSinCalculo = []string{"avg", "stdev", "stdevp", "var", "varp"}
	FiltrosDeFechas     = append([]string{
		"on", "notOn", "before", "beforeOn", "after", "afterOn", "between", "notBetween",
	}, PeriodosFiltro...)
	// EstilosDinamica son los de una tabla con formato (`aspecto.EstilosTabla`).
	EstilosDinamica = []string{"slate", "blue", "green", "amber", "plain"}
	FiltrosPorValor = []string{
		"top", "bottom", "topPct", "bottomPct", "topSum", "bottomSum",
		"gt", "ge", "lt", "le", "eq", "ne", "between", "notBetween",
	}
	FiltrosDeRotulo = []string{"is", "isNot", "begins", "notBegins", "ends", "notEnds", "contains", "notContains"}
	FechasDinamica  = []string{"years", "quarters", "months", "days"}
)

func entrada(m map[string]any, k string) (int, bool) {
	v, ok := m[k]
	if !ok {
		return 0, false
	}
	return entero(v)
}

// indiceDe es `indice`: un entero no negativo, o false.
func indiceDe(v any) (int, bool) {
	n, ok := v.(float64)
	return int(n), ok && n >= 0 && n == math.Trunc(n) && n <= math.MaxInt32
}

// sanearFiltroPorValor es `sanitizeWhere`: nil si no vale. «Entre» pide sus dos límites, y los
// N superiores, un número positivo (entero si son elementos).
func sanearFiltroPorValor(crudo any) *FiltroPorValor {
	m, _ := crudo.(map[string]any)
	op, _ := m["op"].(string)
	by, okBy := indiceDe(m["by"])
	n, okN := m["n"].(float64)
	if !okBy || !okN || !slices.Contains(FiltrosPorValor, op) {
		return nil
	}
	if (strings.HasPrefix(op, "top") || strings.HasPrefix(op, "bottom")) && n <= 0 {
		return nil
	}
	if (op == "top" || op == "bottom") && n != math.Trunc(n) {
		return nil
	}
	w := &FiltroPorValor{By: by, Op: op, N: n}
	if op == "between" || op == "notBetween" {
		x, ok := m["m"].(float64)
		if !ok {
			return nil
		}
		w.M = &x
	}
	return w
}

// sanearBase es `sanitizeBase`.
func sanearBase(crudo any) *BaseDinamica {
	m, _ := crudo.(map[string]any)
	campo, ok := indiceDe(m["field"])
	if !ok {
		return nil
	}
	b := &BaseDinamica{Field: campo}
	if d, _ := m["date"].(string); slices.Contains(FechasDinamica, d) {
		b.Date = d
	}
	b.Group = m["group"] == true
	if s, ok := m["item"].(string); ok {
		b.Item = &s
	} else if m["to"] == "next" {
		b.To = "next"
	}
	return b
}

// nombreSaneado es `nombreDe`: sin espacios de sobra y con 120 caracteres como mucho.
func nombreSaneado(v any) string {
	s, _ := v.(string)
	return cortar(strings.TrimSpace(s), 120)
}

func textosDe(v any) []string {
	var out []string
	lista, _ := v.([]any)
	for _, x := range lista {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// sanearGrupos es `sanitizeGroups`: los que tienen nombre propio y algún elemento que no esté
// ya en otro.
func sanearGrupos(crudo any) []GrupoDinamica {
	var out []GrupoDinamica
	puestos := map[string]bool{}
	lista, _ := crudo.([]any)
	for _, x := range lista {
		m, _ := x.(map[string]any)
		g := GrupoDinamica{Name: nombreSaneado(m["name"])}
		if g.Name == "" || slices.ContainsFunc(out, func(o GrupoDinamica) bool { return o.Name == g.Name }) {
			continue
		}
		for _, k := range textosDe(m["items"]) {
			if !puestos[k] {
				puestos[k] = true
				g.Items = append(g.Items, k)
			}
		}
		if len(g.Items) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// sanearFechas es `sanitizeWhen`: los que comparan piden sus días.
func sanearFechas(crudo any) *FiltroDeFechas {
	m, _ := crudo.(map[string]any)
	op, _ := m["op"].(string)
	switch {
	case slices.Contains(PeriodosFiltro, op):
		return &FiltroDeFechas{Op: op}
	case !slices.Contains(FiltrosDeFechas, op):
		return nil
	}
	a, okA := EsSerial(m["a"])
	b, okB := EsSerial(m["b"])
	dos := op == "between" || op == "notBetween"
	if !okA || dos && !okB {
		return nil
	}
	f := &FiltroDeFechas{Op: op, A: int(a)}
	if dos {
		f.B = int(b)
	}
	return f
}

// sanearCalculados es `sanitizeCalc`: los elementos calculados con nombre propio y fórmula.
func sanearCalculados(crudo any) []ElementoCalculado {
	var out []ElementoCalculado
	lista, _ := crudo.([]any)
	for _, x := range lista {
		m, _ := x.(map[string]any)
		c := ElementoCalculado{Name: nombreSaneado(m["name"]), Formula: sanearCalculo(m["formula"])}
		if c.Name != "" && c.Formula != "" && !slices.ContainsFunc(out, func(o ElementoCalculado) bool { return o.Name == c.Name }) {
			out = append(out, c)
		}
	}
	return out
}

// sanearRotulo es `sanitizeText`.
func sanearRotulo(crudo any) *FiltroDeRotulo {
	m, _ := crudo.(map[string]any)
	op, _ := m["op"].(string)
	v, _ := m["v"].(string)
	if v == "" || !slices.Contains(FiltrosDeRotulo, op) {
		return nil
	}
	return &FiltroDeRotulo{Op: op, V: v}
}

func sanearCampo(crudo any) (CampoDinamica, bool) {
	m, ok := crudo.(map[string]any)
	if !ok {
		return CampoDinamica{}, false
	}
	f, ok := entrada(m, "field")
	if !ok || f < 0 {
		return CampoDinamica{}, false
	}
	c := CampoDinamica{
		Field: f, Groups: sanearGrupos(m["groups"]), Hidden: textosDe(m["hidden"]),
		Text: sanearRotulo(m["text"]), When: sanearFechas(m["when"]),
	}
	if c.Groups == nil {
		if d, _ := m["date"].(string); slices.Contains(FechasDinamica, d) {
			c.Date = d
		}
		c.Bin = sanearIntervalo(m["bin"])
	}
	if m["order"] == "desc" {
		c.Order = "desc"
	}
	if by, ok := indiceDe(m["by"]); ok {
		c.By = &by
	}
	c.Where = sanearFiltroPorValor(m["where"])
	if c.Groups == nil && c.Date == "" && c.Bin == nil {
		c.Calc = sanearCalculados(m["calc"])
	}
	return c, true
}

// sanearIntervalo es el `bin` de un campo: tres números finitos, paso positivo y final
// no menor que el inicio. nil si no vale.
func sanearIntervalo(crudo any) *Intervalo {
	b, ok := crudo.(map[string]any)
	if !ok {
		return nil
	}
	var x [3]float64
	for i, k := range []string{"start", "end", "step"} {
		v, hay := b[k]
		n, ok := numeroJS(v)
		if !hay || !ok || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil
		}
		x[i] = n
	}
	if x[2] <= 0 || x[1] < x[0] {
		return nil
	}
	return &Intervalo{Start: x[0], End: x[1], Step: x[2]}
}

func sanearValor(crudo any, sanearFmt func(any) (any, bool)) (ValorDinamica, bool) {
	m, ok := crudo.(map[string]any)
	if !ok {
		return ValorDinamica{}, false
	}
	v := ValorDinamica{Fn: "sum", Formula: sanearCalculo(m["formula"])}
	if v.Formula == "" {
		if v.Field, ok = entrada(m, "field"); !ok || v.Field < 0 {
			return ValorDinamica{}, false
		}
	}
	if fn, _ := m["fn"].(string); v.Formula == "" && slices.Contains(FuncionesDinamica, fn) {
		v.Fn = fn
	}
	if s, _ := m["show"].(string); s != "normal" && slices.Contains(MostrarDinamica, s) {
		v.Show = s
		if slices.Contains(MostrarConBase, s) {
			v.Base = sanearBase(m["base"])
		}
	}
	v.Name = nombreSaneado(m["name"])
	if sanearFmt != nil {
		if x, ok := sanearFmt(m["fmt"]); ok {
			v.Fmt = x
		}
	}
	return v, true
}

// cortar es `slice(0, n)` de JavaScript: n unidades UTF-16, sin partir un par.
func cortar(s string, n int) string {
	u := 0
	for i, r := range s {
		ancho := 1
		if r > 0xFFFF {
			ancho = 2
		}
		if u+ancho > n {
			return s[:i]
		}
		u += ancho
	}
	return s
}

// sanearCampos son los campos de la lista que se entienden; con `ocultan`, solo los
// que ocultan algo (los filtros ocultos).
func sanearCampos(lista []any, ocultan bool) []CampoDinamica {
	var out []CampoDinamica
	for _, x := range lista {
		if c, ok := sanearCampo(x); ok && (!ocultan || len(c.Hidden) > 0) {
			out = append(out, c)
		}
	}
	return out
}

// sanearTramo es `sanitizeDateFilter`: días enteros, en orden y dentro del calendario.
func sanearTramo(crudo any) (TramoDinamica, bool) {
	m, _ := crudo.(map[string]any)
	campo, ok := m["field"].(float64)
	a, okA := EsSerial(m["from"])
	b, okB := EsSerial(m["to"])
	if !ok || campo < 0 || campo != math.Trunc(campo) || !okA || !okB {
		return TramoDinamica{}, false
	}
	return TramoDinamica{Field: int(campo), From: int(min(a, b)), To: int(max(a, b))}, true
}

// SanearDinamica es `sanitizePivot`: la tabla leída del documento, o false si no vale.
// El formato de número de los valores lo sanea quien sabe de formatos (`sanearFmt`).
func SanearDinamica(crudo any, sanearFmt func(any) (any, bool), rango func(string) bool) (Dinamica, bool) {
	m, ok := crudo.(map[string]any)
	if !ok {
		return Dinamica{}, false
	}
	texto := func(k string) string {
		s, _ := m[k].(string)
		return strings.TrimSpace(s)
	}
	d := Dinamica{Name: texto("name"), Source: strings.ToUpper(texto("source")), Anchor: strings.ToUpper(texto("anchor"))}
	if d.Name == "" || !rango(d.Source) || !rango(d.Anchor) {
		return Dinamica{}, false
	}
	d.Name = cortar(d.Name, 120)
	d.Values = []ValorDinamica{}
	lista := func(k string) []any {
		l, _ := m[k].([]any)
		return l
	}
	d.Rows = append([]CampoDinamica{}, sanearCampos(lista("rows"), false)...)
	d.Cols = append([]CampoDinamica{}, sanearCampos(lista("cols"), false)...)
	d.Filters = sanearCampos(lista("filters"), false)
	d.HiddenFilters = sanearCampos(lista("hiddenFilters"), true) // sin nada oculto no filtra
	for _, x := range lista("dateFilters") {
		if t, ok := sanearTramo(x); ok {
			d.DateFilters = append(d.DateFilters, t)
		}
	}
	for _, x := range lista("values") {
		if v, ok := sanearValor(x, sanearFmt); ok {
			d.Values = append(d.Values, v)
		}
	}
	if s, _ := m["sourceSheet"].(string); s != "" {
		d.SourceSheet = s
	}
	no := false
	if m["grandRows"] == false {
		d.GrandRows = &no
	}
	if m["grandCols"] == false {
		d.GrandCols = &no
	}
	if m["subtotals"] == false {
		d.Subtotals = &no
	}
	if s := m["layout"]; s == "compact" || s == "outline" {
		d.Layout, _ = s.(string)
	}
	d.SubtotalsTop, d.Repeat, d.Blank = m["subtotalsTop"] == true, m["repeat"] == true, m["blank"] == true
	d.BandRows, d.BandCols = m["bandRows"] == true, m["bandCols"] == true
	if s, _ := m["style"].(string); slices.Contains(EstilosDinamica, s) {
		d.Style = s
	}
	if r, _ := m["range"].(string); rango(r) {
		d.Range = strings.ToUpper(r)
	}
	return d, true
}

// SiguienteNombre es `nextPivotName`.
func SiguienteNombre(prefijo string, usados []string) string {
	for i := 1; ; i++ {
		n := prefijo + strconv.Itoa(i)
		if !slices.Contains(usados, n) {
			return n
		}
	}
}

// ElementosDinamica es `pivotItems`: los elementos distintos de un campo del origen, en
// el orden de la tabla, con su clave y su rótulo.
func ElementosDinamica(rejilla [][]formula.Value, ref CampoDinamica, r RotulosDinamica) (claves, rotulos []string) {
	vistos := map[string]bool{}
	var els []*nodoD
	for _, c := range ref.Calc {
		e := c.elemento()
		vistos[e.clave] = true
		els = append(els, &nodoD{el: &e})
	}
	if len(rejilla) > 1 {
		for _, fila := range rejilla[1:] {
			if !slices.ContainsFunc(fila, func(v formula.Value) bool { return !esVacio(v) }) {
				continue
			}
			var v formula.Value = ""
			if ref.Field < len(fila) {
				v = fila[ref.Field]
			}
			e := elementoDe(v, ref, r)
			if !vistos[e.clave] {
				vistos[e.clave] = true
				els = append(els, &nodoD{el: &e})
			}
		}
	}
	slices.SortStableFunc(els, func(a, b *nodoD) int { return compararElementos(*a.el, *b.el, ref.Order == "desc") })
	for _, n := range els {
		claves, rotulos = append(claves, n.el.clave), append(rotulos, n.el.leido(ref.Field, r))
	}
	return claves, rotulos
}
