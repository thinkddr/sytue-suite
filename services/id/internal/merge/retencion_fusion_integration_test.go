// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// La fusión no borra lo muerto que una retención legal manda conservar
// (pg.BlockLegalHold, TipoRetencion).
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.
package merge

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
)

// Con una retención legal en Notes sobre «alice» en el origen, sus capturas
// muertas bloquean en la inspección como BlockLegalHold, antes de pedir la firma
// de nadie; las de «bea», sin retención, siguen siendo muertas y purgables. Y si la
// retención llega después de inspeccionar, la purga vuelve a mirarla y no borra
// nada de nadie. Una retención de toda la organización alcanza a las dos. La del
// destino no cuenta: allí no se purga nada.
func TestLaFusionNoBorraLoMuertoRetenido(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	const tabla = "notes_private_storage_snapshot"
	sembrarCapturaSoltada(t, admin, origen, "alice")
	sembrarCapturaSoltada(t, admin, origen, "bea")
	retener := func(tenant string, subject any) {
		t.Helper()
		if _, err := admin.Exec(ctx, `INSERT INTO legal_holds(tenant,subject,created_by) VALUES($1,$2,'quien-retiene')`, tenant, subject); err != nil {
			t.Fatal(err)
		}
	}
	// Una retención del destino sobre las dos no cambia nada.
	retener(destino, nil)
	antes := inspeccionar(t, h)
	if len(antes.Blockers) != 0 {
		t.Fatalf("sin retenciones en el origen, lo muerto bloqueó: %+v", antes.Blockers)
	}

	retener(origen, "alice")
	insp := inspeccionar(t, h)
	i := slices.IndexFunc(insp.Blockers, func(b pg.ScopeBoundBlocker) bool { return b.Reason == pg.BlockLegalHold })
	if i < 0 || len(insp.Blockers) != 1 {
		t.Fatalf("lo retenido no bloquea: %+v", insp.Blockers)
	}
	if b := insp.Blockers[i]; b.Table != tabla || b.Org != "source" || b.Rows != 2 || !slices.Equal(b.Subjects, []string{"alice"}) {
		t.Fatalf("el bloqueo de lo retenido: %+v", b)
	}
	if src := muertaDe(t, insp, tabla, "source"); !slices.Equal(src.Subjects, []string{"bea"}) || src.Rows != 2 {
		t.Fatalf("lo muerto sin retener: %+v", src)
	}

	// La purga con la inspección de antes de la retención: no borra nada.
	cerrarAdmision(t, h)
	err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		_, err := pg.PurgeDeadScopeBound(ctx, tx, antes, origen, destino)
		return err
	})
	var bound *pg.ScopeBoundError
	if !errors.As(err, &bound) || len(bound.Blockers) != 1 || bound.Blockers[0].Reason != pg.BlockLegalHold || !slices.Equal(bound.Blockers[0].Subjects, []string{"alice"}) {
		t.Fatalf("la purga no vio la retención: %v", err)
	}
	for _, quien := range []string{"alice", "bea"} {
		if n := cuantasCapturas(t, admin, tabla, origen, quien); n != 2 {
			t.Fatalf("con una retención se borró lo de %s: quedan %d", quien, n)
		}
	}

	retener(origen, nil)
	toda := inspeccionar(t, h)
	if len(toda.Blockers) != 1 || toda.Blockers[0].Reason != pg.BlockLegalHold || len(toda.Blockers[0].Subjects) != 2 || len(toda.Dead) != 0 {
		t.Fatalf("la retención de toda la organización no alcanza a todas: %+v %+v", toda.Blockers, toda.Dead)
	}
}
