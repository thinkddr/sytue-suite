// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package appstore

import (
	"encoding/json"
	"strconv"
)

// Helpers para recorrer las respuestas de JSON:API (map[string]any con
// json.Number) sin aserciones de tipo en cada línea. Un camino que no existe
// devuelve el valor cero, como un .get() de Python encadenado.

// Get baja por claves de mapas anidados.
func Get(v any, claves ...string) any {
	for _, k := range claves {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[k]
	}
	return v
}

// Map es v como mapa, o nil.
func Map(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

// Arr es v como lista, o nil.
func Arr(v any) []any {
	a, _ := v.([]any)
	return a
}

// Str es v como cadena; un número se escribe con su literal y lo demás es "".
func Str(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case nil:
		return ""
	case bool:
		if x {
			return "True"
		}
		return "False"
	}
	return ""
}

// Bool dice si v es exactamente true (el `is True` de Python).
func Bool(v any) bool {
	b, ok := v.(bool)
	return ok && b
}

// EsFalse dice si v es exactamente false (el `is False` de Python).
func EsFalse(v any) bool {
	b, ok := v.(bool)
	return ok && !b
}

// Int es v como entero, si lo es.
func Int(v any) (int64, bool) {
	switch x := v.(type) {
	case json.Number:
		n, err := x.Int64()
		return n, err == nil
	case int:
		return int64(x), true
	case int64:
		return x, true
	case float64:
		return int64(x), float64(int64(x)) == x
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		return n, err == nil
	}
	return 0, false
}

// Verdad es la verdad de Python: falso para nil, false, "", 0, listas y mapas vacíos.
func Verdad(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case json.Number:
		f, err := x.Float64()
		return err != nil || f != 0
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}
