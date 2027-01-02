// SPDX-License-Identifier: Apache-2.0

//go:build integration

package http

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// La purga de una organización en el Hub por el camino de producción —
// purgarEnServicio: los contratos de la base (escritura de Notepads, soltar las
// fuentes de quien se va, lo muerto), luego la llave y las pasadas— borra su
// entrada privada de avisos. Si uno de esos contratos dejara la transacción con
// una fusión a medias, el mantenimiento o una sesión de dueño, la puerta no se
// abriría y la base saldría retenida: las pruebas del Hub llaman a pg.PurgarTenant
// sin esos contratos y no lo verían.
func TestLaPurgaDeLaOrganizacionBorraLaEntradaDelHubConSusContratos(t *testing.T) {
	t.Parallel()
	hub := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	ctx := t.Context()
	admin := hub.PoolSinRLS(t)
	for _, slug := range []string{"acme", "globex"} {
		if err := admin.InTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant',$1,true),set_config('app.private_ingress_owner','ana',true),
			    set_config('app.private_ingress_product','hub',true),set_config('app.private_ingress_epoch',$2::text,true)`, slug, uuid.New().String()); err != nil {
				return err
			}
			// key_id es único en toda la tabla, no por organización: cada una lleva
			// su propio destinatario, como pasaría con una clave por organización.
			if _, err := tx.Exec(ctx, `INSERT INTO private_ingress_key_plans(tenant,owner_sub,product,epoch,key_generation,key_id,profile,public_recipient)
			 VALUES($1,'ana','hub',current_setting('app.private_ingress_epoch')::uuid,1,encode(sha256(convert_to('age1ana-'||$1,'UTF8')),'hex'),'age-X25519-v1','age1ana-'||$1)`, slug); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO private_ingress_devices(tenant,owner_sub,product,epoch,device_id,room_id,signing_key)
			 VALUES($1,'ana','hub',current_setting('app.private_ingress_epoch')::uuid,'movil','!sala:hub','firma')`, slug)
			return err
		}); err != nil {
			t.Fatalf("sembrar la entrada de %s: %v", slug, err)
		}
	}
	filas := func(slug string) int {
		var n int
		if err := admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM private_ingress_key_plans WHERE tenant=$1)
		  + (SELECT count(*) FROM private_ingress_devices WHERE tenant=$1)
		  + (SELECT count(*) FROM private_ingress_scopes WHERE tenant=$1)`, slug).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if filas("acme") != 3 {
		t.Fatalf("la siembra dejó %d filas de entrada en acme, no 3", filas("acme"))
	}
	abrir := func(_ context.Context, _ string) (pg.Database, func(), error) { return hub.Pool, func() {}, nil }
	e := purgarEnServicio(ctx, "acme", "hub", store.ProgresoServicio{}, abrir, true)
	if e.Error != "" || e.Retenido != "" || !e.BaseVacia {
		t.Fatalf("la purga del Hub no vació la base: %+v", e)
	}
	if n := filas("acme"); n != 0 {
		t.Fatalf("la entrada de acme sobrevivió a la purga: %d filas", n)
	}
	if n := filas("globex"); n != 3 {
		t.Fatalf("la purga de acme tocó la entrada de globex: %d filas", n)
	}
}
