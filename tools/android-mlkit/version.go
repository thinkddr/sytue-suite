// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"regexp"
	"strings"
)

// previas son los sufijos de las versiones previas, de menor a mayor.
var previas = map[string]int{"alpha": 0, "a": 0, "beta": 1, "b": 1, "milestone": 2, "m": 2, "rc": 3, "cr": 3}

var (
	reVersion = regexp.MustCompile(`^(\d+(?:\.\d+)*)(.*)$`)
	rePrevia  = regexp.MustCompile(`^([a-zA-Z]+)[.-]?(\d*)$`)
)

// trozos es una versión troceada para ordenarla.
type trozos struct {
	numeros []string // sin ceros a la izquierda ni componentes 0 al final
	clase   int      // 0-3 previa, 4 la final, 5 otro sufijo
	n       string   // el número de la previa
	resto   string   // el otro sufijo
}

// trocear es un orden de versiones de Maven lo bastante fiel para las de este árbol:
// los números (1.0 = 1.0.0) y después alpha < beta < milestone < rc < la final <
// cualquier otro sufijo (`-jre`, `-android`, `-empty-to-avoid-conflict-with-guava`).
// Los números se comparan como enteros de cualquier tamaño, como en Python.
func trocear(version string) trozos {
	var t trozos
	resto := version
	if m := reVersion.FindStringSubmatch(version); m != nil {
		for x := range strings.SplitSeq(m[1], ".") {
			t.numeros = append(t.numeros, sinCeros(x))
		}
		resto = m[2]
	}
	for len(t.numeros) > 0 && t.numeros[len(t.numeros)-1] == "0" {
		t.numeros = t.numeros[:len(t.numeros)-1]
	}
	resto = strings.TrimLeft(resto, ".-")
	previa := rePrevia.FindStringSubmatch(resto)
	switch {
	case resto == "":
		t.clase = 4
	case len(previa) == 3 && esPrevia(previa[1]):
		t.clase, t.n = previas[strings.ToLower(previa[1])], sinCeros(previa[2])
	default:
		t.clase, t.resto = 5, resto
	}
	return t
}

func esPrevia(s string) bool {
	_, ok := previas[strings.ToLower(s)]
	return ok
}

// sinCeros es el entero de unas cifras, escrito sin ceros a la izquierda ("" es 0).
func sinCeros(cifras string) string {
	cifras = strings.TrimLeft(cifras, "0")
	if cifras == "" {
		return "0"
	}
	return cifras
}

func compararEnteros(a, b string) int {
	switch {
	case len(a) != len(b):
		if len(a) < len(b) {
			return -1
		}
		return 1
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// comparar es la comparación de las tuplas de Python: (números, (clase, n, resto)).
func comparar(a, b trozos) int {
	for i := 0; i < len(a.numeros) && i < len(b.numeros); i++ {
		if c := compararEnteros(a.numeros[i], b.numeros[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(a.numeros) != len(b.numeros):
		if len(a.numeros) < len(b.numeros) {
			return -1
		}
		return 1
	case a.clase != b.clase:
		if a.clase < b.clase {
			return -1
		}
		return 1
	}
	if c := compararEnteros(a.n, b.n); c != 0 {
		return c
	}
	return strings.Compare(a.resto, b.resto)
}

// mayor es la más alta de dos versiones; a si empatan.
func mayor(a, b string) string {
	if comparar(trocear(a), trocear(b)) >= 0 {
		return a
	}
	return b
}
