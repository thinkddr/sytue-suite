// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestInicioSabeLoQueLlevaDentro: lo que la principal de Sytue One recibe para su
// rejilla son las claves de las secciones, en su orden.
func TestInicioSabeLoQueLlevaDentro(t *testing.T) {
	got := productosDe([]conjunto.Seccion{{Producto: "docs", Marca: iconos.Docs}, {Producto: "bases", Marca: iconos.Bases}})
	if !slices.Equal(got, []string{"docs", "bases"}) {
		t.Errorf("productosDe = %v; quiero [docs bases]", got)
	}
}
