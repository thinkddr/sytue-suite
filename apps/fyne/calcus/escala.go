// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La escala de tiempo (`sheets/escalaTiempo.ts`)
//
// Una segmentación que filtra una columna de fechas por un TRAMO de días, eligiéndolo en una
// regla de años, trimestres, meses o días: la «timeline» de Excel. No guarda su selección:
// vive en lo que filtra. En una columna del autofiltro es su condición «entre», y en una tabla
// dinámica, uno de sus `DateFilters`. Los periodos y sus
// rótulos los cuenta office/aspecto, que es también con lo que se lleva al papel.

// condicionDe es la condición «entre» de un tramo, como la escribiría una persona. Si la columna
// lleva horas, el final va como número con las 23:59:59 de su último día: «entre» compara
// valores, y con la fecha sola se perdería ese día entero salvo las doce de la noche.
func condicionDe(t tramoFechas, horas bool) CondFiltro {
	fecha := func(n int) string {
		a, m, d := fechaDeSerial(n)
		return fmt.Sprintf("%02d/%02d/%d", d, m+1, a)
	}
	c := CondFiltro{Op: "between", A: fecha(t.Desde), B: fecha(t.Hasta)}
	if horas {
		c.B = fmt.Sprintf("%d,999999", t.Hasta)
	}
	return c
}

// conTramo es `pivotWithDates`: la tabla dinámica con el tramo de un campo, o sin él (nil). No
// toca la lista de d: es la de la foto de deshacer.
func conTramo(d analisis.Dinamica, campo int, t *tramoFechas) analisis.Dinamica {
	resto := slices.DeleteFunc(slices.Clone(d.DateFilters), func(f analisis.TramoDinamica) bool { return f.Field == campo })
	if t != nil {
		resto = append(resto, analisis.TramoDinamica{Field: campo, From: t.Desde, To: t.Hasta})
	}
	d.DateFilters = nil
	if len(resto) > 0 {
		d.DateFilters = resto
	}
	return d
}

// fechasDe es lo que enseña la escala de tiempo `s` de la hoja activa.
func (l *Libro) fechasDe(s Segmentacion, t func(string, i18n.Vars) string) fechasEscala {
	var valores []formula.Value
	var f fechasEscala
	poner := func(x tramoFechas, hay bool) {
		if hay {
			f.Filtra = &x
		}
	}
	if s.Pivot != "" {
		var rejilla [][]formula.Value
		if rejilla, f.Campo, f.Activa = l.campoDeDinamica(s, t); !f.Activa {
			return f
		}
		for _, fila := range rejilla[1:] {
			if s.Col < len(fila) {
				valores = append(valores, fila[s.Col])
			}
		}
		d, _ := l.dinamicaDe(s.Pivot)
		poner(tramoDeDinamica(d, s.Col))
	} else {
		if f.Campo, f.Activa = l.campoDeFiltro(s.Col); !f.Activa {
			return f
		}
		valores = l.columnaFiltrada(s.Col)
		if c := l.CondicionFiltro(s.Col); c != nil {
			poner(tramoDeCondicion(c.Op, c.A, c.B, operandoFiltro))
		}
	}
	f.Limites, f.Horas, f.Hay = limitesDe(valores)
	return f
}

// PonerUnidad cambia la unidad de una escala de tiempo. Es de la tarjeta: no cambia lo que
// filtra.
func (l *Libro) PonerUnidad(id, unidad string) bool {
	if porPagina[unidad] == 0 {
		return false
	}
	return l.cambiarSegmentacion(id, func(s Segmentacion) (Segmentacion, bool) {
		s.Dates = unidad
		return s, true
	})
}

// FiltrarFechasDinamica filtra una tabla dinámica por el tramo de una escala (nil, por ninguno) y
// la vuelve a escribir, en UN paso de deshacer.
func (l *Libro) FiltrarFechasDinamica(s Segmentacion, x *tramoFechas, t func(string, i18n.Vars) string) bool {
	d, hay := l.dinamicaDe(s.Pivot)
	return hay && l.escribirDinamicas([]analisis.Dinamica{conTramo(d, s.Col, x)}, t) == ""
}
