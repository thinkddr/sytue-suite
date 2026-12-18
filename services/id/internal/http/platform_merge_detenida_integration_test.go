// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// D2, segunda revisión: una fusión que falla a mitad, con servicios ya movidos, no
// reabre la admisión. Antes la reabría, y en el hueco hasta reanudar alguien podía
// estrenar Matrix (o congelar una fuente) en un servicio todavía sin mover: eso
// bloquea para siempre, así que la reanudación ya no terminaba nunca y la
// organización se quedaba con los datos en el destino y la identidad en el origen.
//
// Y lo mismo al reanudar: si el preflight de la reanudación encuentra algo, tampoco
// la reabre, porque los servicios del primer intento ya están movidos.
//
// VISTO EN ROJO (2026-12-07): con Abort en vez de Detener, la fila de Matrix del
// origen entraba en el hueco tras el primer fallo (el mensaje entonces era «the gap
// admitted source ciphertext»).
func TestFusionQueYaHaMovidoNoReabreLaAdmisionAlFallar(t *testing.T) {
	identity, services := mergeScopeSuiteFixture(t)
	ctx := t.Context()
	sourceID, targetID, job := uuid.NewString(), uuid.NewString(), uuid.NewString()
	if _, err := identity.Pool.Exec(ctx, `INSERT INTO organizations(id) VALUES($1),($2)`, sourceID, targetID); err != nil {
		t.Fatal(err)
	}
	if _, err := identity.Pool.Exec(ctx, `INSERT INTO org_merges(id) VALUES($1)`, job); err != nil {
		t.Fatal(err)
	}
	// El Hub (séptimo) falla al mover: los seis anteriores, Rooms incluido, ya están
	// confirmados en el destino.
	hub := services["hub"].PoolSinRLS(t)
	if _, err := hub.Exec(ctx, `CREATE FUNCTION fallar_al_mover() RETURNS trigger LANGUAGE plpgsql AS $$
	    BEGIN RAISE EXCEPTION 'el hub falla a propósito'; END $$;
	    CREATE TRIGGER fallar_al_mover BEFORE UPDATE ON untouched_domain_rows FOR EACH ROW EXECUTE FUNCTION fallar_al_mover()`); err != nil {
		t.Fatal(err)
	}
	server := &Server{cfg: Config{DatabaseDSN: identity.AppDSN}, store: store.New(identity.Pool), log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	primero := server.executeMerge(ctx, job, "source", "target", sourceID, targetID)
	if primero == nil {
		t.Fatal("el Hub debía hacer fallar la fusión")
	}
	var movidos int
	if err := services["mail"].PoolSinRLS(t).QueryRow(ctx, `SELECT count(*) FROM untouched_domain_rows WHERE tenant='target'`).Scan(&movidos); err != nil || movidos != 2 {
		t.Fatalf("el correo debía estar ya en el destino: %d %v", movidos, err)
	}
	estrenarMatrix := func(subject string) error {
		return services["rooms"].Pool.InTx(ctx, func(tx pgx.Tx) error {
			if err := pg.SetTenant(ctx, tx, "source"); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO matrix_storage_rooms(tenant,subject,product,room_id) VALUES('source',$1,'photos','!hueco:fixture.invalid')`, subject)
			return err
		})
	}
	var cerrada *pgconn.PgError
	if err := estrenarMatrix("en-el-hueco"); !errors.As(err, &cerrada) || cerrada.Code != "PST03" {
		t.Fatalf("el hueco dejó estrenar Matrix en el origen: %v", err)
	}
	// Y el error que queda en org_merges lo dice: hay que reanudarla.
	if !errors.Is(primero, merge.ErrFusionDetenida) {
		t.Fatalf("el fallo a mitad no dice que la fusión queda detenida: %v", primero)
	}

	// La reanudación encuentra un choque en el Hub antes de mover nada: tampoco
	// reabre, porque el primer intento ya movió seis servicios.
	if _, err := hub.Exec(ctx, `CREATE TABLE ajustes_unicos(tenant text PRIMARY KEY);
	    ALTER TABLE ajustes_unicos ENABLE ROW LEVEL SECURITY;
	    ALTER TABLE ajustes_unicos FORCE ROW LEVEL SECURITY;
	    CREATE POLICY ajustes_unicos_merge ON ajustes_unicos USING(current_setting('app.merge',true)='on') WITH CHECK(current_setting('app.merge',true)='on');
	    INSERT INTO ajustes_unicos VALUES('source'),('target')`); err != nil {
		t.Fatal(err)
	}
	err := server.executeMerge(ctx, job, "source", "target", sourceID, targetID)
	var informe *merge.PreflightError
	if !errors.As(err, &informe) || !errors.Is(err, merge.ErrFusionDetenida) {
		t.Fatalf("la reanudación con choque debía parar en el preflight y seguir detenida: %v", err)
	}
	if err := estrenarMatrix("al-reanudar"); !errors.As(err, &cerrada) || cerrada.Code != "PST03" {
		t.Fatalf("la reanudación fallida reabrió la admisión: %v", err)
	}
}
