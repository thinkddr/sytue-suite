// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package merge

import (
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
)

// Lo que el Hub vuelve a crear en el origen después de haberse movido —la fila de
// estado de quien recibe un aviso— no es un resto mientras siga vacía: no sale en
// la verificación, no dispara el barrido y no para la fusión. Con historia de
// soltar sí sale, porque eso es de alguien.
func TestLoVacioQueRenaceEnElHubNoEsUnResto(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	estadoDelHub(t, admin, origen, "alicia")
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("la primera pasada del Hub falló: %v", err)
	}

	// El aviso siguiente la vuelve a crear en el origen, vacía.
	estadoDelHub(t, admin, origen, "alicia")
	if restos, err := LeftoversIn(ctx, h.Pool, "hub", origen); err != nil || len(restos) != 0 {
		t.Fatalf("la fila vacía que renace sale como resto: %v %v", restos, err)
	}

	// La de otra persona, con historia de soltar, sí es un resto.
	estadoDelHub(t, admin, origen, "bruno", uuid.New())
	restos, err := LeftoversIn(ctx, h.Pool, "hub", origen)
	if err != nil || len(restos) != 1 || restos[0].Table != "hub_private_storage_states" || restos[0].Rows != 1 {
		t.Fatalf("la fila con historia tiene que salir, sola: %v %v", restos, err)
	}
}
