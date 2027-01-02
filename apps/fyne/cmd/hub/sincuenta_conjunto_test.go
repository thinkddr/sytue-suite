// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build conjunto

package main

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/local/prueba"
)

// TestRecienInstaladaAbreSinCuenta: Sytue One de las tiendas de Apple, recién instalado, abre
// sin cuenta el Hub y cada una de las apps que lleva dentro, y no abre ninguna conexión.
func TestRecienInstaladaAbreSinCuenta(t *testing.T) {
	prueba.ArrancarConjuntoSinCuenta(t, "hub", len(secciones), main)
}
