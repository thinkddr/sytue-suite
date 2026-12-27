// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import "encoding/json"

// FormaHoja es la forma de hoja más nueva que se sabe leer y escribir: la marca `forma` de
// una hoja, que explica `packages/office/src/editor/sheets/forma.ts`. Quien añada un campo
// anidado la sube allí, aquí y en `apps/fyne/calcus/forma.go`.
//
// Los editores la ponen al guardar. Aquí la necesitan los dos sitios donde el libro sale de
// otra mano: un fichero importado, y los parches de varias personas, donde una quita el
// último campo (y con él la marca) mientras otra añade uno sin mandarla, porque su libro ya
// la tenía.
const FormaHoja = 3

// formaNecesaria es la forma que piden los estilos, las reglas, las validaciones y los
// gráficos de una hoja, tal como los da encoding/json; 0 si no piden ninguna.
func formaNecesaria(estilos, reglas, validaciones, graficos any) int {
	lleva := func(v any, claves ...string) bool {
		m, _ := v.(map[string]any)
		for _, k := range claves {
			if m[k] != nil {
				return true
			}
		}
		return false
	}
	es := func(v any, clave string, valores ...string) bool {
		m, _ := v.(map[string]any)
		s, _ := m[clave].(string)
		for _, x := range valores {
			if s == x {
				return true
			}
		}
		return false
	}
	nivel := 0
	porCelda, _ := estilos.(map[string]any)
	for _, e := range porCelda {
		if lleva(e, "sup") {
			return FormaHoja
		}
		if lleva(e, "rot", "indent", "shrink") {
			nivel = 2
		}
	}
	lista, _ := validaciones.([]any)
	for _, v := range lista {
		if lleva(v, "errorTitle") {
			return FormaHoja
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
		if n := formaNecesaria(h["styles"], h["condFormats"], h["validations"], h["charts"]); float64(n) > hay {
			h["forma"] = n
		}
	}
}

// marcarForma pone en las hojas de un libro importado la marca que pide lo que llevan.
// `escrito` es ese libro ya en JSON. Devuelve si ha puesto alguna.
func (m *sheetModel) marcarForma(escrito []byte) bool {
	var leido struct {
		Sheets []struct {
			Styles      any `json:"styles"`
			CondFormats any `json:"condFormats"` //nolint:tagliatelle // el nombre lo fija el editor
			Validations any `json:"validations"`
			Charts      any `json:"charts"`
		} `json:"sheets"`
	}
	if json.Unmarshal(escrito, &leido) != nil {
		return false
	}
	alguna := false
	for i, h := range leido.Sheets {
		m.Sheets[i].Forma = formaNecesaria(h.Styles, h.CondFormats, h.Validations, h.Charts)
		alguna = alguna || m.Sheets[i].Forma > 0
	}
	return alguna
}
