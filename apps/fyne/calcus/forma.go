// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// La marca `forma` de una hoja (`sheets/forma.ts`): `soloClaves` cierra una hoja con una
// CLAVE que este lienzo no conoce, pero no mira dentro de los estilos, las reglas o los
// gráficos, y un campo nuevo ahí dentro se perdía al guardar sin decir nada. La hoja que
// lleva alguno lo dice en esta clave, con un número.
//
// Quien añada un campo ANIDADO sube `model.FormaHoja` y lo pone con su número en `forma`
// (y en los otros dos sitios que dice `sheets/forma.ts`): esta versión abrirá esas hojas en
// solo lectura, que es para lo que está el número.

// dinamicaNueva dice si la tabla lleva algo que las apps anteriores a la forma 4 no calculaban:
// un tramo de fechas; un orden, un filtro o unos grupos hechos a mano en un campo; un campo o un
// elemento calculado u otro «mostrar como»; o un diseño que no es el tabular de siempre.
func dinamicaNueva(d analisis.Dinamica) bool {
	return d.DateFilters != nil || d.Layout != "" || d.SubtotalsTop || d.Repeat || d.Blank ||
		d.Style != "" || d.BandRows || d.BandCols ||
		slices.ContainsFunc(slices.Concat(d.Rows, d.Cols, d.Filters), func(c analisis.CampoDinamica) bool {
			return c.By != nil || c.Where != nil || c.Text != nil || c.Groups != nil || c.When != nil || c.Calc != nil
		}) ||
		slices.ContainsFunc(d.Values, func(v analisis.ValorDinamica) bool {
			return v.Formula != "" || !slices.Contains([]string{"", "normal", "pctGrand", "pctCol", "pctRow", "pctParent"}, v.Show)
		})
}

// porIcono dice si alguna columna se filtra por el icono del formato condicional.
func (af *Autofiltro) porIcono() bool {
	if af == nil {
		return false
	}
	for _, c := range af.Cond {
		if c.Op == "icon" {
			return true
		}
	}
	return false
}

// forma es la que pide lo que lleva la hoja; 0, que no se escribe, si nada pide ninguna.
//
//nolint:gocyclo // un caso por campo anidado que lleva marca
func (h hojaLibro) forma() int {
	if slices.ContainsFunc(h.graficos, func(g Grafico) bool {
		return aspecto.EsEspecial(g.Type) || g.Pivot != "" || g.Sheet != "" || lejos(g.Posicion()) ||
			g.Percent || g.Log || g.Min != nil || g.Max != nil || g.Errors != "" || g.TrendEq || g.Blanks != "" ||
			g.SecLog || g.SecMin != nil || g.SecMax != nil || g.ErrorsX != "" || g.TrendForward > 0 || g.TrendBackward > 0 || g.SeriesAnalysis != nil ||
			slices.Contains([]string{"log", "power", "poly"}, g.Trend)
	}) || slices.ContainsFunc(h.segs, func(s Segmentacion) bool {
		return s.Dates != "" || lejos(s.Posicion())
	}) || slices.ContainsFunc(h.dinamicas, dinamicaNueva) || h.filtro.porIcono() {
		return model.FormaHoja
	}
	nivel := 0
	for _, e := range h.estilos {
		if e.Subindice || e.Raya != "" {
			return model.FormaHoja
		}
	}
	for _, e := range h.estilos {
		if e.Superindice {
			return 3
		}
		if e.Giro != 0 || e.Sangria != 0 || e.Reducir {
			nivel = 2
		}
	}
	for _, v := range h.validaciones {
		if v.TituloError != "" {
			return 3
		}
		if v.Tipo == "checkbox" || v.TituloAviso != "" || v.Aviso != "" ||
			(v.Tipo == "" || v.Tipo == "list") && v.Formula != "" {
			nivel = 2
		}
	}
	if nivel > 0 {
		return nivel
	}
	if slices.ContainsFunc(h.condiciones, func(r ReglaCond) bool {
		return r.Clase == "above" || r.Clase == "below" || r.Clase == "date"
	}) || slices.ContainsFunc(h.graficos, func(g Grafico) bool { return g.Trend != "" }) {
		return 2
	}
	return 0
}

// topePosicionAntes es el TopePosicion de las versiones que no saben leer la forma 4.
const topePosicionAntes = 2200

// lejos dice si un objeto está más allá de donde lo dejaría una versión anterior.
func lejos[N float32 | float64](x, y N) bool { return x > topePosicionAntes || y > topePosicionAntes }

// formaConocida dice si la marca de una hoja leída es de una forma que se sabe reescribir:
// ninguna, o un número hasta `model.FormaHoja`.
func formaConocida(crudo json.RawMessage) bool {
	if crudo == nil {
		return true
	}
	var v any
	if json.Unmarshal(crudo, &v) != nil {
		return false
	}
	n, ok := v.(float64)
	return ok && n <= model.FormaHoja
}
