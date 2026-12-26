// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !(darwin && !ios && tienda)

package escritorio

// arrancadaAlEntrar: aquí la entrada de inicio es de la suite, y lleva [ArgBandeja].
func arrancadaAlEntrar() bool { return false }
