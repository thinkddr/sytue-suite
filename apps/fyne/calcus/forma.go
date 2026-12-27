// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"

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

// forma es la que pide lo que lleva la hoja; 0, que no se escribe, si nada pide ninguna.
func (h hojaLibro) forma() int {
	nivel := 0
	for _, e := range h.estilos {
		if e.Superindice {
			return model.FormaHoja
		}
		if e.Giro != 0 || e.Sangria != 0 || e.Reducir {
			nivel = 2
		}
	}
	for _, v := range h.validaciones {
		if v.TituloError != "" {
			return model.FormaHoja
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
