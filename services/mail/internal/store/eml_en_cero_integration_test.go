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

// UN .eml COMPARTIDO EN CERO NO SE BORRA SIN CONTAR (mail 0048). Una copia IMAP de
// antes del 2026-12-14 no sumaba su referencia, así que el contador de blob_refs
// puede ir por debajo de los mensajes que usan el objeto. Restar una referencia por
// mensaje purgado lo lleva entonces a cero con el correo de otra persona apuntando
// aún a él. Ni la purga de mensajes ni la del tenant borran ya lo que llega a cero:
// lo mandan a la cola del trabajador, que cuenta los mensajes de todas las
// organizaciones y mira las capturas antes de borrar.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron.

// copiar copia `m` a una carpeta nueva de `acc` y devuelve la copia.
func copiar(ctx context.Context, t *testing.T, st *store.Store, acc domain.Account, m domain.Message) domain.Message {
	t.Helper()
	carpeta, err := st.CreateMailbox(ctx, acc.ID, nil, "Copias "+uuid.NewString()[:8])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CopyMessage(ctx, m.ID, carpeta.ID); err != nil {
		t.Fatal(err)
	}
	copias, err := st.ListMessagesByUID(ctx, carpeta.ID)
	if err != nil || len(copias) != 1 {
		t.Fatalf("la carpeta de la copia tiene %d mensajes: %v", len(copias), err)
	}
	return copias[0]
}

// copiaSinContar copia `m` como lo hacía Store.CopyMessage antes del 2026-12-14:
// la fila nueva apunta al mismo .eml y el contador no se entera.
func copiaSinContar(ctx context.Context, t *testing.T, st *store.Store, admin *pg.Pool, acc domain.Account, m domain.Message) domain.Message {
	t.Helper()
	c := copiar(ctx, t, st, acc, m)
	if _, err := admin.Exec(ctx, `UPDATE blob_refs SET refs = refs - 1 WHERE key = $1`, m.BlobKey); err != nil {
		t.Fatal(err)
	}
	return c
}

// pasarTrabajador da una pasada del trabajador de la cola y devuelve lo que borró
// del almacén, como «organización|clave».
func pasarTrabajador(ctx context.Context, t *testing.T, st *store.Store) []string {
	t.Helper()
	almacen := &almacenDePrueba{}
	if _, err := (store.BorradoDeObjetosPrivados{Store: st, Almacen: almacen}).Pasada(ctx); err != nil {
		t.Fatal(err)
	}
	return almacen.borradas
}

// Una copia cuenta su referencia: el contador sube con ella y purgar el original
// no lo deja en cero mientras la copia exista.
func TestLaCopiaCuentaSuReferencia(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana := seedAccount(ctx, t, st, "ana@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	original := conMensaje(ctx, t, st, ana, key)
	copiar(ctx, t, st, ana, original)
	if refs, _ := contabilidad(ctx, t, admin, key); refs != 2 {
		t.Fatalf("con el original y su copia: refs=%d, quiero 2", refs)
	}

	if err := st.DeleteMessage(ctx, ana.ID, original.ID); err != nil {
		t.Fatal(err)
	}
	if n, huerfanas, err := st.PurgeDeleted(ctx, time.Now().Add(time.Hour)); err != nil || n != 1 || len(huerfanas) != 0 {
		t.Fatalf("purga del original: n=%d huérfanas=%v err=%v", n, huerfanas, err)
	}
	if refs, _ := contabilidad(ctx, t, admin, key); refs != 1 {
		t.Fatalf("con la copia aún: refs=%d, quiero 1", refs)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE key=$1`, key); n != 0 {
		t.Fatalf("un .eml que la copia usa está en la cola del almacén (%d)", n)
	}
}

// Un .eml compartido sin fila en blob_refs (sin contabilidad, de antes) se sigue
// pudiendo copiar: negarse rompería IMAP COPY de ese mensaje, y la copia no crea
// una fila que luego alguien pudiera llevar a cero.
func TestLaCopiaDeUnEmlSinContabilidadEntra(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana := seedAccount(ctx, t, st, "ana@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	original := conMensaje(ctx, t, st, ana, key)
	if _, err := admin.Exec(ctx, `DELETE FROM blob_refs WHERE key = $1`, key); err != nil {
		t.Fatal(err)
	}
	copiar(ctx, t, st, ana, original)
	if refs, _ := contabilidad(ctx, t, admin, key); refs != -1 {
		t.Fatalf("refs=%d, quiero que siga sin fila", refs)
	}
}

// Ana purga su mensaje y una copia sin contar; Bea, de la misma organización,
// tiene el mismo .eml. La purga resta dos y el contador llega a cero, pero el
// objeto no se devuelve para borrarlo: va a la cola, y el trabajador encuentra el
// mensaje de Bea, corrige el contador y no borra nada.
func TestUnCeroDeLaPurgaNoBorraElCorreoDeOtraPersona(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana, bea := seedAccount(ctx, t, st, "ana@acme.eu"), seedAccount(ctx, t, st, "bea@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	deAna := conMensaje(ctx, t, st, ana, key)
	copia := copiaSinContar(ctx, t, st, admin, ana, deAna)
	conMensaje(ctx, t, st, bea, key)
	if refs, _ := contabilidad(ctx, t, admin, key); refs != 2 {
		t.Fatalf("refs=%d, quiero 2 (tres mensajes, una copia sin contar)", refs)
	}

	for _, id := range []uuid.UUID{deAna.ID, copia.ID} {
		if err := st.DeleteMessage(ctx, ana.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	if n, huerfanas, err := st.PurgeDeleted(ctx, time.Now().Add(time.Hour)); err != nil || n != 2 || len(huerfanas) != 0 {
		t.Fatalf("purga de ana: n=%d huérfanas=%v err=%v (el .eml de bea no puede salir a borrar)", n, huerfanas, err)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE slug='acme' AND key=$1`, key); n != 1 {
		t.Fatalf("el .eml en cero no está en la cola (%d)", n)
	}

	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v con el mensaje de bea usándolo", borradas)
	}
	if refs, _ := contabilidad(ctx, t, admin, key); refs != 1 {
		t.Fatalf("refs=%d, quiero 1: el mensaje de bea", refs)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects`); n != 0 {
		t.Fatalf("quedan %d filas en la cola", n)
	}
}

// La purga del tenant: Globex tiene el .eml de antes del 2026-10-16 (sin
// organización en la clave) y una copia sin contar; Acme lo tiene también. Purgar
// Globex lo deja en cero, y antes iba a platform_tenant_purge_keys, que se borra
// sin mirar nada: el correo de Acme se perdía. Ahora va a la cola del trabajador.
func TestLaPurgaDelTenantNoBorraElEmlQueOtraOrganizacionUsa(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	acme, globex := tenantCtx("acme"), tenantCtx("globex")
	ana, bob := seedAccount(acme, t, st, "ana@acme.eu"), seedAccount(globex, t, st, "bob@globex.eu")
	key := "shared/mensajes/" + hashCompartido + ".eml"
	if _, _, err := st.ReservarBlobCompartido(context.Background(), hashCompartido, key, 100); err != nil {
		t.Fatal(err)
	}
	if err := st.MarcarBlobListo(context.Background(), hashCompartido); err != nil {
		t.Fatal(err)
	}
	conMensaje(acme, t, st, ana, key)
	copiaSinContar(globex, t, st, admin, bob, conMensaje(globex, t, st, bob, key))

	contrato := func(ctx context.Context, tx pgx.Tx) error {
		_, err := purgarCorreoPrivado(ctx, tx, "globex", nil, pg.DepartedTenantPurge)
		return err
	}
	res, err := pg.PurgarTenant(globex, h.Pool, "globex", contrato)
	if err != nil || !res.Completa() {
		t.Fatalf("purga de globex: %+v %v", res, err)
	}
	if !strings.Contains(res.Preparado, "1 .eml compartido(s) entre organizaciones sin más referencias") {
		t.Errorf("el gancho contestó %q", res.Preparado)
	}
	if n := contar(acme, t, admin, `SELECT count(*) FROM platform_tenant_purge_keys WHERE key=$1`, key); n != 0 {
		t.Fatalf("el .eml que acme usa está entre las claves que se borran sin mirar (%d)", n)
	}
	if refs, _ := contabilidad(acme, t, admin, key); refs != 0 {
		t.Fatalf("refs=%d, quiero 0 hasta que el trabajador lo mire", refs)
	}
	if n := contar(acme, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE slug='globex' AND key=$1`, key); n != 1 {
		t.Fatalf("el .eml en cero no está en la cola (%d)", n)
	}

	if borradas := pasarTrabajador(acme, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v con el mensaje de acme usándolo", borradas)
	}
	if refs, _ := contabilidad(acme, t, admin, key); refs != 1 {
		t.Fatalf("refs=%d, quiero 1: el mensaje de acme", refs)
	}
}

// El trabajador no borra un .eml en cero que la captura de alguien retiene, aunque
// ningún mensaje lo use: lo deja en la cola y lo borra cuando la captura se va.
//
// Ese estado no sale por los caminos de hoy (los mensajes de una cuenta congelada
// no se pueden borrar), así que se fuerza: el mensaje de ana se borra con su guarda
// apagada. El trabajador se defiende igual, porque el contador ya ha ido corto otras
// veces y en la duda no se borra.
func TestElTrabajadorEsperaALaCapturaQueRetieneElEml(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana := seedAccount(ctx, t, st, "ana@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	deAna := conMensaje(ctx, t, st, ana, key)
	congelar(ctx, t, st, ana)
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		for _, q := range []string{
			`ALTER TABLE messages DISABLE TRIGGER mail_private_messages_guard`,
			`DELETE FROM messages WHERE id = '` + deAna.ID.String() + `'`,
			`ALTER TABLE messages ENABLE TRIGGER mail_private_messages_guard`,
			`UPDATE blob_refs SET refs = 0 WHERE key = '` + key + `'`,
			`INSERT INTO mail_private_purge_objects (slug, key) VALUES ('acme', '` + key + `')`,
		} {
			if _, err := tx.Exec(ctx, q); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v con la captura de ana reteniéndolo", borradas)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE key=$1`, key); n != 1 {
		t.Fatalf("el .eml retenido salió de la cola (%d): nadie lo volvería a mirar", n)
	}
	if refs, _ := contabilidad(ctx, t, admin, key); refs != 0 {
		t.Fatalf("refs=%d, quiero 0", refs)
	}

	// Sin la captura, y pasado el reintento, se borra con su fila.
	suprimir(ctx, t, h, "acme", ana)
	if _, err := admin.Exec(ctx, `UPDATE mail_private_purge_objects SET last_attempt_at = NULL WHERE key = $1`, key); err != nil {
		t.Fatal(err)
	}
	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 1 || borradas[0] != "acme|"+key {
		t.Fatalf("sin la captura el trabajador borró %v; quiero %s", borradas, key)
	}
	if refs, _ := contabilidad(ctx, t, admin, key); refs != -1 {
		t.Fatalf("refs=%d, quiero la fila borrada con el objeto", refs)
	}
}
