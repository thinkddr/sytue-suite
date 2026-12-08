// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"errors"
	"fmt"
	"testing"
)

// El error lleva todos los bloqueos y sigue siendo ErrScopeBoundMerge, también
// envuelto: MoveService y el preflight lo devuelven tal cual o con el servicio
// delante, y quien lo comprueba usa errors.Is. Cada tabla sale una vez aunque
// bloquee en las dos organizaciones o en varios productos.
//
// VISTO EN ROJO (2026-12-07): sin el método Is, errors.Is daba falso; y sin quitar
// repetidos, «pq_vaults» salía dos veces en el texto.
func TestScopeBoundErrorListaCadaTablaUnaVezYSigueSiendoElCentinela(t *testing.T) {
	err := &ScopeBoundError{Blockers: []ScopeBoundBlocker{
		{Table: "pq_vaults", Org: "source", Reason: BlockScopeBound, Product: "notes"},
		{Table: "pq_vaults", Org: "target", Reason: BlockScopeBound, Product: "mail"},
		{Table: "notes_private_storage_snapshot", Org: "source", Reason: BlockCapture},
	}}
	const want = "pg: scope-bound storage blocks organization merge: pq_vaults, notes_private_storage_snapshot"
	if err.Error() != want {
		t.Fatalf("texto\n  got:  %s\n  want: %s", err.Error(), want)
	}
	if !errors.Is(fmt.Errorf("drive: %w", err), ErrScopeBoundMerge) {
		t.Fatal("el informe dejó de ser ErrScopeBoundMerge")
	}
}
