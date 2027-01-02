// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestBuscarPorEtiquetaVaciaNoConsulta vigila dos cosas: una búsqueda vacía no
// llega a tocar la base (ni casa filas sin secuencia cuyo ref es ”) y la
// consulta busca tanto en etiqueta como en ref con plegar().
func TestBuscarPorEtiquetaVaciaNoConsulta(t *testing.T) {
	var s Store // pool nil: si intentara consultar entraría en pánico
	for _, vacia := range []string{"", "   ", "\t\n"} {
		if _, err := s.BuscarPorEtiqueta(context.Background(), "contacto", vacia); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("BuscarPorEtiqueta(%q) = %v, quiero ErrNoEncontrado", vacia, err)
		}
	}
	for _, trozo := range []string{
		"tenant = current_setting('app.tenant', true)",
		"plegar(etiqueta) = plegar($2)",
		"ref <> '' AND plegar(ref) = plegar($2)",
		"deleted_at IS NULL",
	} {
		if !strings.Contains(buscarPorEtiquetaSQL, trozo) {
			t.Errorf("falta %q en buscarPorEtiquetaSQL:\n%s", trozo, buscarPorEtiquetaSQL)
		}
	}
}
