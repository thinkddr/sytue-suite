// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"os"
	"strings"
	"testing"
)

// guardaDelElemento devuelve, de una migración, la definición de
// drive_private_storage_item_guard: desde su CREATE hasta el `$$;` que la cierra,
// sin el «OR REPLACE».
func guardaDelElemento(t *testing.T, migracion string) string {
	t.Helper()
	fuente, err := os.ReadFile("../../db/migrations/" + migracion)
	if err != nil {
		t.Fatal(err)
	}
	texto := strings.ReplaceAll(string(fuente), "CREATE OR REPLACE FUNCTION", "CREATE FUNCTION")
	inicio := strings.Index(texto, "CREATE FUNCTION drive_private_storage_item_guard(")
	if inicio < 0 {
		t.Fatalf("%s no define la guarda del elemento", migracion)
	}
	fin := strings.Index(texto[inicio:], "\n$$;")
	if fin < 0 {
		t.Fatalf("%s: la guarda del elemento no se cierra", migracion)
	}
	return texto[inicio : inicio+fin]
}

// Bajar la 0054 tiene que dejar la valla EXACTAMENTE como la dejó la 0047: lo que
// no se capturó vuelve a cerrarse y nada más. Si la bajada se quedara con otra
// guarda, un despliegue que vuelve atrás abriría o cerraría algo que ninguna
// migración dice. Y la subida no puede ser la misma (no arreglaría nada).
// VISTO EN ROJO (2026-12-14): con la bajada sin la llamada a
// drive_private_compartido, y con la subida copiada en la bajada.
func TestLaBajadaDeLa0054DejaLaGuardaDeLa0047(t *testing.T) {
	de0047 := guardaDelElemento(t, "0047_valla_por_elemento.up.sql")
	bajada := guardaDelElemento(t, "0054_fase2_lo_no_capturado.down.sql")
	subida := guardaDelElemento(t, "0054_fase2_lo_no_capturado.up.sql")
	if bajada != de0047 {
		t.Errorf("la bajada de la 0054 no deja la guarda de la 0047:\n--- 0047\n%s\n--- bajada\n%s", de0047, bajada)
	}
	if subida == de0047 {
		t.Error("la subida de la 0054 no cambia la guarda")
	}
	// Y la subida solo exime lo que ya existe (r), nunca un alta ni un destino.
	if !strings.Contains(subida, "IF r IS NOT NULL") || !strings.Contains(subida, "drive_capturas_sin_compartido") {
		t.Error("la subida de la 0054 exime sin mirar el elemento o el apunte de la época")
	}
}
