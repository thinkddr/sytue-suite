// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// purgadaComoAntesDeD1 cierra la cuenta con Rooms en pie (Rooms ve el
// «suspended») y la anonimiza como lo hacía la purga antes de D1: sin pedir a
// Rooms que borre lo que custodia. Es lo que dejó en Rooms las claves de
// recuperación de quien se fue.
func purgadaComoAntesDeD1(ctx context.Context, t *testing.T, st *store.Store, email string) domain.User {
	t.Helper()
	u := seedUser(ctx, t, st, email)
	if _, err := st.CloseUser(ctx, nil, u.ID, "", "por administración"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(ctx, `UPDATE users SET personal_data_erased_at = now(), purged_at = now(),
		email = id::text || '@cuenta-borrada.invalid' WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}
	return u
}

// borradosDe son las peticiones de borrado en Rooms que hay en el outbox para
// una cuenta.
func borradosDe(ctx context.Context, t *testing.T, st *store.Store, userID string) []eventoMatrix {
	t.Helper()
	var out []eventoMatrix
	for _, e := range eventosMatrixDe(ctx, t, st, userID) {
		if e.tipo == store.MatrixAccessRevoked && e.cambio.Status == "deleted" {
			out = append(out, e)
		}
	}
	return out
}

// Las cuentas purgadas antes de D1 reciben, una vez, la petición de borrado en
// Rooms que la purga no mandó: estado «deleted», de la cuenta entera, con versión
// mayor que la revocación que Rooms ya aplicó y sin entregar todavía. Las
// purgadas después, que ya la tienen, no reciben otra; las que no están purgadas,
// ninguna. Repetirlo no encola nada.
func TestElBorradoEnRoomsDeLasPurgadasAntesDeD1(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	if err := events.Migrate(h.DSN); err != nil {
		t.Fatal(err)
	}
	st, ctx := store.New(h.Pool), context.Background()
	var vistas []store.MatrixAccessChange
	st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(_ context.Context, c store.MatrixAccessChange) error {
		vistas = append(vistas, c)
		return nil
	}})

	// Dos de antes, para que el lote de uno tenga que seguir el cursor.
	antiguas := []domain.User{
		purgadaComoAntesDeD1(ctx, t, st, "antigua-1@acme.example"),
		purgadaComoAntesDeD1(ctx, t, st, "antigua-2@acme.example"),
	}
	suspendida := map[string]int64{}
	for _, v := range vistas {
		suspendida[v.Subject] = v.Version
	}

	// Purgada con D1: su borrado ya está en el outbox.
	reciente := seedUser(ctx, t, st, "reciente@acme.example")
	if err := st.InTx(ctx, func(q pg.Querier) error {
		_, err := st.BorrarCuentaPropia(ctx, q, reciente.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.MarcarDatosPersonalesBorrados(ctx, reciente.ID); err != nil {
		t.Fatal(err)
	}
	if p, err := st.PurgarCuentaPropia(ctx, reciente.ID, time.Now().Add(time.Minute)); err != nil || p == nil {
		t.Fatalf("no se purgó la cuenta de después de D1: %v, %v", p, err)
	}
	if b := borradosDe(ctx, t, st, reciente.ID); len(b) != 1 {
		t.Fatalf("la purga de después de D1 dejó %+v; quiero su borrado", b)
	}

	// Cerrada y sin purgar todavía, y activa: no se tocan.
	cerrada := seedUser(ctx, t, st, "cerrada@acme.example")
	if _, err := st.CloseUser(ctx, nil, cerrada.ID, "", "por administración"); err != nil {
		t.Fatal(err)
	}
	activa := seedUser(ctx, t, st, "activa@acme.example")

	n, err := st.EncolarBorradoMatrixDePurgadas(ctx, 1)
	if err != nil || n != len(antiguas) {
		t.Fatalf("EncolarBorradoMatrixDePurgadas = %d, %v; quiero %d", n, err, len(antiguas))
	}
	for _, u := range antiguas {
		b := borradosDe(ctx, t, st, u.ID)
		if len(b) != 1 || b[0].tenant != "" || b[0].procesado || b[0].cambio.Version <= suspendida[u.ID] {
			t.Fatalf("%s: borrados %+v; quiero uno de la cuenta entera, sin entregar, con versión mayor que %d", u.Email, b, suspendida[u.ID])
		}
	}
	if b := borradosDe(ctx, t, st, reciente.ID); len(b) != 1 {
		t.Fatalf("a la purgada después de D1 se le encoló otro borrado: %+v", b)
	}
	for _, u := range []domain.User{cerrada, activa} {
		if b := borradosDe(ctx, t, st, u.ID); len(b) != 0 {
			t.Fatalf("%s no está purgada y se le pidió el borrado en Rooms: %+v", u.Email, b)
		}
	}
	// Ninguna cuenta pasa a esperar una revocación: el borrado no corta acceso.
	for _, u := range antiguas {
		if desde, err := st.RevocacionMatrixPendiente(ctx, u.ID); err != nil || !desde.IsZero() {
			t.Fatalf("%s: RevocacionMatrixPendiente = %v, %v tras encolar su borrado", u.Email, desde, err)
		}
	}

	if n, err := st.EncolarBorradoMatrixDePurgadas(ctx, 0); err != nil || n != 0 {
		t.Fatalf("repetirlo encoló %d (%v); quiero 0", n, err)
	}

	// Sin guardián —Rooms quitado un rato— pero con el outbox, encola igual: sale
	// cuando vuelva.
	st.SetExternalAccessGuard(store.ExternalAccessGuard{})
	otra := purgadaComoAntesDeD1(ctx, t, st, "antigua-3@acme.example")
	if n, err := st.EncolarBorradoMatrixDePurgadas(ctx, 0); err != nil || n != 1 || len(borradosDe(ctx, t, st, otra.ID)) != 1 {
		t.Fatalf("sin guardián y con outbox encoló %d (%v): %+v", n, err, borradosDe(ctx, t, st, otra.ID))
	}
}

// Una instalación que nunca entregó a Rooms no tiene events_outbox: no hay nada
// que borrar allí, y lo dice en vez de fallar al escribir en una tabla que no
// existe.
func TestSinOutboxNoHayBorradoQuePedirARooms(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st, ctx := store.New(h.Pool), context.Background()
	u := purgadaComoAntesDeD1(ctx, t, st, "sin-rooms@acme.example")
	if n, err := st.EncolarBorradoMatrixDePurgadas(ctx, 0); !errors.Is(err, store.ErrSinOutboxMatrix) || n != 0 {
		t.Fatalf("sin outbox: %d, %v; quiero ErrSinOutboxMatrix", n, err)
	}
	if e := estadoDe(ctx, t, st, u.ID); e != string(domain.StatusDeleted) {
		t.Fatalf("la cuenta quedó %q", e)
	}
}
