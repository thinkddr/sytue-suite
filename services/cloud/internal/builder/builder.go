// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package builder implementa el ciclo de build de Sytue Cloud: toma builds
// 'queued' de la cola (PostgreSQL, FOR UPDATE SKIP LOCKED), clona el repo,
// detecta el framework, construye la imagen OCI con Kaniko (Job de Kapsule,
// rootless), la empuja al Container Registry de Scaleway y cachea capas en S3.
// Al terminar, actualiza el estado de la build y emite un evento que el
// controller reconcilia para desplegar.
//
// El Runner de Kaniko es una interfaz: la implementación por defecto programa un
// Job de Kubernetes; en dev puede sustituirse por un stub. Mantener el orquestador
// desacoplado del cliente de k8s permite tests y evolución sin tocar el bucle.
package builder

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/cloud/internal/config"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/github"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// KanikoRequest describe una construcción a ejecutar con Kaniko.
type KanikoRequest struct {
	BuildID    uuid.UUID
	Tenant     string
	RepoURL    string
	GitRef     string
	CommitSHA  string
	ContextSub string // subdirectorio del monorepo (root_dir)
	Dockerfile string // ruta del Dockerfile (generado o del repo)
	// DockerfileContent es el Dockerfile generado a materializar en /workspace
	// (frameworks gestionados). Vacío => usar el Dockerfile del repo ('docker').
	DockerfileContent string
	// Buildpacks selecciona la estrategia Cloud Native Buildpacks (Job con el
	// lifecycle de CNB / Paketo) en vez de Dockerfile+Kaniko. Con Buildpacks no se
	// usa Dockerfile/DockerfileContent: el buildpack auto-detecta el lenguaje.
	Buildpacks  bool
	Destination string // registry/imagen:tag
	BuildArgs   map[string]string
	// GitSSHKey es la deploy key privada (OpenSSH) para repos privados.
	GitSSHKey string
	// GitHTTPSToken es un installation token efímero de la GitHub App para clonar
	// el repo privado por HTTPS (basic auth x-access-token:<token> vía env desde un
	// Secret montado). Tiene prioridad sobre GitSSHKey si ambos están.
	GitHTTPSToken string
	// OnJobStarted se invoca tras crear el Job (para persistir kaniko_job_name).
	OnJobStarted func(jobName string)
	// IsCanceled consulta si la build fue cancelada (poll durante Wait).
	IsCanceled func() bool
}

// KanikoResult es el desenlace de un Job de Kaniko.
type KanikoResult struct {
	ImageRef string // registry/imagen@sha256:digest
	LogsKey  string // clave S3 del log de build
	JobName  string
	// Commit es el que se clonó, y CommitMessage su asunto sin sanear.
	Commit, CommitMessage string
	Err                   error
}

// Runner ejecuta una build de Kaniko (Job Kapsule rootless) y bloquea hasta su
// fin. La implementación por defecto vive en kaniko.go.
type Runner interface {
	Run(ctx context.Context, req KanikoRequest) KanikoResult
}

// Builder es el worker que drena la cola de builds.
type Builder struct {
	cfg    config.Config
	svc    *service.Service
	runner Runner
	worker string
}

// New construye el Builder.
func New(cfg config.Config, svc *service.Service, runner Runner) *Builder {
	return &Builder{cfg: cfg, svc: svc, runner: runner, worker: "cloud-builder/" + uuid.NewString()[:8]}
}

// Run drena la cola hasta que se cancele el contexto. Hace poll con un breve
// backoff cuando no hay trabajo (la cola vive en PostgreSQL; sin Redis).
func (b *Builder) Run(ctx context.Context) error {
	l := log.From(ctx).With("component", "cloud-builder", "worker", b.worker)
	l.Info("builder arrancado")
	idle := 2 * time.Second
	var lastSweep time.Time
	for {
		if ctx.Err() != nil {
			return nil //nolint:nilerr // cancelación del contexto = apagado ordenado, no un fallo.
		}
		if time.Since(lastSweep) > staleSweepEvery {
			lastSweep = time.Now()
			b.failStale(ctx, l)
		}
		processed, err := b.processOne(ctx)
		if err != nil {
			l.Warn("error procesando build", "error", err)
		}
		if processed {
			continue // drena agresivamente mientras haya trabajo
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(idle):
		}
	}
}

// staleSweepEvery es cada cuánto se buscan builds que otro builder dejó a medias.
const staleSweepEvery = time.Minute

// staleMargin es lo que se espera por encima de BuildTimeout antes de dar por muerta una
// build en curso: guardar el registro y el resultado también lleva su tiempo.
const staleMargin = 10 * time.Minute

// failStale cierra las builds de un builder que murió sin poder decirlo.
func (b *Builder) failStale(ctx context.Context, l *slog.Logger) {
	n, err := b.svc.Store().FailStaleBuilds(ctx, b.cfg.BuildTimeout+staleMargin)
	if err != nil {
		l.Warn("cerrar builds interrumpidas", "error", err)
	} else if n > 0 {
		l.Warn("builds interrumpidas cerradas", "builds", n)
	}
}

// closingTime es lo que se da a escribir el desenlace de una build cuando su contexto ya
// terminó (se apaga el builder, venció el plazo).
const closingTime = 20 * time.Second

// processOne toma y ejecuta una build. Devuelve processed=false si la cola está
// vacía.
func (b *Builder) processOne(ctx context.Context) (bool, error) {
	st := b.svc.Store()
	claimed, ok, err := st.ClaimNextBuild(ctx, b.worker)
	if err != nil {
		return false, fmt.Errorf("reclamar build: %w", err)
	}
	if !ok {
		return false, nil
	}

	l := log.From(ctx).With("build_id", claimed.Build.ID, "tenant", claimed.Build.Tenant,
		"project", claimed.Project.Slug)
	l.Info("build reclamada", "commit", claimed.Build.CommitSHA, "ref", claimed.Build.GitRef)

	res := b.build(ctx, claimed)

	// El resultado se escribe con su propio contexto: con el de la petición, apagar el
	// builder a mitad dejaba la build «en curso» y nadie volvía a tocarla.
	wctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closingTime)
	defer cancel()
	if ctx.Err() != nil && res.Status != domain.BuildSucceeded {
		// Un despliegue nuestro no es un fallo del cliente: otra réplica la empieza de
		// nuevo. El trabajo a medias ya lo borró el Runner.
		l.Info("el builder se apaga: la build vuelve a la cola")
		if err := st.RequeueBuild(wctx, claimed.Build.Tenant, claimed.Build.ID); err != nil {
			return true, fmt.Errorf("devolver build a la cola: %w", err)
		}
		return true, nil
	}
	if res.Status == domain.BuildSucceeded {
		l.Info("build correcta", "image", res.ImageRef)
	} else {
		l.Warn("build fallida", "error", res.ErrorMsg)
	}

	if err := st.FinishBuild(wctx, claimed.Build.Tenant, claimed.Build.ID, res); err != nil {
		return true, fmt.Errorf("finalizar build: %w", err)
	}
	b.recordBuildUsage(wctx, claimed)
	return true, nil
}

// build ejecuta una build completa y devuelve su resultado de store.
func (b *Builder) build(ctx context.Context, c store.ClaimedBuild) store.BuildResult {
	bctx, cancel := context.WithTimeout(ctx, b.cfg.BuildTimeout)
	defer cancel()
	st := b.svc.Store()

	fw := DetectFramework(c.Project)
	strategy := ResolveBuildStrategy(c.Project, fw)

	vars, err := b.buildVars(bctx, c, fw)
	if err != nil {
		return store.BuildResult{Status: domain.BuildFailed, Framework: fw, ErrorMsg: err.Error()}
	}

	dest := b.imageDestination(c.Project, c.Build)
	gitSSHKey := ""
	if len(c.RepoCredsEnc) > 0 {
		if key, err := b.svc.Sealer().OpenString(c.RepoCredsEnc); err == nil {
			gitSSHKey = key
		}
	}
	// GitHub App: acuña un installation token EFÍMERO para clonar el repo privado
	// por HTTPS. No se persiste (vive lo que el Job). Tiene prioridad sobre la
	// deploy-key SSH; si falla, degrada a la deploy-key / clone público.
	gitToken := ""
	if _, repo, ok := github.ParseRepo(c.Project.RepoURL); ok && c.InstallationID != 0 {
		if gh := b.svc.GitHub(); gh != nil {
			if tok, _, err := gh.InstallationToken(bctx, c.InstallationID, repo); err != nil {
				log.From(ctx).Warn("no se pudo acuñar installation token de GitHub App; se usa deploy-key/clone público",
					"error", err, "project", c.Project.Slug)
			} else {
				gitToken = tok
				gitSSHKey = "" // el token HTTPS efímero manda: no montar también la SSH key
			}
		}
	}
	req := KanikoRequest{
		BuildID:       c.Build.ID,
		Tenant:        c.Build.Tenant,
		RepoURL:       c.Project.RepoURL,
		GitRef:        c.Build.GitRef,
		CommitSHA:     c.Build.CommitSHA,
		ContextSub:    c.Project.RootDir,
		Destination:   dest,
		BuildArgs:     vars,
		GitSSHKey:     gitSSHKey,
		GitHTTPSToken: gitToken,
		OnJobStarted: func(jobName string) {
			_ = st.SetBuildJobName(ctx, c.Build.Tenant, c.Build.ID, jobName)
		},
		IsCanceled: func() bool {
			status, err := st.BuildStatus(ctx, c.Build.Tenant, c.Build.ID)
			return err == nil && status == domain.BuildCanceled
		},
	}
	if strategy == domain.BuildStrategyBuildpacks {
		// CNB: el buildpack auto-detecta el lenguaje; no hay Dockerfile.
		req.Buildpacks = true
	} else {
		// Dockerfile propio ('docker') o generado (frameworks gestionados
		// astro/node/go/static). 'auto' no llega aquí por defecto (resuelve a
		// buildpacks); si el usuario fuerza build_strategy='dockerfile' en 'auto',
		// GenerateDockerfile no tiene plantilla y el contenido queda vacío.
		req.Dockerfile = DockerfileFor(fw, c.Project)
		req.DockerfileContent, _ = GenerateDockerfile(fw, c.Project, slices.Sorted(maps.Keys(req.BuildArgs))...)
	}

	out := b.runner.Run(bctx, req)
	res := store.BuildResult{
		Status:        domain.BuildSucceeded,
		ImageRef:      out.ImageRef,
		Framework:     fw,
		LogsKey:       out.LogsKey,
		CommitSHA:     out.Commit,
		CommitMessage: domain.SanitizeCommitMessage(out.CommitMessage),
	}
	if out.Err != nil {
		res.Status, res.ImageRef, res.ErrorMsg = domain.BuildFailed, "", out.Err.Error()
		if req.IsCanceled != nil && req.IsCanceled() {
			res.Status, res.ErrorMsg = domain.BuildCanceled, "cancelada"
		}
	}
	return res
}

// buildVars son las variables que ve la compilación: las del proyecto para el destino de
// este despliegue que NO son secretas. Un secreto en la compilación acaba en una capa de la
// imagen o en su registro, así que esos solo llegan a la app en marcha.
func (b *Builder) buildVars(ctx context.Context, c store.ClaimedBuild, fw domain.Framework) (map[string]string, error) {
	st := b.svc.Store()
	target, err := st.BuildTarget(ctx, c.Build.Tenant, c.Build.ID)
	if err != nil {
		return nil, fmt.Errorf("destino de la compilación: %w", err)
	}
	vars, err := st.ResolveEnvForDeploy(ctx, c.Build.Tenant, c.Project.ID, target)
	if err != nil {
		return nil, fmt.Errorf("variables de la compilación: %w", err)
	}
	return buildArgs(vars, fw, c.Project.BuildCommand), nil
}

// buildArgs escoge, de las variables del proyecto, las que ve la compilación.
func buildArgs(vars []store.ResolvedEnvVar, fw domain.Framework, buildCommand string) map[string]string {
	out := map[string]string{"SYTUE_FRAMEWORK": string(fw)}
	for _, v := range vars {
		// Lo propio del destino llega detrás de lo compartido y manda, también si convierte
		// en secreta una que no lo era. Las que gobiernan al constructor no son suyas.
		delete(out, v.Key)
		if !v.IsSecret && !strings.HasPrefix(v.Key, "BUILDKIT_") && v.Key != "SOURCE_DATE_EPOCH" {
			out[v.Key] = v.Value
		}
	}
	// Los buildpacks de Node solo corren los scripts que se les nombran: sin esto, un
	// proyecto de Next se instalaba y arrancaba sin compilar.
	if m := scriptRe.FindStringSubmatch(buildCommand); m != nil && fw == domain.FrameworkNode {
		if _, own := out["BP_NODE_RUN_SCRIPTS"]; !own {
			out["BP_NODE_RUN_SCRIPTS"] = m[1]
		}
	}
	return out
}

// scriptRe saca el script de package.json que lanza un comando («npm run build»).
var scriptRe = regexp.MustCompile(`^\s*(?:npm run|pnpm(?: run)?|yarn(?: run)?|bun run)\s+([A-Za-z0-9:_-]+)\s*$`)

// imageDestination deriva la etiqueta destino en el Container Registry. Se
// etiqueta por commit corto (inmutable) bajo el repo del proyecto.
func (b *Builder) imageDestination(p domain.Project, bld domain.Build) string {
	tag := bld.CommitSHA
	if len(tag) > 12 {
		tag = tag[:12]
	}
	if tag == "" {
		tag = bld.ID.String()[:12]
	}
	return fmt.Sprintf("%s/%s:%s", strings.TrimRight(b.cfg.RegistryURL, "/"), p.Slug, tag)
}

// recordBuildUsage registra los minutos de build consumidos (facturación).
func (b *Builder) recordBuildUsage(ctx context.Context, c store.ClaimedBuild) {
	var minutes float64
	if c.Build.StartedAt != nil {
		minutes = time.Since(*c.Build.StartedAt).Minutes()
	}
	if minutes <= 0 {
		return
	}
	pid := c.Project.ID
	if err := b.svc.Store().RecordUsage(ctx, store.UsageInput{
		Tenant:     c.Build.Tenant,
		ProjectID:  &pid,
		Metric:     "build_minutes",
		Quantity:   minutes,
		Unit:       "minutes",
		PeriodFrom: *c.Build.StartedAt, // cuando empezó, no cuando se puso en la cola
		PeriodTo:   time.Now().UTC(),
	}); err != nil {
		log.From(ctx).Warn("registrar minutos de compilación", "error", err)
	}
}
