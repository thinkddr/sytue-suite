// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// # Las tablas con formato: `sheets/table.ts`
//
// Una tabla (el ListObject de Excel) es un rango con nombre único en el libro, cabecera
// con los nombres de columna, bandas y, si se pide, fila de totales. Los DATOS siguen en
// `cells`: la tabla solo pone formato y comportamiento —crecer al escribir al lado, las
// referencias `Tabla[Columna]`—. La fila de totales NO son celdas: se calcula al pintar
// sobre las filas visibles, que es la semántica de SUBTOTAL.
//
// Aquí está lo que decide cómo se pinta; lo que las cambia, en `apps/fyne/calcus/tablas.go`.

// Tabla es `SheetTable` tal y como se guarda: solo lo que no es el valor por defecto.
type Tabla struct {
	Name  string `json:"name"`
	Range string `json:"range"`
	Style string `json:"style,omitempty"`
	// Headers solo se guarda cuando es false (la ausencia es «con cabecera»).
	Headers *bool `json:"headers,omitempty"`
	// El contrato es el SheetData de la web, que va en camelCase.
	TotalsRow bool              `json:"totalsRow,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Totals    map[string]string `json:"totals,omitempty"`
}

// TablaCruda es una tabla tal y como llega, sin sanear.
type TablaCruda struct {
	Name      any `json:"name"`
	Range     any `json:"range"`
	Style     any `json:"style"`
	Headers   any `json:"headers"`
	TotalsRow any `json:"totalsRow"` //nolint:tagliatelle // el nombre lo fija la web
	Totals    any `json:"totals"`
}

// EstiloTabla es `TableStyle`: cabecera sólida, banda tenue y contorno fino.
type EstiloTabla struct {
	ID, Clave                 string
	Cabecera, TintaCab, Banda string
	Borde                     string
}

// EstilosTabla son los cinco de `TABLE_STYLES`, en su orden. La clave es la del
// catálogo con la que la web los nombra en el selector.
var EstilosTabla = []EstiloTabla{
	{ID: "slate", Clave: "table.style.slate", Cabecera: "#475569", TintaCab: "#FFFFFF", Banda: "#F1F5F9", Borde: "#CBD5E1"},
	{ID: "blue", Clave: "table.style.blue", Cabecera: "#2563EB", TintaCab: "#FFFFFF", Banda: "#EFF6FF", Borde: "#BFDBFE"},
	{ID: "green", Clave: "table.style.green", Cabecera: "#16A34A", TintaCab: "#FFFFFF", Banda: "#F0FDF4", Borde: "#BBF7D0"},
	{ID: "amber", Clave: "table.style.amber", Cabecera: "#B45309", TintaCab: "#FFFFFF", Banda: "#FFFBEB", Borde: "#FDE68A"},
	{ID: "plain", Clave: "table.style.plain", Cabecera: "#E2E8F0", TintaCab: "#0A0A0A", Banda: "#F8FAFC", Borde: "#CBD5E1"},
}

// EstiloDe es `tableStyleOf`: el de ese id, o el primero.
func EstiloDe(id string) EstiloTabla {
	for _, e := range EstilosTabla {
		if e.ID == id {
			return e
		}
	}
	return EstilosTabla[0]
}

// FuncionesTotal son `TABLE_TOTAL_FNS`: el valor y la clave de su rótulo.
var FuncionesTotal = []struct{ Valor, Clave string }{
	{"none", "table.total.none"},
	{"sum", "query.agg.sum"},
	{"average", "query.agg.avg"},
	{"count", "table.total.count"},
	{"counta", "table.total.counta"},
	{"min", "query.agg.min"},
	{"max", "query.agg.max"},
}

func EsFuncionTotal(v string) bool {
	for _, f := range FuncionesTotal {
		if f.Valor == v {
			return true
		}
	}
	return false
}

// Sanear es `sanitizeTable`: nil si no vale.
//
//nolint:gocyclo // un campo por rama, como `sanitizeTable`
func (t TablaCruda) Sanear() *Tabla {
	nombre, ok := t.Name.(string)
	if !ok || Recortar(nombre) == "" {
		return nil
	}
	rango, ok := t.Range.(string)
	if !ok {
		return nil
	}
	if _, ok := formula.ParseRangeRef(rango); !ok {
		return nil
	}
	out := &Tabla{Name: Recortar(nombre), Range: rango}
	if s, ok := t.Style.(string); ok && EstiloDe(s).ID == s {
		out.Style = s
	}
	if b, ok := t.Headers.(bool); ok && !b {
		out.Headers = &b
	}
	if b, ok := t.TotalsRow.(bool); ok && b {
		out.TotalsRow = true
	}
	if m, ok := t.Totals.(map[string]any); ok {
		for k, v := range m {
			n, err := 0.0, error(nil)
			if Recortar(k) != "" { // `Number('')` es 0
				n, err = strconv.ParseFloat(Recortar(k), 64)
			}
			fn, esTexto := v.(string)
			if err != nil || n != math.Trunc(n) || n < 0 || !esTexto || !EsFuncionTotal(fn) || fn == "none" {
				continue
			}
			if out.Totals == nil {
				out.Totals = map[string]string{}
			}
			out.Totals[k] = fn
		}
	}
	return out
}

// ---- geometría ----

// TablaCompilada es `CompiledTable`: el rango ya leído y el cuerpo precalculado.
type TablaCompilada struct {
	Rect             formula.Rect
	T                Tabla
	Cab, Tot         bool
	Cuerpo1, Cuerpo2 int // filas de datos; Cuerpo2 < Cuerpo1 si no hay ninguna
	// Bandas es solo de una tabla dinámica: qué lleva bandas.
	Bandas *BandasDinamica
}

// BandasDinamica son las filas y las columnas en banda de una tabla dinámica; las de columnas
// se cuentan desde C1, la primera con valores.
type BandasDinamica struct {
	Filas, Columnas bool
	C1              int
}

// CompilarDinamicas son los colores de las tablas dinámicas de una hoja, como si cada una fuera
// una tabla con formato (`compilePivots`): sus filas de encabezado, sus bandas y su total general.
// Solo para pintar. Los filtros del informe quedan fuera, como en Excel.
func CompilarDinamicas(lista []analisis.Dinamica) []TablaCompilada {
	var out []TablaCompilada
	for i := range lista {
		p := &lista[i]
		r, ok := formula.ParseRangeRef(p.Range)
		if !ok || (p.Style == "" && !p.BandRows && !p.BandCols) {
			continue
		}
		if len(p.Filters) > 0 {
			r.R1 += len(p.Filters) + 1
		}
		rotulos := max(1, len(p.Rows))
		if p.Layout == "compact" {
			rotulos = 1
		}
		ct := TablaCompilada{
			Rect: r, T: Tabla{Name: p.Name, Range: p.Range, Style: p.Style}, Cab: true,
			Tot:     len(p.Rows) == 0 || p.GrandRows == nil || *p.GrandRows,
			Cuerpo1: r.R1 + 1, Cuerpo2: r.R2,
			Bandas: &BandasDinamica{Filas: p.BandRows, Columnas: p.BandCols, C1: r.C1 + rotulos},
		}
		if ct.T.Style == "" { // con bandas y sin estilo, el claro: el que menos dice
			ct.T.Style = "plain"
		}
		if len(p.Cols) > 0 {
			ct.Cuerpo1 += len(p.Cols)
		}
		if ct.Tot {
			ct.Cuerpo2--
		}
		out = append(out, ct)
	}
	return out
}

// banda dice si una celda del cuerpo lleva relleno alterno.
func (t TablaCompilada) banda(c, f int) bool {
	fila := (f-t.Cuerpo1)%2 == 1
	if b := t.Bandas; b != nil {
		return fila && b.Filas || b.Columnas && c >= b.C1 && (c-b.C1)%2 == 1
	}
	return fila
}

// CompilarTabla es `compileTable`.
func CompilarTabla(t Tabla) (TablaCompilada, bool) {
	r, ok := formula.ParseRangeRef(t.Range)
	if !ok {
		return TablaCompilada{}, false
	}
	ct := TablaCompilada{Rect: r, T: t, Cab: t.Headers == nil || *t.Headers, Tot: t.TotalsRow}
	ct.Cuerpo1, ct.Cuerpo2 = r.R1, r.R2
	if ct.Cab {
		ct.Cuerpo1++
	}
	if ct.Tot {
		ct.Cuerpo2--
	}
	return ct, true
}

// CompilarTablas es `compileTables`: las de rango inválido fuera, el orden se queda.
func CompilarTablas(lista []Tabla) []TablaCompilada {
	out := make([]TablaCompilada, 0, len(lista))
	for _, t := range lista {
		if ct, ok := CompilarTabla(t); ok {
			out = append(out, ct)
		}
	}
	return out
}

// Los papeles de una celda dentro de su tabla.
const (
	PapelCabecera = "header"
	PapelCuerpo   = "body"
	PapelTotal    = "total"
)

// InfoTabla es `TableCellInfo`.
type InfoTabla struct {
	TablaCompilada
	Papel string
	Banda bool // solo en el cuerpo: fila con relleno alterno
	Col   int  // índice de la columna dentro de la tabla
}

// InfoTablaEn es `tableCellInfo`: la ÚLTIMA tabla que cubre la celda gana.
func InfoTablaEn(tablas []TablaCompilada, c, f int) (InfoTabla, bool) {
	var out InfoTabla
	hay := false
	for _, ct := range tablas {
		r := ct.Rect
		if c < r.C1 || c > r.C2 || f < r.R1 || f > r.R2 {
			continue
		}
		papel := PapelCuerpo
		switch {
		case ct.Cab && f < ct.Cuerpo1:
			papel = PapelCabecera
		case ct.Tot && f == r.R2:
			papel = PapelTotal
		}
		out, hay = InfoTabla{TablaCompilada: ct, Papel: papel, Banda: papel == PapelCuerpo && ct.banda(c, f), Col: c - r.C1}, true
	}
	return out, hay
}

// ValorTotal es `tableTotalValue`: la agregación de la fila de totales sobre los valores
// de las filas VISIBLES. "" es la celda en blanco.
func ValorTotal(fn string, vals []formula.Value) formula.Value {
	if fn == "none" {
		return ""
	}
	if fn == "counta" {
		n := 0
		for _, v := range vals {
			if _, err := v.(formula.Error); !err && v != "" {
				n++
			}
		}
		return float64(n)
	}
	var nums []float64
	for _, v := range vals {
		if x, ok := v.(float64); ok && !math.IsNaN(x) && !math.IsInf(x, 0) {
			nums = append(nums, x)
		}
	}
	if fn == "count" {
		return float64(len(nums))
	}
	if len(nums) == 0 {
		if fn == "sum" {
			return 0.0
		}
		return ""
	}
	switch fn {
	case "sum", "average":
		s := 0.0
		for _, x := range nums {
			s += x
		}
		if fn == "average" {
			return s / float64(len(nums))
		}
		return s
	case "min":
		return slices.Min(nums)
	case "max":
		return slices.Max(nums)
	}
	return ""
}

// Total es lo que da la fila de totales en la columna de la celda, sobre las filas que se ven;
// falso si esa columna no lleva función.
func (i InfoTabla) Total(valor func(c, f int) formula.Value, oculta func(f int) bool) (formula.Value, bool) {
	fn := i.T.Totals[strconv.Itoa(i.Col)]
	if fn == "" || fn == "none" {
		return "", false
	}
	var vals []formula.Value
	for f := i.Cuerpo1; f <= i.Cuerpo2; f++ {
		if !oculta(f) {
			vals = append(vals, valor(i.Rect.C1+i.Col, f))
		}
	}
	return ValorTotal(fn, vals), true
}

// Colores son el relleno y la letra que la tabla da a la celda; "" donde no da ninguno.
func (i InfoTabla) Colores() (fondo, tinta string) {
	e := EstiloDe(i.T.Style)
	switch {
	case i.Papel == PapelCabecera:
		return e.Cabecera, e.TintaCab
	case i.Papel == PapelTotal || i.Banda:
		return e.Banda, ""
	}
	return "", ""
}

// Recortar es `String.prototype.trim`.
func Recortar(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f' || r == 0xA0 || r == 0xFEFF ||
			r == 0x1680 || (r >= 0x2000 && r <= 0x200A) || r == 0x2028 || r == 0x2029 || r == 0x202F || r == 0x205F || r == 0x3000
	})
}
