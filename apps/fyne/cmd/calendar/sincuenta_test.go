// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !conjunto

package main

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/local/prueba"
)

// TestRecienInstaladaAbreSinCuenta corre el main de verdad en el driver de pruebas de Fyne,
// recién instalado: abre entera sin cuenta y no abre ninguna conexión (ADR 0116).
func TestRecienInstaladaAbreSinCuenta(t *testing.T) { prueba.ArrancarSinCuenta(t, "calendar", main) }
