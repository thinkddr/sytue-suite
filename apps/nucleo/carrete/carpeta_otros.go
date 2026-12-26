// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !windows && !linux && !(darwin && cgo)

package carrete

// carpetasGaleria es una: la de imágenes del perfil.
func carpetasGaleria() ([]string, error) {
	r, err := raiz()
	return []string{r}, err
}

// redMedida: sin cgo, macOS no lo dice.
func redMedida() bool { return false }
