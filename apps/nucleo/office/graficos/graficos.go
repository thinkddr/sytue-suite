// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package graficos lee la rejilla de un gráfico de Docus o de Diapos: sus rótulos y sus series.
// Lo usan el dibujo de la app nativa (`apps/nucleo/office/figuras`) y la exportación a `.pptx`
// (`office/model`), para que los dos entiendan los mismos datos.
package graficos

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

var hayLetras = regexp.MustCompile(`[a-zA-Z]`)

// Celda es `parseChartCell`: número (coma decimal de es-ES) o texto.
func Celda(crudo string) (float64, string, bool) {
	t := strings.TrimSpace(crudo)
	if t == "" || hayLetras.MatchString(t) {
		return 0, t, false
	}
	s := t
	if strings.Contains(t, ",") {
		s = strings.Replace(strings.ReplaceAll(t, ".", ""), ",", ".", 1)
	}
	s = strings.ReplaceAll(s, "%", "")
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
		return 0, t, false
	}
	return n, "", true
}

// Serie es `ChartSeries`.
type Serie struct {
	Nombre  string
	Valores []float64
}

// Datos es `extractChartData` sobre la rejilla entera, con `headerRow`: la primera
// columna son los rótulos si hay más de una, y la primera fila SIEMPRE la cabecera, aunque
// traiga números («2025», «2026»), porque así lo dice el editor de datos del gráfico.
func Datos(rejilla [][]string) ([]string, []Serie) {
	filas := len(rejilla)
	cols := 0
	for _, f := range rejilla {
		cols = max(cols, len(f))
	}
	if filas == 0 || cols == 0 {
		return nil, nil
	}
	celda := func(c, r int) (float64, string, bool) {
		if c < len(rejilla[r]) {
			return Celda(rejilla[r][c])
		}
		return 0, "", false
	}
	texto := func(c, r int) string {
		n, s, num := celda(c, r)
		if num {
			return formula.FormatNumber(n)
		}
		return s
	}
	conRotulos := cols > 1
	c1 := 0
	if conRotulos {
		c1 = 1
	}
	cabecera := filas > 1
	r1 := 0
	if cabecera {
		r1 = 1
	}
	rotulos := make([]string, 0, filas-r1)
	for r := r1; r < filas; r++ {
		if conRotulos {
			rotulos = append(rotulos, texto(0, r))
		} else {
			rotulos = append(rotulos, strconv.Itoa(r+1))
		}
	}
	series := make([]Serie, 0, cols-c1)
	for c := c1; c < cols; c++ {
		s := Serie{Nombre: formula.NumToCol(c)}
		if n := texto(c, 0); cabecera && n != "" {
			s.Nombre = n
		}
		for r := r1; r < filas; r++ {
			n, _, num := celda(c, r)
			if !num {
				n = 0
			}
			s.Valores = append(s.Valores, n)
		}
		series = append(series, s)
	}
	return rotulos, series
}
