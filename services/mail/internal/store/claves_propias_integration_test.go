// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// LAS CLAVES PROPIAS QUE LA CAPTURA RETENÍA (mail 0050). La purga de un mensaje
// cuya clave propia retiene la captura de alguien ya no la olvida: la anota, y el
// trabajador la borra cuando la captura se va, si nadie la usa y ninguna retención
// legal alcanza a su cuenta.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron.

// clavePropiaRetenida deja la clave propia de ana sin ningún mensaje que la use y
// con la captura de ana reteniéndola, anotada por la purga del mensaje de bea, y
// devuelve a ana y la clave.
//
// Ese estado no sale entero por los caminos de hoy: los mensajes de una cuenta
// congelada no se pueden borrar, así que el de ana se borra con su guarda apagada
// (como en TestElTrabajadorEsperaALaCapturaQueRetieneElEml), y bea tiene un mensaje
// con la clave de ana. Lo que se prueba es que la purga de mensajes la anota en vez
// de olvidarla, y lo que hace el trabajador con ella.
func clavePropiaRetenida(ctx context.Context, t *testing.T, st *store.Store, admin *pg.Pool) (domain.Account, string) {
	t.Helper()
	ana, bea := seedAccount(ctx, t, st, "ana@acme.eu"), seedAccount(ctx, t, st, "bea@acme.eu")
	key := "messages/" + ana.ID.String() + "/" + uuid.NewString() + ".eml"
	deAna := conMensaje(ctx, t, st, ana, key)
	deBea := conMensaje(ctx, t, st, bea, key)
	congelar(ctx, t, st, ana)
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		for _, q := range []string{
			`ALTER TABLE messages DISABLE TRIGGER mail_private_messages_guard`,
			`DELETE FROM messages WHERE id = '` + deAna.ID.String() + `'`,
			`ALTER TABLE messages ENABLE TRIGGER mail_private_messages_guard`,
		} {
			if _, err := tx.Exec(ctx, q); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteMessage(ctx, bea.ID, deBea.ID); err != nil {
		t.Fatal(err)
	}
	if n, huerfanas, err := st.PurgeDeleted(ctx, time.Now().Add(time.Hour)); err != nil || n != 1 || len(huerfanas) != 0 {
		t.Fatalf("purga de bea: n=%d huérfanas=%v err=%v; la clave retenida no se devuelve para borrar", n, huerfanas, err)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_claves_propias_retenidas WHERE slug='acme' AND key=$1`, key); n != 1 {
		t.Fatalf("la clave propia retenida no está anotada (%d): nadie la borraría al irse la captura", n)
	}
	return ana, key
}

// Mientras la captura de ana la retiene, la clave se queda anotada y no se borra;
// al suprimir a ana, la pasada siguiente la pasa a la cola y la borra.
func TestLaClavePropiaQueLaCapturaReteniaSeBorraAlIrseLaCaptura(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana, key := clavePropiaRetenida(ctx, t, st, admin)

	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v con la captura de ana reteniéndola", borradas)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_claves_propias_retenidas WHERE key=$1`, key); n != 1 {
		t.Fatalf("la clave salió de la anotación con la captura aún ahí (%d)", n)
	}

	suprimir(ctx, t, h, "acme", ana)
	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 1 || borradas[0] != "acme|"+key {
		t.Fatalf("sin la captura el trabajador borró %v; quiero %s", borradas, key)
	}
	for _, tabla := range []string{"mail_claves_propias_retenidas", "mail_private_purge_objects"} {
		if n := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE key=$1`, key); n != 0 {
			t.Errorf("la clave borrada sigue en %s (%d)", tabla, n)
		}
	}
}

// Sin la captura pero con una retención legal sobre ana, la clave espera en la cola;
// al levantarla, se borra.
func TestLaClavePropiaEsperaALaRetencionLegalDeSuCuenta(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana, key := clavePropiaRetenida(ctx, t, st, admin)
	suprimir(ctx, t, h, "acme", ana)
	hold, err := st.CreateHold(ctx, domain.LegalHold{Subject: ana.Subject, Case: "C-0050", CreatedBy: "admin-1"})
	if err != nil {
		t.Fatal(err)
	}

	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v con una retención legal sobre ana", borradas)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE slug='acme' AND key=$1`, key); n != 1 {
		t.Fatalf("la clave retenida por la ley salió de la cola (%d): nadie la volvería a mirar", n)
	}

	if err := st.ReleaseHold(ctx, hold.ID, "admin-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `UPDATE mail_private_purge_objects SET last_attempt_at = NULL WHERE key = $1`, key); err != nil {
		t.Fatal(err)
	}
	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 1 || borradas[0] != "acme|"+key {
		t.Fatalf("sin la retención el trabajador borró %v; quiero %s", borradas, key)
	}
}

// Con la cuenta ya borrada y la organización anotada fusionada en otra, la retención
// de toda la organización de ahora frena el borrado: una fusión mueve legal_holds al
// destino, y el slug anotado ya no tiene ninguna. Mientras la organización está a
// mitad de una fusión, también espera. Al levantar la retención, se borra.
func TestLaClavePropiaEsperaALaRetencionDeLaOrganizacionQueAbsorbioLaSuya(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	// La cuenta de la clave no existe: se borró después de purgar su mensaje.
	key := "messages/" + uuid.NewString() + "/" + uuid.NewString() + ".eml"
	if _, err := admin.Exec(ctx, `INSERT INTO mail_private_purge_objects (slug, key) VALUES ('acme', $1)`, key); err != nil {
		t.Fatal(err)
	}
	// La admisión como la deja una fusión. Con su marca interna: su guardián
	// rechaza cualquier cambio sin ella, también el de un superusuario.
	admision := func(filas string) {
		t.Helper()
		if err := admin.InTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.scope_admission_internal', 'on', true)`); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `
				INSERT INTO private_scope_admission_control (scope_key, state, generation, merge_id, merge_role, peer, transition_xid)
				SELECT k, e, g, gen_random_uuid(), r, p, pg_current_xact_id() FROM (VALUES `+filas+`) AS v(k, e, g, r, p)
				ON CONFLICT (scope_key) DO UPDATE SET state = EXCLUDED.state, generation = EXCLUDED.generation,
				    merge_id = EXCLUDED.merge_id, merge_role = EXCLUDED.merge_role, peer = EXCLUDED.peer,
				    transition_xid = EXCLUDED.transition_xid`)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	reintentar := func() {
		t.Helper()
		if _, err := admin.Exec(ctx, `UPDATE mail_private_purge_objects SET last_attempt_at = NULL WHERE key = $1`, key); err != nil {
			t.Fatal(err)
		}
	}

	// A mitad de la fusión de acme en grupo: se espera.
	admision(`('acme', 'closed', 1::bigint, 'source', 'grupo'), ('grupo', 'closed', 1::bigint, 'target', 'acme')`)
	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v con la organización a mitad de una fusión", borradas)
	}

	// Terminada, con una retención de toda la organización grupo: se espera.
	admision(`('acme', 'retired', 2::bigint, 'source', 'grupo'), ('grupo', 'open', 2::bigint, 'target', 'acme')`)
	hold, err := st.CreateHold(tenantCtx("grupo"), domain.LegalHold{Case: "C-0050-fusion", CreatedBy: "admin-1"})
	if err != nil {
		t.Fatal(err)
	}
	reintentar()
	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v con una retención sobre la organización que absorbió acme", borradas)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE slug='acme' AND key=$1`, key); n != 1 {
		t.Fatalf("la clave retenida salió de la cola (%d): nadie la volvería a mirar", n)
	}

	if err := st.ReleaseHold(tenantCtx("grupo"), hold.ID, "admin-1"); err != nil {
		t.Fatal(err)
	}
	reintentar()
	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 1 || borradas[0] != "acme|"+key {
		t.Fatalf("sin la retención el trabajador borró %v; quiero %s", borradas, key)
	}
}

// Si un mensaje de otra organización usa la clave (lo que pudo dejar una fusión),
// no se borra: sale de la cola sin tocar el almacén.
func TestLaClavePropiaQueUsaOtraOrganizacionNoSeBorra(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana, key := clavePropiaRetenida(ctx, t, st, admin)
	globex := tenantCtx("globex")
	conMensaje(globex, t, st, seedAccount(globex, t, st, "cris@globex.eu"), key)
	suprimir(ctx, t, h, "acme", ana)

	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v, que usa un mensaje de globex", borradas)
	}
	for _, tabla := range []string{"mail_claves_propias_retenidas", "mail_private_purge_objects"} {
		if n := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE key=$1`, key); n != 0 {
			t.Errorf("la clave en uso sigue en %s (%d)", tabla, n)
		}
	}
}

// La bajada de la 0050 se niega con una clave propia anotada: deshacerla la
// perdería, y su objeto se quedaría en el almacén para siempre.
func TestLaBajadaDeLa0050SeNiegaConClavesPropiasPendientes(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	key := "messages/" + uuid.NewString() + "/" + uuid.NewString() + ".eml"
	if _, err := admin.Exec(ctx, `INSERT INTO mail_claves_propias_retenidas (slug, key) VALUES ('acme', $1)`, key); err != nil {
		t.Fatal(err)
	}
	migrador := bajarHasta(t, h, 50)
	if err := migrador.Steps(-1); err == nil || !strings.Contains(err.Error(), "mail_claves_propias_retenidas guarda 1 clave(s) propia(s)") {
		t.Fatalf("la bajada debía negarse: %v", err)
	}
}

// bajarHasta deshace las migraciones posteriores a `version` y devuelve el
// migrador, para probar la bajada de esa: un Steps(-1) a secas deshace la última,
// que deja de ser la que se quiere probar en cuanto llega otra.
func bajarHasta(t *testing.T, h *pgtest.Harness, version uint) *pg.Migrator {
	t.Helper()
	migrador, err := pg.NewMigrator(db.Migrations, db.MigrationsDir, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { migrador.Close() })
	for {
		v, sucia, err := migrador.Version()
		if err != nil || sucia {
			t.Fatalf("versión %d (sucia %v): %v", v, sucia, err)
		}
		if v <= version {
			return migrador
		}
		if err := migrador.Steps(-1); err != nil {
			t.Fatalf("deshacer la %d: %v", v, err)
		}
	}
}
