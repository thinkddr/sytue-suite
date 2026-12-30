// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package historia

import (
	"encoding/json"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Las capturas no son momentos: volver atrás no las quita.

// maxBytesDeCapturas es lo que ocupan entre todas: con el historial y la receta tienen que caber en lo que
// admite el servicio de una vez.
const maxBytesDeCapturas = 512 << 10

// CabeCaptura dice si se puede hacer otra.
func (h Historial) CabeCaptura() bool {
	if len(h.Capturas) >= model.MaxCapturas {
		return false
	}
	capturas, _ := json.Marshal(h.Capturas)
	pasos, _ := json.Marshal(h.Receta.Pasos)
	return len(capturas)+len(pasos) <= maxBytesDeCapturas
}

// ConCaptura guarda la edición como está. Dos hechas a la vez se llevan un milisegundo, que es lo que las
// distingue.
func (h Historial) ConCaptura(nombre string, cuando int64) Historial {
	if !h.CabeCaptura() {
		return h
	}
	for h.Captura(cuando) != nil {
		cuando++
	}
	h.Capturas = append(slices.Clone(h.Capturas), model.Captura{Nombre: nombre, Cuando: cuando, Pasos: h.Receta.Pasos})
	return h
}

// Captura es la de ese momento, o nil.
func (h Historial) Captura(cuando int64) *model.Captura {
	for _, c := range h.Capturas {
		if c.Cuando == cuando {
			return &c
		}
	}
	return nil
}

// SinCaptura la quita.
func (h Historial) SinCaptura(cuando int64) Historial {
	h.Capturas = slices.DeleteFunc(slices.Clone(h.Capturas), func(c model.Captura) bool { return c.Cuando == cuando })
	return h
}

// Restaurada deja la foto como en la captura. Es un cambio más, que se llama como ella: `rotulo`.
func (h Historial) Restaurada(c model.Captura, rotulo string, cuando int64) Historial {
	r := h.Receta
	r.Pasos = slices.Clip(c.Pasos)
	antes := h.ahora
	if h = h.Con(r, "", cuando); h.ahora != antes {
		h.momentos[h.sitio(h.ahora)].Captura = rotulo
	}
	return h
}
