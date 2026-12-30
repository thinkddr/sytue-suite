// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build js || ios

package sistema

// Registrar: en el navegador no hay descodificador del sistema, y en iOS no se registra
// todavía el que hay (avfoundation_darwin.go). El de Android está en mediacodec_android.go.
func Registrar() bool { return false }
