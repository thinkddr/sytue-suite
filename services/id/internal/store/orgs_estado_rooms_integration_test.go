// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Renombrar una organización ya suspendida no espera a Rooms: los ajustes de la
// organización mandan siempre nombre y estado, y decidir por el estado que queda
// volvía a revocar a todos sus miembros, así que con Rooms caído un cambio de
// nombre daba 503. Suspender una activa sigue esperando a Rooms y, si no confirma,
// no cambia nada (ni el nombre, que va en la misma transacción).
func TestRenombrarUnaOrganizacionSuspendidaNoEsperaARooms(t *testing.T) {
	t.Parallel()
	// Con el outbox: reactivar encola ahí las activaciones, y un fallo de Rooms
	// encola la que compensa la revocación que pudo aplicar.
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	if err := events.Migrate(h.DSN); err != nil {
		t.Fatal(err)
	}
	st, ctx := store.New(h.Pool), context.Background()
	user := seedUser(ctx, t, st, "rooms-caido@acme.example")
	org, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "rooms-caido", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: user.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	caido := errors.New("rooms caído")
	var llamadas []store.MatrixAccessChange
	rooms := func(err error) {
		st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(_ context.Context, c store.MatrixAccessChange) error {
			llamadas = append(llamadas, c)
			return err
		}})
	}

	// Con Rooms caído, suspender una activa falla cerrada y no cambia nada.
	rooms(caido)
	if _, err := st.UpdateOrgSettings(ctx, nil, org.ID, "Acme nueva", domain.StatusSuspended); !errors.Is(err, caido) {
		t.Fatalf("suspender con Rooms caído: error = %v; quiero %v", err, caido)
	}
	if got, err := st.GetOrgByID(ctx, org.ID); err != nil || got.Status != domain.StatusActive || got.Name != "Acme" {
		t.Fatalf("tras el fallo: %+v, %v; quiero Acme activa", got, err)
	}
	if len(llamadas) != 1 || llamadas[0].Subject != user.ID || llamadas[0].Tenant != org.Slug || llamadas[0].Status != "removed" {
		t.Fatalf("Rooms vio %+v; quiero la retirada de %s en %s", llamadas, user.ID, org.Slug)
	}

	// Con Rooms en pie, se suspende.
	rooms(nil)
	if _, err := st.UpdateOrgSettings(ctx, nil, org.ID, "Acme", domain.StatusSuspended); err != nil {
		t.Fatalf("suspender con Rooms en pie: %v", err)
	}

	// Renombrarla suspendida, con Rooms caído: sale, y Rooms ni se entera.
	rooms(caido)
	llamadas = nil
	got, err := st.UpdateOrgSettings(ctx, nil, org.ID, "Acme renombrada", domain.StatusSuspended)
	if err != nil {
		t.Fatalf("renombrar una suspendida con Rooms caído: %v", err)
	}
	if got.Name != "Acme renombrada" || got.Status != domain.StatusSuspended {
		t.Fatalf("tras renombrar: %+v; quiero «Acme renombrada» suspendida", got)
	}
	if len(llamadas) != 0 {
		t.Fatalf("renombrar una suspendida llamó a Rooms: %+v", llamadas)
	}

	// Reactivarla tampoco espera a Rooms: la activación va por el outbox.
	if _, err := st.UpdateOrgSettings(ctx, nil, org.ID, "Acme renombrada", domain.StatusActive); err != nil {
		t.Fatalf("reactivar con Rooms caído: %v", err)
	}
	if len(llamadas) != 0 {
		t.Fatalf("reactivar llamó a Rooms en el momento: %+v", llamadas)
	}
}
