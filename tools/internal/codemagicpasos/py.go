// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codemagicpasos

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Lo que sigue reproduce lo poco de Python que se ve desde fuera del ejecutor:
// cómo se escribe un valor del YAML que no es una cadena (str()), qué es verdad
// en `continue-on-error`. Las líneas de $GITHUB_ENV las parte comopython.Lineas
// (str.splitlines()).

// textoPy es str(v) de Python para lo que sale de leer el YAML.
func textoPy(v any) string {
	switch x := v.(type) {
	case string:
		return x
	default:
		return reprPy(v)
	}
}

func reprPy(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case float64:
		return flotantePy(x)
	case string:
		return cadenaPy(x)
	case []any:
		partes := make([]string, len(x))
		for i, e := range x {
			partes[i] = reprPy(e)
		}
		return "[" + strings.Join(partes, ", ") + "]"
	case map[string]any:
		// Python conserva el orden del fichero; aquí ya no se conoce, y nada lo
		// usa: se ordena para que al menos sea estable.
		claves := make([]string, 0, len(x))
		for k := range x {
			claves = append(claves, k)
		}
		sort.Strings(claves)
		partes := make([]string, len(claves))
		for i, k := range claves {
			partes[i] = cadenaPy(k) + ": " + reprPy(x[k])
		}
		return "{" + strings.Join(partes, ", ") + "}"
	}
	return fmt.Sprint(v)
}

func flotantePy(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	case math.IsNaN(f):
		return "nan"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e16 {
		return strconv.FormatFloat(f, 'f', 1, 64)
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if i := strings.IndexAny(s, "e"); i >= 0 {
		mantisa, exponente := s[:i], s[i+1:]
		signo := "+"
		if exponente[0] == '-' || exponente[0] == '+' {
			if exponente[0] == '-' {
				signo = "-"
			}
			exponente = exponente[1:]
		}
		if len(exponente) < 2 {
			exponente = "0" + exponente
		}
		return mantisa + "e" + signo + exponente
	}
	return s
}

// cadenaPy es repr() de una cadena: comillas simples salvo que lleve simples y
// no dobles.
func cadenaPy(s string) string {
	comilla := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		comilla = '"'
	}
	var b strings.Builder
	b.WriteRune(comilla)
	for _, r := range s {
		switch {
		case r == comilla || r == '\\':
			b.WriteRune('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r >= 0x80 && !unicode.IsPrint(r):
			switch {
			case r <= 0xff:
				fmt.Fprintf(&b, `\x%02x`, r)
			case r <= 0xffff:
				fmt.Fprintf(&b, `\u%04x`, r)
			default:
				fmt.Fprintf(&b, `\U%08x`, r)
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteRune(comilla)
	return b.String()
}

// verdadPy es la verdad de Python sobre un valor del YAML.
func verdadPy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case int:
		return x != 0
	case int64:
		return x != 0
	case uint64:
		return x != 0
	case float64:
		return x != 0
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}
