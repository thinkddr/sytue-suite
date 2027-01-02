// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package visores

import (
	"fmt"
	"image/color"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Valor es una de las cifras con las que se dice un color: su letra, cuánto y en qué.
type Valor struct {
	Letra  string  `json:"letra"`
	Cuanto float64 `json:"cuanto"`
	Unidad string  `json:"unidad,omitempty"`
}

// Valores dice un color de esa manera (`modelo` de una [model.Muestra]). La web dice lo mismo en
// `editor/valores.ts`.
func Valores(modelo int, c color.NRGBA) []Valor {
	tantos := func(letras string, v []float64) []Valor {
		sale := make([]Valor, len(v))
		for i := range v {
			sale[i] = Valor{letras[i : i+1], 100 * v[i], "%"}
		}
		return sale
	}
	switch modelo {
	case model.EnTantos:
		return tantos("RGB", render.EnEspacio(model.EspacioRGB, c))
	case model.EnTSL:
		h, s, l := render.EnTSL(c)
		return append([]Valor{{"H", h, "°"}}, tantos("SL", []float64{s, l})...)
	case model.EnLab:
		v := render.EnEspacio(model.EspacioLab, c)
		// El cero de los dos ejes está a la mitad de una escala de ocho bits.
		return []Valor{{"L", 100 * v[0], ""}, {"a", 255*v[1] - 128, ""}, {"b", 255*v[2] - 128, ""}}
	case model.EnCMYK:
		return tantos("CMYK", render.EnEspacio(model.EspacioCMYK, c))
	case model.EnGris:
		return tantos("L", render.EnEspacio(model.EspacioGris, c))
	case model.EnTinta:
		suma := 0.0
		for _, v := range render.EnEspacio(model.EspacioCMYK, c) {
			suma += 100 * v
		}
		return []Valor{{"CMYK", suma, "%"}}
	case model.EnHexadecimal:
		return []Valor{{fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B), 0, ""}}
	}
	return []Valor{{"R", float64(c.R), ""}, {"G", float64(c.G), ""}, {"B", float64(c.B), ""}}
}
