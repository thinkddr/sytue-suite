//go:build integration

// SPDX-License-Identifier: Apache-2.0
package store_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/rooms/db"
)

// sembrarRutaDeRecurso deja una ruta de sesión de recurso del tenant, como las
// que registra el arranque de una sesión. Se siembra como dueño y con los
// disparadores apagados: el registro de verdad pide un plan firmado y verificado
// (matrix_resource_routes_integration_test.go), y aquí solo importa que la fila
// exista con su forma real (registro y su sha256, clase `legacy`).
func sembrarRutaDeRecurso(ctx context.Context, t *testing.T, admin *pg.Pool, tenant, sala, recurso string) {
	t.Helper()
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		for _, q := range []string{
			`ALTER TABLE matrix_resource_routes DISABLE TRIGGER USER`,
			`INSERT INTO matrix_resource_routes
			     (room_id, tenant, product, kind, resource_id, service_id, registration, registration_sha256)
			 SELECT '` + sala + `', '` + tenant + `', 'docs', 'document', '` + recurso + `', 'docs',
			        r, encode(digest(r, 'sha256'), 'hex')
			 FROM (SELECT convert_to('{}', 'UTF8') AS r) x`,
			`ALTER TABLE matrix_resource_routes ENABLE TRIGGER USER`,
		} {
			if _, err := tx.Exec(ctx, q); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// La orden de purga lleva las salas de las sesiones de recurso del tenant, y solo
// las suyas. Antes de la 0091 el gancho las leía con la fusión encendida y su
// RESTRICTIVE las escondía todas: la orden salía sin ellas. Hoy esa orden no se
// cumple mientras la tabla tenga filas (la purga la retiene, ver la cabecera de la
// 0091), pero tiene que estar completa para el día en que se suelte. Y el gancho
// devuelve el ensayo como lo encontró: la purga sigue con la fusión encendida y sin
// origen fijado.
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió.
func TestLaPurgaAnotaLasSalasDeLasSesionesDeRecurso(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	admin := h.PoolSinRLS(t)
	ctx := context.Background()
	sembrarRutaDeRecurso(ctx, t, admin, "acme", "!ruta-acme:matrix.test", "doc-acme")
	sembrarRutaDeRecurso(ctx, t, admin, "otra", "!ruta-otra:matrix.test", "doc-otra")

	var nota *string
	var fusion, ensayo, origen string
	if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		if err := pg.SetTenant(ctx, tx, "acme"); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT platform_tenant_purge_prepare('acme')`).Scan(&nota); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT current_setting('app.merge', true),
		        coalesce(current_setting('app.merge_preflight', true), ''),
		        coalesce(current_setting('app.merge_source', true), '')`).Scan(&fusion, &ensayo, &origen)
	}); err != nil {
		t.Fatal(err)
	}
	if fusion != "on" || ensayo == "on" || origen != "" {
		t.Fatalf("el gancho no devolvió el contexto: merge=%q preflight=%q source=%q", fusion, ensayo, origen)
	}
	if nota == nil {
		t.Fatal("el gancho no dice que haya salas que borrar en Synapse")
	}

	var claves []string
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		filas, err := tx.Query(ctx, `SELECT slug || ' ' || key FROM platform_tenant_purge_keys ORDER BY 1`)
		if err != nil {
			return err
		}
		claves, err = pgx.CollectRows(filas, pgx.RowTo[string])
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(claves) != 1 || claves[0] != "acme matrix-room:!ruta-acme:matrix.test" {
		t.Fatalf("la orden de acme debía llevar solo su sala de recurso; lleva %q", claves)
	}
}
