// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// reagrupar es `pivotRegroup` (`sheets/pivot-hoja.ts`): la tabla dinámica de la primera celda
// elegida con los rótulos de la selección juntos en un grupo, o con el del primero deshecho. false
// si ahí no hay rótulos que se puedan agrupar.
func (l *Libro) reagrupar(en formula.Rect, juntar bool, t func(string, i18n.Vars) string) (analisis.Dinamica, bool) {
	hay := l.DinamicaEn(en.C1, en.R1)
	if hay == nil {
		return analisis.Dinamica{}, false
	}
	d := copiaDinamica(*hay)
	rr, ok := formula.ParseRangeRef(d.Range)
	rejilla, formatoCampo, hayOrigen := l.origenDinamica(d)
	if !ok || !hayOrigen {
		return d, false
	}
	elemento := analisis.ElementosDeTabla(rejilla, d.DefDinamica, rotulosConFormato(t, formatoCampo))
	e, ok := elemento(en.R1-rr.R1, en.C1-rr.C1)
	if !ok {
		return d, false
	}
	if !juntar {
		d.DefDinamica, ok = d.Desagrupar(e)
		return d, ok
	}
	var claves []string
	for f := en.R1; f <= min(en.R2, rr.R2); f++ {
		for c := en.C1; c <= min(en.C2, rr.C2); c++ {
			if x, es := elemento(f-rr.R1, c-rr.C1); es && x.Eje == e.Eje && x.I == e.I {
				claves = append(claves, x.Clave)
			}
		}
	}
	campos := d.Rows
	if e.Eje == "cols" {
		campos = d.Cols
	}
	var usados []string
	for _, c := range campos {
		if c.Field == campos[e.I].Field {
			for _, g := range c.Groups {
				usados = append(usados, g.Name)
			}
		}
	}
	d.DefDinamica, ok = d.Agrupar(e.Eje, e.I, claves, nombreLibreEn(t, "pivot.group.name", usados))
	return d, ok
}

// nombreLibreEn es el primer nombre de esa clave («Grupo 1», «Grupo 2»…) que no está usado.
func nombreLibreEn(t func(string, i18n.Vars) string, clave string, usados []string) string {
	for n := 1; ; n++ {
		s := t(clave, i18n.Vars{"n": n})
		// Sin catálogo todos los nombres son la clave: no hay más que probar.
		if n > len(usados) || !slices.Contains(usados, s) {
			return s
		}
	}
}
