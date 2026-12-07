// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)

//go:build integration

package store_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// CLOUD-08 con la decisión del dueño (2026-10-17): el slug de un proyecto borrado
// lo recupera solo su organización hasta que pasen 90 días y se hayan borrado sus
// imágenes; después, cualquiera.
func TestSlugDeProyectoBorradoRetenido(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	acme, mallory := tenantCtx("acme"), tenantCtx("mallory")
	nuevo := func(ctx context.Context) error {
		_, err := st.CreateProject(ctx, store.NewProjectRecord{
			Slug: "tienda", Name: "tienda", GitProvider: domain.GitGeneric,
			ProductionRef: "main", Framework: domain.FrameworkDetect,
		}, 0)
		return err
	}
	if err := nuevo(acme); err != nil {
		t.Fatalf("alta: %v", err)
	}
	ps, err := st.ListProjects(acme)
	if err != nil || len(ps) != 1 {
		t.Fatalf("ListProjects: %v %v", ps, err)
	}
	if err := st.DeleteProject(acme, ps[0].ID); err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}

	if err := nuevo(mallory); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("otra organización toma el slug recién borrado: %v", err)
	}
	if taken, _ := st.SlugsTaken(mallory, []string{"tienda"}); !taken["tienda"] {
		t.Fatal("la disponibilidad lo da por libre")
	}

	// Purgado pero dentro del plazo: sigue retenido.
	if err := st.MarkProjectPurged(context.Background(), ps[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := nuevo(mallory); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("purgado pero dentro de los 90 días: %v", err)
	}

	// 91 días después y purgado: libre para cualquiera.
	admin, err := pgx.Connect(context.Background(), h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(context.Background())
	if _, err := admin.Exec(context.Background(),
		`UPDATE projects SET deleted_at = now() - interval '91 days' WHERE id=$1`, ps[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := nuevo(mallory); err != nil {
		t.Fatalf("pasado el plazo y purgado, el slug está libre: %v", err)
	}
}

// La propia organización sí lo recupera antes del plazo.
func TestSlugBorradoLoRecuperaSuOrganizacion(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	acme := tenantCtx("acme")
	rec := store.NewProjectRecord{
		Slug: "tienda", Name: "tienda", GitProvider: domain.GitGeneric,
		ProductionRef: "main", Framework: domain.FrameworkDetect,
	}
	p, err := st.CreateProject(acme, rec, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteProject(acme, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateProject(acme, rec, 0); err != nil {
		t.Fatalf("la misma organización recupera su slug: %v", err)
	}
	pend, err := st.ListProjectsToPurge(context.Background(), 10)
	if err != nil || len(pend) != 1 || !pend[0].SlugVivo {
		t.Fatalf("el borrado con el slug ya recuperado no debe purgar imágenes: %+v %v", pend, err)
	}
}

// La purga de la organización entera (ADR 0054) borra las filas de sus proyectos,
// y con ellas la retención: el slug quedaba libre en el acto con las imágenes
// todavía en el registry. El gancho de la purga lo apunta aparte, y la retención
// es la misma: hasta borrar las imágenes Y que pasen 90 días. Visto en rojo
// quitando la consulta a slugs_de_tenants_purgados del alta (mallory tomaba
// «tienda» recién purgada).
func TestSlugDeOrganizacionPurgadaRetenido(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx := context.Background()
	acme, mallory := tenantCtx("acme"), tenantCtx("mallory")
	alta := func(ctx context.Context, slug string) (domain.Project, error) {
		return st.CreateProject(ctx, store.NewProjectRecord{
			Slug: slug, Name: slug, GitProvider: domain.GitGeneric,
			ProductionRef: "main", Framework: domain.FrameworkDetect,
		}, 0)
	}
	for _, slug := range []string{"tienda", "blog", "viejo"} {
		if _, err := alta(acme, slug); err != nil {
			t.Fatalf("alta %s: %v", slug, err)
		}
	}
	// «viejo» se borró hace 91 días y sus imágenes ya se purgaron: ya estaba libre
	// antes de la purga y no hay nada que retener.
	ps, err := st.ListProjects(acme)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.Slug != "viejo" {
			continue
		}
		if err := st.DeleteProject(acme, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := st.MarkProjectPurged(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		maintExec(t, h.Pool, `UPDATE projects SET deleted_at = now() - interval '91 days' WHERE id = $1`, p.ID)
	}

	res, err := pg.PurgarTenant(ctx, h.Pool, "acme")
	if err != nil || !res.Completa() {
		t.Fatalf("PurgarTenant: %+v, %v", res, err)
	}
	if n := maintCount(t, h.Pool, `SELECT count(*) FROM projects WHERE tenant = 'acme'`); n != 0 {
		t.Fatalf("la purga dejó %d proyectos", n)
	}
	pendientes := func() []string {
		t.Helper()
		q, err := st.SlugsPurgadosConImagenes(ctx, 10)
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	if q := pendientes(); !slices.Equal(q, []string{"blog", "tienda"}) {
		t.Errorf("slugs con imágenes por borrar: %v; quiero blog y tienda", q)
	}
	retenido := func(slug string) bool {
		t.Helper()
		taken, err := st.SlugsTaken(mallory, []string{slug})
		if err != nil {
			t.Fatal(err)
		}
		_, err = alta(mallory, slug)
		if taken[slug] != errors.Is(err, domain.ErrConflict) {
			t.Fatalf("%s: la disponibilidad (%v) y el alta (%v) no coinciden", slug, taken[slug], err)
		}
		if err != nil && !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("alta %s: %v", slug, err)
		}
		return taken[slug]
	}
	if !retenido("tienda") {
		t.Error("otra organización toma el slug de una purgada antes de borrar sus imágenes")
	}

	// Imágenes de «tienda» borradas, pero dentro de los 90 días: sigue retenido.
	if err := st.MarcarImagenesDeSlugPurgadoBorradas(ctx, "tienda"); err != nil {
		t.Fatal(err)
	}
	if q := pendientes(); !slices.Equal(q, []string{"blog"}) {
		t.Errorf("tras borrar las imágenes de tienda quedan %v; quiero blog", q)
	}
	if !retenido("tienda") {
		t.Error("con las imágenes borradas pero dentro de los 90 días, el slug se libera")
	}

	// 91 días después: «tienda» queda libre; «blog», con imágenes aún, no.
	maintExec(t, h.Pool, `UPDATE slugs_de_tenants_purgados SET purgado_en = now() - interval '91 days'`)
	if !retenido("blog") {
		t.Error("pasado el plazo pero con imágenes en el registry, el slug se libera")
	}
	if retenido("tienda") {
		t.Error("pasado el plazo y con las imágenes borradas, el slug sigue retenido")
	}
	if retenido("viejo") {
		t.Error("un slug que ya estaba libre antes de la purga queda retenido")
	}
}
