// SPDX-License-Identifier: Apache-2.0
//go:build integration

// La purga ve la entrada privada de Calendar (migración 0034, la pieza común de
// platform/pkg/pg/private_ingress_purge_v1.sql): la del tenant entero, la de una
// persona en su supresión y la bajada que se niega con filas dentro.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.
package store_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/calendar/db"
)

// entradaDeCalendar deja a `owner` con una época de entrada en `tenant`: plan de
// clave (y su ámbito, que crea el guardián de época), aparato, tarea, cuerpo cifrado
// y una acción firmada; seis de las nueve tablas. Con el rol privilegiado pero con
// los GUC del dueño, que es lo que exige el guardián del ámbito para escribir.
func entradaDeCalendar(t *testing.T, admin *pg.Pool, tenant, owner string) {
	t.Helper()
	ctx := t.Context()
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant',$1,true),set_config('app.private_ingress_owner',$2,true),
		    set_config('app.private_ingress_product','calendar',true),set_config('app.private_ingress_epoch',$3::text,true)`, tenant, owner, uuid.New().String()); err != nil {
			return err
		}
		for _, q := range []string{
			// key_id es único en toda la tabla: la misma persona en dos tenants lleva
			// un destinatario distinto en cada uno.
			`INSERT INTO private_ingress_key_plans(tenant,owner_sub,product,epoch,key_generation,key_id,profile,public_recipient)
			 VALUES($1,$2,'calendar',current_setting('app.private_ingress_epoch')::uuid,1,
			  encode(sha256(convert_to('age1'||$2::text||'-'||$1::text,'UTF8')),'hex'),'age-X25519-v1','age1'||$2::text||'-'||$1::text)`,
			`INSERT INTO private_ingress_devices(tenant,owner_sub,product,epoch,device_id,room_id,signing_key)
			 VALUES($1,$2,'calendar',current_setting('app.private_ingress_epoch')::uuid,'movil','!sala:calendar','firma')`,
			`INSERT INTO private_ingress_tasks(tenant,owner_sub,product,epoch,id,kind,key_generation)
			 VALUES($1,$2,'calendar',current_setting('app.private_ingress_epoch')::uuid,'invitacion-1','calendar.receive',1)`,
			`INSERT INTO private_ingress_bodies(tenant,owner_sub,product,epoch,id,task_id,ciphertext,cipher_sha256)
			 VALUES($1,$2,'calendar',current_setting('app.private_ingress_epoch')::uuid,'cuerpo-1','invitacion-1','\x01'::bytea,encode(sha256('\x01'::bytea),'hex'))`,
			`INSERT INTO private_ingress_actions(tenant,owner_sub,product,epoch,nonce,action,expires_at)
			 VALUES($1,$2,'calendar',current_setting('app.private_ingress_epoch')::uuid,gen_random_uuid(),'{}'::jsonb,now()+interval '5 minutes')`,
		} {
			if _, err := tx.Exec(ctx, q, tenant, owner); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("sembrar la entrada de %s en %s: %v", owner, tenant, err)
	}
}

// filasDeEntradaDeCalendar cuenta, sin RLS, las filas de cada tabla de la entrada
// en `tenant` (de `owner`, si no está vacío).
func filasDeEntradaDeCalendar(t *testing.T, admin *pg.Pool, tenant, owner string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, tabla := range pg.TablasDeEntradaPrivada() {
		var n int
		if err := admin.QueryRow(t.Context(), `SELECT count(*) FROM `+pgx.Identifier{tabla}.Sanitize()+
			` WHERE tenant=$1 AND ($2='' OR owner_sub=$2)`, tenant, owner).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			out[tabla] = n
		}
	}
	return out
}

// La purga de una organización borra su entrada privada de Calendar —antes la
// contaba como cero y daba la base por vacía— y solo la suya.
func TestLaPurgaDelTenantBorraLaEntradaDeCalendar(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	entradaDeCalendar(t, admin, "acme", "ana")
	entradaDeCalendar(t, admin, "globex", "bea")
	if got := filasDeEntradaDeCalendar(t, admin, "acme", ""); len(got) != 6 {
		t.Fatalf("la siembra no dejó las seis tablas con filas: %v", got)
	}
	res, err := pg.PurgarTenant(ctx, h.Pool, "acme")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Completa() {
		t.Fatalf("la purga dejó tablas retenidas: %+v", res.Retenidas)
	}
	for tabla := range filasDeEntradaDeCalendar(t, admin, "globex", "") {
		if res.Filas[tabla] != 1 {
			t.Errorf("%s: la purga dice %d filas, no 1", tabla, res.Filas[tabla])
		}
	}
	if got := filasDeEntradaDeCalendar(t, admin, "acme", ""); len(got) != 0 {
		t.Fatalf("la entrada de acme sobrevivió a la purga: %v", got)
	}
	if got := filasDeEntradaDeCalendar(t, admin, "globex", ""); len(got) != 6 {
		t.Fatalf("la purga de acme tocó la entrada de globex: %v", got)
	}
}

// La supresión de una persona borra su entrada en Calendar y nada de nadie más del
// mismo tenant; repetida, no borra nada. Con la admisión del tenant cerrada (una
// fusión en curso) no borra nada y lo dice con su error, no con el del guardián.
func TestLaSupresionBorraSoloLaEntradaDeCalendarDeLaPersona(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	entradaDeCalendar(t, admin, "acme", "ana")
	entradaDeCalendar(t, admin, "acme", "carla")
	purgar := func() (map[string]int, error) {
		var filas map[string]int
		err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			var err error
			filas, err = pg.PurgarEntradaPrivadaDeUnaPersona(ctx, tx, "calendar", "acme", "ana")
			return err
		})
		return filas, err
	}

	t.Run("con una fusión en curso", func(t *testing.T) {
		job := uuid.New()
		if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			return pg.TransitionScopeAdmission(ctx, tx, job, "acme", "destino", "close")
		}); err != nil {
			t.Fatal(err)
		}
		_, err := purgar()
		if !errors.Is(err, pg.ErrPrivateIngressPurgeScopeNotOpen) || !strings.Contains(err.Error(), "acme: closed") {
			t.Fatalf("con la admisión cerrada: %v", err)
		}
		if got := filasDeEntradaDeCalendar(t, admin, "acme", "ana"); len(got) != 6 {
			t.Fatalf("con la admisión cerrada se borró algo: %v", got)
		}
		if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			return pg.TransitionScopeAdmission(ctx, tx, job, "acme", "destino", "abort")
		}); err != nil {
			t.Fatal(err)
		}
	})

	filas, err := purgar()
	if err != nil {
		t.Fatal(err)
	}
	if len(filas) != 6 {
		t.Fatalf("la supresión cuenta %v; quiere una fila en cada una de las seis tablas sembradas", filas)
	}
	if got := filasDeEntradaDeCalendar(t, admin, "acme", "ana"); len(got) != 0 {
		t.Fatalf("quedan filas de ana: %v", got)
	}
	if got := filasDeEntradaDeCalendar(t, admin, "acme", "carla"); len(got) != 6 {
		t.Fatalf("la supresión de ana tocó la entrada de carla: %v", got)
	}
	if filas, err := purgar(); err != nil || len(filas) != 0 {
		t.Fatalf("repetida, la supresión borró %v (%v)", filas, err)
	}
}

// La bajada de 0034 cierra la puerta. Con filas en la entrada se niega (es la
// negativa de la bajada de la pieza, private_ingress_purge_rows_present), porque sin
// la puerta ni la purga del tenant ni la supresión podrían borrarlas; vacía, baja, y
// la subida se puede volver a aplicar.
//
// Y deja escrita la recuperación tras la negativa: golang-migrate apunta la versión
// de destino de la bajada (la 33) como sucia ANTES de ejecutarla, así que al negarse
// el registro dice «33 sucia» con el esquema aún en la 34. Lo que se fuerza es la 34.
// Forzar la 33 (o solo quitar `dirty`) haría que el siguiente arranque volviera a
// aplicar la 0034 sobre la puerta que sigue puesta, y Calendar no arrancaría.
func TestLaBajadaDe0034SeNiegaConEntrada(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	mg, err := pg.NewMigrator(db.Migrations, db.MigrationsDir, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mg.Close() })
	version := func() uint {
		t.Helper()
		v, dirty, err := mg.Version()
		if err != nil || dirty {
			t.Fatalf("versión: %d dirty=%v %v", v, dirty, err)
		}
		return v
	}
	// Lo posterior a la 0034, si lo hay, se baja antes de sembrar y tras cada arranque.
	bajarHasta34 := func() {
		t.Helper()
		for version() > 34 {
			if err := mg.Steps(-1); err != nil {
				t.Fatalf("bajar hasta la 0034: %v", err)
			}
		}
	}
	bajarHasta34()
	if v := version(); v != 34 {
		t.Fatalf("la base está en la %d; esta prueba es de la 0034", v)
	}
	admin := h.PoolSinRLS(t)
	entradaDeCalendar(t, admin, "acme", "ana")

	err = mg.Steps(-1)
	if err == nil || !strings.Contains(err.Error(), "private_ingress_purge_rows_present") {
		t.Fatalf("la bajada con entrada no se negó con su error: %v", err)
	}
	if v, dirty, err := mg.Version(); err != nil || v != 33 || !dirty {
		t.Fatalf("tras negarse, golang-migrate debía dejar la 33 sucia (la recuperación de abajo cuenta con ello): %d dirty=%v %v", v, dirty, err)
	}
	// La recuperación que dice el HINT: forzar la 34 (`migrate force 34`).
	if _, err := admin.Exec(ctx, `UPDATE schema_migrations SET version=34, dirty=false`); err != nil {
		t.Fatal(err)
	}
	if v := version(); v != 34 {
		t.Fatalf("tras forzar la 34, la base está en la %d", v)
	}
	// Con la 34 forzada, arrancar (Up) no vuelve a aplicarla: solo lo posterior.
	if err := mg.Up(); err != nil {
		t.Fatalf("tras forzar la 34, el arranque falló: %v", err)
	}
	bajarHasta34()
	if got := filasDeEntradaDeCalendar(t, admin, "acme", ""); len(got) != 6 {
		t.Fatalf("la bajada que se negó tocó la entrada: %v", got)
	}
	// La puerta sigue en su sitio: la RLS forzada que la bajada levanta para contar
	// volvió con el ROLLBACK.
	var forzadas int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM pg_class WHERE relname = ANY($1) AND relforcerowsecurity`, pg.TablasDeEntradaPrivada()).Scan(&forzadas); err != nil {
		t.Fatal(err)
	}
	if forzadas != len(pg.TablasDeEntradaPrivada()) {
		t.Fatalf("tras negarse, solo %d de las nueve tablas siguen con la RLS forzada", forzadas)
	}

	if _, err := pg.PurgarTenant(ctx, h.Pool, "acme"); err != nil {
		t.Fatal(err)
	}
	if err := mg.Steps(-1); err != nil {
		t.Fatalf("vacía, la bajada se negó: %v", err)
	}
	if v := version(); v != 33 {
		t.Fatalf("tras bajar, la base está en la %d", v)
	}
	// Sin la puerta, la supresión no da por borrado lo que no puede ver: es lo que
	// ve Sytue ID si se despliega antes que la 0034, y la supresión sigue abierta.
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		_, err := pg.PurgarEntradaPrivadaDeUnaPersona(ctx, tx, "calendar", "acme", "ana")
		return err
	}); !errors.Is(err, pg.ErrPrivateIngressPurgeMissing) {
		t.Fatalf("sin la puerta, la supresión de la entrada de Calendar devolvió %v", err)
	}
	if err := mg.Steps(1); err != nil {
		t.Fatalf("la subida no se pudo volver a aplicar tras la bajada: %v", err)
	}
}
