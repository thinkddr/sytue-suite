// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !unix

package main

// cambiarUmask no hace nada donde no hay umask: la herramienta es para el Mac, y aquí
// solo tiene que compilar.
func cambiarUmask(int) int { return 0 }
