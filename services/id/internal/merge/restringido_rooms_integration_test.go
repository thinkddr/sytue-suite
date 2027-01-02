// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package merge

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	roomsdb "git.sytue.eu/sytue/one/services/rooms/db"
)

// Rooms tiene tres políticas RESTRICTIVE que escondían filas a la fusión (0068,
// 0072 y 0074). Con su migración 0090 el inventario las juzga y no la deja sin
// contrato; y lo que el juicio da por bueno es verdad: los consentimientos con
// consumidor o con propósito del origen ya no se quedan atrás.
func TestRoomsSinRestrictivasQueEscondanFilasALaFusion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, roomsdb.Migrations, roomsdb.MigrationsDir)
	pgtest.ExigirPoliticaDeFusion(t, h)
	ctx := t.Context()
	inv, err := pg.ConsultaInventarioDeFusion(ctx, h.Pool)
	if err != nil || len(inv.Restrictivas) != 0 {
		t.Fatalf("Restrictivas = %v, err = %v", inv.Restrictivas, err)
	}

	if err := h.PoolSinRLS(t).InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.matrix_resource_session_contract','1',true)`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO matrix_native_consents(tenant,state_hash,subject,challenge,product,native_consumer,expires_at)
		    VALUES($1,'con-consumidor','alicia',repeat('A',43),'drive','mail',now()+interval '2 minutes')`, origen)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO matrix_native_consents(tenant,state_hash,subject,challenge,product,purpose,resource_client_id,expires_at)
		    VALUES($1,'con-proposito','alicia',repeat('B',43),'drive','resources:drive','sytue-desktop',now()+interval '2 minutes')`, origen)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatal(err)
	}
	var quedan int
	if err := h.PoolSinRLS(t).QueryRow(ctx, `SELECT count(*) FROM matrix_native_consents WHERE tenant=$1`, origen).Scan(&quedan); err != nil || quedan != 0 {
		t.Fatalf("quedan %d consentimientos en el origen (%v): el gancho no los veía", quedan, err)
	}
}

// Una publicación de almacenamiento del origen bloquea la fusión antes de tocar
// nada. Antes la política de la tabla no dejaba leerla al ensayo, la fusión pasaba
// y la publicación se quedaba en la organización retirada.
func TestRoomsPublicacionDelOrigenBloquea(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, roomsdb.Migrations, roomsdb.MigrationsDir)
	ctx := t.Context()
	if err := h.PoolSinRLS(t).InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.matrix_publication_contract','1',true),set_config('app.tenant',$1,true),
		    set_config('app.matrix_authority_owner','alicia',true),set_config('app.matrix_authority_product','drive',true)`, origen); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO matrix_storage_publications(tenant,subject,product,id,namespace,origin_kind,matrix_user_id,device_id,room_id,transaction_id,cipher_sha256,authority_generation,status,event_id)
		    VALUES($1,'alicia','drive',gen_random_uuid(),'storage:drive','legacy','@alicia:fixture.invalid','','!sala:fixture.invalid','t1',repeat('a',64),0,'sending','$evento')`, origen)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveService(ctx, h.Pool, origen, destino); !errors.Is(err, pg.ErrScopeBoundMerge) {
		t.Fatalf("la publicación del origen no bloquea: %v", err)
	}
}
