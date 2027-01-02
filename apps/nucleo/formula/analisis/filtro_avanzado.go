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

// EL FILTRO AVANZADO: la gemela de `packages/office/src/editor/sheets/filtroAvanzado.ts`, con los
// mismos vectores (testdata/filtro_avanzado.json). Allí está explicado; los nombres son los mismos.

// OrdenFiltroAvanzado es el JSON del comando `advfilter`.
type OrdenFiltroAvanzado struct {
	Range    string `json:"range"`              // los datos, con su encabezado
	Criteria string `json:"criteria,omitempty"` // las condiciones; "", valen todas las filas
	CopyTo   string `json:"copyTo,omitempty"`   //nolint:tagliatelle // el nombre lo fija la web
	Unique   bool   `json:"unique,omitempty"`   // sin filas repetidas
}

func comoTexto(v formula.Value) string { return strings.TrimSpace(formula.Display(v)) }

func columnaDe(campos []string, nombre string) int {
	return slices.IndexFunc(campos, func(x string) bool { return strings.EqualFold(x, nombre) })
}

// Encabezados son los de un rango: el texto de su primera fila.
func Encabezados(m *formula.Engine, x RangoDeHoja) []string {
	out := make([]string, 0, x.C2-x.C1+1)
	for c := x.C1; c <= x.C2; c++ {
		out = append(out, comoTexto(m.ValueAt(x.Hoja, c, x.R1)))
	}
	return out
}

// ColumnasQueSeCopian son las de los encabezados que ya hay en el destino o, si no hay, todas.
// `campo` es el primero que no es de los datos.
func ColumnasQueSeCopian(datos, destino []string) (cols []int, campo string) {
	if n := slices.Index(destino, ""); n >= 0 {
		destino = destino[:n]
	}
	if len(destino) == 0 {
		for i := range datos {
			cols = append(cols, i)
		}
		return cols, ""
	}
	for _, x := range destino {
		i := columnaDe(datos, x)
		if i < 0 {
			return nil, x
		}
		cols = append(cols, i)
	}
	return cols, ""
}

// condicion es la de una celda de los criterios para cada fila de datos, o nil si va vacía.
func condicion(datos RangoDeHoja, col int, v formula.Value, f string) func(fila int) string {
	if v == "" {
		return nil
	}
	if col < 0 { // la fórmula mira la primera fila de datos: para las demás, se baja con ellas
		return func(fila int) string { return formula.ShiftRefs(f, 0, fila-datos.R1-1) }
	}
	literal := formula.Display(v)
	switch x := v.(type) {
	case formula.Error:
		return func(int) string { return "=FALSE" }
	case bool:
		literal = strings.ToUpper(strconv.FormatBool(x))
	case string:
		if _, err := strconv.ParseFloat(strings.TrimSpace(x), 64); err != nil && !strings.ContainsAny(x[:1], "=<>") {
			x += "*"
		}
		literal = `"` + strings.ReplaceAll(x, `"`, `""`) + `"`
	}
	return func(fila int) string {
		return "=COUNTIF(" + formula.PrefijoHoja(datos.Hoja) + extremoA1(datos.C1+col+1, fila+1) + "," + literal + ")"
	}
}

// alternativas son las condiciones de cada fila de los criterios. `campo` es el encabezado que no
// es de los datos y no lleva una fórmula debajo.
func alternativas(m *formula.Engine, datos RangoDeHoja, crit *RangoDeHoja, formulaDe func(c, f int) string) (out [][]func(int) string, campo string) {
	if crit == nil {
		return nil, ""
	}
	campos, deCrit := Encabezados(m, datos), Encabezados(m, *crit)
	for f := crit.R1 + 1; f <= crit.R2; f++ {
		var todas []func(int) string
		for c := crit.C1; c <= crit.C2; c++ {
			nombre, col := deCrit[c-crit.C1], -1
			if nombre != "" {
				col = columnaDe(campos, nombre)
			}
			texto := formulaDe(c, f)
			fn := condicion(datos, col, m.ValueAt(crit.Hoja, c, f), texto)
			switch {
			case fn == nil:
			case col < 0 && texto == "":
				return nil, nombre
			default:
				todas = append(todas, fn)
			}
		}
		out = append(out, todas)
	}
	return out, ""
}

// FilasQueValen son las filas (0-based, de la hoja) que cumplen los criterios. `formulaDe` es la
// fórmula de una celda de los criterios, o "" si no lo es; `unicas`, las columnas por las que se
// quitan las repetidas, o nil. `campo`, un encabezado de los criterios que no es de los datos.
func FilasQueValen(m *formula.Engine, datos RangoDeHoja, crit *RangoDeHoja, formulaDe func(c, f int) string, unicas []int) (filas []int, campo string) {
	alts, campo := alternativas(m, datos, crit, formulaDe)
	if campo != "" {
		return nil, campo
	}
	vistas := map[string]bool{}
	for fila := datos.R1 + 1; fila <= datos.R2; fila++ {
		falsa := func(fn func(int) string) bool {
			v := m.EvaluarMatriz(datos.Hoja, fn(fila), datos.C1, fila)
			if len(v) == 0 || len(v[0]) == 0 {
				return true
			}
			n, ok := v[0][0].(float64)
			return v[0][0] != true && (!ok || n == 0 || math.IsNaN(n))
		}
		if len(alts) > 0 && !slices.ContainsFunc(alts, func(todas []func(int) string) bool { return !slices.ContainsFunc(todas, falsa) }) {
			continue
		}
		if unicas != nil {
			clave := make([]string, len(unicas))
			for i, c := range unicas {
				clave[i] = strings.ToUpper(formula.Display(m.ValueAt(datos.Hoja, datos.C1+c, fila)))
			}
			k := strings.Join(clave, "\x00")
			if vistas[k] {
				continue
			}
			vistas[k] = true
		}
		filas = append(filas, fila)
	}
	return filas, ""
}
