// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package builder

import (
	"context"
	"encoding/base64"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/config"
	"git.sytue.eu/sytue/one/services/cloud/internal/crypto"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// corredor hace de Kubernetes: apunta lo que se le pide y contesta lo que se le diga.
type corredor struct {
	req  KanikoRequest
	sale func(context.Context) KanikoResult
}

func (c *corredor) Run(ctx context.Context, req KanikoRequest) KanikoResult {
	c.req = req
	return c.sale(ctx)
}

func bien(context.Context) KanikoResult { return KanikoResult{ImageRef: "rg/web@sha256:abc"} }

type taller struct {
	b   *Builder
	st  *store.Store
	r   *corredor
	ctx context.Context
	p   domain.Project
}

func nuevoTaller(t *testing.T) *taller {
	t.Helper()
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenancy.Into(t.Context(), tenancy.Tenant{Slug: "acme"})
	sealer, err := crypto.NewSealer(base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))
	if err != nil {
		t.Fatal(err)
	}
	p, err := st.CreateProject(ctx, store.NewProjectRecord{
		Slug: "web", Name: "web", GitProvider: domain.GitGeneric, ProductionRef: "main",
		Framework: domain.FrameworkNode, BuildCommand: "npm run build", RepoURL: "https://git.ejemplo.eu/acme/web",
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	r := &corredor{sale: bien}
	cfg := config.Config{BuildTimeout: time.Minute, RegistryURL: "rg"}
	return &taller{b: New(cfg, service.New(cfg, st, sealer, nil, nil), r), st: st, r: r, ctx: ctx, p: p}
}

func (tl *taller) encola(t *testing.T, target domain.DeployTarget, pr *int) (domain.Build, domain.Deployment) {
	t.Helper()
	b, d, err := tl.st.EnqueueDeployment(tl.ctx, store.NewBuildRecord{ProjectID: tl.p.ID, GitRef: "main", Framework: tl.p.Framework},
		store.NewDeploymentRecord{ProjectID: tl.p.ID, Target: target, PRNumber: pr, GitRef: "main", URL: "https://web.ejemplo.eu"})
	if err != nil {
		t.Fatal(err)
	}
	if d.BuildID == nil || *d.BuildID != b.ID {
		t.Fatalf("el despliegue no espera a su compilación: %v", d.BuildID)
	}
	return b, d
}

func (tl *taller) procesa(ctx context.Context, t *testing.T) {
	t.Helper()
	if ok, err := tl.b.processOne(ctx); err != nil || !ok {
		t.Fatalf("processOne = %v, %v", ok, err)
	}
}

func (tl *taller) minutos(t *testing.T) int {
	t.Helper()
	u, err := tl.st.ListUsage(tl.ctx, time.Now().Add(-time.Hour), time.Now().Add(time.Hour), 10)
	if err != nil {
		t.Fatal(err)
	}
	return len(u)
}

// La compilación ve las variables de SU destino, y nunca las secretas: acabarían en una
// capa de la imagen.
func TestLaCompilacionVeLasVariablesDeSuDestino(t *testing.T) {
	tl := nuevoTaller(t)
	for _, v := range []store.EnvVarRecord{
		{Key: "VITE_API_URL", ValuePlain: "https://api.ejemplo.eu", Scope: domain.ScopeAll},
		{Key: "VITE_API_URL", ValuePlain: "https://pruebas.ejemplo.eu", Scope: domain.ScopePreview},
		{Key: "CLAVE", ValueEnc: []byte("cifrado"), IsSecret: true, Scope: domain.ScopeAll},
		{Key: "SOLO_PRODUCCION", ValuePlain: "si", Scope: domain.ScopeProduction},
	} {
		v.ProjectID = tl.p.ID
		if _, err := tl.st.UpsertEnvVar(tl.ctx, v); err != nil {
			t.Fatal(err)
		}
	}
	tl.encola(t, domain.TargetProduction, nil)
	tl.procesa(t.Context(), t)
	produccion := map[string]string{
		"SYTUE_FRAMEWORK": "node", "BP_NODE_RUN_SCRIPTS": "build",
		"VITE_API_URL": "https://api.ejemplo.eu", "SOLO_PRODUCCION": "si",
	}
	if !maps.Equal(tl.r.req.BuildArgs, produccion) {
		t.Errorf("producción: %v", tl.r.req.BuildArgs)
	}
	for k := range produccion {
		if !strings.Contains(tl.r.req.DockerfileContent, "ARG "+k+"\n") {
			t.Errorf("la receta no declara %s", k)
		}
	}
	pr := 3
	tl.encola(t, domain.TargetPreview, &pr)
	tl.procesa(t.Context(), t)
	if got := slices.Sorted(maps.Keys(tl.r.req.BuildArgs)); tl.r.req.BuildArgs["VITE_API_URL"] != "https://pruebas.ejemplo.eu" ||
		slices.Contains(got, "SOLO_PRODUCCION") || slices.Contains(got, "CLAVE") {
		t.Errorf("vista previa: %v", tl.r.req.BuildArgs)
	}
}

// El constructor se apaga a mitad (un despliegue nuestro): la compilación vuelve a la cola,
// no se da por fallida ni se cobra. Al terminar otra, sí.
func TestApagarElConstructorNoPierdeLaCompilacion(t *testing.T) {
	tl := nuevoTaller(t)
	b, _ := tl.encola(t, domain.TargetProduction, nil)
	ctx, apaga := context.WithCancel(t.Context())
	tl.r.sale = func(ctx context.Context) KanikoResult {
		apaga()
		return KanikoResult{Err: ctx.Err()}
	}
	tl.procesa(ctx, t)
	if got, err := tl.st.GetBuild(tl.ctx, b.ID); err != nil || got.Status != domain.BuildQueued {
		t.Fatalf("queda %s, %v; se esperaba en cola", got.Status, err)
	}
	if n := tl.minutos(t); n != 0 {
		t.Errorf("se han apuntado %d usos por una compilación que se va a repetir", n)
	}
	tl.r.sale = bien
	tl.procesa(t.Context(), t)
	if got, _ := tl.st.GetBuild(tl.ctx, b.ID); got.Status != domain.BuildSucceeded {
		t.Errorf("la otra réplica la deja %s", got.Status)
	}
	if n := tl.minutos(t); n != 1 {
		t.Errorf("%d usos apuntados", n)
	}
}

// Una que termina bien justo cuando se apaga el constructor se guarda igual.
func TestTerminarAlApagarseCuenta(t *testing.T) {
	tl := nuevoTaller(t)
	b, _ := tl.encola(t, domain.TargetProduction, nil)
	ctx, apaga := context.WithCancel(t.Context())
	tl.r.sale = func(ctx context.Context) KanikoResult { apaga(); return bien(ctx) }
	tl.procesa(ctx, t)
	if got, _ := tl.st.GetBuild(tl.ctx, b.ID); got.Status != domain.BuildSucceeded || got.ImageRef == "" {
		t.Errorf("queda %s %q", got.Status, got.ImageRef)
	}
}

// El motivo de un fallo llega al despliegue, lo cancele quien lo cancele o falle como falle.
func TestElMotivoDelFalloSeGuarda(t *testing.T) {
	tl := nuevoTaller(t)
	b, _ := tl.encola(t, domain.TargetProduction, nil)
	tl.r.sale = func(context.Context) KanikoResult {
		return KanikoResult{LogsKey: "build-logs/x.log", Err: errors.New("la compilación falló al construir la imagen (código 1)")}
	}
	tl.procesa(t.Context(), t)
	got, err := tl.st.GetBuild(tl.ctx, b.ID)
	if err != nil || got.Status != domain.BuildFailed || !strings.Contains(got.ErrorMsg, "código 1") || got.LogsKey == "" {
		t.Errorf("queda %s %q %q, %v", got.Status, got.ErrorMsg, got.LogsKey, err)
	}
}
