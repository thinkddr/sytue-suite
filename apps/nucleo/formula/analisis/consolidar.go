// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// CONSOLIDAR: la gemela de `packages/office/src/editor/sheets/consolidar.ts`, con los mismos
// vectores (testdata/consolidar.json). Allí está explicado; los nombres son los mismos.

// FuncionesConsolidar son las del cuadro, en su orden, con su rótulo.
var FuncionesConsolidar = [][2]string{
	{"SUM", "query.agg.sum"},
	{"COUNTA", "query.agg.count"},
	{"AVERAGE", "query.agg.avg"},
	{"MAX", "query.agg.max"},
	{"MIN", "query.agg.min"},
	{"PRODUCT", "pivot.agg.product"},
	{"COUNT", "pivot.agg.countNums"},
	{"STDEV", "pivot.agg.stdev"},
	{"STDEVP", "pivot.agg.stdevp"},
	{"VAR", "pivot.agg.var"},
	{"VARP", "pivot.agg.varp"},
}

// OrdenConsolidar es el JSON del comando `consolidate`.
type OrdenConsolidar struct {
	Fn     string   `json:"fn"`
	Ranges []string `json:"ranges"`         // «Enero!A1:C10»; sin hoja, la activa
	Top    bool     `json:"top,omitempty"`  // juntar por los rótulos de la primera fila
	Left   bool     `json:"left,omitempty"` // … y por los de la primera columna
	Link   bool     `json:"link,omitempty"` // dejar las fórmulas, que siguen a los datos
}

// MaxRangosConsolidar es cuántos se juntan de una vez.
const (
	MaxRangosConsolidar  = 100
	maxCeldasConsolidada = 100_000
)

// Valida dice si la orden se entiende.
func (o OrdenConsolidar) Valida() bool {
	for _, f := range FuncionesConsolidar {
		if f[0] == o.Fn {
			return len(o.Ranges) > 0 && len(o.Ranges) <= MaxRangosConsolidar
		}
	}
	return false
}

// RangoDeHoja es un rectángulo de una hoja del libro.
type RangoDeHoja struct {
	Hoja string
	formula.Rect
}

// LeerRangoDeHoja es `rangoDeHoja`: el que dice `texto`, de una hoja del libro.
func LeerRangoDeHoja(texto, activa string, hojas []string) (RangoDeHoja, bool) {
	t := strings.TrimSpace(texto)
	refs := formula.ExtractRefs("=" + t)
	if len(refs) != 1 || refs[0].Inicio != 1 || refs[0].Fin != len(t)+1 {
		return RangoDeHoja{}, false
	}
	nombre := refs[0].Hoja
	if nombre == "" {
		nombre = activa
	}
	for _, h := range hojas {
		if strings.EqualFold(h, nombre) {
			return RangoDeHoja{h, refs[0].Rect}, true
		}
	}
	return RangoDeHoja{}, false
}

// OrigenConsolidado es una celda de un rango: de ella toma el formato la del resultado.
type OrigenConsolidado struct {
	Hoja string
	C, F int
}

// CeldaConsolidada es una del resultado: lo que se escribe ("" = nada) y de dónde sale.
type CeldaConsolidada struct {
	Texto string
	De    *OrigenConsolidado
}

// ejeConsolidado es una fila o una columna del resultado: su rótulo y, por rango, cuáles son
// las suyas.
type ejeConsolidado struct {
	rotulo CeldaConsolidada
	en     [][]int
}

type consolidacion struct {
	rangos []RangoDeHoja
	leer   func(hoja string, c, f int) formula.Value
}

// ejes son los que hay al saltarse `salto`, contados por `cuantos`. Con `rotulo`, los que se
// llaman igual son el mismo.
func (x consolidacion) ejes(cuantos func(RangoDeHoja) int, salto int, rotulo func(r RangoDeHoja, i int) (c, f int)) []*ejeConsolidado {
	var out []*ejeConsolidado
	vistos := map[string]*ejeConsolidado{}
	for k, r := range x.rangos {
		for i := salto; i < cuantos(r); i++ {
			var e *ejeConsolidado
			if rotulo == nil {
				if i-salto == len(out) {
					out = append(out, &ejeConsolidado{en: make([][]int, len(x.rangos))})
				}
				e = out[i-salto]
			} else {
				c, f := rotulo(r, i)
				v := x.leer(r.Hoja, c, f)
				t := formula.Display(v)
				clave := strings.ToLower(strings.TrimSpace(t))
				if clave == "" {
					continue
				}
				if e = vistos[clave]; e == nil {
					if _, esTexto := v.(string); esTexto {
						t = formula.TextoForzado(t)
					}
					e = &ejeConsolidado{CeldaConsolidada{t, &OrigenConsolidado{r.Hoja, c, f}}, make([][]int, len(x.rangos))}
					vistos[clave] = e
					out = append(out, e)
				}
			}
			e.en[k] = append(e.en[k], i)
		}
	}
	return out
}

// Consolidar es la tabla consolidada; false si es demasiado grande.
func Consolidar(o OrdenConsolidar, rangos []RangoDeHoja, activa string, leer func(hoja string, c, f int) formula.Value) ([][]CeldaConsolidada, bool) {
	x := consolidacion{rangos, leer}
	top, left := 0, 0
	var deFila, deCol func(r RangoDeHoja, i int) (c, f int)
	if o.Left {
		left, deFila = 1, func(r RangoDeHoja, i int) (int, int) { return r.C1, r.R1 + i }
	}
	if o.Top {
		top, deCol = 1, func(r RangoDeHoja, i int) (int, int) { return r.C1 + i, r.R1 }
	}
	filas := x.ejes(func(r RangoDeHoja) int { return r.R2 - r.R1 + 1 }, top, deFila)
	cols := x.ejes(func(r RangoDeHoja) int { return r.C2 - r.C1 + 1 }, left, deCol)
	if len(filas)*len(cols) > maxCeldasConsolidada {
		return nil, false
	}
	var out [][]CeldaConsolidada
	if o.Top {
		cabecera := make([]CeldaConsolidada, left, left+len(cols))
		for _, c := range cols {
			cabecera = append(cabecera, c.rotulo)
		}
		out = append(out, cabecera)
	}
	for _, f := range filas {
		var fila []CeldaConsolidada
		if o.Left {
			fila = append(fila, f.rotulo)
		}
		for _, c := range cols {
			fila = append(fila, x.celda(o.Fn, activa, f, c))
		}
		out = append(out, fila)
	}
	return out, true
}

func (x consolidacion) celda(fn, activa string, f, c *ejeConsolidado) CeldaConsolidada {
	var refs []string
	var de *OrigenConsolidado
	for k, r := range x.rangos {
		prefijo := ""
		if r.Hoja != activa {
			prefijo = formula.PrefijoHoja(r.Hoja)
		}
		for _, i := range f.en[k] {
			for _, j := range c.en[k] {
				col, fila := r.C1+j, r.R1+i
				if v := x.leer(r.Hoja, col, fila); v == nil || v == "" {
					continue
				}
				if de == nil {
					de = &OrigenConsolidado{r.Hoja, col, fila}
				}
				refs = append(refs, prefijo+formula.NumToCol(col)+strconv.Itoa(fila+1))
			}
		}
	}
	if de == nil {
		return CeldaConsolidada{}
	}
	return CeldaConsolidada{"=" + fn + "(" + strings.Join(refs, ",") + ")", de}
}
