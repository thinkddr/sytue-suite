// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package merge

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	castdb "git.sytue.eu/sytue/one/services/cast/db"
	drivedb "git.sytue.eu/sytue/one/services/drive/db"
)

// Quien tiene la fuente de Drive o la de Cast fuera de legacy también se da de
// baja. La congeló una app que migraba a Matrix (o, en Drive, la bóveda), y con
// la cuenta ya borrada no puede entrar a soltarla. Antes la guarda de la fuente
// retenida rechazaba el DELETE de BorrarPersona con PST01: el barrido de bajas lo
// reintentaba para siempre y la ficha no se purgaba nunca. En Cast bastaba con
// que la congelada fuera la OTRA persona del bloqueo. La guarda sigue en pie
// fuera de la baja: un DELETE sin `app.merge` de lo retenido se rechaza igual.
// En Cast, desde 0018 (D8, ADR 0091), retenido es solo lo que la bóveda se llevó:
// un bloqueo que no está en la instantánea de la época vigente ya no se valla.
func TestBorrarPersonaConLaFuenteCongelada(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	congelar := func(t *testing.T, admin *pg.Pool, tabla, owner string) {
		t.Helper()
		if _, err := admin.Exec(ctx, fmt.Sprintf(`UPDATE %s SET mode='frozen',epoch=gen_random_uuid(),started_at=now()
			WHERE tenant='acme' AND owner_sub=$1`, pgx.Identifier{tabla}.Sanitize()), owner); err != nil {
			t.Fatalf("congelar %s: %v", tabla, err)
		}
	}
	rechazado := func(t *testing.T, err error) {
		t.Helper()
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "PST01" {
			t.Fatalf("un DELETE fuera de la baja pasó la guarda de la fuente retenida: %v", err)
		}
	}

	t.Run("drive", func(t *testing.T) {
		h := pgtest.New(t, drivedb.Migrations, drivedb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		var carpeta string
		if err := admin.QueryRow(ctx, `INSERT INTO folders(tenant,name,is_root,owner_sub)
			VALUES('acme','Raíz',true,'se-va') RETURNING id::text`).Scan(&carpeta); err != nil {
			t.Fatalf("sembrar: %v", err)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO favorites(tenant,subject,folder_id) VALUES('acme','se-va',$1::uuid)`, carpeta); err != nil {
			t.Fatalf("sembrar el favorito: %v", err)
		}
		congelar(t, admin, "drive_private_storage_states", "se-va")
		_, err := admin.Exec(ctx, `DELETE FROM favorites WHERE subject='se-va'`)
		rechazado(t, err)
		if n, err := BorrarPersona(ctx, h.Pool, []string{"favorites"}, "se-va"); err != nil || n != 1 {
			t.Fatalf("BorrarPersona con Drive congelado: %d filas, %v; quiero 1", n, err)
		}
	})

	t.Run("cast", func(t *testing.T) {
		h := pgtest.New(t, castdb.Migrations, castdb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		if _, err := admin.Exec(ctx, `INSERT INTO person_blocks (blocker_sub, blocked_sub)
			VALUES ('se-va', 'congelada'), ('congelada', 'se-va'), ('se-va', 'otra')`); err != nil {
			t.Fatalf("sembrar: %v", err)
		}
		// La congelada es la otra persona: tendría que soltar lo suyo para que la
		// baja de esta pasara, y no tiene por qué saberlo. Su bóveda se llevó el
		// bloqueo que le puso quien se va; sin esa fila en la instantánea, 0018 ya
		// no lo vallaría y el DELETE de abajo pasaría sin la baja. Va en una
		// transacción: la instantánea solo admite filas con el estado en
		// 'building', y el disparador diferido no deja confirmar un 'building'.
		err := admin.InTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `INSERT INTO cast_private_storage_states(tenant,owner_sub,mode,epoch,started_at)
				VALUES('acme','congelada','building',gen_random_uuid(),now())`); err != nil {
				return fmt.Errorf("estado de Cast: %w", err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO cast_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload,size_bytes,sha256)
				SELECT s.tenant, s.owner_sub, s.epoch, 'person_block', cast_private_block_id('se-va','congelada'),
				       p.b, octet_length(p.b), encode(digest(p.b,'sha256'),'hex')
				  FROM cast_private_storage_states s,
				       (SELECT convert_to('{"blocker_sub":"se-va","blocked_sub":"congelada"}','UTF8') AS b) p
				 WHERE s.tenant='acme' AND s.owner_sub='congelada'`); err != nil {
				return fmt.Errorf("retener el bloqueo: %w", err)
			}
			_, err := tx.Exec(ctx, `UPDATE cast_private_storage_states SET mode='frozen',source_rows=1
				WHERE tenant='acme' AND owner_sub='congelada'`)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = admin.Exec(ctx, `DELETE FROM person_blocks WHERE blocker_sub='se-va'`)
		rechazado(t, err)
		if n, err := BorrarPersona(ctx, h.Pool, []string{"person_blocks"}, "se-va"); err != nil || n != 2 {
			t.Fatalf("BorrarPersona con el Cast de la otra persona congelado: %d filas, %v; quiero 2", n, err)
		}
		var suyos, deOtra int
		_ = admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE blocker_sub = 'se-va'),
			count(*) FILTER (WHERE blocker_sub = 'congelada') FROM person_blocks`).Scan(&suyos, &deOtra)
		if suyos != 0 || deOtra != 1 {
			t.Fatalf("tras borrar: %d suyos (quiero 0), %d de la otra persona (quiero 1)", suyos, deOtra)
		}
	})
}
