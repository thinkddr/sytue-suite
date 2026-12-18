//go:build integration

// SPDX-License-Identifier: Apache-2.0
package store_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/drive/db"
)

// Las políticas de la 0055 solo dejan anotar una clave propia, y de quién era,
// durante la purga de lo muerto de una fusión de VERDAD: la admisión del origen
// cerrada hacia el destino. Poner a mano las variables de la purga de una fusión
// no basta. Lo que sí anota la fusión lo comprueba
// services/id/internal/merge (TestLaPurgaDeDriveApuntaLoPropioConSuOrganizacion).
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió.
func TestSinLaAdmisionCerradaNadieAnotaLoPropioComoFusion(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	for nombre, sql := range map[string]string{
		"clave propia": `INSERT INTO blobs_candidatos (storage_key, organizacion) VALUES ('` + clavePropia + `', 'acme')`,
		"de quién era": `INSERT INTO blobs_candidatos_personas (storage_key, organizacion, persona) VALUES ('` + clavePropia + `', 'acme', 'ana')`,
	} {
		t.Run(nombre, func(t *testing.T) {
			err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
				if err := pg.SetTenant(ctx, tx, "acme"); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `SELECT set_config('app.merge_purge', 'on', true),
				        set_config('app.merge_source', 'acme', true),
				        set_config('app.merge_target', 'globex', true)`); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, sql)
				return err
			})
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
				t.Fatalf("sin la admisión cerrada se anotó como fusión: %v", err)
			}
		})
	}
}
