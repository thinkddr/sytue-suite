// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/nombrehoja"
)

// # Los objetos de la hoja: minigráficos, gráficos y segmentaciones
//
// Son los `Sparkline`, `ChartSpec` y `Slicer` de `types.ts`, con los saneados de
// `sheets/format.ts` y `sheets/slicer.ts`: lo que la web descartaría al cargar, aquí
// también, y lo que se guarda sale con las mismas claves y sin los valores por defecto.
// Las tablas con formato, que traen más lógica, van en `tablas.go`.

// origenGrafico es el de format.ts: de dónde salen los datos de un gráfico tal como se
// escribe, «A1:C9» o «Ventas!A1:C9» (también con el `=` y los `$` de Excel). false si no es
// un rango o esa hoja no existe. La hoja propia (`activa`) se guarda sin nombre.
func origenGrafico(texto string, hojas []string, activa string) (rango, hoja string, ok bool) {
	t := strings.TrimPrefix(strings.TrimSpace(texto), "=")
	corte := strings.LastIndexByte(t, '!')
	rango = t[corte+1:]
	if !rangoValido(rango) {
		return "", "", false
	}
	if corte < 0 {
		return rango, "", true
	}
	escrita := t[:corte]
	if n := len(escrita); n >= 2 && escrita[0] == '\'' && escrita[n-1] == '\'' {
		escrita = strings.ReplaceAll(escrita[1:n-1], "''", "'")
	}
	i := nombrehoja.Gemela(hojas, escrita, -1)
	if i < 0 {
		return "", "", false
	}
	if hojas[i] == activa {
		return rango, "", true
	}
	return rango, hojas[i], true
}

// posicion es `clampChartPos` de un número finito; nil si no lo es.
func posicion(v any) *float64 {
	x, ok := v.(float64)
	if !ok || math.IsNaN(x) || math.IsInf(x, 0) {
		return nil
	}
	p := min(TopePosicion, max(0, redondearJS(x)))
	return &p
}

// Segmentacion es `Slicer`: la tarjeta que filtra una columna del autofiltro o, con
// Pivot, un campo (Col, del origen) de esa tabla dinámica de la hoja.
type Segmentacion struct {
	ID    string `json:"id"`
	Col   int    `json:"col"`
	Pivot string `json:"pivot,omitempty"`
	// Dates es la unidad de una escala de tiempo (escala.go): `years`, `quarters`, `months` o
	// `days`; vacía, es la lista de valores.
	Dates string   `json:"dates,omitempty"`
	X     *float64 `json:"x,omitempty"`
	Y     *float64 `json:"y,omitempty"`
}

// segmentacionCruda es una segmentación tal y como llega.
type segmentacionCruda struct {
	ID, Col, Pivot, Dates, X, Y any
}

// sanear es `sanitizeSlicer`.
func (s segmentacionCruda) sanear() (Segmentacion, bool) {
	col, ok := numeroEntero(s.Col)
	if !ok || col < 0 || col >= MaxColumnas {
		return Segmentacion{}, false
	}
	out := Segmentacion{Col: col, X: posicion(s.X), Y: posicion(s.Y)}
	if p, ok := s.Pivot.(string); ok {
		out.Pivot = p
	}
	if u, ok := s.Dates.(string); ok && porPagina[u] > 0 {
		out.Dates = u
	}
	if id, ok := s.ID.(string); ok && id != "" {
		out.ID = id
	} else {
		out.ID = nuevoID()
	}
	return out, true
}

// numeroEntero es `Math.trunc(Number(v))` cuando da un entero finito.
func numeroEntero(v any) (int, bool) {
	switch x := v.(type) {
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, false
		}
		return int(math.Trunc(x)), true
	case string:
		t := jsTrimCalc(x)
		if t == "" {
			return 0, true // `Number('')` es 0
		}
		n, err := strconv.ParseFloat(t, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, false
		}
		return int(math.Trunc(n)), true
	case bool:
		return enteroJS(x), true
	}
	// ponytail: `null` y una clave que falta llegan igual (nil); la web da 0 al primero y
	// NaN al segundo. Se toma la ausencia, que es lo que escribe cualquiera a mano.
	return 0, false
}
