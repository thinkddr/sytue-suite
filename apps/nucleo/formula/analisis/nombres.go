// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Crear nombres desde la selección: la gemela de esa parte de
// `packages/office/src/editor/sheets/nombres.ts`, con los mismos vectores
// (testdata/nombres.json). Allí está explicado; los nombres son los mismos.

// MaxNombre es el tope de Excel para la longitud de un nombre.
const MaxNombre = 255

var (
	// reNombreR1C1 es la forma de referencia R1C1 («RC», «R2C3», «R4», «C7»): Excel no la admite.
	reNombreR1C1 = expresion.Perezosa(`(?i)^(R\d*C\d*|R\d+|C\d+)$`)
	reNoNombre   = expresion.Perezosa(`[^\p{L}\p{M}\p{Nd}_.]+`)
)

// NombreValido dice si vale como nombre definido.
func NombreValido(nombre string) bool {
	return formula.NombreValido(nombre) && !reNombreR1C1.MatchString(nombre)
}

// LadosNombres son los bordes que llevan rótulos.
type LadosNombres struct {
	Top    bool `json:"top,omitempty"`
	Left   bool `json:"left,omitempty"`
	Bottom bool `json:"bottom,omitempty"`
	Right  bool `json:"right,omitempty"`
}

// NombrePropuesto es un nombre y el rango al que se refiere.
type NombrePropuesto struct {
	Nombre string
	Rect   formula.Rect
}

// NombreDeRotulo es el nombre que sale de un rótulo: «Ventas 2025» → «Ventas_2025»; "" si no da.
func NombreDeRotulo(rotulo string) string {
	limpio := strings.TrimRight(reNoNombre.ReplaceAllString(strings.TrimSpace(rotulo), "_"), "_")
	if r := []rune(limpio); len(r) >= MaxNombre {
		limpio = string(r[:MaxNombre-1])
	}
	if !strings.ContainsFunc(limpio, func(r rune) bool { return unicode.IsLetter(r) || unicode.Is(unicode.Nd, r) }) {
		return ""
	}
	if NombreValido(limpio) {
		return limpio
	}
	return "_" + limpio
}

// LadosPropuestos son los bordes de la zona que parecen rótulos: los de arriba y los de la
// izquierda, si todo lo que hay en ellos es texto. La esquina no cuenta.
func LadosPropuestos(z formula.Rect, valor func(c, f int) formula.Value) (l LadosNombres) {
	esTexto := func(c1, f1, c2, f2 int) bool {
		hay := false
		for f := f1; f <= f2; f++ {
			for c := c1; c <= c2; c++ {
				v := valor(c, f)
				if v == "" {
					continue
				}
				if _, ok := v.(string); !ok {
					return false
				}
				hay = true
			}
		}
		return hay
	}
	varias, altas := z.C2 > z.C1, z.R2 > z.R1
	l.Left = varias && altas && esTexto(z.C1, z.R1+1, z.C1, z.R2)
	desde := z.C1
	if varias {
		desde++
	}
	l.Top = altas && esTexto(desde, z.R1, z.C2, z.R1)
	return l
}

// NombresDesde son los de esos bordes, con su rango: cada columna y cada fila de dentro, y el
// interior entero para el rótulo de una esquina. De dos iguales queda el primero.
func NombresDesde(z formula.Rect, l LadosNombres, texto func(c, f int) string) []NombrePropuesto {
	uno := func(si bool) int {
		if si {
			return 1
		}
		return 0
	}
	d := formula.Rect{C1: z.C1 + uno(l.Left), R1: z.R1 + uno(l.Top), C2: z.C2 - uno(l.Right), R2: z.R2 - uno(l.Bottom)}
	if d.C1 > d.C2 || d.R1 > d.R2 {
		return nil
	}
	var out []NombrePropuesto
	vistos := map[string]bool{}
	poner := func(c, f int, r formula.Rect) {
		n := NombreDeRotulo(texto(c, f))
		if clave := strings.ToUpper(n); n != "" && !vistos[clave] {
			vistos[clave] = true
			out = append(out, NombrePropuesto{n, r})
		}
	}
	for _, lado := range []struct {
		si bool
		f  int
	}{{l.Top, z.R1}, {l.Bottom, z.R2}} {
		for c := z.C1; lado.si && c <= z.C2; c++ {
			r := d
			if c >= d.C1 && c <= d.C2 {
				r.C1, r.C2 = c, c
			}
			poner(c, lado.f, r)
		}
	}
	for _, lado := range []struct {
		si bool
		c  int
	}{{l.Left, z.C1}, {l.Right, z.C2}} {
		for f := d.R1; lado.si && f <= d.R2; f++ {
			poner(lado.c, f, formula.Rect{C1: d.C1, R1: f, C2: d.C2, R2: f})
		}
	}
	return out
}
