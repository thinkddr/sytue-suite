// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Impresion es el `print` de una hoja (`SheetPrint` del editor): qué sale en papel y cómo.
// Sin ella sale todo lo escrito, en A4 vertical y encogido hasta que quepa a lo ancho. Las
// reglas son las de sheets/impresion.ts, y testdata/impresion.json las ata.
type Impresion struct {
	// Area es «A1:F40», o varias separadas por comas: cada una empieza página.
	Area string `json:"area,omitempty"`
	// Rows («1:2») y Cols («A:B») se repiten en cada página.
	Rows      string `json:"rows,omitempty"`
	Cols      string `json:"cols,omitempty"`
	Landscape bool   `json:"landscape,omitempty"`
	Paper     string `json:"paper,omitempty"` // uno de Papeles; "" = A4
	// Scale es el tamaño en %; sin él se ajusta a FitW páginas de ancho y FitH de alto (0 = las
	// que hagan falta). Sin ninguno de los tres, a una de ancho.
	Scale int `json:"scale,omitempty"`
	FitW  int `json:"fitW,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	FitH  int `json:"fitH,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// Margins son los de arriba, derecha, abajo e izquierda, en mm.
	Margins []float64 `json:"margins,omitempty"`
	// RowBreaks y ColBreaks son los saltos puestos a mano: el número de la fila o de la columna
	// (desde 1) que empieza página.
	RowBreaks []int `json:"rowBreaks,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	ColBreaks []int `json:"colBreaks,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// HeaderFooter son el encabezado y el pie propios; nil, los de serie.
	HeaderFooter *EncabezadoHoja `json:"headerFooter,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
}

// Papeles son los que se pueden elegir además del A4.
var Papeles = []string{"A3", "A5", "letter", "legal"}

// Los topes de lo que se puede pedir.
const (
	MinEscalaImpresion = 10
	MaxEscalaImpresion = 400
	MaxPaginasAjuste   = 99
	MaxMargenMm        = 100

	maxAreasImpresion = 20
	maxSaltos         = 1000    // por eje; Excel no pasa de 1026
	maxColumnaHoja    = 16384   // XFD, el tope de Excel
	maxFilaHoja       = 1048576 // idem
)

// MargenesDeSerie, MargenesEstrechos y MargenesAnchos son los que se eligen por su nombre.
var (
	MargenesDeSerie   = [4]float64{19, 18, 19, 18}
	MargenesEstrechos = [4]float64{19, 6.4, 19, 6.4}
	MargenesAnchos    = [4]float64{25.4, 25.4, 25.4, 25.4}
)

// Rango es un trozo de la hoja, 1-based; 0 en F* son columnas enteras, y en C*, filas enteras.
type Rango struct{ C1, F1, C2, F2 int }

// LeerRango acepta «B2», «B2:D10», columnas enteras «B:D» y filas enteras «3:5», con `$` o sin él.
func LeerRango(ref string) (Rango, bool) {
	ref = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(ref), "$", ""))
	a, b, par := strings.Cut(ref, ":")
	if !par {
		b = a
	}
	if c1, f1, ok := LeerCelda(a); ok {
		c2, f2, ok2 := LeerCelda(b)
		if !ok2 {
			return Rango{}, false
		}
		return Rango{min(c1, c2), min(f1, f2), max(c1, c2), max(f1, f2)}, true
	}
	if c1, ok := leerColumna(a); ok { // «B:D»
		c2, ok2 := leerColumna(b)
		if !ok2 {
			return Rango{}, false
		}
		return Rango{C1: min(c1, c2), C2: max(c1, c2)}, true
	}
	f1, e1 := strconv.Atoi(a) // «3:5»
	f2, e2 := strconv.Atoi(b)
	if e1 != nil || e2 != nil || f1 < 1 || f2 < 1 || f1 > maxFilaHoja || f2 > maxFilaHoja {
		return Rango{}, false
	}
	return Rango{F1: min(f1, f2), F2: max(f1, f2)}, true
}

// leerColumna: «A» → 1, «AA» → 27.
func leerColumna(s string) (int, bool) {
	if s == "" || len(s) > 3 {
		return 0, false
	}
	n := 0
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return 0, false
		}
		n = n*26 + int(r-'A') + 1
	}
	return n, n <= maxColumnaHoja
}

// LeerCelda: «B12» → (2, 12).
func LeerCelda(ref string) (col, fila int, ok bool) {
	ref = strings.ToUpper(strings.TrimSpace(ref))
	i := 0
	for i < len(ref) && ref[i] >= 'A' && ref[i] <= 'Z' {
		i++
	}
	c, okc := leerColumna(ref[:i])
	f, err := strconv.Atoi(ref[i:])
	if !okc || err != nil || f < 1 || f > maxFilaHoja || strings.ContainsAny(ref[i:], "+-") {
		return 0, 0, false
	}
	return c, f, true
}

// A1 escribe el rango, también uno de columnas o de filas enteras.
func (r Rango) A1() string {
	a, b := extremoA1(r.C1, r.F1), extremoA1(r.C2, r.F2)
	if a == b && r.C1 > 0 && r.F1 > 0 {
		return a
	}
	return a + ":" + b
}

func extremoA1(c, f int) string {
	col, fila := "", ""
	if c > 0 {
		col = formula.NumToCol(c - 1)
	}
	if f > 0 {
		fila = strconv.Itoa(f)
	}
	return col + fila
}

// AreaDeImpresion lee una o varias áreas separadas por comas o puntos y comas; false si alguna
// no se entiende.
func AreaDeImpresion(texto string) (string, bool) {
	partes := strings.FieldsFunc(texto, func(r rune) bool { return r == ',' || r == ';' })
	if len(partes) != strings.Count(texto, ",")+strings.Count(texto, ";")+1 || len(partes) > maxAreasImpresion {
		return "", false
	}
	for i, p := range partes {
		r, ok := LeerRango(p)
		if !ok {
			return "", false
		}
		partes[i] = r.A1()
	}
	return strings.Join(partes, ","), true
}

// FilasDeTitulo lee «1:2», o «2», que es «2:2».
func FilasDeTitulo(texto string) (string, bool) {
	r, ok := LeerRango(texto)
	return r.A1(), ok && r.C1 == 0
}

// ColumnasDeTitulo lee «A:B», o «B», que es «B:B».
func ColumnasDeTitulo(texto string) (string, bool) {
	r, ok := LeerRango(texto)
	return r.A1(), ok && r.F1 == 0
}

// MargenesValidos dice si son cuatro y ninguno se sale.
func MargenesValidos(m []float64) bool {
	return len(m) == 4 && !slices.ContainsFunc(m, func(x float64) bool { return !(x >= 0 && x <= MaxMargenMm) })
}

// Sana deja solo lo que se entiende; nil si no queda nada que decir.
func (p *Impresion) Sana() *Impresion {
	if p == nil {
		return nil
	}
	out := Impresion{Landscape: p.Landscape}
	var areas []string
	for a := range strings.SplitSeq(p.Area, ",") {
		if r, ok := LeerRango(a); ok && len(areas) < maxAreasImpresion {
			areas = append(areas, r.A1())
		}
	}
	out.Area = strings.Join(areas, ",")
	if r, ok := FilasDeTitulo(p.Rows); ok {
		out.Rows = r
	}
	if r, ok := ColumnasDeTitulo(p.Cols); ok {
		out.Cols = r
	}
	if slices.Contains(Papeles, p.Paper) {
		out.Paper = p.Paper
	}
	if p.Scale != 0 {
		out.Scale = min(max(p.Scale, MinEscalaImpresion), MaxEscalaImpresion)
	} else {
		out.FitW, out.FitH = min(max(p.FitW, 0), MaxPaginasAjuste), min(max(p.FitH, 0), MaxPaginasAjuste)
	}
	if MargenesValidos(p.Margins) {
		out.Margins = slices.Clone(p.Margins)
	}
	out.RowBreaks, out.ColBreaks = sanearSaltos(p.RowBreaks, maxFilaHoja), sanearSaltos(p.ColBreaks, maxColumnaHoja)
	out.HeaderFooter = p.HeaderFooter.Sano()
	if out.Vacia() {
		return nil
	}
	return &out
}

// sanearSaltos los deja en orden y sin repetir. Antes de la primera no hay nada que cortar.
func sanearSaltos(saltos []int, tope int) (out []int) {
	for _, n := range saltos {
		if n >= 2 && n <= tope {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	return out[:min(len(out), maxSaltos)]
}

// conSaltos es una copia con los de un eje cambiados.
func (p *Impresion) conSaltos(filas bool, cambia func([]int) []int) *Impresion {
	var out Impresion
	if p != nil {
		out = *p
	}
	saltos := &out.ColBreaks
	if filas {
		saltos = &out.RowBreaks
	}
	*saltos = cambia(slices.Clone(*saltos))
	return out.Sana()
}

// ConSalto pone el salto de antes de la fila o la columna n, o lo quita si estaba.
func (p *Impresion) ConSalto(filas bool, n int) *Impresion {
	return p.conSaltos(filas, func(ns []int) []int {
		if i := slices.Index(ns, n); i >= 0 {
			return slices.Delete(ns, i, i+1)
		}
		return append(ns, n)
	})
}

// MoverSalto lleva uno a otra fila o columna; antes de la primera, lo quita.
func (p *Impresion) MoverSalto(filas bool, de, a int) *Impresion {
	return p.conSaltos(filas, func(ns []int) []int {
		if i := slices.Index(ns, de); i >= 0 {
			ns[i] = a
		}
		return ns
	})
}

// SinSaltos quita todos los puestos a mano.
func (p *Impresion) SinSaltos() *Impresion {
	if p == nil {
		return nil
	}
	out := *p
	out.RowBreaks, out.ColBreaks = nil, nil
	return out.Sana()
}

// Vacia dice si es lo de serie.
func (p *Impresion) Vacia() bool {
	return p.Area == "" && p.Rows == "" && p.Cols == "" && !p.Landscape && p.Paper == "" && p.Scale == 0 && p.FitW == 0 && p.FitH == 0 && p.Margins == nil &&
		p.RowBreaks == nil && p.ColBreaks == nil && p.HeaderFooter == nil
}

// SanearImpresion lee el `print` de un documento, con cualquier cosa dentro.
func SanearImpresion(crudo any) *Impresion {
	m, ok := crudo.(map[string]any)
	if !ok {
		return nil
	}
	texto := func(k string) string { s, _ := m[k].(string); return s }
	entero := func(k string) int { n, _ := m[k].(float64); return int(min(max(n, -1), 1e6)) }
	p := Impresion{
		Area: texto("area"), Rows: texto("rows"), Cols: texto("cols"), Landscape: m["landscape"] == true, Paper: texto("paper"),
		Scale: entero("scale"), FitW: entero("fitW"), FitH: entero("fitH"),
	}
	if ms, ok := m["margins"].([]any); ok {
		for _, x := range ms {
			n, ok := x.(float64)
			if !ok {
				n = -1
			}
			p.Margins = append(p.Margins, n)
		}
	}
	saltos := func(k string) (out []int) {
		ns, _ := m[k].([]any)
		for _, x := range ns {
			if n, ok := x.(float64); ok && n == math.Trunc(n) && n <= maxFilaHoja {
				out = append(out, int(n))
			}
		}
		return out
	}
	p.RowBreaks, p.ColBreaks = saltos("rowBreaks"), saltos("colBreaks")
	p.HeaderFooter = sanearEncabezado(m["headerFooter"])
	return p.Sana()
}

// Mover lleva el área, los títulos y los saltos con sus filas y columnas; `mover` devuelve false si el rango
// se ha borrado entero. nil si no queda nada que decir.
func (p *Impresion) Mover(mover func(string) (string, bool)) *Impresion {
	if p == nil {
		return nil
	}
	lista := func(s string) string {
		var out []string
		for x := range strings.SplitSeq(s, ",") {
			if r, ok := mover(x); ok {
				out = append(out, r)
			}
		}
		return strings.Join(out, ",")
	}
	n := *p
	n.Area, n.Rows, n.Cols = lista(p.Area), lista(p.Rows), lista(p.Cols)
	saltos := func(ns []int, ref func(int) Rango) (out []int) {
		for _, x := range ns {
			if s, ok := mover(ref(x).A1()); ok {
				r, _ := LeerRango(s)
				out = append(out, r.C1+r.F1)
			}
		}
		return out
	}
	n.RowBreaks = saltos(p.RowBreaks, func(f int) Rango { return Rango{F1: f, F2: f} })
	n.ColBreaks = saltos(p.ColBreaks, func(c int) Rango { return Rango{C1: c, C2: c} })
	return n.Sana()
}

// Ajuste son las páginas de ancho y de alto en las que tiene que caber.
func (p *Impresion) Ajuste() (ancho, alto int) {
	if p.FitW == 0 && p.FitH == 0 {
		return 1, 0
	}
	return p.FitW, p.FitH
}

// Margenes son los elegidos o los de serie.
func (p *Impresion) Margenes() [4]float64 {
	if len(p.Margins) == 4 {
		return [4]float64(p.Margins)
	}
	return MargenesDeSerie
}
