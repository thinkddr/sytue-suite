// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// Se cobra lo que estuvo encendido: ni la pausa, ni las horas en que servía otra versión.
func TestNoSeCobraLoQueNoEstabaEncendido(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	fondo := context.Background()
	ctx := tenancy.Into(fondo, tenancy.Tenant{Slug: "acme"})
	p, err := st.CreateProject(ctx, store.NewProjectRecord{
		Slug: "web", Name: "web", GitProvider: domain.GitGeneric, ProductionRef: "main", Framework: domain.FrameworkDetect,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	despliega := func() domain.Deployment {
		t.Helper()
		d, err := st.CreateDeployment(ctx, store.NewDeploymentRecord{ProjectID: p.ID, Target: domain.TargetProduction, GitRef: "main", ImageRef: "rg/web:1"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.PromoteBuilt(ctx, d.ID); err != nil {
			t.Fatal(err)
		}
		return d
	}
	hace := func(id uuid.UUID, d time.Duration) { // la última medición fue hace d
		t.Helper()
		maintExec(t, h.Pool, `UPDATE deployments SET metered_at=$2 WHERE id=$1`, id, time.Now().Add(-d))
	}
	// cobra mide como el controlador y devuelve los minutos que se cobrarían.
	cobra := func() int {
		t.Helper()
		now := time.Now().UTC()
		w, err := st.ClaimComputeUsage(fondo, now, 0, 2*time.Hour, 10)
		if err != nil || len(w) != 1 {
			t.Fatalf("ClaimComputeUsage = %v, %v", w, err)
		}
		return int(now.Sub(w[0].Since).Minutes())
	}

	uno := despliega()
	hace(uno.ID, 30*time.Minute)
	if got := cobra(); got != 30 {
		t.Errorf("en marcha: %d minutos", got)
	}
	enPausa := func(v bool) {
		t.Helper()
		if _, err := st.UpdateProject(ctx, p.ID, store.UpdateProjectRecord{Paused: &v}); err != nil {
			t.Fatal(err)
		}
	}
	hace(uno.ID, time.Hour)
	enPausa(false) // no lo estaba: no regala nada
	if got := cobra(); got != 60 {
		t.Errorf("«reanudar» uno en marcha deja en %d los 60 minutos", got)
	}
	enPausa(true)
	hace(uno.ID, time.Hour)
	enPausa(false)
	if got := cobra(); got != 0 {
		t.Errorf("la hora en pausa se cobra: %d minutos", got)
	}

	// Una segunda versión sirve una hora; se vuelve a la primera.
	dos := despliega()
	hace(uno.ID, time.Hour)
	hace(dos.ID, 0)
	if _, err := st.Promote(ctx, uno.ID); err != nil {
		t.Fatal(err)
	}
	if got := cobra(); got != 0 {
		t.Errorf("volver a una versión cobra otra vez la hora de la que servía: %d minutos", got)
	}
}

// El reparto por proyecto suma el total, con cualquier número de mediciones.
func TestElRepartoPorProyectoSumaElTotal(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenancy.Into(t.Context(), tenancy.Tenant{Slug: "acme"})
	desde := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	ids := make([]*uuid.UUID, 1, 3) // el primero, sin proyecto
	for _, slug := range []string{"web", "api"} {
		p, err := st.CreateProject(ctx, store.NewProjectRecord{
			Slug: slug, Name: slug, GitProvider: domain.GitGeneric, ProductionRef: "main", Framework: domain.FrameworkDetect,
		}, 0)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, &p.ID)
	}
	for i, id := range ids {
		maintExec(t, h.Pool, `
			INSERT INTO usage_records (tenant, project_id, metric, quantity, unit, period_from, period_to)
			SELECT 'acme', $1::uuid, 'compute_gb_hours', $2::numeric, 'gb_hours', $3::timestamptz + n * interval '5 minutes', $3::timestamptz + (n+1) * interval '5 minutes'
			FROM generate_series(0, 1999) n`, id, i+1, desde)
	}
	hasta := desde.AddDate(0, 1, 0)
	total, err := st.SummarizeUsage(ctx, desde, hasta)
	if err != nil || len(total) != 1 || total[0].ProjectID != nil || total[0].Total != 12000 {
		t.Fatalf("total = %+v, %v", total, err)
	}
	partes, err := st.SummarizeUsageByProject(ctx, desde, hasta)
	if err != nil || len(partes) != 3 {
		t.Fatalf("partes = %+v, %v", partes, err)
	}
	var suma float64
	for _, u := range partes {
		suma += u.Total
	}
	if suma != total[0].Total {
		t.Errorf("las partes suman %v y el total es %v", suma, total[0].Total)
	}

	// Tiene consumo y nunca abrió la facturación: se le factura igual.
	if ts, err := st.ListTenantsToInvoice(t.Context(), desde, hasta, 0); err != nil || !slices.Equal(ts, []string{"acme"}) {
		t.Errorf("organizaciones por facturar = %v, %v", ts, err)
	}
}
