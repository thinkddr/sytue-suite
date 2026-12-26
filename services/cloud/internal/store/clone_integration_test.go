// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// instalacion es la instalación de la GitHub App con la que se compila el proyecto.
func instalacion(t *testing.T, h *pgtest.Harness, id uuid.UUID, quiero int) {
	t.Helper()
	if n := maintCount(t, h.Pool, `SELECT github_installation_id FROM projects WHERE id=$1`, id); n != quiero {
		t.Errorf("instalación = %d, quiero %d", n, quiero)
	}
}

func TestLaGitHubAppValeParaElRepositorioComprobado(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st, ctx := store.New(h.Pool), tenantCtx("acme")
	id := proyectoDe(ctx, t, st, "web")
	cambia := func(url string) {
		t.Helper()
		if _, err := st.UpdateProject(ctx, id, store.UpdateProjectRecord{RepoURL: &url}); err != nil {
			t.Fatal(err)
		}
	}
	web, nominas := "https://github.com/acme/web.git", "https://github.com/acme/nominas.git"
	cambia(nominas)
	// Se comprobó `web` y, antes de guardarlo, alguien puso otro repositorio.
	if err := st.SetProjectInstallation(ctx, id, 999, web); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("se liga a un repositorio que no se comprobó: %v", err)
	}
	cambia(web)
	if err := st.SetProjectInstallation(ctx, id, 999, web); err != nil {
		t.Fatal(err)
	}
	nombre := "Web"
	if _, err := st.UpdateProject(ctx, id, store.UpdateProjectRecord{Name: &nombre, RepoURL: &web}); err != nil {
		t.Fatal(err)
	}
	instalacion(t, h, id, 999) // el mismo repositorio
	conectado := func(quiero bool) {
		t.Helper()
		if p, err := st.GetProject(ctx, id); err != nil || p.GitHubConnected != quiero {
			t.Errorf("GitHubConnected = %v (%v), quiero %v", p.GitHubConnected, err, quiero)
		}
	}
	conectado(true)
	cambia(nominas)
	instalacion(t, h, id, 0)
	conectado(false)
}

func TestElClonSeLlevaLosAjustes(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st, ctx := store.New(h.Pool), tenantCtx("acme")
	de, a := proyectoDe(ctx, t, st, "web"), proyectoDe(ctx, t, st, "web-staging")
	repo, orden, aviso, auth := "https://github.com/acme/web.git", "migrar", "https://avisos.example.eu/x", "preview:$2a$10$x"
	reglas := domain.HTTPRules{Headers: map[string]string{"X-Frame-Options": "DENY"}}
	clave := []byte("sellada")
	if _, err := st.UpdateProject(ctx, de, store.UpdateProjectRecord{
		RepoURL: &repo, ReleaseCommand: &orden, NotifyWebhookURL: &aviso, PreviewAuthHash: &auth, HTTPRules: &reglas, RepoCredsEnc: &clave,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetProjectInstallation(ctx, de, 999, repo); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpsertEnvVar(ctx, store.EnvVarRecord{ProjectID: de, Key: "CLAVE", ValueEnc: []byte("x"), IsSecret: true, Scope: domain.ScopeProduction}); err != nil {
		t.Fatal(err)
	}
	if n, err := st.CloneProjectSettings(ctx, de, a); err != nil || n != 1 {
		t.Fatalf("CloneProjectSettings = %d, %v", n, err)
	}
	p, err := st.GetProject(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if p.ReleaseCommand != orden || p.NotifyWebhookURL != aviso || p.PreviewAuthHash != auth || p.HTTPRules.Headers["X-Frame-Options"] != "DENY" {
		t.Errorf("el clon: %+v", p)
	}
	instalacion(t, h, a, 999)
	if enc, err := st.GetProjectRepoCredsEnc(context.Background(), "acme", a); err != nil || string(enc) != "sellada" {
		t.Errorf("clave del repositorio = %q, %v", enc, err)
	}
	// De otra organización no se copia nada.
	ajeno := proyectoDe(tenantCtx("globex"), t, st, "suyo")
	if _, err := st.CloneProjectSettings(tenantCtx("globex"), de, ajeno); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("clonar el de otra organización: %v", err)
	}
}
