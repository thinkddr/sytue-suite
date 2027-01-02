// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package aspecto es lo que se ve de una hoja de Calcus y no está en sus celdas: el formato
// condicional, las tablas con formato, los minigráficos y la escena de los gráficos. Lo pintan
// la app nativa y el papel (office/model); la web lo calcula igual, y los vectores compartidos
// (packages/office/test/vectores) atan los dos lados.
package aspecto

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// # El formato condicional
//
// Es `condFormats` de SheetData y `buildCondDecor` de `sheets/format.ts`: una lista de
// reglas en orden de PRIORIDAD que deciden, celda a celda, un relleno, una barra de
// datos o un icono. Cada canal lo pone la primera regla que lo produce; el relleno
// condicional gana al del estilo.

// Regla es `CondRule`: los campos de todas las clases de regla, cada una usa los
// suyos. `kind` vacío es la regla de celda de siempre ({range, op, value, fill}).
type Regla struct {
	Rango   string   `json:"range"`
	Clase   string   `json:"kind,omitempty"`
	Op      string   `json:"op,omitempty"`
	Valor   *string  `json:"value,omitempty"`
	Relleno string   `json:"fill,omitempty"`
	Formula string   `json:"formula,omitempty"`
	Puesto  int      `json:"rank,omitempty"`
	Porcien bool     `json:"percent,omitempty"`
	Color   string   `json:"color,omitempty"`
	Escala  []string `json:"scale,omitempty"`
	Iconos  string   `json:"icons,omitempty"`
	// Tinta es `textColor`: el color de letra de una regla que pinta, con relleno o sin él.
	Tinta string `json:"textColor,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
}

// Pinta dice si una regla de las que pintan la celda (no barras, escalas ni iconos) tiene
// algo que pintar: el relleno o la letra.
func (r Regla) Pinta() bool { return r.Relleno != "" || r.Tinta != "" }

// Celda es una celda: su columna y su fila, desde 0.
type Celda struct{ C, F int }

var reHex = expresion.Perezosa(`^#[0-9a-fA-F]{6}$`)

var (
	clasesCond = []string{"cell", "formula", "top", "bottom", "dup", "unique", "dataBar", "colorScale", "iconSet", "above", "below", "date"}
	opsCond    = []string{"gt", "ge", "lt", "le", "eq", "ne", "contains"}
	juegosIcon = []string{"arrows", "traffic", "symbols"}
)

// ReglaCruda es una CondRule como llega del documento.
type ReglaCruda struct {
	Rango   any `json:"range"`
	Clase   any `json:"kind"`
	Op      any `json:"op"`
	Valor   any `json:"value"`
	Relleno any `json:"fill"`
	Formula any `json:"formula"`
	Puesto  any `json:"rank"`
	Porcien any `json:"percent"`
	Color   any `json:"color"`
	Escala  any `json:"scale"`
	Iconos  any `json:"icons"`
	Tinta   any `json:"textColor"` //nolint:tagliatelle // el nombre lo fija la web
}

// Sanear es `sanitizeCondRule`: false si la regla no vale. Cada clase se queda solo con
// sus campos, así el JSON que se vuelve a escribir es el mínimo, como el de la web.
func (c ReglaCruda) Sanear() (Regla, bool) {
	rango, ok := c.Rango.(string)
	if !ok {
		return Regla{}, false
	}
	if _, ok := formula.ParseRangeRef(rango); !ok {
		return Regla{}, false
	}
	clase, _ := c.Clase.(string)
	if !slices.Contains(clasesCond, clase) {
		clase = "cell"
	}
	return c.sanearClase(clase, Regla{Rango: rango})
}

// sanearClase valida los campos de cada clase de regla y se queda solo con los suyos.
// Las de relleno van por sanearRelleno; las demás, aquí.
func (c ReglaCruda) sanearClase(clase string, r Regla) (Regla, bool) {
	switch clase {
	case "cell", "formula", "top", "bottom", "dup", "unique", "above", "below", "date":
		r, ok := c.sanearRelleno(clase, r)
		if !ok {
			return Regla{}, false
		}
		// Lo que pinta: el relleno, la letra o los dos (`withFill`).
		if s, ok := c.Relleno.(string); ok && reHex.MatchString(s) {
			r.Relleno = s
		}
		if s, ok := c.Tinta.(string); ok && reHex.MatchString(s) {
			r.Tinta = s
		}
		return r, r.Pinta()
	case "dataBar":
		s, ok := c.Color.(string)
		if !ok || !reHex.MatchString(s) {
			return Regla{}, false
		}
		r.Clase, r.Color = clase, s
		return r, true
	case "colorScale":
		lista, _ := c.Escala.([]any)
		for _, x := range lista {
			if s, ok := x.(string); ok && reHex.MatchString(s) {
				r.Escala = append(r.Escala, s)
			}
		}
		if len(r.Escala) != 2 && len(r.Escala) != 3 {
			return Regla{}, false
		}
		r.Clase = clase
		return r, true
	}
	// iconSet
	r.Clase, r.Iconos = clase, "arrows"
	if s, ok := c.Iconos.(string); ok && slices.Contains(juegosIcon, s) {
		r.Iconos = s
	}
	return r, true
}

// sanearRelleno son los campos propios de las clases que rellenan (el relleno lo pone
// quien llama). La clase «cell» no se escribe: es la de por defecto.
func (c ReglaCruda) sanearRelleno(clase string, r Regla) (Regla, bool) {
	switch clase {
	case "cell":
		v, okV := c.Valor.(string)
		op, okOp := c.Op.(string)
		if !okV || !okOp || !slices.Contains(opsCond, op) {
			return Regla{}, false
		}
		r.Op, r.Valor = op, &v
	case "formula":
		f, ok := c.Formula.(string)
		if !ok || strings.TrimSpace(f) == "" {
			return Regla{}, false
		}
		r.Clase, r.Formula = clase, strings.TrimSpace(f)
	case "top", "bottom":
		n := NumeroJS(c.Puesto)
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) <= 0 {
			return Regla{}, false
		}
		r.Clase, r.Porcien, r.Puesto = clase, c.Porcien == true, int(math.Trunc(n))
		tope := 1000
		if r.Porcien {
			tope = 100
		}
		r.Puesto = min(tope, r.Puesto)
	case "date":
		p, _ := c.Valor.(string)
		if !slices.Contains(Periodos, p) {
			return Regla{}, false
		}
		r.Clase, r.Valor = clase, &p
	default: // dup, unique, above, below: sin campos propios
		r.Clase = clase
	}
	return r, true
}

// NumeroJS es `Number(v)`: un número, o una cadena que lo es; si no, NaN.
func NumeroJS(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		if n, err := strconv.ParseFloat(strings.TrimSpace(x), 64); err == nil {
			return n
		}
	case bool:
		if x {
			return 1
		}
		return 0
	}
	return math.NaN()
}

// Cumple es `condMatches`: la regla de celda sobre su VALOR. Los errores y las celdas
// vacías nunca cumplen.
func (r Regla) Cumple(v formula.Value) bool {
	if r.Op == "" || r.Valor == nil || formula.IsError(v) || v == "" {
		return false
	}
	texto := formula.Display(v)
	if r.Op == "contains" {
		return strings.Contains(strings.ToLower(texto), strings.ToLower(strings.TrimSpace(*r.Valor)))
	}
	if n, esNum := v.(float64); esNum {
		if rv, ok := consulta.Numero(*r.Valor); ok {
			switch r.Op {
			case "gt":
				return n > rv
			case "ge":
				return n >= rv
			case "lt":
				return n < rv
			case "le":
				return n <= rv
			case "eq":
				return n == rv
			case "ne":
				return n != rv
			}
			return false
		}
	}
	if r.Op == "eq" || r.Op == "ne" {
		igual := strings.EqualFold(strings.TrimSpace(texto), strings.TrimSpace(*r.Valor))
		return igual == (r.Op == "eq")
	}
	return false
}

// Barra es `CellDataBar`.
type Barra struct {
	Frac, Eje float64
	Neg       bool
	Color     string
}

// Tramo es de dónde a dónde va, en fracción del ancho de la celda: desde el eje del cero hacia
// la derecha o, si el valor es negativo, hacia la izquierda. Al décimo de porcentaje, como
// `dataBarBackground`.
func (b Barra) Tramo() (ini, fin float64) {
	pct := func(n float64) float64 { return numfmt.RedondearJS(min(max(n, 0), 100)*10) / 1000 }
	eje := b.Eje * 100
	if b.Neg {
		return pct(max(0, eje-float64(b.Frac*b.Eje*100))), pct(eje)
	}
	return pct(eje), pct(eje + float64(b.Frac*(100-eje)))
}

// Decoracion es `CellDecor`: lo que el formato condicional le pone a una celda.
type Decoracion struct {
	Relleno string
	Tinta   string // el color de letra
	Barra   *Barra
	Icono   string // «juego:nivel»
	// Senal es la señal de una regla de media o de fecha («above», «below» o «date»): el
	// color no puede ser lo único que lo diga.
	Senal string
}

// Decorar es `buildCondDecor`: la decoración de cada celda de la hoja activa según sus
// reglas, en orden de prioridad. `evalFormula` evalúa una regla de fórmula desplazada a
// una celda (la pone el libro, con una celda de apoyo del motor). topeC y topeF acotan
// lo que se recorre: la extensión de la hoja, no el millón de filas de Excel. `hoy` es el
// número de serie de hoy, para las reglas por fechas.
func Decorar(reglas []Regla, valor func(c, f int) formula.Value, evalFormula func(f string, dc, df int) bool, topeC, topeF, hoy int) map[Celda]*Decoracion {
	d := decorador{mapa: map[Celda]*Decoracion{}, valor: valor, evalFormula: evalFormula}
	for _, r := range reglas {
		rect, ok := formula.ParseRangeRef(r.Rango)
		if !ok {
			continue
		}
		// Acotado a la extensión de la hoja: una regla sobre A1:A9999999 recorría diez
		// millones de celdas en cada edición (FYE-03), y la de un .xlsx importado suele
		// ser de la columna entera (A1:A1048576). Más allá de lo usado todo está vacío.
		d.rect = formula.Rect{C1: min(rect.C1, topeC-1), R1: min(rect.R1, topeF-1), C2: min(rect.C2, topeC-1), R2: min(rect.R2, topeF-1)}
		switch r.Clase {
		case "", "cell":
			d.celda(r)
		case "formula":
			d.formula(r)
		case "top", "bottom":
			d.extremos(r)
		case "dup", "unique":
			d.repetidos(r)
		case "colorScale":
			d.escala(r)
		case "dataBar":
			d.barras(r)
		case "iconSet":
			d.iconos(r)
		case "above", "below":
			d.media(r)
		case "date":
			d.fechas(r, hoy)
		}
	}
	return d.mapa
}

// decorador es lo que comparten las clases de regla mientras se decora: el mapa, cómo
// se lee un valor y el rango de la regla en curso.
type decorador struct {
	mapa        map[Celda]*Decoracion
	valor       func(c, f int) formula.Value
	evalFormula func(f string, dc, df int) bool
	rect        formula.Rect
}

func (d *decorador) en(c, f int) *Decoracion {
	k := Celda{C: c, F: f}
	x := d.mapa[k]
	if x == nil {
		x = &Decoracion{}
		d.mapa[k] = x
	}
	return x
}

// rellenar pone el relleno si ninguna regla anterior lo ha puesto: la primera gana.
func (d *decorador) rellenar(c, f int, color string) {
	if x := d.en(c, f); x.Relleno == "" {
		x.Relleno = color
	}
}

// pintar es lo que pone una regla que cumple: su relleno y su color de letra, cada canal el
// de la primera regla que lo da.
func (d *decorador) pintar(c, f int, r Regla) {
	if r.Relleno != "" {
		d.rellenar(c, f, r.Relleno)
	}
	x := d.en(c, f)
	if r.Tinta != "" && x.Tinta == "" {
		x.Tinta = r.Tinta
	}
	if x.Senal == "" && (r.Clase == "above" || r.Clase == "below" || r.Clase == "date") {
		x.Senal = r.Clase
	}
}

func (d *decorador) recorrer(fn func(c, f int)) {
	for f := d.rect.R1; f <= d.rect.R2; f++ {
		for c := d.rect.C1; c <= d.rect.C2; c++ {
			fn(c, f)
		}
	}
}

func (d *decorador) numero(c, f int) (float64, bool) {
	n, ok := d.valor(c, f).(float64)
	return n, ok && !math.IsNaN(n) && !math.IsInf(n, 0)
}

// numeros son todos los del rango, para los mínimos, los máximos y los puestos.
func (d *decorador) numeros() []float64 {
	var out []float64
	d.recorrer(func(c, f int) {
		if n, ok := d.numero(c, f); ok {
			out = append(out, n)
		}
	})
	return out
}

func (d *decorador) celda(r Regla) {
	d.recorrer(func(c, f int) {
		if r.Pinta() && r.Cumple(d.valor(c, f)) {
			d.pintar(c, f, r)
		}
	})
}

func (d *decorador) formula(r Regla) {
	if r.Formula == "" || !r.Pinta() {
		return
	}
	d.recorrer(func(c, f int) {
		if d.evalFormula(r.Formula, c-d.rect.C1, f-d.rect.R1) {
			d.pintar(c, f, r)
		}
	})
}

// extremos son los N (o el N %) superiores o inferiores, con los empates del umbral,
// como Excel.
func (d *decorador) extremos(r Regla) {
	nums := d.numeros()
	if !r.Pinta() || r.Puesto == 0 || len(nums) == 0 {
		return
	}
	slices.Sort(nums)
	if r.Clase == "top" {
		slices.Reverse(nums)
	}
	cuantos := min(r.Puesto, len(nums))
	if r.Porcien {
		cuantos = max(1, int(math.Ceil(float64(r.Puesto)/100*float64(len(nums)))))
	}
	umbral := nums[cuantos-1]
	d.recorrer(func(c, f int) {
		if n, ok := d.numero(c, f); ok && ((r.Clase == "top" && n >= umbral) || (r.Clase == "bottom" && n <= umbral)) {
			d.pintar(c, f, r)
		}
	})
}

// media son las que pasan de la media del rango, o las que no llegan.
func (d *decorador) media(r Regla) {
	nums := d.numeros()
	if !r.Pinta() || len(nums) == 0 {
		return
	}
	suma := 0.0
	for _, n := range nums {
		suma += n
	}
	media := suma / float64(len(nums))
	d.recorrer(func(c, f int) {
		if n, ok := d.numero(c, f); ok && (r.Clase == "above" && n > media || r.Clase == "below" && n < media) {
			d.pintar(c, f, r)
		}
	})
}

// fechas son las que caen en el periodo de la regla. Una fecha tecleada («15/03/2026») se
// queda en texto: también es una fecha.
func (d *decorador) fechas(r Regla, hoy int) {
	if !r.Pinta() || r.Valor == nil {
		return
	}
	desde, hasta := TramoDePeriodo(*r.Valor, hoy)
	d.recorrer(func(c, f int) {
		n, ok := d.numero(c, f)
		if s, texto := d.valor(c, f).(string); texto {
			n, ok = consulta.Fecha(s)
		}
		if ok && math.Floor(n) >= float64(desde) && math.Floor(n) <= float64(hasta) {
			d.pintar(c, f, r)
		}
	})
}

// repetidos son los duplicados o los únicos, comparando lo que se VE.
func (d *decorador) repetidos(r Regla) {
	if !r.Pinta() {
		return
	}
	cuenta := map[string]int{}
	d.recorrer(func(c, f int) {
		if t := formula.Display(d.valor(c, f)); t != "" {
			cuenta[t]++
		}
	})
	d.recorrer(func(c, f int) {
		t := formula.Display(d.valor(c, f))
		if n := cuenta[t]; t != "" && ((r.Clase == "dup" && n > 1) || (r.Clase == "unique" && n == 1)) {
			d.pintar(c, f, r)
		}
	})
}

// escala es la escala de colores: el mínimo del rango en el primero, el máximo en el
// último y lo de en medio interpolado.
func (d *decorador) escala(r Regla) {
	nums := d.numeros()
	if len(nums) == 0 || len(r.Escala) < 2 {
		return
	}
	lo, hi := slices.Min(nums), slices.Max(nums)
	d.recorrer(func(c, f int) {
		n, ok := d.numero(c, f)
		if !ok {
			return
		}
		t := 0.5
		if hi != lo {
			t = (n - lo) / (hi - lo)
		}
		d.rellenar(c, f, ColorEnEscala(r.Escala, t))
	})
}

// barras son las barras de datos: proporcionales al mayor |valor| del rango, con el
// cero de eje.
func (d *decorador) barras(r Regla) {
	nums := d.numeros()
	if len(nums) == 0 || r.Color == "" {
		return
	}
	lo, hi := min(0, slices.Min(nums)), max(0, slices.Max(nums))
	den := max(math.Abs(lo), math.Abs(hi))
	if den == 0 {
		den = 1
	}
	eje := 0.0
	if hi != lo {
		eje = -lo / (hi - lo) // dónde cae el cero, de 0 a 1
	}
	d.recorrer(func(c, f int) {
		n, ok := d.numero(c, f)
		if !ok || n == 0 {
			return
		}
		if x := d.en(c, f); x.Barra == nil {
			x.Barra = &Barra{Frac: math.Abs(n) / den, Eje: eje, Neg: n < 0, Color: r.Color}
		}
	})
}

// iconos son los juegos de iconos: el nivel por tercios entre el mínimo y el máximo.
func (d *decorador) iconos(r Regla) {
	nums := d.numeros()
	if len(nums) == 0 {
		return
	}
	juego := r.Iconos
	if juego == "" {
		juego = "arrows"
	}
	lo, hi := slices.Min(nums), slices.Max(nums)
	d.recorrer(func(c, f int) {
		n, ok := d.numero(c, f)
		if !ok {
			return
		}
		t := 1.0
		if hi != lo {
			t = (n - lo) / (hi - lo)
		}
		nivel := 0
		switch {
		case t >= 2.0/3:
			nivel = 2
		case t >= 1.0/3:
			nivel = 1
		}
		if x := d.en(c, f); x.Icono == "" {
			x.Icono = juego + ":" + strconv.Itoa(nivel)
		}
	})
}

// ColorEnEscala es `colorScaleAt`: el color de una escala de 2 o 3 colores en t ∈ [0, 1].
func ColorEnEscala(escala []string, t float64) string {
	t = min(max(t, 0), 1)
	if len(escala) >= 3 {
		if t <= 0.5 {
			return mezclarHex(escala[0], escala[1], t/0.5)
		}
		return mezclarHex(escala[1], escala[2], (t-0.5)/0.5)
	}
	return mezclarHex(escala[0], escala[len(escala)-1], t)
}

// mezclarHex es `lerpHex`: interpola dos #RRGGBB, con el redondeo de `Math.round`.
func mezclarHex(a, b string, t float64) string {
	ca, cb := hexRGB(a), hexRGB(b)
	t = min(max(t, 0), 1)
	var out strings.Builder
	out.WriteString("#")
	for i := range 3 {
		v := min(max(float64(ca[i])+(float64(cb[i])-float64(ca[i]))*t, 0), 255)
		h := strconv.FormatInt(int64(numfmt.RedondearJS(v)), 16)
		if len(h) < 2 {
			h = "0" + h
		}
		out.WriteString(h)
	}
	return out.String()
}

func hexRGB(s string) [3]int64 {
	var out [3]int64
	for i := range out {
		out[i], _ = strconv.ParseInt(s[1+2*i:3+2*i], 16, 64)
	}
	return out
}

// LadoIcono es el del cuadro en el que se dibujan un icono y una señal.
const LadoIcono = 12.0

// MarcasSenal es `marcaSvg`: la señal de una regla de media o de fecha, en trazo y del color de
// la letra, para que se distinga también sin ver el relleno.
func MarcasSenal(senal, color string) []Marca {
	trazo := map[string]string{
		"above": "M6 2.5 10 9H2Z",
		"below": "M2 3h8L6 9.5Z",
		"date":  "M2.5 3h7v6.5h-7Z M4 1.5V4 M8 1.5V4 M2.5 5h7",
	}[senal]
	return []Marca{{K: "path", D: trazo, Fill: "none", Stroke: color, SW: 1.25}}
}

// MarcasIcono es `iconSetSvg`: el icono de un juego (12×12), con los mismos trazos que la web.
func MarcasIcono(icono string) []Marca {
	juego, nivelTxt, _ := strings.Cut(icono, ":")
	nivel, _ := strconv.Atoi(nivelTxt)
	nivel = min(max(nivel, 0), 2)
	col := [...]string{"#DC2626", "#D97706", "#16A34A"}[nivel] // bajo, medio, alto
	switch juego {
	case "traffic":
		return []Marca{{K: "circle", CX: 6, CY: 6, R: 4.5, Fill: col}}
	case "symbols":
		d := [...]string{"M3 3l6 6M9 3l-6 6", "M2.5 6h7", "M2.5 6.3 5 8.8 9.5 3.5"}[nivel]
		return []Marca{{K: "path", D: d, Fill: "none", Stroke: col, SW: 1.8, Round: true}}
	}
	return []Marca{{K: "path", D: [...]string{"M2 3.5h8L6 9.5Z", "M2.5 3.5 9.5 6 2.5 8.5Z", "M6 2.5 10 8.5H2Z"}[nivel], Fill: col}}
}

// SvgSenal y SvgIcono son esos dibujos como SVG.
func SvgSenal(senal, color string) string { return svgDe(MarcasSenal(senal, color)) }
func SvgIcono(icono string) string        { return svgDe(MarcasIcono(icono)) }

func svgDe(ms []Marca) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12" width="12" height="12">`)
	for _, m := range ms {
		b.WriteString(m.SVG())
	}
	return b.String() + `</svg>`
}

// celdaApoyo es `SCRATCH`: la celda del motor donde se evalúan las reglas de fórmula. Es la
// última celda de Excel: una más cercana podía ser una de verdad de la hoja, y se pisaba.
const celdaApoyo = "XFD1048576"

// Evaluar dice si se cumple la fórmula `f` de una regla, corrida `dc` columnas y `df` filas: es
// VERDADERO o un número que no es cero. Queda escrita en la celda de apoyo.
func Evaluar(m *formula.Engine, hoja, f string, dc, df int) bool {
	if !strings.HasPrefix(f, "=") {
		f = "=" + f
	}
	_ = m.SetCell(hoja, celdaApoyo, formula.ShiftRefs(f, dc, df))
	v, _ := m.GetValue(hoja, celdaApoyo)
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	}
	return false
}

// Condicionales decora una hoja del motor con sus reglas: la fórmula de cada una se evalúa
// corrida a cada celda, en la celda de apoyo, que queda vacía al acabar.
func Condicionales(m *formula.Engine, hoja string, reglas []Regla, valor func(c, f int) formula.Value, topeC, topeF, hoy int) map[Celda]*Decoracion {
	if len(reglas) == 0 {
		return map[Celda]*Decoracion{}
	}
	usada := false
	evaluar := func(f string, dc, df int) bool {
		usada = true
		return Evaluar(m, hoja, f, dc, df)
	}
	mapa := Decorar(reglas, valor, evaluar, topeC, topeF, hoy)
	if usada {
		_ = m.SetCell(hoja, celdaApoyo, "")
	}
	return mapa
}
