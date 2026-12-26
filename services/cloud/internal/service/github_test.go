// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/cache"
	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/github"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

func TestConnectGitHubAppValidatesInstallationAndRepo(t *testing.T) {
	ctx := tenantCtx(t)

	// installation id <= 0 → inválido (no persiste nada).
	s := newTestService(&fakeStore{project: domain.Project{RepoURL: "https://github.com/o/r"}}, nil)
	if err := s.ConnectGitHubApp(ctx, uuid.New(), 0); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("installation<=0 debe ser ErrInvalidInput: %v", err)
	}

	// repo no-GitHub → inválido (la App solo cubre github.com).
	s = newTestService(&fakeStore{project: domain.Project{RepoURL: "https://gitlab.com/o/r"}}, nil)
	if err := s.ConnectGitHubApp(ctx, uuid.New(), 123); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("repo no-GitHub debe ser ErrInvalidInput: %v", err)
	}

	// Con instalación y repo GitHub válidos, el connect está FAIL-CLOSED (sin
	// verificación de propiedad OAuth): rechaza con ErrPermission y NO persiste —
	// cierra el confused-deputy cross-tenant de ligar un installation_id ajeno.
	fs := &fakeStore{project: domain.Project{RepoURL: "https://github.com/o/r"}}
	s = newTestService(fs, nil)
	if err := s.ConnectGitHubApp(ctx, uuid.New(), 999); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("connect debe estar fail-closed (ErrPermission): %v", err)
	}
	if fs.setInstallID != 0 {
		t.Fatalf("connect fail-closed NO debe persistir la instalación: %d", fs.setInstallID)
	}

	// Desconectar sigue disponible (seguro): llama a SetProjectInstallation(0).
	if err := s.DisconnectGitHubApp(ctx, uuid.New()); err != nil {
		t.Fatalf("disconnect: %v", err)
	}
	if fs.setInstallID != 0 {
		t.Fatalf("disconnect debe dejar la instalación en 0: %d", fs.setInstallID)
	}
}

// githubDePrueba simula lo que GitHub contesta en la conexión de un repositorio.
type githubDePrueba struct {
	// suyas son las instalaciones que ve la persona que ha vuelto: id → cuenta.
	suyas map[int64]string
	// lee son los repositorios que esa persona puede leer.
	lee []string
	// llega es la instalación por la que la App llega a cada repositorio.
	llega map[string]int64
	// falla responde 500 en esa ruta.
	falla string
	// comoApp apunta los repositorios por los que se ha preguntado COMO App.
	comoApp []string
}

func (g *githubDePrueba) cliente(t *testing.T) *github.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		repo, esInstalacion := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/repos/"), "/installation")
		switch {
		case r.URL.Path == g.falla:
			w.WriteHeader(http.StatusInternalServerError)
		case r.URL.Path == "/login/oauth/access_token":
			_, _ = w.Write([]byte(`{"access_token":"ghu_user"}`))
		case r.URL.Path == "/user/installations":
			type cuenta struct {
				Login string `json:"login"`
			}
			type instalacion struct {
				ID      int64  `json:"id"`
				Account cuenta `json:"account"`
			}
			todas := make([]instalacion, 0, len(g.suyas))
			for id, login := range g.suyas {
				todas = append(todas, instalacion{id, cuenta{login}})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"total_count": len(todas), "installations": todas})
		case r.URL.Path == "/app":
			_, _ = w.Write([]byte(`{"slug":"sytue-devx"}`))
		case esInstalacion:
			g.comoApp = append(g.comoApp, repo)
			if id := g.llega[repo]; id != 0 {
				_ = json.NewEncoder(w).Encode(map[string]any{"id": id})
				return
			}
			w.WriteHeader(http.StatusNotFound)
		case slices.Contains(g.lee, repo):
			_, _ = w.Write([]byte(`{"id":1}`))
		default: // GitHub contesta 404 a un repositorio que la persona no puede leer
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generar clave: %v", err)
	}
	pemStr := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	c, err := github.NewClient(1234, pemStr, github.WithBaseURLs(srv.URL, srv.URL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// conGitHub es un servicio con la App configurada y un proyecto sobre `repo`.
func conGitHub(t *testing.T, g *githubDePrueba, repo string) (*Service, *fakeStore) {
	t.Helper()
	mr := miniredis.RunT(t)
	c, err := cache.New(context.Background(), "redis://"+mr.Addr())
	if err != nil {
		t.Fatalf("cache: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	fs := &fakeStore{project: domain.Project{Slug: "web", RepoURL: repo}}
	s := newTestService(fs, nil)
	s.UsarCache(c)
	s.cfg.PublicURL = "https://cloud.sytue.localhost"
	s.cfg.GitHubAppClientID, s.cfg.GitHubAppClientSecret = "Iv1.cid", "secret"
	s.SetGitHub(g.cliente(t))
	return s, fs
}

// estadoDeLaURL saca el `state` de la dirección a la que se manda a la persona.
func estadoDeLaURL(t *testing.T, donde string) string {
	t.Helper()
	u, err := url.Parse(donde)
	if err != nil || u.Query().Get("state") == "" {
		t.Fatalf("la dirección no lleva state: %q %v", donde, err)
	}
	return u.Query().Get("state")
}

func empezar(t *testing.T, s *Service) string {
	t.Helper()
	donde, err := s.StartGitHubInstall(tenantCtx(t), uuid.New(), "ana")
	if err != nil {
		t.Fatalf("empezar: %v", err)
	}
	return estadoDeLaURL(t, donde)
}

func TestEmpezarAConectarGitHub(t *testing.T) {
	s, _ := conGitHub(t, &githubDePrueba{}, "https://github.com/acme/web")
	donde, err := s.StartGitHubInstall(tenantCtx(t), uuid.New(), "ana")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(donde)
	if u.Path != "/login/oauth/authorize" || u.Query().Get("client_id") != "Iv1.cid" {
		t.Errorf("no se empieza por decir quién es: %s", donde)
	}
	// Al PANEL: la API contesta 401 a un navegador.
	if vuelta := u.Query().Get("redirect_uri"); vuelta != "https://cloud.sytue.localhost/cloud/api/github/callback" {
		t.Errorf("vuelve a %q", vuelta)
	}

	s, _ = conGitHub(t, &githubDePrueba{}, "https://gitlab.com/acme/web")
	if _, err := s.StartGitHubInstall(tenantCtx(t), uuid.New(), "ana"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("un repositorio que no es de GitHub: %v", err)
	}
	for falta, quitar := range map[string]func(*Service){
		"la App":          func(s *Service) { s.gh = nil },
		"el client_id":    func(s *Service) { s.cfg.GitHubAppClientID = "" },
		"el secreto":      func(s *Service) { s.cfg.GitHubAppClientSecret = "" },
		"dónde guardarlo": func(s *Service) { s.cache = nil },
	} {
		s, _ = conGitHub(t, &githubDePrueba{}, "https://github.com/acme/web")
		quitar(s)
		if _, err := s.StartGitHubInstall(tenantCtx(t), uuid.New(), "ana"); !errors.Is(err, domain.ErrInvalidState) || s.GitHubEnabled() {
			t.Errorf("sin %s se ofrece igual: %v", falta, err)
		}
	}
}

func TestVolverDeGitHub(t *testing.T) {
	const repo = "https://github.com/acme/web"
	casos := map[string]struct {
		github  githubDePrueba
		vuelta  GitHubReturn
		quiero  GitHubStatus
		ligada  int64
		comoApp bool
	}{
		"todo en orden": {
			github: githubDePrueba{suyas: map[int64]string{111: "otra", 999: "Acme"}, lee: []string{"acme/web"}, llega: map[string]int64{"acme/web": 999}},
			vuelta: GitHubReturn{Code: "c"}, quiero: GitHubConnected, ligada: 999, comoApp: true,
		},
		// La App está instalada en la cuenta de otros. Ni se liga ni se dice: sería contar
		// quién usa Sytue DevX.
		"la instalación no es de quien vuelve": {
			github: githubDePrueba{suyas: map[int64]string{111: "otra"}, lee: []string{"acme/web"}, llega: map[string]int64{"acme/web": 999}},
			vuelta: GitHubReturn{Code: "c"}, quiero: GitHubInstall,
		},
		// Es de su organización, y ese repositorio, de otro equipo: la App sí lo lee.
		"no puede leer ese repositorio": {
			github: githubDePrueba{suyas: map[int64]string{999: "acme"}, lee: []string{"acme/otro"}, llega: map[string]int64{"acme/web": 999}},
			vuelta: GitHubReturn{Code: "c"}, quiero: GitHubInstall,
		},
		"la App solo llega a otros de la cuenta": {
			github: githubDePrueba{suyas: map[int64]string{999: "acme"}, lee: []string{"acme/web"}},
			vuelta: GitHubReturn{Code: "c"}, quiero: GitHubInstall, comoApp: true,
		},
		"llega por una instalación que no ve": {
			github: githubDePrueba{suyas: map[int64]string{999: "acme"}, lee: []string{"acme/web"}, llega: map[string]int64{"acme/web": 555}},
			vuelta: GitHubReturn{Code: "c"}, quiero: GitHubInstall, comoApp: true,
		},
		"dice que no":                      {vuelta: GitHubReturn{}, quiero: GitHubDenied},
		"lo pide a quien manda":            {vuelta: GitHubReturn{Code: "c", Requested: true}, quiero: GitHubPending},
		"el canje falla":                   {github: githubDePrueba{falla: "/login/oauth/access_token"}, vuelta: GitHubReturn{Code: "c"}, quiero: GitHubFailed},
		"no se saben sus instalaciones":    {github: githubDePrueba{falla: "/user/installations"}, vuelta: GitHubReturn{Code: "c"}, quiero: GitHubFailed},
		"no se sabe si lee el repositorio": {github: githubDePrueba{suyas: map[int64]string{999: "acme"}, falla: "/repos/acme/web"}, vuelta: GitHubReturn{Code: "c"}, quiero: GitHubFailed},
		"no se sabe si la App llega": {
			github: githubDePrueba{suyas: map[int64]string{999: "acme"}, lee: []string{"acme/web"}, falla: "/repos/acme/web/installation"},
			vuelta: GitHubReturn{Code: "c"}, quiero: GitHubFailed,
		},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			s, fs := conGitHub(t, &c.github, repo)
			c.vuelta.State = empezar(t, s)
			out, err := s.FinishGitHubInstall(tenantCtx(t), c.vuelta, "ana")
			if err != nil {
				t.Fatal(err)
			}
			if out.Status != c.quiero || out.ProjectSlug != "web" {
				t.Errorf("acaba en %+v, se esperaba %q", out, c.quiero)
			}
			if fs.setInstallID != c.ligada {
				t.Errorf("queda ligada la instalación %d, se esperaba %d", fs.setInstallID, c.ligada)
			}
			if preguntado := len(c.github.comoApp) > 0; preguntado != c.comoApp {
				t.Errorf("se pregunta como App: %v, se esperaba %v", preguntado, c.comoApp)
			}
		})
	}
}

// Falta instalar la App: se manda a hacerlo con otro `state`, y al volver se conecta. Si
// sigue sin llegar se dice, sin volver a mandar.
func TestInstalarLaAppPorElCamino(t *testing.T) {
	g := &githubDePrueba{lee: []string{"acme/web"}}
	s, fs := conGitHub(t, g, "https://github.com/acme/web")
	ida := func() string {
		t.Helper()
		out, err := s.FinishGitHubInstall(tenantCtx(t), GitHubReturn{State: empezar(t, s), Code: "c"}, "ana")
		if err != nil || out.Status != GitHubInstall || !strings.Contains(out.InstallURL, "/apps/sytue-devx/installations/new?") {
			t.Fatalf("%+v %v", out, err)
		}
		return estadoDeLaURL(t, out.InstallURL)
	}

	out, err := s.FinishGitHubInstall(tenantCtx(t), GitHubReturn{State: ida(), Code: "c2"}, "ana")
	if err != nil || out.Status != GitHubUnreachable || out.InstallURL != "" {
		t.Errorf("sin instalarla: %+v %v", out, err)
	}

	state := ida()
	g.suyas, g.llega = map[int64]string{999: "acme"}, map[string]int64{"acme/web": 999}
	out, err = s.FinishGitHubInstall(tenantCtx(t), GitHubReturn{State: state, Code: "c3"}, "ana")
	if err != nil || out.Status != GitHubConnected || fs.setInstallID != 999 {
		t.Errorf("instalada: %+v %v (ligada %d)", out, err, fs.setInstallID)
	}
}

// TestCommentPreviewNoopWhenDisabled: sin GitHub App (gh nil) el comentario de
// preview es un no-op y no toca el store (no panic aunque st sea nil).
func TestCommentPreviewNoopWhenDisabled(t *testing.T) {
	n := &DeployNotifier{} // gh nil, st nil
	for _, ev := range []events.Event{
		{Type: store.EventDeployReady, Tenant: "acme"},
		{Type: store.EventDeployError, Tenant: "acme"},
	} {
		if err := n.commentPreview(context.Background(), ev); err != nil {
			t.Fatalf("commentPreview no-op debe devolver nil: %v", err)
		}
	}
}
