// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"encoding/json"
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

// La baja que pide la persona y la supresión RGPD no esperan a Rooms (ADR 0091,
// enmienda del 2026-12-07). Estas pruebas cubren contra PostgreSQL lo que la
// unitaria (TestLaBajaPedidaPorLaPersonaNoEsperaARooms) no puede: la fila real
// del outbox y la espera de la purga. La entrega del repartidor, con el cableado
// de cmd/id/main.go, la cubre TestElRepartidorEntregaARoomsLaRevocacionAplazada
// (internal/http).

// conOutboxYRoomsCaido monta un Sytue ID con el outbox de Matrix y un guardián
// que siempre falla, y devuelve también las revocaciones que vio Rooms.
func conOutboxYRoomsCaido(t *testing.T) (*store.Store, *pgtest.Harness, context.Context, *[]store.MatrixAccessChange) {
	t.Helper()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	if err := events.Migrate(h.DSN); err != nil {
		t.Fatal(err)
	}
	st, ctx := store.New(h.Pool), context.Background()
	var vistas []store.MatrixAccessChange
	st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(_ context.Context, c store.MatrixAccessChange) error {
		vistas = append(vistas, c)
		return store.ErrRoomsNoContesta
	}})
	return st, h, ctx, &vistas
}

// eventoMatrix es una fila del outbox de Matrix de una cuenta.
type eventoMatrix struct {
	tipo, tenant string
	cambio       store.MatrixAccessChange
	procesado    bool
}

func eventosMatrixDe(ctx context.Context, t *testing.T, st *store.Store, userID string) []eventoMatrix {
	t.Helper()
	rows, err := st.DB().Query(ctx, `SELECT type, tenant, payload, processed_at IS NOT NULL FROM events_outbox
		WHERE payload->>'subject' = $1 ORDER BY (payload->>'version')::bigint`, userID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []eventoMatrix
	for rows.Next() {
		var e eventoMatrix
		var payload []byte
		if err := rows.Scan(&e.tipo, &e.tenant, &payload, &e.procesado); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(payload, &e.cambio); err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func estadoDe(ctx context.Context, t *testing.T, st *store.Store, userID string) string {
	t.Helper()
	var estado string
	if err := st.DB().QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, userID).Scan(&estado); err != nil {
		t.Fatal(err)
	}
	return estado
}

// enOrgConSupresion mete a la persona en una organización nueva y le abre una
// solicitud RGPD de supresión, sin iniciarla.
func enOrgConSupresion(ctx context.Context, t *testing.T, st *store.Store, user domain.User, slug string) (org domain.Organization, solicitud string) {
	t.Helper()
	org, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: slug, Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: user.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	sol, err := st.CrearSolicitudRGPD(ctx, store.SolicitudRGPD{
		OrgID: org.ID, SubjectUserID: user.ID, SubjectEmail: user.Email,
		Kind: store.SolicitudSupresion, Channel: "email", ReceivedAt: time.Now(),
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	return org, sol.ID
}

// Con Rooms caído, «Borrar mi cuenta» se confirma y deja en el outbox
// exactamente la revocación que vio Rooms, con su misma versión y sin ninguna
// activación detrás.
func TestLaBajaPropiaNoEsperaARooms(t *testing.T) {
	t.Parallel()
	st, _, ctx, vistas := conOutboxYRoomsCaido(t)
	user := seedUser(ctx, t, st, "se-va-sin-rooms@acme.example")

	var borrada bool
	if err := st.InTx(ctx, func(q pg.Querier) (err error) {
		borrada, err = st.BorrarCuentaPropia(ctx, q, user.ID)
		return err
	}); err != nil || !borrada {
		t.Fatalf("la baja propia esperó a Rooms: borrada=%v, %v", borrada, err)
	}
	if e := estadoDe(ctx, t, st, user.ID); e != string(domain.StatusDeleted) {
		t.Fatalf("tras la baja la cuenta está %q", e)
	}
	if len(*vistas) != 1 {
		t.Fatalf("Rooms vio %+v; quiero un intento", *vistas)
	}
	vista := (*vistas)[0]
	ev := eventosMatrixDe(ctx, t, st, user.ID)
	if len(ev) != 1 || ev[0].tipo != store.MatrixAccessRevoked || ev[0].tenant != "" || ev[0].cambio != vista || ev[0].procesado {
		t.Fatalf("outbox = %+v; quiero solo la revocación que vio Rooms, %+v, sin procesar", ev, vista)
	}
	if desde, err := st.RevocacionMatrixPendiente(ctx, user.ID); err != nil || desde.IsZero() {
		t.Fatalf("RevocacionMatrixPendiente = %v, %v; quiero la hora a la que se encoló", desde, err)
	}
}

// Las bajas que no se confirman no dejan revocación en el outbox: la de
// administración porque falla cerrada, y la propia que se deshace porque la
// fila se va con la transacción. En las dos la cuenta sigue activa y queda la
// activación de versión mayor que compensa lo que Rooms pudo aplicar.
func TestLasBajasQueNoSeConfirmanNoDejanRevocacion(t *testing.T) {
	t.Parallel()
	otroFallo := errors.New("otro paso de la baja falló")
	for _, caso := range []struct {
		nombre    string
		baja      func(context.Context, *store.Store, string) error
		quiereErr error
	}{
		{
			nombre: "cerrar por administración", quiereErr: store.ErrRoomsNoContesta,
			baja: func(ctx context.Context, st *store.Store, id string) error {
				_, err := st.CloseUser(ctx, nil, id, "", "por administración")
				return err
			},
		},
		{
			nombre: "baja propia que se deshace", quiereErr: otroFallo,
			baja: func(ctx context.Context, st *store.Store, id string) error {
				return st.InTx(ctx, func(q pg.Querier) error {
					if _, err := st.BorrarCuentaPropia(ctx, q, id); err != nil {
						return err
					}
					return otroFallo
				})
			},
		},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			st, _, ctx, vistas := conOutboxYRoomsCaido(t)
			user := seedUser(ctx, t, st, "no-se-va@acme.example")
			if err := caso.baja(ctx, st, user.ID); !errors.Is(err, caso.quiereErr) {
				t.Fatalf("error = %v; quiero %v", err, caso.quiereErr)
			}
			if e := estadoDe(ctx, t, st, user.ID); e != string(domain.StatusActive) {
				t.Fatalf("una baja sin confirmar dejó la cuenta %q", e)
			}
			if len(*vistas) != 1 {
				t.Fatalf("Rooms vio %+v; quiero un intento", *vistas)
			}
			ev := eventosMatrixDe(ctx, t, st, user.ID)
			if len(ev) != 1 || ev[0].tipo != store.MatrixAccessActive || ev[0].cambio.Version <= (*vistas)[0].Version {
				t.Fatalf("outbox = %+v; quiero solo la activación que compensa la revocación %d", ev, (*vistas)[0].Version)
			}
		})
	}
}

// La supresión RGPD tampoco espera a Rooms, pero la anonimización sí: no se
// purga mientras la revocación siga sin confirmar. Confirmada, se purga y se
// pide a Rooms, con versión mayor, que borre lo que custodia de la persona
// (estado «deleted»: matrix_recovery_keys y matrix_recovery_wrappers, ver
// services/rooms/internal/store/matrix_lifecycle.go). Esa no cuenta como
// revocación pendiente.
func TestLaSupresionRGPDNoEsperaARoomsYLaPurgaSi(t *testing.T) {
	t.Parallel()
	st, _, ctx, vistas := conOutboxYRoomsCaido(t)
	user := seedUser(ctx, t, st, "suprimir-sin-rooms@acme.example")
	org, sol := enOrgConSupresion(ctx, t, st, user, "supresion-sin-rooms")
	if _, err := st.IniciarSupresionRGPD(ctx, org.ID, sol, ""); err != nil {
		t.Fatalf("la supresión esperó a Rooms: %v", err)
	}
	if e := estadoDe(ctx, t, st, user.ID); e != string(domain.StatusDeleted) {
		t.Fatalf("tras la supresión la cuenta está %q", e)
	}
	if err := st.MarcarDatosPersonalesBorrados(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if p, err := st.PurgarCuentaPropia(ctx, user.ID, time.Now()); err != nil || p != nil {
		t.Fatalf("purgó sin que Rooms confirmara la revocación: %v, %v", p, err)
	}

	// Rooms vuelve y el repartidor la entrega.
	if _, err := st.DB().Exec(ctx, `UPDATE events_outbox SET processed_at = now()
		WHERE type = $1 AND payload->>'subject' = $2`, store.MatrixAccessRevoked, user.ID); err != nil {
		t.Fatal(err)
	}
	if p, err := st.PurgarCuentaPropia(ctx, user.ID, time.Now()); err != nil || p == nil {
		t.Fatalf("confirmada la revocación, no purgó: %v, %v", p, err)
	}
	revocada := (*vistas)[0].Version
	var borrado *eventoMatrix
	for _, e := range eventosMatrixDe(ctx, t, st, user.ID) {
		if e.tipo == store.MatrixAccessRevoked && e.cambio.Status == "deleted" {
			borrado = &e
		}
	}
	if borrado == nil || borrado.tenant != "" || borrado.procesado || borrado.cambio.Version <= revocada {
		t.Fatalf("la purga no pidió a Rooms que borre lo que custodia (estado deleted, versión mayor que %d): %+v", revocada, borrado)
	}
	if desde, err := st.RevocacionMatrixPendiente(ctx, user.ID); err != nil || !desde.IsZero() {
		t.Fatalf("RevocacionMatrixPendiente = %v, %v tras la purga; el borrado no corta ningún acceso", desde, err)
	}
}

// Una supresión RGPD sobre una cuenta que ya estaba cerrada encola una
// revocación nueva sin tocar closed_at. Lo que espera la purga se mide desde esa
// fila del outbox: medido desde closed_at, una caída de Rooms de minutos parecía
// de meses y el barrido escribía un error que mandaba a buscar un 409.
func TestLaEsperaARoomsSeMideDesdeElOutbox(t *testing.T) {
	t.Parallel()
	st, _, ctx, _ := conOutboxYRoomsCaido(t)
	user := seedUser(ctx, t, st, "cerrada-hace-meses@acme.example")
	org, sol := enOrgConSupresion(ctx, t, st, user, "supresion-de-cerrada")
	// Cerrada por administración hace dos meses, con Rooms en pie.
	guardian := store.ExternalAccessGuard{Apply: func(context.Context, store.MatrixAccessChange) error { return nil }}
	st.SetExternalAccessGuard(guardian)
	if _, err := st.CloseUser(ctx, nil, user.ID, "", "por administración"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(ctx, `UPDATE users SET closed_at = now() - interval '60 days' WHERE id = $1`, user.ID); err != nil {
		t.Fatal(err)
	}
	// La supresión, con Rooms caído.
	guardian.Apply = func(context.Context, store.MatrixAccessChange) error { return store.ErrRoomsNoContesta }
	st.SetExternalAccessGuard(guardian)
	antes := time.Now()
	if _, err := st.IniciarSupresionRGPD(ctx, org.ID, sol, ""); err != nil {
		t.Fatal(err)
	}
	desde, err := st.RevocacionMatrixPendiente(ctx, user.ID)
	if err != nil || desde.Before(antes.Add(-time.Second)) {
		t.Fatalf("RevocacionMatrixPendiente = %v, %v; quiero la hora a la que la supresión encoló la revocación (después de %v)", desde, err, antes)
	}
}

// Quitar el guardián un rato (la salida de operations para una caída larga de
// Rooms) no hace que la purga se salte la espera ni el borrado en Rooms: con el
// outbox en la base, la purga espera la revocación que quedó pendiente y, al
// anonimizar, encola el «deleted», que sale cuando el guardián vuelve.
func TestQuitarElGuardianNoSaltaLaEsperaDeLaPurga(t *testing.T) {
	t.Parallel()
	st, _, ctx, _ := conOutboxYRoomsCaido(t)
	user := seedUser(ctx, t, st, "sin-guardian@acme.example")
	org, sol := enOrgConSupresion(ctx, t, st, user, "supresion-sin-guardian")
	if _, err := st.IniciarSupresionRGPD(ctx, org.ID, sol, ""); err != nil {
		t.Fatal(err)
	}
	if err := st.MarcarDatosPersonalesBorrados(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	st.SetExternalAccessGuard(store.ExternalAccessGuard{})

	if desde, err := st.RevocacionMatrixPendiente(ctx, user.ID); err != nil || desde.IsZero() {
		t.Fatalf("sin guardián, RevocacionMatrixPendiente = %v, %v; quiero la revocación que sigue en el outbox", desde, err)
	}
	if p, err := st.PurgarCuentaPropia(ctx, user.ID, time.Now()); err != nil || p != nil {
		t.Fatalf("sin guardián, purgó con la revocación pendiente: %v, %v", p, err)
	}
	if _, err := st.DB().Exec(ctx, `UPDATE events_outbox SET processed_at = now()
		WHERE type = $1 AND payload->>'subject' = $2`, store.MatrixAccessRevoked, user.ID); err != nil {
		t.Fatal(err)
	}
	if p, err := st.PurgarCuentaPropia(ctx, user.ID, time.Now()); err != nil || p == nil {
		t.Fatalf("confirmada la revocación, no purgó: %v, %v", p, err)
	}
	var borrado bool
	for _, e := range eventosMatrixDe(ctx, t, st, user.ID) {
		borrado = borrado || (e.tipo == store.MatrixAccessRevoked && e.cambio.Status == "deleted" && !e.procesado)
	}
	if !borrado {
		t.Fatalf("sin guardián, la purga no encoló el borrado en Rooms: %+v", eventosMatrixDe(ctx, t, st, user.ID))
	}
}
