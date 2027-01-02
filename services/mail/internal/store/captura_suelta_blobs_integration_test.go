// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// LO QUE LA CAPTURA RETENÍA DE blob_refs (mail 0048). La purga de un mensaje cuyo
// .eml retiene la captura de alguien deja la referencia pendiente; al borrar la
// captura se resta una vez, nunca por debajo de lo que otros usan, y solo con el
// contador en cero de verdad se borra el objeto.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron.

const hashCompartido = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// emlCompartido reserva y marca listo el .eml de `slug` con ese hash y devuelve su
// clave.
func emlCompartido(ctx context.Context, t *testing.T, st *store.Store, slug, hash string) string {
	t.Helper()
	key := "shared/mensajes/" + slug + "/" + hash + ".eml"
	if _, _, err := st.ReservarBlobCompartido(ctx, slug+"/"+hash, key, 100); err != nil {
		t.Fatal(err)
	}
	if err := st.MarcarBlobListo(ctx, slug+"/"+hash); err != nil {
		t.Fatal(err)
	}
	return key
}

// conMensaje da a `acc` un mensaje en su bandeja de entrada con esa clave.
func conMensaje(ctx context.Context, t *testing.T, st *store.Store, acc domain.Account, key string) domain.Message {
	t.Helper()
	inbox, err := st.MailboxByRole(ctx, acc.ID, domain.RoleInbox)
	if err != nil {
		t.Fatal(err)
	}
	m := mensaje(acc, inbox.ID, key)
	if err := st.InsertMessage(ctx, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// congelar pasa a `acc` al almacenamiento privado: su captura retiene las claves de
// sus mensajes. Lo que lee la captura mide lo que dice `mensaje` (100 bytes): si no,
// la captura se niega con ErrMessageTooLarge, que es también su «no mide lo que dice».
func congelar(ctx context.Context, t *testing.T, st *store.Store, acc domain.Account) {
	t.Helper()
	if _, err := st.BeginPrivateStorageMigration(ctx, acc.Subject, uuid.New(), mailSourceReader(bytes.Repeat([]byte("x"), 100))); err != nil {
		t.Fatal(err)
	}
}

func suprimir(ctx context.Context, t *testing.T, h *pgtest.Harness, tenant string, acc domain.Account) {
	t.Helper()
	if _, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, tenant, &acc.Subject, pg.DepartedErasure); err != nil {
		t.Fatal(err)
	}
}

// contabilidad lee sin RLS el contador de una clave y su baja pendiente.
func contabilidad(ctx context.Context, t *testing.T, admin *pg.Pool, key string) (refs, pendientes int) {
	t.Helper()
	refs = contar(ctx, t, admin, `SELECT coalesce((SELECT refs FROM blob_refs WHERE key=$1),-1)`, key)
	pendientes = contar(ctx, t, admin, `SELECT coalesce((SELECT bajas FROM blob_refs_retenidas WHERE key=$1),0)`, key)
	return refs, pendientes
}

// La captura de ana retiene el .eml; bea purga sus dos copias: no se resta nada y
// quedan dos bajas pendientes. Al suprimir a ana se restan las dos, una vez: el
// mensaje de ana sigue contado (la supresión no borra su buzón legacy), y repetirla
// no resta más.
func TestLaSupresionRestaLoQueLaCapturaRetenia(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana, bea := seedAccount(ctx, t, st, "ana@acme.eu"), seedAccount(ctx, t, st, "bea@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	conMensaje(ctx, t, st, ana, key)
	copias := []domain.Message{conMensaje(ctx, t, st, bea, key), conMensaje(ctx, t, st, bea, key)}
	congelar(ctx, t, st, ana)

	for _, m := range copias {
		if err := st.DeleteMessage(ctx, bea.ID, m.ID); err != nil {
			t.Fatal(err)
		}
	}
	if n, huerfanas, err := st.PurgeDeleted(ctx, time.Now().Add(time.Hour)); err != nil || n != 2 || len(huerfanas) != 0 {
		t.Fatalf("purga de bea: n=%d huérfanas=%v err=%v", n, huerfanas, err)
	}
	if refs, pendientes := contabilidad(ctx, t, admin, key); refs != 3 || pendientes != 2 {
		t.Fatalf("con la captura de ana: refs=%d pendientes=%d, quiero 3 y 2", refs, pendientes)
	}

	for range 2 {
		suprimir(ctx, t, h, "acme", ana)
		if refs, pendientes := contabilidad(ctx, t, admin, key); refs != 1 || pendientes != 0 {
			t.Fatalf("tras suprimir a ana: refs=%d pendientes=%d, quiero 1 y 0", refs, pendientes)
		}
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE key=$1`, key); n != 0 {
		t.Fatalf("un .eml que ana aún usa está en la cola del almacén (%d)", n)
	}
}

// Dos capturas retienen el mismo .eml: lo pendiente espera a la última.
func TestLoPendienteEsperaALaUltimaCaptura(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana, bea, cris := seedAccount(ctx, t, st, "ana@acme.eu"), seedAccount(ctx, t, st, "bea@acme.eu"), seedAccount(ctx, t, st, "cris@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	conMensaje(ctx, t, st, ana, key)
	conMensaje(ctx, t, st, cris, key)
	deBea := conMensaje(ctx, t, st, bea, key)
	congelar(ctx, t, st, ana)
	congelar(ctx, t, st, cris)
	if err := st.DeleteMessage(ctx, bea.ID, deBea.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.PurgeDeleted(ctx, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	suprimir(ctx, t, h, "acme", ana)
	if refs, pendientes := contabilidad(ctx, t, admin, key); refs != 3 || pendientes != 1 {
		t.Fatalf("con la captura de cris aún: refs=%d pendientes=%d, quiero 3 y 1", refs, pendientes)
	}
	suprimir(ctx, t, h, "acme", cris)
	if refs, pendientes := contabilidad(ctx, t, admin, key); refs != 2 || pendientes != 0 {
		t.Fatalf("sin capturas: refs=%d pendientes=%d, quiero 2 y 0", refs, pendientes)
	}
}

// Con la purga de un mensaje a medias (la fila de blob_refs bloqueada), la supresión
// espera; y la baja pendiente que esa purga anota al ver la clave retenida la recoge
// el disparador al seguir. Sin el cerrojo antes de leer lo pendiente, se quedaría
// anotada sin captura que la retuviera, para siempre.
func TestLaSupresionEsperaALaPurgaQueMiraLaClave(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana, bea := seedAccount(ctx, t, st, "ana@acme.eu"), seedAccount(ctx, t, st, "bea@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	conMensaje(ctx, t, st, ana, key)
	conMensaje(ctx, t, st, bea, key)
	congelar(ctx, t, st, ana)

	conCerrojo, seguir, finPurga := make(chan int32, 1), make(chan struct{}), make(chan error, 1)
	go func() {
		finPurga <- h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			var pid int32
			if err := tx.QueryRow(ctx, `SELECT pg_backend_pid() FROM blob_refs WHERE key=$1 FOR UPDATE`, key).Scan(&pid); err != nil {
				return err
			}
			conCerrojo <- pid
			<-seguir
			// Lo que soltarBlobs hace al ver la clave retenida.
			_, err := tx.Exec(ctx, `INSERT INTO blob_refs_retenidas (key, bajas) VALUES ($1, 1)`, key)
			return err
		})
	}()
	var purga int32
	select {
	case purga = <-conCerrojo:
	case err := <-finPurga:
		t.Fatal(err)
	}
	enSupresion, finSupresion := make(chan int32, 1), make(chan error, 1)
	go func() {
		finSupresion <- h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			var pid int32
			if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
				return err
			}
			enSupresion <- pid
			_, err := purgarCorreoPrivado(ctx, tx, "acme", &ana.Subject, pg.DepartedErasure)
			return err
		})
	}()
	supresion := <-enSupresion
	espera, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()
	pgtest.WaitBlocked(espera, t, admin, supresion, purga)
	close(seguir)
	if err := <-finPurga; err != nil {
		t.Fatal(err)
	}
	if err := <-finSupresion; err != nil {
		t.Fatal(err)
	}
	if refs, pendientes := contabilidad(ctx, t, admin, key); refs != 1 || pendientes != 0 {
		t.Fatalf("refs=%d pendientes=%d, quiero 1 y 0", refs, pendientes)
	}
}

type almacenDePrueba struct{ borradas []string }

func (a *almacenDePrueba) Delete(_ context.Context, t tenancy.Tenant, key string) error {
	a.borradas = append(a.borradas, t.Slug+"|"+key)
	return nil
}

// Al llegar a cero con la captura, el .eml va a la cola del almacén; el trabajador
// solo lo borra si, con la fila bloqueada, el contador sigue en cero y ningún
// mensaje lo usa. Aquí el contador está mal a propósito (la baja pendiente es de
// más) y el mensaje de ana lo sigue usando: no se borra y el contador se corrige.
// Los demás casos de la cola: sin referencias se borra con su fila; vuelto a usar
// o sin fila, se deja.
func TestElTrabajadorSoloBorraElEmlQueNadieUsa(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana := seedAccount(ctx, t, st, "ana@acme.eu")
	enUso := emlCompartido(ctx, t, st, "acme", hashCompartido)
	conMensaje(ctx, t, st, ana, enUso)
	congelar(ctx, t, st, ana)
	if _, err := admin.Exec(ctx, `INSERT INTO blob_refs_retenidas (key, bajas) VALUES ($1, 1)`, enUso); err != nil {
		t.Fatal(err)
	}
	suprimir(ctx, t, h, "acme", ana)
	if refs, _ := contabilidad(ctx, t, admin, enUso); refs != 0 {
		t.Fatalf("refs=%d, quiero 0", refs)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE slug='acme' AND key=$1`, enUso); n != 1 {
		t.Fatalf("el .eml en cero no está en la cola (%d)", n)
	}

	libre := emlCompartido(ctx, t, st, "acme", strings.Repeat("a", 64))
	vuelto := emlCompartido(ctx, t, st, "acme", strings.Repeat("b", 64))
	sinFila := "shared/mensajes/acme/" + strings.Repeat("c", 64) + ".eml"
	if _, err := admin.Exec(ctx, `UPDATE blob_refs SET refs = 1 WHERE key = $1`, vuelto); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{libre, vuelto, sinFila} {
		if _, err := admin.Exec(ctx, `INSERT INTO mail_private_purge_objects (slug, key) VALUES ('acme', $1)`, k); err != nil {
			t.Fatal(err)
		}
	}

	almacen := &almacenDePrueba{}
	hechos, err := store.BorradoDeObjetosPrivados{Store: st, Almacen: almacen}.Pasada(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if hechos != 1 || len(almacen.borradas) != 1 || almacen.borradas[0] != "acme|"+libre {
		t.Fatalf("borrados %d: %v; quiero solo %s", hechos, almacen.borradas, libre)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects`); n != 0 {
		t.Fatalf("quedan %d filas en la cola", n)
	}
	for k, quiere := range map[string]int{enUso: 1, libre: -1, vuelto: 1, sinFila: -1} {
		if refs, _ := contabilidad(ctx, t, admin, k); refs != quiere {
			t.Errorf("%s: refs=%d, quiero %d (-1: sin fila)", k, refs, quiere)
		}
	}
}

// La bajada de la 0048 se niega con una baja pendiente: deshacerla la perdería.
// Antes bajaba un solo paso desde la última, que desde la 0049 ya no era la 0048: se
// deshacía la 0049 sin error y la prueba fallaba sin haber mirado la 0048.
func TestLaBajadaDeLa0048SeNiegaConBajasPendientes(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	if _, err := admin.Exec(ctx, `INSERT INTO blob_refs_retenidas (key, bajas) VALUES ($1, 1)`, key); err != nil {
		t.Fatal(err)
	}
	migrador := bajarHasta(t, h, 48)
	if err := migrador.Steps(-1); err == nil || !strings.Contains(err.Error(), "blob_refs_retenidas guarda 1 baja(s) pendiente(s)") {
		t.Fatalf("la bajada debía negarse: %v", err)
	}
}
