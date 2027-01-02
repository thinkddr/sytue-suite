// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes_test

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/notes"
)

// El contrato de Notepads (TestContratoDeNotas) corre también sobre la base SQLite de
// Sytue Office, abierta como la abre `local/apps/notes`: local/cuadernos importa notes,
// así que el puerto se pone desde aquí, fuera del paquete.
func init() {
	notes.PonerPuertoDeNotas("en SQLite", func(t *testing.T) *notes.Repository {
		repo, err := cuadernos.AbrirRepositorio(t.Context(), t.TempDir(), "instalacion-1", cuadernos.Opciones{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(repo.Close)
		return repo
	})
}
