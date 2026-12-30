// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func TestLasDeSerieSeDibujan(t *testing.T) {
	formas, papeles := Lista()
	for _, nombre := range slices.Concat(formas, papeles) {
		d, hay := Serie(nombre)
		if !hay {
			t.Errorf("%s no está", nombre)
			continue
		}
		if err := (model.Punta{Dibujos: []model.Dibujo{d, {Serie: nombre}}}).Valida(); err != nil {
			t.Errorf("%s: %v", nombre, err)
		}
		tapa := 0.0
		for y := range d.Alto {
			for x := range d.Ancho {
				tapa += d.En(x, y)[3]
			}
		}
		if tapa /= float64(d.Ancho * d.Alto); tapa < 0.01 || tapa > 0.95 {
			t.Errorf("%s tapa %.3f: o no pinta o es un cuadrado", nombre, tapa)
		}
	}
	if _, hay := Serie("nada"); hay {
		t.Error("hay una que no existe")
	}
}
