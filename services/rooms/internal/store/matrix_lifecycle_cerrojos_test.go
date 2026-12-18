// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"slices"
	"testing"
)

// filasQueChocan es la tabla de cerrojos de fila de PostgreSQL que chocan entre
// sí («Conflicting Row-Level Locks», en Explicit Locking). Un UPDATE que no toca
// columnas de clave toma FOR NO KEY UPDATE; un DELETE, FOR UPDATE. Sin cerrojo
// ("") no choca con nada.
func filasQueChocan(a, b string) bool {
	chocan := map[string][]string{
		"FOR KEY SHARE":     {"FOR UPDATE"},
		"FOR SHARE":         {"FOR NO KEY UPDATE", "FOR UPDATE"},
		"FOR NO KEY UPDATE": {"FOR SHARE", "FOR NO KEY UPDATE", "FOR UPDATE"},
		"FOR UPDATE":        {"FOR KEY SHARE", "FOR SHARE", "FOR NO KEY UPDATE", "FOR UPDATE"},
	}
	return slices.Contains(chocan[a], b)
}

// Los dos cerrojos de fila del espejo cumplen a la vez R2 y el despliegue
// gradual: la llamada del ciclo a Synapse no frena a la puerta ni a la marca de
// una orden más nueva, y sí a las réplicas anteriores a R2, que aplicaban una
// orden entera con FOR UPDATE; y la puerta, la marca y la confirmación siguen
// excluyéndose entre sí y con esas réplicas.
//
// VISTO EN ROJO (2026-12-13): con filaParaLlamar = "FOR UPDATE", «la puerta
// espera la llamada a Synapse» y «una orden más nueva no se marca hasta que
// termina la llamada a Synapse»; con filaParaLlamar = "" (la llamada sin la fila,
// como en el primer arreglo de R2), «una réplica anterior a R2 llama a la vez»;
// con filaParaEscribir = "FOR SHARE", «dos puertas o una puerta y una marca no
// se excluyen».
func TestCerrojosDelEspejo(t *testing.T) {
	const replicaAnterior = "FOR UPDATE"        // la orden entera y la puerta, antes de R2
	const updateDeLaMarca = "FOR NO KEY UPDATE" // el UPDATE de status, version y applied
	if filasQueChocan(filaParaEscribir, filaParaLlamar) {
		t.Error("la puerta espera la llamada a Synapse")
	}
	if filasQueChocan(updateDeLaMarca, filaParaLlamar) {
		t.Error("una orden más nueva no se marca hasta que termina la llamada a Synapse")
	}
	if !filasQueChocan(replicaAnterior, filaParaLlamar) {
		t.Error("una réplica anterior a R2 llama a la vez")
	}
	if !filasQueChocan(filaParaEscribir, filaParaEscribir) || !filasQueChocan(filaParaEscribir, updateDeLaMarca) {
		t.Error("dos puertas o una puerta y una marca no se excluyen")
	}
	if !filasQueChocan(filaParaEscribir, replicaAnterior) {
		t.Error("la puerta no espera a una réplica anterior a R2")
	}
}
