// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"path/filepath"
	"slices"
)

// ApuntarReciente añade un fichero del EQUIPO a los documentos recientes del sistema. Los
// de la nube no se apuntan: su nombre, que la suite cifra, quedaría en claro en el equipo.
func ApuntarReciente(ruta, tipoMIME string) error {
	if !filepath.IsAbs(ruta) {
		return ErrNoDisponible
	}
	return apuntarReciente(filepath.Clean(ruta), tipoMIME)
}

// Recientes son los de esta app, del más nuevo al más viejo; vacía donde el sistema no los
// devuelve.
func Recientes() []string {
	return slices.DeleteFunc(recientes(), func(r string) bool { return !filepath.IsAbs(r) })
}

// OlvidarRecientes vacía los de esta app.
func OlvidarRecientes() error { return olvidarRecientes() }
