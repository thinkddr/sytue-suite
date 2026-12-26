// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build android || ios || (!linux && !darwin && !windows)

package ortografia

// Hay dice si el sistema puede revisar alguno de esos idiomas: aquí, no.
func Hay([]string) bool { return false }

func delSistema(string) diccionario { return nil }
