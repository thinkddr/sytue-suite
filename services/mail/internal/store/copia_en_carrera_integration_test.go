// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// retenerEnTx abre una transacción en `admin`, ejecuta `tomar` (que retiene un
// cerrojo y devuelve el pid de la sesión) y se queda abierta hasta que se llama a la
// función que devuelve; después ejecuta `luego`, si lo hay, y confirma. El error de
// la transacción llega por el canal. Si la prueba falla con el cerrojo cogido, el
// defer de quien llama lo suelta igual: la base no se queda con una transacción
// abierta al limpiar.
func retenerEnTx(ctx context.Context, t *testing.T, admin *pg.Pool,
	tomar func(pgx.Tx) (int32, error), luego func(pgx.Tx) error,
) (pid int32, soltar func(), fin <-chan error) {
	t.Helper()
	conCerrojo, seguir, termina := make(chan int32, 1), make(chan struct{}), make(chan error, 1)
	go func() {
		termina <- admin.InTx(ctx, func(tx pgx.Tx) error {
			pid, err := tomar(tx)
			if err != nil {
				return err
			}
			conCerrojo <- pid
			<-seguir
			if luego != nil {
				return luego(tx)
			}
			return nil
		})
	}()
	select {
	case pid = <-conCerrojo:
	case err := <-termina:
		t.Fatal(err)
	}
	return pid, sync.OnceFunc(func() { close(seguir) }), termina
}

// LA COPIA IMAP EN CARRERA CON LA PURGA (R11). Store.CopyMessage lee el original con
// FOR KEY SHARE: mientras la copia no confirme, la purga del original espera; al
// seguir ve la copia, que ya ha sumado su referencia, y el .eml no llega a cero ni
// va a la cola del trabajador. Sin el cerrojo, la purga lo llevaba a cero y el
// trabajador lo borraba con la copia a punto de entrar apuntando a él.
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió.
//
// La copia se detiene a mitad reteniendo la fila de la cuenta, que es lo que escribe
// después de leer el original (el uso). FOR NO KEY UPDATE y no FOR UPDATE: la clave
// foránea del INSERT de la copia toma KEY SHARE sobre la cuenta y tiene que pasar. El
// otro orden (la purga confirma antes de que la copia lea) no necesita prueba: la
// copia no encuentra el original y devuelve ErrNotFound, como con cualquier mensaje
// ya borrado.
func TestLaPurgaEsperaALaCopiaQueLeeElOriginal(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana := seedAccount(ctx, t, st, "ana@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	original := conMensaje(ctx, t, st, ana, key)
	destino, err := st.CreateMailbox(ctx, ana.ID, nil, "Copias")
	if err != nil {
		t.Fatal(err)
	}
	espera, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()

	cuenta, soltarCuenta, finCuenta := retenerEnTx(ctx, t, admin, func(tx pgx.Tx) (int32, error) {
		var pid int32
		err := tx.QueryRow(ctx, `SELECT pg_backend_pid() FROM accounts WHERE id=$1 FOR NO KEY UPDATE`, ana.ID).Scan(&pid)
		return pid, err
	}, nil)
	defer soltarCuenta()
	finCopia := make(chan error, 1)
	go func() {
		_, err := st.CopyMessage(ctx, original.ID, destino.ID)
		finCopia <- err
	}()
	copia := pgtest.EsperarBloqueadaPor(espera, t, admin, cuenta)

	// Marcar el original como borrado (deleted_at) no espera a la copia: KEY SHARE,
	// no SHARE. Va directo y no con DeleteMessage porque este también descuenta el
	// uso de la cuenta, que la prueba tiene retenida.
	marcar, cancelarMarcar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelarMarcar()
	if _, err := admin.Exec(marcar, `UPDATE messages SET deleted_at = now() WHERE id = $1`, original.ID); err != nil {
		t.Fatalf("marcar el original como borrado esperó a la copia o falló: %v", err)
	}

	// La purga del original espera a la copia.
	type purgado struct {
		n         int64
		huerfanas []string
		err       error
	}
	finPurga := make(chan purgado, 1)
	go func() {
		n, huerfanas, err := st.PurgeDeleted(ctx, time.Now().Add(time.Hour))
		finPurga <- purgado{n, huerfanas, err}
	}()
	pgtest.EsperarBloqueadaPor(espera, t, admin, copia)

	soltarCuenta()
	if err := <-finCuenta; err != nil {
		t.Fatal(err)
	}
	if err := <-finCopia; err != nil {
		t.Fatalf("la copia: %v", err)
	}
	if p := <-finPurga; p.err != nil || p.n != 1 || len(p.huerfanas) != 0 {
		t.Fatalf("la purga: n=%d huérfanas=%v err=%v", p.n, p.huerfanas, p.err)
	}

	if refs, _ := contabilidad(ctx, t, admin, key); refs != 1 {
		t.Fatalf("refs=%d, quiero 1: la copia sigue usando el .eml", refs)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE key=$1`, key); n != 0 {
		t.Fatalf("el .eml de la copia está en la cola del almacén (%d)", n)
	}
	if borradas := pasarTrabajador(ctx, t, st); len(borradas) != 0 {
		t.Fatalf("el trabajador borró %v, que usa la copia", borradas)
	}
	copias, err := st.ListMessagesByUID(ctx, destino.ID)
	if err != nil || len(copias) != 1 || copias[0].BlobKey != key {
		t.Fatalf("la carpeta de destino: %v, %v", copias, err)
	}
}

// COPIAR Y MOVER EL MISMO MENSAJE A LA MISMA CARPETA A LA VEZ. MoveMessage,
// MoveMessages y moverHiloTx bloquean la carpeta de destino (uid_next) y después
// cambian el mensaje (mailbox_id y uid, la clave de messages_mailbox_uid_idx, que
// pide FOR UPDATE). Si la copia retuviera el original con KEY SHARE antes de la
// carpeta, cada una esperaría a la otra: PostgreSQL abortaría una con 40P01 y una de
// las dos personas vería un NO de IMAP o un 500. La copia reserva la carpeta primero
// y no toca el original mientras espera.
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió.
func TestCopiarYMoverALaMismaCarpetaNoSeBloqueanEnCruz(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	ana := seedAccount(ctx, t, st, "ana@acme.eu")
	key := emlCompartido(ctx, t, st, "acme", hashCompartido)
	original := conMensaje(ctx, t, st, ana, key)
	carpeta, err := st.CreateMailbox(ctx, ana.ID, nil, "Guardados")
	if err != nil {
		t.Fatal(err)
	}
	espera, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()

	// El movimiento, como MoveMessage: la carpeta primero (y se queda con el UID)…
	var uid int64
	movimiento, mover, finMovimiento := retenerEnTx(ctx, t, admin, func(tx pgx.Tx) (int32, error) {
		var pid int32
		err := tx.QueryRow(ctx, `UPDATE mailboxes SET uid_next = uid_next + 1 WHERE id = $1
			RETURNING pg_backend_pid(), uid_next - 1`, carpeta.ID).Scan(&pid, &uid)
		return pid, err
	}, func(tx pgx.Tx) error {
		// …y el mensaje después. Con la copia reteniendo el original, esto
		// esperaría a la copia y la copia a la carpeta.
		if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '10s'`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE messages SET mailbox_id = $2, uid = $3 WHERE id = $1`, original.ID, carpeta.ID, uid)
		return err
	})
	defer mover()
	finCopia := make(chan error, 1)
	go func() {
		_, err := st.CopyMessage(ctx, original.ID, carpeta.ID)
		finCopia <- err
	}()
	pgtest.EsperarBloqueadaPor(espera, t, admin, movimiento)

	mover()
	if err := <-finMovimiento; err != nil {
		t.Fatalf("mover el original con la copia esperando: %v", err)
	}
	if err := <-finCopia; err != nil {
		t.Fatalf("la copia: %v", err)
	}
	mensajes, err := st.ListMessagesByUID(ctx, carpeta.ID)
	if err != nil || len(mensajes) != 2 {
		t.Fatalf("en «Guardados» tienen que estar el original movido y su copia: %v, %v", mensajes, err)
	}
	if refs, _ := contabilidad(ctx, t, admin, key); refs != 2 {
		t.Fatalf("refs=%d, quiero 2: el original y la copia", refs)
	}
}
