// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/cast/model"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
)

// Un bloqueo que se llevó la bóveda sigue vallado —borrarlo, cambiarlo o volver a
// insertarlo da PST01—, y uno nuevo de la misma persona entra (D8). La guarda
// reconoce el retenido por el mismo identificador que la captura:
// cast_private_block_id en SQL es compositeID de apps/nucleo/cast/model, también
// con nombres de varios bytes y con los dos puntos del separador dentro.
//
// VISTO EN ROJO (2026-12-07): sin cast_private_block_id (0017) la paridad no se
// podía ni preguntar; con la guarda sin mirar la instantánea, borrar el bloqueo
// retenido pasaba.
func TestPrivateCastRetainedBlockStaysFencedAndMatchesItsID(t *testing.T) {
	f := newPrivateCastFixture(t)
	comoSuperusuario(f.ctx, t, f.h, `INSERT INTO person_blocks(blocker_sub,blocked_sub)VALUES('alice','carol')`)
	f.freeze(t)
	admin, err := pgx.Connect(f.ctx, f.h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(f.ctx)

	var capturado string
	if err := admin.QueryRow(f.ctx, `SELECT id FROM cast_private_storage_snapshot WHERE tenant='t1' AND owner_sub='alice' AND kind='person_block'`).Scan(&capturado); err != nil {
		t.Fatal("the retained block was not captured", err)
	}
	for _, par := range [][2]string{{"alice", "carol"}, {"ñandú", "漢字é"}, {"a:1", "b"}, {"1:a", "1:b"}, {"x", "1:y"}} {
		raw, _ := json.Marshal(map[string]string{"blocker_sub": par[0], "blocked_sub": par[1]})
		row, err := model.RetainedRow("person_block", raw)
		if err != nil {
			t.Fatal(err)
		}
		var sqlID string
		if err := admin.QueryRow(f.ctx, `SELECT cast_private_block_id($1,$2)`, par[0], par[1]).Scan(&sqlID); err != nil {
			t.Fatal(err)
		}
		if sqlID != row.ID {
			t.Fatalf("block id of %q differs: SQL %s, Go %s", par, sqlID, row.ID)
		}
		if par[0] == "alice" && sqlID != capturado {
			t.Fatalf("block id %s is not the captured %s", sqlID, capturado)
		}
	}

	escribir := func(query string) error {
		return f.h.PoolSinRLS(t).InTx(f.ctx, func(tx pgx.Tx) error { _, err := tx.Exec(f.ctx, query); return err })
	}
	for _, query := range []string{
		`DELETE FROM person_blocks WHERE blocker_sub='alice' AND blocked_sub='carol'`,
		`UPDATE person_blocks SET blocked_name='Carol' WHERE blocker_sub='alice' AND blocked_sub='carol'`,
		`INSERT INTO person_blocks(blocker_sub,blocked_sub)VALUES('alice','carol') ON CONFLICT DO NOTHING`,
	} {
		if err := escribir(query); !privateCastBlocked(err) {
			t.Fatal("retained block escaped the fence", query, err)
		}
	}
	for _, query := range []string{
		`INSERT INTO person_blocks(blocker_sub,blocked_sub)VALUES('alice','dave')`,
		`DELETE FROM person_blocks WHERE blocker_sub='alice' AND blocked_sub='dave'`,
	} {
		if err := escribir(query); err != nil {
			t.Fatal("a block the vault never took was fenced", query, err)
		}
	}
}

// Una denuncia de la persona congelada sobre un vídeo ajeno se captura como
// 'external_report', no como 'report' (castPrivateInventorySQL). Si la guarda solo
// mirara 'report', una así retenida dejaría de estar vallada. El comienzo hoy no
// las admite (cast_private_unmodeled), así que se retiene a mano. Una denuncia
// nueva de la misma persona entra.
//
// VISTO EN ROJO (2026-12-07): mirando solo el kind 'report', cambiar la denuncia
// retenida pasaba; y con la guarda de 0013 la denuncia nueva daba PST01.
func TestPrivateCastRetainedExternalReportStaysFenced(t *testing.T) {
	st, h := montarConHarness(t)
	ctx := ctxCorto(t)
	deBob := listo(ctx, t, st, "t1", "bob", domain.VisibilityOrg, domain.StatusReady)
	var denuncia uuid.UUID
	conn, err := pgx.Connect(ctx, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if err := conn.QueryRow(ctx, `
		INSERT INTO reports(tenant,kind,video_id,target_id,reason,reporter_sub,reporter_key)
		VALUES('t1','video',$1,$2,'spam','alice','clave-alice') RETURNING id`, deBob.ID, deBob.ID.String()).Scan(&denuncia); err != nil {
		t.Fatal(err)
	}
	// Alicia, retenida en t2 con esa denuncia en su instantánea: en una transacción,
	// porque la instantánea solo admite filas con el estado en 'building'.
	if err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		epoch := uuid.New()
		if _, err := tx.Exec(ctx, `INSERT INTO cast_private_storage_states(tenant,owner_sub,mode,epoch,started_at)VALUES('t2','alice','building',$1,now())`, epoch); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO cast_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload,size_bytes,sha256)
			SELECT 't2','alice',$1,'external_report',r.id::text,p,octet_length(p),encode(digest(p,'sha256'),'hex')
			  FROM reports r CROSS JOIN LATERAL (SELECT convert_to(to_jsonb(r)::text,'UTF8')) x(p) WHERE r.id=$2`, epoch, denuncia); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE cast_private_storage_states SET mode='frozen',source_rows=1 WHERE tenant='t2' AND owner_sub='alice'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	escribir := func(query string, args ...any) error {
		return h.PoolSinRLS(t).InTx(ctx, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, query, args...); return err })
	}
	if err := escribir(`UPDATE reports SET details='otra cosa' WHERE id=$1`, denuncia); !privateCastBlocked(err) {
		t.Fatal("retained external report escaped the fence", err)
	}
	if err := escribir(`
		INSERT INTO reports(tenant,kind,video_id,target_id,reason,reporter_sub,reporter_key)
		VALUES('t1','person',$1,'bob','harassment','alice','clave-alice')`, deBob.ID); err != nil {
		t.Fatal("a report the vault never took was fenced", err)
	}
}
