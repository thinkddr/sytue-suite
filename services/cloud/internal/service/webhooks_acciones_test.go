// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

func almacenConRepo() *fakeStore {
	p := domain.Project{ID: uuid.New(), Slug: "web", ProductionRef: "main"}
	return &fakeStore{
		memberCount: 1,
		resolved:    store.ResolvedRepo{Tenant: "acme", Project: p},
		project:     p,
		build:       domain.Build{ID: uuid.New()},
		dep:         domain.Deployment{ID: uuid.New()},
	}
}

func recibe(t *testing.T, s *Service, fs *fakeStore, prov domain.GitProvider, evento, cuerpo string) (ignorado bool, err error) {
	t.Helper()
	ev, err := ParseWebhook(prov, evento, []byte(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	_, ignorado, err = s.HandleGitEvent(context.Background(), fs.resolved, ev, "e1", nil)
	return ignorado, err
}

// Qué hace cada aviso de un pull request, con las palabras de cada forja: solo lo que trae
// código nuevo compila, y cerrar —también en GitLab— retira la vista previa.
func TestQueHaceCadaAvisoDeUnPullRequest(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	github := func(accion string) string {
		return `{"action":"` + accion + `","number":7,"pull_request":{"title":"t","head":{"sha":"` + sha + `","ref":"rama",
			"repo":{"id":1,"full_name":"acme/web"}}},"repository":{"id":1,"full_name":"acme/web","clone_url":"https://git.ejemplo.eu/acme/web.git"}}`
	}
	gitlab := func(accion, oldrev string) string {
		return `{"object_attributes":{"action":"` + accion + `","oldrev":"` + oldrev + `","iid":7,"title":"t","source_branch":"rama",
			"last_commit":{"id":"` + sha + `"},"source_project_id":1,"target_project_id":1},
			"project":{"git_http_url":"https://git.ejemplo.eu/acme/web.git"}}`
	}
	for _, c := range []struct {
		prov           domain.GitProvider
		evento, cuerpo string
		hace           string
	}{
		{domain.GitHub, "pull_request", github("opened"), "compila"},
		{domain.GitHub, "pull_request", github("reopened"), "compila"},
		{domain.GitHub, "pull_request", github("synchronize"), "compila"},
		{domain.GitHub, "pull_request", github("synchronized"), "compila"}, // Gitea y Forgejo
		{domain.GitHub, "pull_request", github("closed"), "retira"},
		{domain.GitHub, "pull_request", github("labeled"), ""},
		{domain.GitHub, "pull_request", github("edited"), ""},
		{domain.GitHub, "pull_request", github("review_requested"), ""},
		{domain.GitLab, "Merge Request Hook", gitlab("open", ""), "compila"},
		{domain.GitLab, "Merge Request Hook", gitlab("reopen", ""), "compila"},
		{domain.GitLab, "Merge Request Hook", gitlab("update", "f00"), "compila"},
		{domain.GitLab, "Merge Request Hook", gitlab("update", ""), ""},
		{domain.GitLab, "Merge Request Hook", gitlab("approved", ""), ""},
		{domain.GitLab, "Merge Request Hook", gitlab("close", ""), "retira"},
		{domain.GitLab, "Merge Request Hook", gitlab("merge", ""), "retira"},
	} {
		fs := almacenConRepo()
		fs.deps = []domain.Deployment{{ID: uuid.New(), Target: domain.TargetPreview, PRNumber: new(7), Status: domain.DeployReady}}
		if _, err := recibe(t, newTestService(fs, &capturePub{}), fs, c.prov, c.evento, c.cuerpo); err != nil {
			t.Errorf("%s %.60s: %v", c.prov, c.cuerpo, err)
			continue
		}
		hace := ""
		if fs.newDep != nil {
			hace = "compila"
		}
		if fs.canceled {
			hace += "retira"
		}
		if hace != c.hace {
			t.Errorf("%s %.60s: %q; se esperaba %q", c.prov, c.cuerpo, hace, c.hace)
		}
	}
}

// Si el despliegue no se pudo crear, la entrega no cuenta como atendida: volver a enviarla
// desde la forja tiene que valer.
func TestUnEmpujonQueFallaSePuedeRepetir(t *testing.T) {
	const push = `{"ref":"refs/heads/main","after":"0123456789abcdef0123456789abcdef01234567","repository":{"clone_url":"https://git.ejemplo.eu/acme/web.git"}}`
	fs := almacenConRepo()
	fs.buildErr = errors.New("sin base de datos")
	s := newTestService(fs, &capturePub{})
	if _, err := recibe(t, s, fs, domain.GitHub, "push", push); err == nil {
		t.Fatal("el fallo tiene que llegar a la forja")
	}
	if quiero := fs.resolved.Project.ID.String() + ":e1"; len(fs.forgotten) != 1 || fs.forgotten[0] != quiero {
		t.Errorf("olvidadas %v; se esperaba %s", fs.forgotten, quiero)
	}
	fs.buildErr, fs.forgotten = nil, nil
	if _, err := recibe(t, s, fs, domain.GitHub, "push", push); err != nil || len(fs.forgotten) != 0 {
		t.Errorf("una que va bien se queda anotada: %v, %v", fs.forgotten, err)
	}
}

// Una organización a la que se le retiró el acceso no despliega empujando a su repositorio.
func TestSinAccesoNoSeDespliegaPorWebhook(t *testing.T) {
	const push = `{"ref":"refs/heads/main","after":"0123456789abcdef0123456789abcdef01234567","repository":{"clone_url":"https://git.ejemplo.eu/acme/web.git"}}`
	fs := almacenConRepo()
	s := newTestService(fs, &capturePub{})
	s.cfg.TenantsPermitidos = []string{"globex"}
	if ignorado, err := recibe(t, s, fs, domain.GitHub, "push", push); err != nil || !ignorado || fs.newDep != nil {
		t.Errorf("ignorado=%v, err=%v, desplegado=%v", ignorado, err, fs.newDep != nil)
	}
}

// Con la lista de cambios recortada no se sabe qué tocó el empujón, así que se compila.
func TestUnEmpujonLargoNoSeQuedaSinDesplegar(t *testing.T) {
	commits := func(n int) string {
		return strings.TrimSuffix(strings.Repeat(`{"modified":["docs/a.md"]},`, n), ",")
	}
	for _, c := range []struct {
		total, vienen int
		despliega     bool
	}{{5, 5, false}, {0, 5, false}, {8, 5, true}, {0, ghMaxCommits, true}} {
		fs := almacenConRepo()
		fs.resolved.Project.RootDir = "apps/web"
		cuerpo := `{"ref":"refs/heads/main","after":"0123456789abcdef0123456789abcdef01234567","total_commits":` + strconv.Itoa(c.total) +
			`,"repository":{"clone_url":"https://git.ejemplo.eu/acme/web.git"},"commits":[` + commits(c.vienen) + `]}`
		if _, err := recibe(t, newTestService(fs, &capturePub{}), fs, domain.GitHub, "push", cuerpo); err != nil {
			t.Fatal(err)
		}
		if got := fs.newDep != nil; got != c.despliega {
			t.Errorf("%d de %d commits, todos en docs/: despliega=%v", c.vienen, c.total, got)
		}
	}
}
