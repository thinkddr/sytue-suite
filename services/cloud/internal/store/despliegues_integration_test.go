// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// obra es un proyecto en el que se despliega: dos empujones, cancelar, volver atrás.
type obra struct {
	t     *testing.T
	h     *pgtest.Harness
	st    *store.Store
	ctx   context.Context // con el tenant
	fondo context.Context
	p     domain.Project
}

func nuevaObra(t *testing.T) *obra {
	t.Helper()
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	return &obra{t: t, h: h, st: st, ctx: ctx, fondo: context.Background(), p: seedProject(ctx, t, st, "tienda")}
}

// empujon crea un despliegue con su compilación, como un `git push`.
func (o *obra) empujon(target domain.DeployTarget, pr *int) domain.Deployment {
	o.t.Helper()
	b := seedBuild(o.ctx, o.t, o.st, o.p.ID)
	d, err := o.st.CreateDeployment(o.ctx, store.NewDeploymentRecord{
		ProjectID: o.p.ID, BuildID: &b.ID, Target: target, PRNumber: pr, GitRef: "main", URL: "https://tienda.ejemplo.eu",
	})
	if err != nil {
		o.t.Fatal(err)
	}
	return d
}

func (o *obra) estado(id uuid.UUID) domain.DeployStatus {
	o.t.Helper()
	d, err := o.st.GetDeployment(o.ctx, id)
	if err != nil {
		o.t.Fatal(err)
	}
	return d.Status
}

func (o *obra) build(d domain.Deployment) domain.BuildStatus {
	o.t.Helper()
	s, err := o.st.BuildStatus(o.fondo, "acme", *d.BuildID)
	if err != nil {
		o.t.Fatal(err)
	}
	return s
}

func (o *obra) lista(d domain.Deployment) error {
	_, err := o.st.PromoteBuilt(o.ctx, d.ID)
	return err
}

// porDesmontar son los deployments que el controlador desmontaría ahora.
func (o *obra) porDesmontar() map[uuid.UUID]bool {
	o.t.Helper()
	rows, err := o.st.ListRetirableDeployments(o.fondo, 100)
	if err != nil {
		o.t.Fatal(err)
	}
	out := map[uuid.UUID]bool{}
	for _, r := range rows {
		out[r.ID] = true
	}
	return out
}

func (o *obra) envejece(id uuid.UUID, d time.Duration) {
	o.t.Helper()
	maintExec(o.t, o.h.Pool, `UPDATE deployments SET updated_at=$2 WHERE id=$1`, id, time.Now().Add(-d))
}

// Dos empujones seguidos: gana el segundo, acaben en el orden que acaben.
func TestDosEmpujonesSeguidosGanaElUltimo(t *testing.T) {
	o := nuevaObra(t)
	primero, segundo := o.empujon(domain.TargetProduction, nil), o.empujon(domain.TargetProduction, nil)

	if err := o.lista(segundo); err != nil {
		t.Fatal(err)
	}
	if s := o.estado(primero.ID); s != domain.DeployRetired {
		t.Errorf("el primero, aún a medias, queda %s; ya no va a ninguna parte", s)
	}
	if s := o.build(primero); s != domain.BuildCanceled {
		t.Errorf("su compilación sigue %s: son minutos que se cobran por nada", s)
	}

	// Y si el primero ya estaba arrancando cuando se promocionó el segundo.
	tercero, cuarto := o.empujon(domain.TargetProduction, nil), o.empujon(domain.TargetProduction, nil)
	if err := o.lista(cuarto); err != nil {
		t.Fatal(err)
	}
	if err := o.lista(tercero); !errors.Is(err, domain.ErrInvalidState) {
		t.Errorf("promocionar el sustituido = %v; se esperaba ErrInvalidState", err)
	}
	if a, b := o.estado(tercero.ID), o.estado(cuarto.ID); a != domain.DeployRetired || b != domain.DeployReady {
		t.Errorf("tercero %s y cuarto %s; quien manda es el cuarto", a, b)
	}

	// Aunque nadie lo hubiera retirado (el controlador murió entre medias), un despliegue
	// viejo que termina tarde no quita al nuevo.
	quinto := o.empujon(domain.TargetProduction, nil)
	maintExec(t, o.h.Pool, `UPDATE deployments SET created_at=$2 WHERE id=$1`, quinto.ID, time.Now().Add(-time.Hour))
	if err := o.lista(quinto); err != nil {
		t.Fatal(err)
	}
	if a, b := o.estado(quinto.ID), o.estado(cuarto.ID); a != domain.DeployRetired || b != domain.DeployReady {
		t.Errorf("el viejo que termina tarde queda %s y el actual %s", a, b)
	}
}

// Volver a una versión anterior solo vale con una que llegó a funcionar, y después el
// siguiente despliegue desmonta esa versión como a cualquier otra.
func TestVolverAUnaVersionAnterior(t *testing.T) {
	o := nuevaObra(t)
	buena, nueva := o.empujon(domain.TargetProduction, nil), o.empujon(domain.TargetProduction, nil)
	if err := o.lista(buena); err != nil {
		t.Fatal(err)
	}
	if err := o.lista(nueva); err != nil {
		t.Fatal(err)
	}
	if err := o.st.MarkDeploymentTornDown(o.fondo, "acme", buena.ID); err != nil {
		t.Fatal(err)
	}

	rota, sinEmpezar := o.empujon(domain.TargetProduction, nil), o.empujon(domain.TargetProduction, nil)
	if err := o.st.SetDeploymentStatus(o.fondo, "acme", rota.ID, domain.DeployError, "", "no compila"); err != nil {
		t.Fatal(err)
	}
	for _, d := range []domain.Deployment{rota, sinEmpezar} {
		if _, err := o.st.Promote(o.ctx, d.ID); !errors.Is(err, domain.ErrInvalidState) {
			t.Errorf("volver a una versión en %s = %v; retira la buena y no deja nada", o.estado(d.ID), err)
		}
	}
	if s := o.estado(nueva.ID); s != domain.DeployReady {
		t.Fatalf("la producción quedó %s", s)
	}

	if _, err := o.st.Promote(o.ctx, buena.ID); err != nil {
		t.Fatal(err)
	}
	otra := o.empujon(domain.TargetProduction, nil)
	if err := o.lista(otra); err != nil {
		t.Fatal(err)
	}
	o.envejece(buena.ID, time.Minute)
	if !o.porDesmontar()[buena.ID] {
		t.Error("la versión a la que se volvió no se desmonta al sustituirla: sigue contestando en la misma dirección")
	}
}

// «Desplegar main» no dice qué commit es: lo apunta el constructor al clonar, y lo que ya
// traía el webhook no se toca.
func TestElDespliegueApuntaSuCommit(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	o := nuevaObra(t)
	d := o.empujon(domain.TargetProduction, nil)
	fin := store.BuildResult{Status: domain.BuildFailed, ErrorMsg: "x", CommitSHA: sha, CommitMessage: "fix: el carrito"}
	if err := o.st.FinishBuild(o.fondo, "acme", *d.BuildID, fin); err != nil {
		t.Fatal(err)
	}
	if d, _ = o.st.GetDeployment(o.ctx, d.ID); d.CommitSHA != sha || d.CommitMessage != "fix: el carrito" {
		t.Errorf("quedó %q %q", d.CommitSHA, d.CommitMessage)
	}
	if b, err := o.st.GetBuild(o.ctx, *d.BuildID); err != nil || b.CommitSHA != sha {
		t.Errorf("la compilación quedó con %q, %v", b.CommitSHA, err)
	}
	b := seedBuild(o.ctx, t, o.st, o.p.ID)
	pr := 3
	if d, _ = o.st.CreateDeployment(o.ctx, store.NewDeploymentRecord{
		ProjectID: o.p.ID, BuildID: &b.ID, Target: domain.TargetPreview, PRNumber: &pr, GitRef: "rama",
		CommitSHA: sha[:7], CommitMessage: "El título de la solicitud", URL: "https://tienda.ejemplo.eu",
	}); d.BuildID == nil {
		t.Fatal("sin despliegue")
	}
	if err := o.st.FinishBuild(o.fondo, "acme", b.ID, fin); err != nil {
		t.Fatal(err)
	}
	if d, _ = o.st.GetDeployment(o.ctx, d.ID); d.CommitSHA != sha || d.CommitMessage != "El título de la solicitud" {
		t.Errorf("la preview quedó %q %q", d.CommitSHA, d.CommitMessage)
	}
}

// Lo cancelado sigue cancelado, lo cancele quien lo cancele y termine lo que termine.
func TestCancelarAMedias(t *testing.T) {
	o := nuevaObra(t)
	pr := 7
	for _, d := range []domain.Deployment{o.empujon(domain.TargetProduction, nil), o.empujon(domain.TargetPreview, &pr)} {
		if err := o.st.CancelDeployment(o.ctx, d.ID); err != nil {
			t.Fatal(err)
		}
		if s := o.build(d); s != domain.BuildCanceled {
			t.Errorf("la compilación sigue %s", s)
		}
		// El constructor termina bien un segundo después, y el controlador lo da por listo.
		if err := o.st.FinishBuild(o.fondo, "acme", *d.BuildID, store.BuildResult{
			Status: domain.BuildSucceeded, ImageRef: "rg/tienda@sha256:abc", LogsKey: "build-logs/x.log",
		}); err != nil {
			t.Fatal(err)
		}
		b, err := o.st.GetBuild(o.ctx, *d.BuildID)
		if err != nil || b.Status != domain.BuildCanceled || b.ImageRef != "" || b.LogsKey == "" {
			t.Errorf("build = %s %q %q, %v; cancelada y con su registro", b.Status, b.ImageRef, b.LogsKey, err)
		}
		if err := o.st.SetDeploymentStatus(o.fondo, "acme", d.ID, domain.DeployReady, "", ""); !errors.Is(err, domain.ErrInvalidState) {
			t.Errorf("revivir un despliegue cancelado = %v", err)
		}
		if s := o.estado(d.ID); s != domain.DeployCanceled {
			t.Errorf("quedó %s", s)
		}
	}

	// Cancelar mientras arranca: la compilación ya acabó, y sigue constando que acabó bien.
	d := o.empujon(domain.TargetProduction, nil)
	if err := o.st.FinishBuild(o.fondo, "acme", *d.BuildID, store.BuildResult{Status: domain.BuildSucceeded, ImageRef: "rg/x@sha256:abc"}); err != nil {
		t.Fatal(err)
	}
	if err := o.st.CancelDeployment(o.ctx, d.ID); err != nil || o.build(d) != domain.BuildSucceeded || o.estado(d.ID) != domain.DeployCanceled {
		t.Errorf("cancelar mientras arranca = %v; build %s, despliegue %s", err, o.build(d), o.estado(d.ID))
	}
}

// Dos empujones al mismo pull request: la compilación del primero se para, y su vista
// previa sigue en pie hasta que la nueva está lista.
func TestDosEmpujonesAlMismoPullRequest(t *testing.T) {
	o := nuevaObra(t)
	pr := 7
	a := o.empujon(domain.TargetPreview, &pr)
	if err := o.st.SetDeploymentStatus(o.fondo, "acme", a.ID, domain.DeployReady, "", ""); err != nil {
		t.Fatal(err)
	}
	b := o.empujon(domain.TargetPreview, &pr)
	if o.porDesmontar()[a.ID] {
		t.Error("la vista previa anterior se desmonta en cuanto entra el empujón: la dirección se queda sin nada mientras compila")
	}
	c := o.empujon(domain.TargetPreview, &pr)
	if s := o.build(b); s != domain.BuildCanceled {
		t.Errorf("la compilación del empujón de en medio sigue %s", s)
	}
	if err := o.st.SetDeploymentStatus(o.fondo, "acme", c.ID, domain.DeployReady, "", ""); err != nil {
		t.Fatal(err)
	}
	if td := o.porDesmontar(); !td[a.ID] || !td[b.ID] || td[c.ID] {
		t.Errorf("con la nueva lista, por desmontar = %v; se esperaban las dos anteriores", td)
	}
}

// Lo que falló deja de gastar cupo, pero no antes de que dé tiempo a mirarlo.
func TestLoQueFalloSeDesmonta(t *testing.T) {
	o := nuevaObra(t)
	d := o.empujon(domain.TargetProduction, nil)
	if err := o.st.SetDeploymentStatus(o.fondo, "acme", d.ID, domain.DeployError, "", "no arranca"); err != nil {
		t.Fatal(err)
	}
	if o.porDesmontar()[d.ID] {
		t.Error("recién fallado ya se desmonta")
	}
	o.envejece(d.ID, 2*time.Hour)
	if !o.porDesmontar()[d.ID] {
		t.Error("un despliegue fallido hace dos horas sigue ocupando sitio")
	}
}

// El mensaje de error de una compilación es lo que escribió su última orden: puede traer
// cualquier cosa, y que no se pueda guardar no deja la compilación en marcha.
func TestUnErrorRaroNoDejaLaCompilacionEnMarcha(t *testing.T) {
	o := nuevaObra(t)
	d := o.empujon(domain.TargetProduction, nil)
	raro := "caf\xe9 \x00" + strings.Repeat("ó", 2000)
	if err := o.st.FinishBuild(o.fondo, "acme", *d.BuildID, store.BuildResult{Status: domain.BuildFailed, ErrorMsg: raro}); err != nil {
		t.Fatalf("FinishBuild: %v", err)
	}
	if s := o.build(d); s != domain.BuildFailed {
		t.Errorf("la compilación quedó %s", s)
	}
	if err := o.st.SetDeploymentStatus(o.fondo, "acme", d.ID, domain.DeployError, "", raro); err != nil {
		t.Errorf("SetDeploymentStatus: %v", err)
	}
}

// Una compilación cuyo constructor se apaga vuelve a la cola; si murió sin decir nada, se
// cierra sola.
func TestCompilacionesInterrumpidas(t *testing.T) {
	o := nuevaObra(t)
	d := o.empujon(domain.TargetProduction, nil)
	reclama := func() bool {
		t.Helper()
		c, ok, err := o.st.ClaimNextBuild(o.fondo, "w")
		if err != nil {
			t.Fatal(err)
		}
		return ok && c.Build.ID == *d.BuildID
	}
	if !reclama() {
		t.Fatal("no se reclama")
	}
	if err := o.st.RequeueBuild(o.fondo, "acme", *d.BuildID); err != nil {
		t.Fatal(err)
	}
	if !reclama() {
		t.Error("devuelta a la cola, nadie la vuelve a empezar")
	}
	if n, err := o.st.FailStaleBuilds(o.fondo, 30*time.Minute); err != nil || n != 0 {
		t.Errorf("una que acaba de empezar se cierra: %d, %v", n, err)
	}
	maintExec(t, o.h.Pool, `UPDATE builds SET started_at=$2 WHERE id=$1`, *d.BuildID, time.Now().Add(-time.Hour))
	if n, err := o.st.FailStaleBuilds(o.fondo, 30*time.Minute); err != nil || n != 1 || o.build(d) != domain.BuildFailed {
		t.Errorf("una de hace una hora: %d cerradas, %v, queda %s", n, err, o.build(d))
	}
	// Una cancelada no vuelve a la cola.
	otra := o.empujon(domain.TargetProduction, nil)
	if err := o.st.CancelDeployment(o.ctx, otra.ID); err != nil {
		t.Fatal(err)
	}
	if err := o.st.RequeueBuild(o.fondo, "acme", *otra.BuildID); err != nil || o.build(otra) != domain.BuildCanceled {
		t.Errorf("una cancelada queda %s (%v)", o.build(otra), err)
	}
}

// La cola se reparte por el que lleva más tiempo sin mirarse: uno que no avanza nunca no
// tapa a los demás.
func TestUnDespliegueAtascadoNoTapaALosDemas(t *testing.T) {
	o := nuevaObra(t)
	atascado, otro := o.empujon(domain.TargetProduction, nil), o.empujon(domain.TargetProduction, nil)
	o.envejece(atascado.ID, time.Hour)
	vistos := map[uuid.UUID]bool{}
	for range 2 {
		pds, err := o.st.ListPendingDeployments(o.fondo, 1)
		if err != nil || len(pds) != 1 {
			t.Fatalf("%d, %v", len(pds), err)
		}
		if pds[0].Project.ID != o.p.ID {
			t.Errorf("el proyecto no viaja con el despliegue: %+v", pds[0].Project)
		}
		vistos[pds[0].Deployment.ID] = true
	}
	if !vistos[atascado.ID] || !vistos[otro.ID] {
		t.Errorf("en dos ciclos de uno se miró %v", vistos)
	}
}

// Un aviso de la forja trae la dirección de clonar, y la gente pega la del navegador.
func TestElRepositorioCasaComoSeEscriba(t *testing.T) {
	o := nuevaObra(t)
	for guardada, aviso := range map[string]string{
		"https://git.ejemplo.eu/acme/web":     "https://git.ejemplo.eu/acme/web.git",
		"https://git.ejemplo.eu/acme/api.git": "https://git.ejemplo.eu/acme/api",
		"https://git.ejemplo.eu/Acme/Cola/":   "https://git.ejemplo.eu/acme/cola.git",
	} {
		maintExec(t, o.h.Pool, `UPDATE projects SET repo_url=$2 WHERE id=$1`, o.p.ID, guardada)
		rr, err := o.st.ResolveRepos(o.fondo, aviso)
		if err != nil || len(rr) != 1 || rr[0].Project.ID != o.p.ID {
			t.Errorf("%s con un aviso de %s: %d proyectos, %v", guardada, aviso, len(rr), err)
		}
	}
	if _, err := o.st.ResolveRepos(o.fondo, "https://git.ejemplo.eu/acme/colador.git"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("otro repositorio = %v", err)
	}
}

// Una entrega que no se pudo atender se puede volver a enviar.
func TestUnaEntregaFallidaSeRepite(t *testing.T) {
	o := nuevaObra(t)
	anota := func() bool {
		t.Helper()
		dup, err := o.st.RecordWebhook(o.fondo, "acme", o.p.ID, "github", "e1", "push", nil)
		if err != nil {
			t.Fatal(err)
		}
		return dup
	}
	if anota() || !anota() {
		t.Fatal("la segunda vez es repetida")
	}
	if err := o.st.ForgetWebhook(o.fondo, "globex", "github", "e1"); err != nil || !anota() {
		t.Errorf("otra organización ha borrado la entrega (%v)", err)
	}
	if err := o.st.ForgetWebhook(o.fondo, "acme", "github", "e1"); err != nil || anota() {
		t.Errorf("olvidada, sigue contando como repetida (%v)", err)
	}
}
