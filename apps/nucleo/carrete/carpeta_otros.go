// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !windows && !linux && !(darwin && cgo && !conjunto)

package carrete

// carpetasGaleria es una: la de imágenes del perfil.
func carpetasGaleria() ([]string, error) {
	r, err := raiz()
	return []string{r}, err
}

// redMedida: sin cgo, o en un conjunto (carrete_apple.go), macOS e iOS no lo dicen.
func redMedida() bool { return false }
