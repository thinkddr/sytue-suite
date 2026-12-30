// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// Lo que enseña una segmentación (`slicer.ts`), para la app y para el papel.

// EntradaFiltro es `SlicerEntry`: un valor distinto de la columna y si está excluido.
type EntradaFiltro struct {
	Valor string
	// Rotulo es lo que se enseña si no es el valor: los elementos de una tabla dinámica,
	// que se guardan por su clave. Vacío, el valor (o «(Vacías)» si es "").
	Rotulo string
	Oculto bool
}

// EntradasFiltro es `filterEntries` + `slicerEntries`: los distintos de los valores de una
// columna, en orden es-ES numérico y con «(Vacías)» —el texto vacío— al final. `visto` es cómo se
// lee el i-ésimo en la hoja, y `excl`, los que el autofiltro esconde.
func EntradasFiltro(valores []formula.Value, visto func(i int) string, excl []string) []EntradaFiltro {
	var out []EntradaFiltro
	vistos, ocultos := map[string]bool{}, make(map[string]bool, len(excl))
	for _, x := range excl {
		ocultos[x] = true
	}
	for i, v := range valores {
		t := formula.Display(v)
		if vistos[t] {
			continue
		}
		vistos[t] = true
		en := EntradaFiltro{Valor: t, Oculto: ocultos[t]}
		// Se agrupan por su valor y se leen como en la hoja: una fecha, como fecha.
		if s := visto(i); t != "" && s != t {
			en.Rotulo = s
		}
		out = append(out, en)
	}
	slices.SortStableFunc(out, func(a, b EntradaFiltro) int {
		switch {
		case a.Valor == b.Valor:
			return 0
		case a.Valor == "":
			return 1
		case b.Valor == "":
			return -1
		}
		return analisis.CompararTexto(a.Valor, b.Valor)
	})
	return out
}

// CampoSegmentado es `pivotSlicerRef`: el campo en filtros, filas o columnas, por ese
// orden (con su agrupación); si no está en la tabla, su filtro oculto, o uno nuevo.
func CampoSegmentado(d analisis.DefDinamica, campo int) analisis.CampoDinamica {
	for _, c := range slices.Concat(d.Filters, d.Rows, d.Cols, d.HiddenFilters) {
		if c.Field == campo {
			return c
		}
	}
	return analisis.CampoDinamica{Field: campo}
}

// EntradasDinamica son los elementos de un campo del origen de una tabla dinámica, por su clave,
// con su rótulo y lo que la tabla oculta.
func EntradasDinamica(rejilla [][]formula.Value, d analisis.DefDinamica, campo int, r analisis.RotulosDinamica) []EntradaFiltro {
	ref := CampoSegmentado(d, campo)
	claves, rotulos := analisis.ElementosDinamica(rejilla, ref, r)
	out := make([]EntradaFiltro, len(claves))
	for i, k := range claves {
		out[i] = EntradaFiltro{Valor: k, Rotulo: rotulos[i], Oculto: slices.Contains(ref.Hidden, k)}
	}
	return out
}
