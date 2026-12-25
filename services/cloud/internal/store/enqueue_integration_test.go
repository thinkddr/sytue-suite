// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store

import (
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// Si el despliegue no se puede crear, su compilación tampoco queda en la cola: se
// ejecutaría y se cobraría para nadie.
func TestUnaCompilacionNoSeQuedaSinDespliegue(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := New(h.Pool)
	ctx := tenancy.Into(t.Context(), tenancy.Tenant{Slug: "acme"})
	p, err := st.CreateProject(ctx, NewProjectRecord{
		Slug: "web", Name: "web", GitProvider: domain.GitGeneric, ProductionRef: "main", Framework: domain.FrameworkDetect,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, d, err := st.EnqueueDeployment(ctx, NewBuildRecord{ProjectID: p.ID, GitRef: "main"},
		NewDeploymentRecord{ProjectID: p.ID, Target: domain.TargetProduction, GitRef: "main"})
	if err != nil || d.BuildID == nil || *d.BuildID != b.ID {
		t.Fatalf("EnqueueDeployment = %v, %v, %v", b.ID, d.BuildID, err)
	}
	if _, _, err := st.EnqueueDeployment(ctx, NewBuildRecord{ProjectID: p.ID, GitRef: "main"},
		NewDeploymentRecord{ProjectID: p.ID, Target: "otro", GitRef: "main"}); err == nil {
		t.Fatal("un destino que no existe se ha aceptado")
	}
	if n, _, err := st.ActiveWork(ctx, p.ID, nil); err != nil || n != 1 {
		t.Errorf("%d compilaciones en la cola, %v; se esperaba la primera y ninguna más", n, err)
	}
}
