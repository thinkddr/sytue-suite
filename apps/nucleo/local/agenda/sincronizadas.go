// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package agenda

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Sincronizadas son los calendarios o las libretas de aquí (por su id) que son la copia de
// los de una cuenta, según los estados que dejaron los [Sincronizador] en la carpeta dir. Es
// para quien los lee desde fuera, con la app cerrada (`local/subir`): lo que ya vive en otra
// cuenta no es solo de este equipo. Lo que no se deja leer no cuenta; sin carpeta, ninguna.
func Sincronizadas(dir string) map[string]bool {
	out := map[string]bool{}
	ficheros, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, f := range ficheros {
		raw, err := os.ReadFile(f) //nolint:gosec // G304: los de la carpeta de la app
		if err != nil {
			continue
		}
		var e estado
		if json.Unmarshal(raw, &e) != nil {
			continue
		}
		for _, c := range e.Colecciones {
			if c != nil && c.Local != "" {
				out[c.Local] = true
			}
		}
	}
	return out
}
