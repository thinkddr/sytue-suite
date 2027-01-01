// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// orgConMiembro crea una organización con una persona dentro: sin miembros,
// suspenderla o eliminarla no pregunta nada a Rooms.
func orgConMiembro(ctx context.Context, t *testing.T, st *store.Store, slug string) (domain.Organization, domain.User) {
	t.Helper()
	u := seedUser(ctx, t, st, "miembro@"+slug+".example")
	org, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: slug, Name: slug})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	return org, u
}

// retiradaConfirmada dice si la organización tiene escrito que Rooms confirmó la
// retirada de sus miembros (matrix_revoked_at, mig 0134).
func retiradaConfirmada(ctx context.Context, t *testing.T, st *store.Store, orgID string) bool {
	t.Helper()
	var confirmada bool
	if err := st.DB().QueryRow(ctx, `SELECT matrix_revoked_at IS NOT NULL FROM organizations WHERE id = $1`, orgID).Scan(&confirmada); err != nil {
		t.Fatal(err)
	}
	return confirmada
}

// retiradasDe son las retiradas de una organización que hay en el outbox para una
// persona.
func retiradasDe(ctx context.Context, t *testing.T, st *store.Store, userID, slug string) []eventoMatrix {
	t.Helper()
	var out []eventoMatrix
	for _, e := range eventosMatrixDe(ctx, t, st, userID) {
		if e.tipo == store.MatrixAccessRevoked && e.cambio.Tenant == slug && e.cambio.Status == "removed" {
			out = append(out, e)
		}
	}
	return out
}

// Eliminar desde la plataforma una organización suspendida cuya retirada Rooms
// confirmó al suspenderla no espera a Rooms: con Rooms caído se elimina, Rooms no
// recibe nada en el momento y la retirada de cada miembro queda en el outbox, con
// versión mayor que la de la suspensión. No hace esperar a la purga de la cuenta
// de nadie. Reactivarla después borra la marca y encola las activaciones detrás.
func TestEliminarUnaOrganizacionSuspendidaNoEsperaARooms(t *testing.T) {
	t.Parallel()
	st, ctx, rooms, vistas := conRoomsConmutable(t)
	org, u := orgConMiembro(ctx, t, st, "eliminar-suspendida")
	caido := errors.New("rooms caído")

	rooms(nil)
	if _, err := st.SetOrgStatus(ctx, nil, org.ID, domain.StatusSuspended); err != nil {
		t.Fatalf("suspender con Rooms en pie: %v", err)
	}
	if len(*vistas) != 1 || (*vistas)[0].Subject != u.ID || (*vistas)[0].Tenant != org.Slug || (*vistas)[0].Status != "removed" {
		t.Fatalf("al suspender Rooms vio %+v; quiero la retirada de %s en %s", *vistas, u.ID, org.Slug)
	}
	suspension := (*vistas)[0].Version
	if !retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("suspendida con Rooms en pie y sin la marca de retirada confirmada")
	}

	rooms(caido)
	*vistas = nil
	got, err := st.SetOrgStatus(ctx, nil, org.ID, domain.StatusDeleted)
	if err != nil {
		t.Fatalf("eliminar una suspendida con Rooms caído: %v", err)
	}
	if got.Status != domain.StatusDeleted {
		t.Fatalf("tras eliminarla: %+v; quiero deleted", got)
	}
	if len(*vistas) != 0 {
		t.Fatalf("eliminar una suspendida llamó a Rooms: %+v", *vistas)
	}
	r := retiradasDe(ctx, t, st, u.ID, org.Slug)
	if len(r) != 1 || r[0].tenant != org.Slug || r[0].procesado || r[0].cambio.Version <= suspension {
		t.Fatalf("retiradas en el outbox = %+v; quiero una de %s, sin entregar, con versión mayor que %d", r, org.Slug, suspension)
	}
	if desde, err := st.RevocacionMatrixPendiente(ctx, u.ID); err != nil || !desde.IsZero() {
		t.Fatalf("RevocacionMatrixPendiente = %v, %v; la retirada de una organización no hace esperar a la purga", desde, err)
	}
	if !retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("eliminarla por el outbox borró la marca de la suspensión")
	}

	// Reactivarla: la marca se va y la activación sale detrás de la retirada.
	rooms(nil)
	if _, err := st.SetOrgStatus(ctx, nil, org.ID, domain.StatusActive); err != nil {
		t.Fatalf("reactivar: %v", err)
	}
	if retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("reactivada y con la marca de retirada confirmada")
	}
	ev := eventosMatrixDe(ctx, t, st, u.ID)
	if ultimo := ev[len(ev)-1]; ultimo.tipo != store.MatrixAccessActive || ultimo.cambio.Tenant != org.Slug || ultimo.cambio.Version <= r[0].cambio.Version {
		t.Fatalf("la orden más nueva de %s es %+v; quiero su activación en %s, detrás de la retirada %d", u.ID, ultimo, org.Slug, r[0].cambio.Version)
	}
}

// Una organización suspendida sin el guardián de Rooms (antes del 2026-11-26, o
// con el guardián quitado) nunca mandó la retirada de sus miembros: no se sabe si
// Rooms la tiene, así que eliminarla espera a Rooms como siempre. Con Rooms caído
// falla cerrada y no cambia nada; con Rooms en pie se elimina y queda la marca.
func TestEliminarUnaOrganizacionSuspendidaSinGuardianEsperaARooms(t *testing.T) {
	t.Parallel()
	st, ctx, rooms, vistas := conRoomsConmutable(t)
	org, u := orgConMiembro(ctx, t, st, "suspendida-sin-guardian")
	caido := errors.New("rooms caído")

	st.SetExternalAccessGuard(store.ExternalAccessGuard{})
	if _, err := st.SetOrgStatus(ctx, nil, org.ID, domain.StatusSuspended); err != nil {
		t.Fatalf("suspender sin guardián: %v", err)
	}
	if retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("suspendida sin guardián y con la marca de retirada confirmada")
	}

	rooms(caido)
	if _, err := st.SetOrgStatus(ctx, nil, org.ID, domain.StatusDeleted); !errors.Is(err, caido) {
		t.Fatalf("eliminar con Rooms caído una suspendida sin confirmar: error = %v; quiero %v", err, caido)
	}
	if got, err := st.GetOrgByID(ctx, org.ID); err != nil || got.Status != domain.StatusSuspended {
		t.Fatalf("tras el fallo: %+v, %v; quiero la organización suspendida", got, err)
	}
	if len(*vistas) != 1 || (*vistas)[0].Subject != u.ID || (*vistas)[0].Tenant != org.Slug || !(*vistas)[0].Sincrona {
		t.Fatalf("Rooms vio %+v; quiero la retirada síncrona de %s en %s", *vistas, u.ID, org.Slug)
	}
	if r := retiradasDe(ctx, t, st, u.ID, org.Slug); len(r) != 0 {
		t.Fatalf("la eliminación fallida dejó retiradas en el outbox: %+v", r)
	}

	rooms(nil)
	if _, err := st.SetOrgStatus(ctx, nil, org.ID, domain.StatusDeleted); err != nil {
		t.Fatalf("eliminar con Rooms en pie: %v", err)
	}
	if !retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("eliminada esperando a Rooms y sin la marca de retirada confirmada")
	}
}

// Los ajustes de la organización (la consola de quien la administra) escriben la
// marca al suspenderla con Rooms en pie, la conservan al renombrarla suspendida y
// la borran al reactivarla. Sin guardián no la escriben: no se confirmó nada.
func TestLosAjustesDeLaOrganizacionLlevanLaMarcaDeRooms(t *testing.T) {
	t.Parallel()
	st, ctx, rooms, _ := conRoomsConmutable(t)
	org, _ := orgConMiembro(ctx, t, st, "ajustes-marca")

	rooms(nil)
	if _, err := st.UpdateOrgSettings(ctx, nil, org.ID, "Acme", domain.StatusSuspended); err != nil {
		t.Fatal(err)
	}
	if !retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("suspendida desde los ajustes con Rooms en pie y sin la marca")
	}
	rooms(errors.New("rooms caído"))
	if _, err := st.UpdateOrgSettings(ctx, nil, org.ID, "Acme renombrada", domain.StatusSuspended); err != nil {
		t.Fatal(err)
	}
	if !retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("renombrarla suspendida borró la marca")
	}
	rooms(nil)
	if _, err := st.UpdateOrgSettings(ctx, nil, org.ID, "Acme", domain.StatusActive); err != nil {
		t.Fatal(err)
	}
	if retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("reactivada desde los ajustes y con la marca")
	}

	st.SetExternalAccessGuard(store.ExternalAccessGuard{})
	if _, err := st.UpdateOrgSettings(ctx, nil, org.ID, "Acme", domain.StatusSuspended); err != nil {
		t.Fatal(err)
	}
	if retiradaConfirmada(ctx, t, st, org.ID) {
		t.Fatal("suspendida desde los ajustes sin guardián y con la marca")
	}
}
