// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
)

// baseLarga es una base con el nombre y la descripción que no caben en una línea.
const baseLarga = `{"id":"b8","name":"Seguimiento de candidaturas del proceso de selección de otoño 2026",` +
	`"description":"Una fila por persona candidata, con la fase del proceso, quién la entrevista y las notas de cada ronda",` +
	`"owner_sub":"u1","role":"editor","created_at":"2026-10-01T09:00:00Z","updated_at":"2026-10-05T09:00:00Z"}`

// TestCapturasEsteticas deja con SYTUE_CAPTURAS «Mis bases» vacía, la lista con dos y
// con descripciones (una, larga) y una base abierta en las ocho combinaciones de la
// auditoría del 2026-11-24 (ver `montaje.Capturar`).
func TestCapturasEsteticas(t *testing.T) {
	_, _, vacia := montar(t, map[string]string{"GET /bases": "[]"})
	montaje.Capturar(t, vacia, "bases-vacia", iconos.Bases)

	_, _, lista := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + basePedidos + "]"})
	montaje.Capturar(t, lista, "bases-lista", iconos.Bases)

	_, _, descritas := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + baseCafe + "," + baseLarga + "]"})
	montaje.Capturar(t, descritas, "bases-lista-descripciones", iconos.Bases)

	_, base := abrir(t, nuevoFalso(12))
	montaje.Capturar(t, base, "bases-base", iconos.Bases)
}
