// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
)

// Lo que `id cancel-merge` hace con la admisión, contra las bases de la suite: un
// intento que la cerró y se cortó antes de mover nada la deja cerrada (PST03 al
// estrenar Matrix en el origen); merge.AdmisionCerradaPor lo ve, y
// merge.ReabrirAdmision la reabre en todas, sin mover ni borrar una fila. Repetirlo
// no cambia nada.
func TestCancelarReabreLaAdmisionQueDejoCerradaUnIntentoCortado(t *testing.T) {
	identity, services := mergeScopeSuiteFixture(t)
	ctx := t.Context()
	sourceID, targetID, job := uuid.NewString(), uuid.NewString(), uuid.NewString()
	if _, err := identity.Pool.Exec(ctx, `INSERT INTO organizations(id) VALUES($1),($2)`, sourceID, targetID); err != nil {
		t.Fatal(err)
	}
	if _, err := identity.Pool.Exec(ctx, `INSERT INTO org_merges(id) VALUES($1)`, job); err != nil {
		t.Fatal(err)
	}
	// El intento que se corta: cierra la admisión, pasa el preflight y el pod se
	// apaga antes de marcar el primer servicio.
	owner, err := merge.AcquireOwnership(ctx, identity.AppDSN, job)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := merge.PrepareOwnedAdmission(ctx, owner, "source", "target"); err != nil {
		t.Fatalf("el primer intento no llegó a cerrar la admisión: %v", err)
	}
	if err := owner.Close(context.WithoutCancel(ctx)); err != nil {
		t.Fatal(err)
	}
	estrenarMatrix := func(subject string) error {
		return services["rooms"].Pool.InTx(ctx, func(tx pgx.Tx) error {
			if err := pg.SetTenant(ctx, tx, "source"); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO matrix_storage_rooms(tenant,subject,product,room_id) VALUES('source',$1,'photos','!cancelada:fixture.invalid')`, subject)
			return err
		})
	}
	var cerrada *pgconn.PgError
	if err := estrenarMatrix("con-la-fusion-cortada"); !errors.As(err, &cerrada) || cerrada.Code != "PST03" {
		t.Fatalf("el intento cortado debía dejar la admisión cerrada: %v", err)
	}
	contar := func() int {
		var n int
		if err := services["mail"].PoolSinRLS(t).QueryRow(ctx, `SELECT count(*) FROM untouched_domain_rows`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	antes := contar()

	owner, err = merge.AcquireOwnership(ctx, identity.AppDSN, job)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = owner.Close(context.WithoutCancel(ctx)) }()
	cerradas, err := merge.AdmisionCerradaPor(ctx, owner, "source", "target")
	if err != nil || len(cerradas) == 0 {
		t.Fatalf("AdmisionCerradaPor no ve la admisión cerrada: %v %v", cerradas, err)
	}
	// `--dry` lee lo mismo sin el cerrojo, que es uno para todas las operaciones de
	// organización.
	if enSeco, err := merge.AdmisionCerradaSinCerrojo(ctx, identity.AppDSN, job, "source", "target"); err != nil || !slices.Equal(enSeco, cerradas) {
		t.Fatalf("en seco ve %v (%v); con el cerrojo, %v", enSeco, err, cerradas)
	}
	for vez := 1; vez <= 2; vez++ {
		if err := merge.ReabrirAdmision(ctx, owner, "source", "target"); err != nil {
			t.Fatalf("reabrir (vez %d): %v", vez, err)
		}
		if cerradas, err := merge.AdmisionCerradaPor(ctx, owner, "source", "target"); err != nil || len(cerradas) > 0 {
			t.Fatalf("tras reabrir (vez %d) sigue cerrada en %v (%v)", vez, cerradas, err)
		}
	}
	if err := estrenarMatrix("tras-cancelar"); err != nil {
		t.Fatalf("cancelada, el origen sigue sin poder estrenar Matrix: %v", err)
	}
	if despues := contar(); despues != antes {
		t.Fatalf("reabrir la admisión tocó datos: %d filas antes y %d después", antes, despues)
	}
}
