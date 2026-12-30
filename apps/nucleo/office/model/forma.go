// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"slices"
)

// FormaHoja es la forma de hoja más nueva que se sabe leer y escribir: la marca `forma` de
// una hoja, que explica `packages/office/src/editor/sheets/forma.ts`. Quien añada un campo
// anidado la sube allí, aquí y en `apps/fyne/calcus/forma.go`.
//
// Los editores la ponen al guardar. Aquí la necesitan los dos sitios donde el libro sale de
// otra mano: un fichero importado, y los parches de varias personas, donde una quita el
// último campo (y con él la marca) mientras otra añade uno sin mandarla, porque su libro ya
// la tenía.
const FormaHoja = 4

// lleva dice si un objeto tiene alguna de esas claves.
func lleva(v any, claves ...string) bool {
	m, _ := v.(map[string]any)
	return slices.ContainsFunc(claves, func(k string) bool { return m[k] != nil })
}

// es dice si el texto de esa clave es uno de esos valores.
func es(v any, clave string, valores ...string) bool {
	m, _ := v.(map[string]any)
	s, _ := m[clave].(string)
	return slices.Contains(valores, s)
}

// posicionAntigua es lo más lejos, en px, que una app anterior a la forma 4 deja un gráfico: al
// abrir la hoja lo traería hasta ahí.
const posicionAntigua = 2200

// lejano dice si un gráfico está más allá.
func lejano(v any) bool {
	m, _ := v.(map[string]any)
	return slices.ContainsFunc([]string{"x", "y"}, func(k string) bool {
		n, ok := m[k].(float64)
		if t, esTexto := m[k].(json.Number); esTexto {
			var err error
			n, err = t.Float64()
			ok = err == nil
		}
		return ok && n > posicionAntigua
	})
}

// mostrarAntes son los «mostrar como» de una dinámica que llevaban las apps anteriores a la 4.
var mostrarAntes = []string{"normal", "pctGrand", "pctCol", "pctRow", "pctParent"}

// dinamicaNueva dice si una dinámica lleva algo que las de antes no calculaban: un tramo de
// fechas; un orden, un filtro o unos grupos hechos a mano en un campo; un campo o un elemento
// calculado u otro «mostrar como»; o un diseño que no es el tabular de siempre.
func dinamicaNueva(p any) bool {
	m, _ := p.(map[string]any)
	alguno := func(k string, vale func(any) bool) bool {
		l, _ := m[k].([]any)
		return slices.ContainsFunc(l, vale)
	}
	campo := func(c any) bool { return lleva(c, "by", "where", "text", "groups", "when", "calc") }
	return lleva(p, "dateFilters", "layout", "subtotalsTop", "repeat", "blank", "style", "bandRows", "bandCols") || alguno("rows", campo) || alguno("cols", campo) || alguno("filters", campo) ||
		alguno("values", func(v any) bool {
			return lleva(v, "formula") || lleva(v, "show") && !es(v, "show", mostrarAntes...)
		})
}

// formaDeEstilos es la que piden los estilos de las celdas; 0 si ninguno pide nada.
func formaDeEstilos(estilos any) int {
	nivel := 0
	porCelda, _ := estilos.(map[string]any)
	for _, e := range porCelda {
		switch {
		case lleva(e, "sub", "ul"):
			return FormaHoja
		case lleva(e, "sup"):
			nivel = max(nivel, 3)
		case lleva(e, "rot", "indent", "shrink"):
			nivel = max(nivel, 2)
		}
	}
	return nivel
}

// formaNecesaria es la forma que pide una hoja, tal como la da encoding/json; 0 si no pide
// ninguna.
//
//nolint:gocyclo // un caso por campo anidado que lleva marca
func formaNecesaria(h map[string]any) int {
	estilos, reglas, validaciones, graficos := h["styles"], h["condFormats"], h["validations"], h["charts"]
	// Una escala de tiempo, un tramo de fechas o una segmentación más allá de donde las llevaban.
	lista, _ := h["slicers"].([]any)
	if slices.ContainsFunc(lista, func(s any) bool { return lleva(s, "dates") || lejano(s) }) {
		return FormaHoja
	}
	lista, _ = h["pivots"].([]any)
	if slices.ContainsFunc(lista, dinamicaNueva) {
		return FormaHoja
	}
	filtro, _ := h["autofilter"].(map[string]any)
	condiciones, _ := filtro["cond"].(map[string]any)
	for _, c := range condiciones {
		if es(c, "op", "icon") {
			return FormaHoja
		}
	}
	lista, _ = graficos.([]any)
	for _, g := range lista {
		// Los que calculan lo que pintan, el dinámico, el que tiene los datos en otra hoja y el que
		// está más allá de donde los llevaban las apps de antes; y los límites del eje, las barras de
		// error y las tendencias que esas no sabían.
		if lleva(g, "pivot", "sheet", "percent", "min", "max", "log", "secMin", "secMax", "secLog", "errors", "errorsX",
			"trendEq", "trendForward", "trendBackward", "seriesAnalysis", "blanks") || es(g, "trend", "log", "power", "poly") ||
			lejano(g) || es(g, "type", "waterfall", "histogram", "pareto", "funnel", "box", "treemap", "sunburst", "bubble", "stock") {
			return FormaHoja
		}
	}
	nivel := formaDeEstilos(estilos)
	if nivel > 2 {
		return nivel
	}
	lista, _ = validaciones.([]any)
	for _, v := range lista {
		if lleva(v, "errorTitle") {
			return 3
		}
		if es(v, "type", "checkbox") || lleva(v, "promptTitle", "prompt") || es(v, "type", "", "list") && lleva(v, "formula") {
			nivel = 2
		}
	}
	if nivel > 0 {
		return nivel
	}
	lista, _ = reglas.([]any)
	for _, r := range lista {
		if es(r, "kind", "above", "below", "date") {
			return 2
		}
	}
	lista, _ = graficos.([]any)
	for _, g := range lista {
		if lleva(g, "trend") {
			return 2
		}
	}
	return 0
}

// marcarFormas pone la marca en las hojas de `libro` que la necesitan y no la llevan. No
// quita ninguna: que sobre solo cierra una app sin actualizar; que falte le deja borrar.
func marcarFormas(libro map[string]any) {
	hojas, _ := libro["sheets"].([]any)
	for _, x := range hojas {
		h, ok := x.(map[string]any)
		if !ok {
			continue
		}
		var hay float64
		if n, ok := h["forma"].(json.Number); ok {
			hay, _ = n.Float64()
		}
		if n := formaNecesaria(h); float64(n) > hay {
			h["forma"] = n
		}
	}
}

// marcarForma pone en las hojas de un libro importado la marca que pide lo que llevan.
// `escrito` es ese libro ya en JSON. Devuelve si ha puesto alguna.
func (m *sheetModel) marcarForma(escrito []byte) bool {
	var leido struct {
		// Solo lo que se mira: las celdas de un libro grande no hacen falta.
		Sheets []struct {
			Styles      any `json:"styles"`
			CondFormats any `json:"condFormats"` //nolint:tagliatelle // el nombre lo fija el editor
			Validations any `json:"validations"`
			Charts      any `json:"charts"`
			Slicers     any `json:"slicers"`
			Pivots      any `json:"pivots"`
			Autofilter  any `json:"autofilter"`
		} `json:"sheets"`
	}
	if json.Unmarshal(escrito, &leido) != nil {
		return false
	}
	alguna := false
	for i, h := range leido.Sheets {
		m.Sheets[i].Forma = formaNecesaria(map[string]any{
			"styles": h.Styles, "condFormats": h.CondFormats, "validations": h.Validations,
			"charts": h.Charts, "slicers": h.Slicers, "pivots": h.Pivots, "autofilter": h.Autofilter,
		})
		alguna = alguna || m.Sheets[i].Forma > 0
	}
	return alguna
}
