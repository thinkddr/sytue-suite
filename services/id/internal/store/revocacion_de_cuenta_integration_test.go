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

// conRoomsConmutable monta un Sytue ID con el outbox de Matrix y devuelve el
// interruptor del guardián (nil: Rooms en pie; un error: Rooms caído con ese
// error) y lo que Rooms ha visto.
func conRoomsConmutable(t *testing.T) (*store.Store, context.Context, func(error), *[]store.MatrixAccessChange) {
	t.Helper()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	if err := events.Migrate(h.DSN); err != nil {
		t.Fatal(err)
	}
	st, ctx := store.New(h.Pool), context.Background()
	var vistas []store.MatrixAccessChange
	rooms := func(fallo error) {
		st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(_ context.Context, c store.MatrixAccessChange) error {
			vistas = append(vistas, c)
			return fallo
		}})
	}
	return st, ctx, rooms, &vistas
}

// Un PATCH de SCIM de atributos de una cuenta suspendida no espera a Rooms:
// UpdateUser recibe siempre el estado, y decidir por el que queda volvía a
// revocarla, así que con Rooms caído un cambio de puesto daba 503. Dejar de estar
// activa sigue esperando a Rooms y, si no confirma, no cambia nada (ni el puesto,
// que va en la misma transacción). Reactivarla no lo espera: la activación va al
// outbox.
func TestUnPATCHDeAtributosDeUnaCuentaSuspendidaNoEsperaARooms(t *testing.T) {
	t.Parallel()
	st, ctx, rooms, vistas := conRoomsConmutable(t)
	u := seedUser(ctx, t, st, "patch-suspendida@acme.example")
	caido := errors.New("rooms caído")

	// Con Rooms caído, desaprovisionar (active=false) falla cerrado.
	rooms(caido)
	u.Status, u.Title = domain.StatusSuspended, "Jefa de sala"
	if _, err := st.UpdateUser(ctx, nil, u); !errors.Is(err, caido) {
		t.Fatalf("desaprovisionar con Rooms caído: error = %v; quiero %v", err, caido)
	}
	if got, err := st.GetUserByID(ctx, u.ID); err != nil || got.Status != domain.StatusActive || got.Title != "" {
		t.Fatalf("tras el fallo: %+v, %v; quiero la cuenta activa y sin puesto", got, err)
	}
	if len(*vistas) != 1 || (*vistas)[0].Subject != u.ID || (*vistas)[0].Status != "suspended" || !(*vistas)[0].Sincrona {
		t.Fatalf("Rooms vio %+v; quiero la revocación síncrona de %s", *vistas, u.ID)
	}

	// Con Rooms en pie, se suspende.
	rooms(nil)
	if _, err := st.UpdateUser(ctx, nil, u); err != nil {
		t.Fatalf("desaprovisionar con Rooms en pie: %v", err)
	}

	// El PATCH de atributos de la suspendida, con Rooms caído: sale, y Rooms ni se
	// entera.
	rooms(caido)
	*vistas = nil
	u.Title, u.Department = "Directora de sala", "Sala"
	got, err := st.UpdateUser(ctx, nil, u)
	if err != nil {
		t.Fatalf("PATCH de atributos de una suspendida con Rooms caído: %v", err)
	}
	if got.Status != domain.StatusSuspended || got.Title != "Directora de sala" || got.Department != "Sala" {
		t.Fatalf("tras el PATCH: %+v; quiero la cuenta suspendida con el puesto nuevo", got)
	}
	if len(*vistas) != 0 {
		t.Fatalf("un PATCH de atributos de una suspendida llamó a Rooms: %+v", *vistas)
	}

	// Reactivarla con Rooms caído tampoco lo espera: la activación queda en el
	// outbox.
	u.Status = domain.StatusActive
	if got, err := st.UpdateUser(ctx, nil, u); err != nil || got.Status != domain.StatusActive {
		t.Fatalf("reactivar con Rooms caído: %+v, %v", got, err)
	}
	if len(*vistas) != 0 {
		t.Fatalf("reactivar llamó a Rooms: %+v", *vistas)
	}
	ev := eventosMatrixDe(ctx, t, st, u.ID)
	if len(ev) == 0 || ev[len(ev)-1].tipo != store.MatrixAccessActive {
		t.Fatalf("outbox tras reactivar: %+v; quiero la activación al final", ev)
	}
}

// Sobre una cuenta borrada y purgada, suspenderla desde la plataforma, cerrarla
// otra vez o repetir el DELETE de SCIM no llega a Rooms: el «deleted» que encoló
// la purga sigue siendo la orden más nueva de esa cuenta, y Rooms lo aplica y
// borra las claves custodiadas. Antes, la suspensión salía con versión mayor, el
// «deleted» llegaba viejo y Rooms lo descartaba.
func TestUnaSuspensionSobreUnaCuentaPurgadaNoDejaViejoSuDeleted(t *testing.T) {
	t.Parallel()
	st, ctx, rooms, vistas := conRoomsConmutable(t)
	u := seedUser(ctx, t, st, "purgada@acme.example")
	rooms(nil)
	if err := st.InTx(ctx, func(q pg.Querier) error {
		_, err := st.BorrarCuentaPropia(ctx, q, u.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.MarcarDatosPersonalesBorrados(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if p, err := st.PurgarCuentaPropia(ctx, u.ID, time.Now().Add(time.Minute)); err != nil || p == nil {
		t.Fatalf("no se purgó: %v, %v", p, err)
	}
	borrado := borradosDe(ctx, t, st, u.ID)
	if len(borrado) != 1 {
		t.Fatalf("la purga dejó %+v; quiero su «deleted»", borrado)
	}

	for _, fallo := range []error{nil, errors.New("rooms caído")} {
		rooms(fallo)
		*vistas = nil
		if cambiada, err := st.SetUserStatus(ctx, nil, u.ID, domain.StatusSuspended); err != nil || cambiada {
			t.Fatalf("suspender una purgada (Rooms: %v): %v, %v; quiero false, nil", fallo, cambiada, err)
		}
		if cerrada, err := st.CloseUser(ctx, nil, u.ID, "", "por administración"); err != nil || cerrada {
			t.Fatalf("cerrar una purgada (Rooms: %v): %v, %v; quiero false, nil", fallo, cerrada, err)
		}
		if err := st.DeleteUser(ctx, nil, u.ID); err != nil {
			t.Fatalf("DELETE de SCIM de una purgada (Rooms: %v): %v", fallo, err)
		}
		if len(*vistas) != 0 {
			t.Fatalf("Rooms vio %+v (Rooms: %v); quiero nada", *vistas, fallo)
		}
	}
	ev := eventosMatrixDe(ctx, t, st, u.ID)
	ultimo := ev[len(ev)-1]
	if ultimo.cambio.Status != "deleted" || ultimo.cambio.Version != borrado[0].cambio.Version {
		t.Fatalf("la orden más nueva de la cuenta es %+v; quiero su «deleted» %d", ultimo, borrado[0].cambio.Version)
	}
}

// Una baja propia con Rooms caído deja su revocación en el outbox. Suspender esa
// cuenta borrada desde la plataforma no manda otra encima: la del outbox no se da
// por absorbida por una más nueva que después podía fallar, y la purga sigue
// esperándola.
func TestUnaSuspensionSobreUnaBajaPendienteNoAbsorbeSuRevocacion(t *testing.T) {
	t.Parallel()
	st, ctx, rooms, vistas := conRoomsConmutable(t)
	u := seedUser(ctx, t, st, "baja-pendiente@acme.example")
	rooms(store.ErrRoomsNoContesta)
	if err := st.InTx(ctx, func(q pg.Querier) error {
		_, err := st.BorrarCuentaPropia(ctx, q, u.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	desde, err := st.RevocacionMatrixPendiente(ctx, u.ID)
	if err != nil || desde.IsZero() {
		t.Fatalf("RevocacionMatrixPendiente = %v, %v; quiero la de la baja", desde, err)
	}

	rooms(nil)
	*vistas = nil
	if _, err := st.SetUserStatus(ctx, nil, u.ID, domain.StatusSuspended); err != nil {
		t.Fatal(err)
	}
	if len(*vistas) != 0 {
		t.Fatalf("Rooms vio %+v; quiero nada", *vistas)
	}
	if otra, err := st.RevocacionMatrixPendiente(ctx, u.ID); err != nil || !otra.Equal(desde) {
		t.Fatalf("RevocacionMatrixPendiente = %v, %v; quiero la misma de la baja, %v", otra, err, desde)
	}
}
