// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// Borrar un proyecto retira sus bases de datos y para sus compilaciones, que es lo que
// promete el panel; lo del proyecto de al lado no se toca.
func TestBorrarProyectoSeLlevaLoQueTieneEnMarcha(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx, fondo := tenantCtx("acme"), context.Background()
	fuera, queda := seedProject(ctx, t, st, "fuera"), seedProject(ctx, t, st, "queda")
	servicio := func(p domain.Project) domain.ManagedService {
		t.Helper()
		m, err := st.ProvisionService(ctx, store.NewServiceRecord{ProjectID: p.ID, Kind: domain.ServicePostgres, Name: "db"}, 0)
		if err != nil {
			t.Fatalf("ProvisionService: %v", err)
		}
		if err := st.MarkServiceReady(fondo, "acme", m.ID, m.UpdatedAt, nil, []byte("x")); err != nil {
			t.Fatalf("MarkServiceReady: %v", err)
		}
		return m
	}
	base, vecina := servicio(fuera), servicio(queda)
	compila, otra := seedBuild(ctx, t, st, fuera.ID), seedBuild(ctx, t, st, queda.ID)

	if err := st.DeleteProject(ctx, fuera.ID); err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}

	pend, err := st.ListPendingServices(fondo, 10)
	if err != nil {
		t.Fatalf("ListPendingServices: %v", err)
	}
	if len(pend) != 1 || pend[0].ID != base.ID || pend[0].Status != domain.ServiceDeleting {
		t.Errorf("servicios en la cola del controlador = %+v; se esperaba solo la base borrada", pend)
	}
	if got, _ := st.GetService(ctx, vecina.ID); got.Status != domain.ServiceReady {
		t.Errorf("la base del otro proyecto quedó %q", got.Status)
	}
	if b, _ := st.GetBuild(ctx, compila.ID); b.Status != domain.BuildCanceled {
		t.Errorf("la compilación del proyecto borrado quedó %q", b.Status)
	}
	if b, _ := st.GetBuild(ctx, otra.ID); b.Status != domain.BuildQueued {
		t.Errorf("la compilación del otro proyecto quedó %q", b.Status)
	}
}
