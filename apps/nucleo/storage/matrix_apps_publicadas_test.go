// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package storage

import (
	"slices"
	"testing"
)

// Los productos que el servidor solo abre en Matrix por las apps nativas ya
// publicadas son del catálogo, sin repetidos, no están también en la lista de los
// que siguen en Matrix, y son exactamente los doce que la v4.0.26 abre en Matrix:
// todos menos pdf, que ninguna app publicada abre. ServidorAbreMatrix es la suma de
// las dos listas y nada más.
//
// La lista se vacía a mano en una versión posterior a la primera que publique la
// fase A en todas las tiendas: entonces este test se cambia en el mismo commit.
//
// VISTO EN ROJO (2026-12-06), al pasar a los doce: «ProductosConMatrixEnAppsPublicadas()
// = [drive docs sheets slides]; quiero [drive docs sheets slides calendar contacts
// notes erp bases cast hub photos]». Y antes, con el fichero vacío, «ProductosConMatrixEnAppsPublicadas()
// = []; quiero [drive docs sheets slides]»; con mail añadido, «"mail" está en
// matrix-apps-publicadas.txt y en matrix-products.txt: o sigue en Matrix o solo lo
// abren las apps publicadas».
func TestProductosConMatrixEnAppsPublicadas(t *testing.T) {
	t.Parallel()
	lista := ProductosConMatrixEnAppsPublicadas()
	vistos := map[string]bool{}
	for _, product := range lista {
		if !Product(product) {
			t.Errorf("%q está en matrix-apps-publicadas.txt y no en el catálogo (products.txt)", product)
		}
		if ProductoConMatrix(product) {
			t.Errorf("%q está en matrix-apps-publicadas.txt y en matrix-products.txt: o sigue en Matrix o solo lo abren las apps publicadas", product)
		}
		if vistos[product] {
			t.Errorf("%q está repetido en matrix-apps-publicadas.txt", product)
		}
		vistos[product] = true
	}
	quiero := []string{"drive", "docs", "sheets", "slides", "calendar", "contacts", "notes", "erp", "bases", "cast", "hub", "photos"}
	if !slices.Equal(lista, quiero) {
		t.Fatalf("ProductosConMatrixEnAppsPublicadas() = %v; quiero %v", lista, quiero)
	}
	lista[0] = "hub"
	if got := ProductosConMatrixEnAppsPublicadas(); got[0] != "drive" {
		t.Fatalf("ProductosConMatrixEnAppsPublicadas() no devuelve una copia: %v", got)
	}
	abiertos := append(ProductosConMatrix(), quiero...)
	for _, product := range Products() {
		if got := ServidorAbreMatrix(product); got != slices.Contains(abiertos, product) {
			t.Errorf("ServidorAbreMatrix(%q) = %v; el servidor abre %v", product, got, abiertos)
		}
	}
	for _, product := range []string{"foo", ""} {
		if ServidorAbreMatrix(product) || ProductoConMatrixEnAppsPublicadas(product) {
			t.Errorf("ServidorAbreMatrix(%q) = true; no es del catálogo", product)
		}
	}
}
