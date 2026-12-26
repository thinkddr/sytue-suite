// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)

//go:build integration

package store_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

func proyectoDe(ctx context.Context, t *testing.T, st *store.Store, slug string) uuid.UUID {
	t.Helper()
	p, err := st.CreateProject(ctx, store.NewProjectRecord{
		Slug: slug, Name: slug, GitProvider: domain.GitGeneric,
		ProductionRef: "main", Framework: domain.FrameworkDetect,
	}, 0)
	if err != nil {
		t.Fatalf("CreateProject(%s): %v", slug, err)
	}
	return p.ID
}

// CLOUD-10: otra organización reclama el dominio de la víctima y no lo verifica
// nunca. La víctima puede añadirlo igual; gana quien lo verifica.
func TestDominioPendienteNoOcupa(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	acme, mallory := tenantCtx("acme"), tenantCtx("mallory")
	pa, pm := proyectoDe(acme, t, st, "tienda"), proyectoDe(mallory, t, st, "intruso")

	dm, err := st.AddDomain(mallory, pm, "tienda.example.eu", "t-m")
	if err != nil {
		t.Fatalf("reclamación de mallory: %v", err)
	}
	da, err := st.AddDomain(acme, pa, "tienda.example.eu", "t-a")
	if err != nil {
		t.Fatalf("la dueña no puede añadir su dominio: %v", err)
	}
	if err := st.SetDomainStatus(context.Background(), "acme", da.ID, domain.DomainVerified); err != nil {
		t.Fatalf("verificar el de la dueña: %v", err)
	}
	if err := st.SetDomainStatus(context.Background(), "mallory", dm.ID, domain.DomainVerified); !errors.Is(err, domain.ErrDomainTaken) {
		t.Fatalf("el segundo en verificar tiene que perder: %v", err)
	}
	if _, err := st.AddDomain(mallory, pm, "TIENDA.example.eu", "t-m2"); !errors.Is(err, domain.ErrDomainTaken) {
		t.Fatalf("un dominio ya verificado sigue ocupado: %v", err)
	}
}

// CLOUD-06: cincuenta dominios que nunca se verifican no impiden mirar el 51.
func TestColaDeDominiosSeReparte(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	pid := proyectoDe(ctx, t, st, "web")
	for i := range 50 {
		if _, err := st.AddDomain(ctx, pid, fmt.Sprintf("d%d.example.eu", i), "t"); err != nil {
			t.Fatal(err)
		}
	}
	ultimo, err := st.AddDomain(ctx, pid, "ultimo.example.eu", "t")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.ListPendingDomains(context.Background(), 50); err != nil {
		t.Fatal(err)
	}
	segunda, err := st.ListPendingDomains(context.Background(), 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range segunda {
		if d.ID == ultimo.ID {
			return
		}
	}
	t.Fatalf("la segunda vuelta no recoge el que no se miró (%d dominios)", len(segunda))
}

// Un dominio que se activa o se quita rehace el Ingress de la producción, aunque lleve meses
// desplegada: el controlador solo reaplica las tocadas hace poco.
func TestElDominioLlegaALaProduccionEstable(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st, fondo, ctx := store.New(h.Pool), context.Background(), tenantCtx("acme")
	pid, otro := proyectoDe(ctx, t, st, "web"), proyectoDe(ctx, t, st, "api")
	for _, p := range []uuid.UUID{pid, otro} {
		d, err := st.CreateDeployment(ctx, store.NewDeploymentRecord{ProjectID: p, Target: domain.TargetProduction, GitRef: "main", ImageRef: "rg/web:1"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.PromoteBuilt(ctx, d.ID); err != nil {
			t.Fatal(err)
		}
	}
	// reaplica dice qué proyectos rehace el controlador, y los deja otra vez quietos.
	reaplica := func() []uuid.UUID {
		t.Helper()
		ps, err := st.ListReadyProductions(fondo, time.Now().Add(-5*time.Minute), 0)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]uuid.UUID, 0, len(ps))
		for _, p := range ps {
			out = append(out, p.Project.ID)
		}
		maintExec(t, h.Pool, `UPDATE deployments SET updated_at = now() - interval '90 days'`)
		return out
	}
	reaplica()

	d, err := st.AddDomain(ctx, pid, "a.b-example.eu", "t")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		estado domain.DomainStatus
		quiero []uuid.UUID
	}{{domain.DomainVerified, nil}, {domain.DomainActive, []uuid.UUID{pid}}} {
		if err := st.SetDomainStatus(fondo, "acme", d.ID, c.estado); err != nil {
			t.Fatal(err)
		}
		if got := reaplica(); !slices.Equal(got, c.quiero) {
			t.Errorf("%s: se reaplican %v, quiero %v", c.estado, got, c.quiero)
		}
	}
	// Su certificado se llamaría igual que el que ya está sirviendo.
	if _, err := st.AddDomain(ctx, otro, "a-b.example.eu", "t"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("a-b.example.eu junto a a.b-example.eu: %v", err)
	}
	if _, err := st.AddDomain(tenantCtx("globex"), proyectoDe(tenantCtx("globex"), t, st, "suya"), "a-b.example.eu", "t"); err != nil {
		t.Errorf("en otra organización no choca con nada: %v", err)
	}
	if _, err := st.RemoveDomain(ctx, d.ID); err != nil {
		t.Fatal(err)
	}
	if got := reaplica(); !slices.Equal(got, []uuid.UUID{pid}) {
		t.Errorf("al quitarlo se reaplican %v", got)
	}
}
