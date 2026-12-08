// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/merge"
)

// El renombrado usa el mismo motor que la fusión, así que hereda su contrato: el
// DSN de cada base se deriva del de Sytue ID cambiando SOLO el nombre de la base.
// Si eso se rompiera, el renombrado escribiría en la base equivocada en vez de
// fallar, que es el peor modo posible.
func TestRenameOrgUsaElMismoContratoDeDSNQueLaFusion(t *testing.T) {
	// Se comprueba a través del paquete merge para que un cambio allí rompa aquí
	// también: son la misma operación sobre las mismas filas.
	if !strings.Contains(strings.Join(merge.Services, ","), "mail") {
		t.Fatal("el renombrado no recorrería la base de correo")
	}
	// Y el destino nunca se construye a mano: si el DSN no es una URL, falla en
	// vez de adivinar.
	if _, err := merge.DSNForDatabase("host=localhost dbname=id", "mail"); err == nil {
		t.Error("un DSN key=value debería rechazarse, no adivinarse")
	}
}

// D2: si el renombrado no se puede hacer, la CLI lo dice entero y deja claro que el
// nombre nuevo sigue libre, que es lo que el operador necesita saber para decidir.
//
// VISTO EN ROJO (2026-12-07): con el motivo fijo, un servicio sin comprobar salía
// como «hay datos que esta versión no sabe mover»; y sin el Texto del informe, la
// línea de Matrix no aparecía.
func TestRenameNoSoportadoDiceQueNoSeHaReservadoNada(t *testing.T) {
	bloqueado := (&renameNoSoportado{to: "nueva", informe: merge.Informe{
		Blockers: []merge.Bloqueo{{Org: "source", Service: "rooms", Product: "mail", Kind: merge.TipoMatrix, People: 1, Rows: 1, Tables: []string{"matrix_storage_rooms"}}},
	}}).Error()
	for _, want := range []string{"no soportado: hay datos que esta versión no sabe mover", `no se ha reservado "nueva"`, "Matrix de Rooms", "matrix_storage_rooms"} {
		if !strings.Contains(bloqueado, want) {
			t.Errorf("falta %q en %q", want, bloqueado)
		}
	}
	sinMirar := (&renameNoSoportado{to: "nueva", informe: merge.Informe{
		Problems: []merge.Problema{{Service: "hub", Kind: "sin_conexion", Detail: "connection refused"}},
	}}).Error()
	if !strings.Contains(sinMirar, "no se ha podido comprobar cada servicio") || !strings.Contains(sinMirar, "hub: sin conexión") {
		t.Errorf("servicio sin comprobar: %q", sinMirar)
	}
}
