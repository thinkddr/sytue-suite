// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !(ios && cgo)

package sistema

// zonaDelTelefono no hace falta en un escritorio: Go ya lee la del sistema.
func zonaDelTelefono() (nombre string, desfase int) { return "", 0 }
