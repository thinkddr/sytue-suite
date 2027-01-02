// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package storage

import (
	"slices"
	"testing"
)

// La lista de los productos que siguen en Matrix (ADR 0091) es parte del catálogo,
// sin repetidos, y solo tiene Mail y Rooms. Es la que usa Rooms para no abrir
// Matrix a los demás: un producto que se colara aquí volvería a meter a alguien en
// Matrix, y uno que no fuera del catálogo no tendría sentido.
//
// VISTO EN ROJO (2026-12-06): «"foo" está en matrix-products.txt y no en el
// catálogo (products.txt)» y «ProductosConMatrix() = [mail rooms drive]; quiero
// [mail rooms]».
func TestProductosConMatrixSonDelCatalogo(t *testing.T) {
	t.Parallel()
	lista := ProductosConMatrix()
	vistos := map[string]bool{}
	for _, product := range lista {
		if !Product(product) {
			t.Errorf("%q está en matrix-products.txt y no en el catálogo (products.txt)", product)
		}
		if vistos[product] {
			t.Errorf("%q está repetido en matrix-products.txt", product)
		}
		vistos[product] = true
	}
	if !slices.Equal(lista, []string{"mail", "rooms"}) {
		t.Fatalf("ProductosConMatrix() = %v; quiero [mail rooms]", lista)
	}
	lista[0] = "drive"
	if got := ProductosConMatrix(); got[0] != "mail" {
		t.Fatalf("ProductosConMatrix() no devuelve una copia: %v", got)
	}
	for _, product := range []string{"mail", "rooms"} {
		if !ProductoConMatrix(product) {
			t.Errorf("ProductoConMatrix(%q) = false; sigue en Matrix", product)
		}
	}
	for _, product := range []string{"foo", "drive", "hub", ""} {
		if ProductoConMatrix(product) {
			t.Errorf("ProductoConMatrix(%q) = true; no sigue en Matrix", product)
		}
	}
}
