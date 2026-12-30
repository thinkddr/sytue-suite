// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// CuerpoDinamica es lo que pinta de una tabla dinámica su gráfico: las filas y las columnas
// de datos, sin los subtotales ni los totales, con sus rótulos. Las filas y las columnas son
// de la hoja, desde cero.
type CuerpoDinamica struct {
	Filas, Columnas  []int
	Rotulos, Nombres []string
	// Cabecera es la primera fila de rótulos de columna, y Rotuladas, cuántas columnas de
	// rótulos hay a la izquierda de los datos.
	Cabecera, Rotuladas int
}

// LeerCuerpo lee ese cuerpo de lo escrito en la hoja (`pivotChartData` en la web). `ver` es el
// texto de una celda y `sangria`, la suya: en el diseño compacto es lo que dice el nivel de una
// fila. Falso si la tabla no tiene valores.
func LeerCuerpo(p Dinamica, ver func(c, f int) string, sangria func(c, f int) int) (CuerpoDinamica, bool) {
	r, ok := formula.ParseRangeRef(p.Range)
	nv := len(p.Values)
	if !ok || nv == 0 {
		return CuerpoDinamica{}, false
	}
	cab := r.R1
	if len(p.Filters) > 0 {
		cab += len(p.Filters) + 1
	}
	f1 := cab + len(p.Cols) + 1
	niveles := max(1, len(p.Rows))
	nf := niveles
	leer := func(n, f int) string { return ver(r.C1+n, f) }
	if p.Layout == "compact" {
		nf = 1
		leer = func(n, f int) string {
			if sangria(r.C1, f) != n {
				return ""
			}
			return ver(r.C1, f)
		}
	}
	c1 := r.C1 + nf
	d := CuerpoDinamica{Cabecera: cab, Rotuladas: nf}
	f2 := r.R2
	if len(p.Rows) > 0 && (p.GrandRows == nil || *p.GrandRows) {
		f2--
	}
	antes := make([]string, niveles)
	for f := f1; f <= f2; f++ {
		rotulo := caminoDeRotulos(antes, func(n int) string { return leer(n, f) })
		// Lo que abre o cierra un grupo deja vacío el último nivel, y una fila en blanco, todos.
		if len(p.Rows) > 0 && leer(niveles-1, f) == "" {
			continue
		}
		d.Filas = append(d.Filas, f)
		d.Rotulos = append(d.Rotulos, rotulo)
	}
	d.columnas(p, r.C2, c1, f1, ver)
	return d, true
}

// caminoDeRotulos es el rótulo de una fila o columna: el de cada nivel o, si no lo repite, el de antes.
func caminoDeRotulos(antes []string, leer func(n int) string) string {
	for n := range antes {
		if s := leer(n); s != "" {
			antes[n] = s
		}
	}
	return strings.Join(antes, " · ")
}

// columnas lee las columnas de datos, desde c1, con sus nombres.
func (d *CuerpoDinamica) columnas(p Dinamica, c2, c1, f1 int, ver func(c, f int) string) {
	nv, nc := len(p.Values), len(p.Cols)
	if nc > 0 && (p.GrandCols == nil || *p.GrandCols) {
		c2 -= nv
	}
	antes := make([]string, nc)
	for c := c1; c+nv-1 <= c2; c += nv {
		if nc > 0 && ver(c, d.Cabecera+nc-1) == "" {
			continue
		}
		nombre := caminoDeRotulos(antes, func(n int) string { return ver(c, d.Cabecera+n) })
		for i := range nv {
			partes := []string{nombre}
			if nc == 0 || nv > 1 {
				partes = append(partes, ver(c+i, f1-1))
			}
			d.Columnas = append(d.Columnas, c+i)
			d.Nombres = append(d.Nombres, strings.Join(slices.DeleteFunc(partes, func(s string) bool { return s == "" }), " · "))
		}
	}
}
