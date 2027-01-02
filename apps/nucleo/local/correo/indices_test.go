// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package correo

import (
	"strings"
	"testing"
)

// TestLoQueSeRepiteNoLeeElBuzonEntero: lo que corre solo cada tres segundos y lo que corre con cada
// cambio salen de un índice, sin leer las filas, que llevan el texto de cada mensaje.
//
// VISTO EN ROJO sin cada uno de los dos índices, y sin INDEXED BY (SQLite va por mensajes_uid).
func TestLoQueSeRepiteNoLeeElBuzonEntero(t *testing.T) {
	x, err := abrirIndice(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = x.cerrar() })
	plan := func(consulta string) string {
		filas, err := x.db.QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+consulta, make([]any, strings.Count(consulta, "?"))...)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = filas.Close() }()
		var pasos strings.Builder
		for filas.Next() {
			var a, b, c int
			var paso string
			if err := filas.Scan(&a, &b, &c, &paso); err != nil {
				t.Fatal(err)
			}
			pasos.WriteString(paso + "\n")
		}
		if err := filas.Err(); err != nil {
			t.Fatal(err)
		}
		return pasos.String()
	}
	for consulta, indice := range map[string]string{
		"SELECT id FROM mensajes WHERE " + dondeVencidos: "COVERING INDEX mensajes_pospuesto",
		contarCarpetas: "COVERING INDEX mensajes_cuentas",
	} {
		if p := plan(consulta); !strings.Contains(p, indice) {
			t.Errorf("%s\nno sale de %s:\n%s", consulta, indice, p)
		}
	}
}
