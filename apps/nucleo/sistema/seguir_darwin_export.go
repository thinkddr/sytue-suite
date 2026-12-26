// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && cgo

package sistema

// Aparte de seguir_darwin.go porque cgo no admite definiciones de C en el preámbulo de un
// fichero que exporta.

import "C"

//export sytueAjustesCambiados
func sytueAjustesCambiados() { ajustesCambiados() }
