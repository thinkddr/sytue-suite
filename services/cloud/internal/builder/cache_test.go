// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package builder

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/fake"

	"git.sytue.eu/sytue/one/services/cloud/internal/buildcache"
	"git.sytue.eu/sytue/one/services/cloud/internal/config"
)

// cacheFalsa es la caché de builds sin Scaleway: apunta los tenants que le piden y las
// imágenes intermedias que le mandan borrar (con lo que ya se había limpiado antes).
type cacheFalsa struct {
	pedidos  []string
	falla    error
	borradas []string
	jobs     *jobsFalsos
}

func (c *cacheFalsa) BorrarIntermedia(_ context.Context, tenant, imagen, etiqueta string) error {
	limpio := c.jobs != nil && len(c.jobs.limpiados) > 0
	c.borradas = append(c.borradas, fmt.Sprintf("%s %s:%s tras limpiar=%v", tenant, imagen, etiqueta, limpio))
	return nil
}

// jobsFalsos programa Jobs sin Kapsule: el Job sale bien o mal y apunta lo que se limpia.
type jobsFalsos struct {
	sale      bool
	spec      JobSpec
	limpiados []string
}

func (j *jobsFalsos) Submit(_ context.Context, spec JobSpec) (string, error) {
	j.spec = spec
	return spec.Name, nil
}

func (j *jobsFalsos) Wait(context.Context, string, string, func() bool) (JobOutcome, error) {
	return JobOutcome{Succeeded: j.sale, Logs: []byte("exportado"), Digest: "sha256:abc"}, nil
}

func (j *jobsFalsos) Cleanup(_ context.Context, _, name string) error {
	j.limpiados = append(j.limpiados, name)
	return nil
}

func (c *cacheFalsa) Asegurar(_ context.Context, tenant string) (buildcache.Destino, error) {
	c.pedidos = append(c.pedidos, tenant)
	if c.falla != nil {
		return buildcache.Destino{}, c.falla
	}
	return buildcache.Destino{Secret: "build-cache-" + tenant, Repositorio: "rg.fr-par.scw.cloud/sytue-cache-" + tenant}, nil
}

func reqDeCache(buildpacks bool) KanikoRequest {
	return KanikoRequest{
		BuildID: uuid.New(), Tenant: "acme", RepoURL: "https://github.com/a/b", GitRef: "main",
		Dockerfile: "Dockerfile", Destination: "rg.fr-par.scw.cloud/sytue-prod-paas/acme-web:abc123",
		Buildpacks: buildpacks,
	}
}

// TestLaCacheDeRegistryVaConLaCredencialDelTenant: con la caché configurada, una build con
// Dockerfile importa y exporta su caché de capas en la imagen de caché DEL TENANT, y el
// contenedor de build monta SOLO esa credencial (la de plataforma sigue en el push).
func TestLaCacheDeRegistryVaConLaCredencialDelTenant(t *testing.T) {
	cache := &cacheFalsa{}
	k := NewKubeRunner(config.Config{BuildNamespace: "sytue-builds"}, nil, nil).ConCache(cache)
	req := reqDeCache(false)
	spec := k.specFor(req)
	k.conCacheDeRegistry(t.Context(), req, &spec)

	const imagen = "rg.fr-par.scw.cloud/sytue-cache-acme/acme-web:buildkit"
	if spec.CacheSecret != "build-cache-acme" || spec.CacheImage != imagen {
		t.Fatalf("CacheSecret/CacheImage = %q / %q", spec.CacheSecret, spec.CacheImage)
	}
	if !slices.Contains(spec.Args, "--export-cache=type=registry,ref="+imagen+",mode=max") ||
		!slices.Contains(spec.Args, "--import-cache=type=registry,ref="+imagen) ||
		slices.Contains(spec.Args, "--export-cache=type=inline") {
		t.Errorf("args de caché: %v", spec.Args)
	}
	// El resto de la build no cambia: sigue escribiendo un tarball, sin empujar.
	if a := strings.Join(spec.Args, " "); !strings.Contains(a, "dest="+kanikoTarPath) || strings.Contains(a, "type=image") {
		t.Errorf("la build ya no va a un tarball: %v", spec.Args)
	}

	spec.RegistrySecret = "sytue-registry"
	c := newKubeJobClientFor(fake.NewSimpleClientset(), KubeJobConfig{BuildkitImage: "bk:test", CraneImage: "crane:test"})
	job := c.buildJob(spec)
	build := containerByName(job.Spec.Template.Spec.InitContainers, "build")
	push := containerByName(job.Spec.Template.Spec.Containers, "push")
	if build == nil || push == nil {
		t.Fatal("faltan los contenedores build/push")
	}
	if m := mountByName(build.VolumeMounts, "cache-docker-config"); m == nil || m.MountPath != cacheDockerConfigDir || !m.ReadOnly {
		t.Errorf("el build no monta la credencial de caché (ro) en %s: %+v", cacheDockerConfigDir, build.VolumeMounts)
	}
	if !hasEnv(build.Env, "DOCKER_CONFIG", cacheDockerConfigDir) {
		t.Errorf("el build no apunta DOCKER_CONFIG a la credencial de caché: %v", build.Env)
	}
	if mountByName(build.VolumeMounts, "docker-config") != nil {
		t.Error("el build monta la credencial de plataforma")
	}
	if mountByName(push.VolumeMounts, "cache-docker-config") != nil {
		t.Error("el push monta la credencial de caché")
	}
	var vol bool
	for _, v := range job.Spec.Template.Spec.Volumes {
		if v.Name == "cache-docker-config" {
			vol = v.Secret != nil && v.Secret.SecretName == "build-cache-acme" &&
				len(v.Secret.Items) == 1 && v.Secret.Items[0].Key == ".dockerconfigjson" && v.Secret.Items[0].Path == "config.json"
		}
	}
	if !vol {
		t.Errorf("el volumen de la credencial de caché no es el Secret del tenant: %+v", job.Spec.Template.Spec.Volumes)
	}
}

// TestSinCacheDeRegistryLaBuildSigueEnLinea: sin provisioner o con un fallo de Scaleway,
// la build es la de siempre, con Dockerfile o con buildpacks: caché en línea (o en el
// emptyDir de CNB) y ninguna credencial más.
func TestSinCacheDeRegistryLaBuildSigueEnLinea(t *testing.T) {
	cfg := config.Config{BuildNamespace: "sytue-builds"}
	casos := map[string]struct {
		cache      *cacheFalsa
		buildpacks bool
		pide       bool
	}{
		"sin provisioner":                  {nil, false, false},
		"fallo de Scaleway":                {&cacheFalsa{falla: errors.New("403")}, false, true},
		"buildpacks sin provisioner":       {nil, true, false},
		"buildpacks con fallo de Scaleway": {&cacheFalsa{falla: errors.New("403")}, true, true},
	}
	for nombre, cs := range casos {
		k := NewKubeRunner(cfg, nil, nil)
		if cs.cache != nil {
			k.ConCache(cs.cache)
		}
		req := reqDeCache(cs.buildpacks)
		spec := k.specFor(req)
		antes := slices.Clone(spec.Args)
		k.conCacheDeRegistry(t.Context(), req, &spec)
		if spec.CacheSecret != "" || spec.CacheImage != "" || spec.CNBIntermedia != "" || !slices.Equal(spec.Args, antes) {
			t.Errorf("%s: la build cambió: %+v", nombre, spec)
		}
		if cs.cache != nil && (len(cs.cache.pedidos) > 0) != cs.pide {
			t.Errorf("%s: pedidos a la caché = %v", nombre, cs.cache.pedidos)
		}
		job := newKubeJobClientFor(fake.NewSimpleClientset(), KubeJobConfig{BuildkitImage: "bk:test"}).jobFor(spec)
		for _, v := range job.Spec.Template.Spec.Volumes {
			if v.Name == "cache-docker-config" {
				t.Errorf("%s: el Job lleva la credencial de caché", nombre)
			}
		}
	}
}

// TestElProvisionerDeCachePideIAMYRegistryDeScaleway: sin la secret key, la organización
// o un registry de Scaleway no hay caché por registry (fail-closed).
func TestElProvisionerDeCachePideIAMYRegistryDeScaleway(t *testing.T) {
	jobs := newKubeJobClientFor(fake.NewSimpleClientset(), KubeJobConfig{})
	bien := config.Config{SCWSecretKey: "k", SCWOrgID: "o", RegistryURL: "rg.fr-par.scw.cloud/sytue-prod-paas", SCWAPIURL: "https://api.scaleway.com", BuildNamespace: "b"}
	if ProvisionerDeCache(bien, jobs) == nil {
		t.Error("con todo configurado no hay provisioner")
	}
	for nombre, cambia := range map[string]func(*config.Config){
		"sin secret key":     func(c *config.Config) { c.SCWSecretKey = "" },
		"sin organización":   func(c *config.Config) { c.SCWOrgID = "" },
		"registry no de SCW": func(c *config.Config) { c.RegistryURL = "localhost:5000/sytue" },
	} {
		c := bien
		cambia(&c)
		if ProvisionerDeCache(c, jobs) != nil {
			t.Errorf("%s: hay provisioner", nombre)
		}
	}
	if ProvisionerDeCache(bien, nil) != nil {
		t.Error("sin cliente de Kapsule hay provisioner")
	}
}

// TestLaCacheDeBuildpacksVaAlRegistryDelTenant: con la caché configurada, el lifecycle
// de CNB trabaja con la credencial de la caché DEL TENANT contra una imagen intermedia de
// su proyecto (una etiqueta por build), y la credencial de plataforma solo la monta el
// push, que copia esa imagen al destino. Las fases que ejecutan código del buildpack
// (detector y builder) no montan ninguna credencial. Visto en rojo con el montaje
// anterior (la caché en el emptyDir) y montando la credencial del tenant en cnb-build.
func TestLaCacheDeBuildpacksVaAlRegistryDelTenant(t *testing.T) {
	cache := &cacheFalsa{}
	k := NewKubeRunner(config.Config{BuildNamespace: "sytue-builds", CNBBuilderImage: "paketo:test", CNBGitImage: "git:test"}, nil, nil).ConCache(cache)
	req := reqDeCache(true)
	spec := k.specFor(req)
	k.conCacheDeRegistry(t.Context(), req, &spec)

	const repo = "rg.fr-par.scw.cloud/sytue-cache-acme/acme-web"
	if spec.CacheSecret != "build-cache-acme" || spec.CacheImage != repo+":cnb" || spec.CNBIntermedia != repo+":"+spec.Name {
		t.Fatalf("CacheSecret/CacheImage/CNBIntermedia = %q / %q / %q", spec.CacheSecret, spec.CacheImage, spec.CNBIntermedia)
	}

	c := newKubeJobClientFor(fake.NewSimpleClientset(), KubeJobConfig{CraneImage: "crane:test"})
	pod := c.jobFor(spec).Spec.Template.Spec
	if got := initNames(pod.InitContainers); !slices.Equal(got, []string{"git-clone", "cnb-analyze", "cnb-detect", "cnb-restore", "cnb-build", "cnb-export", "cnb-pull"}) {
		t.Fatalf("initContainers = %v", got)
	}
	if len(pod.Containers) != 1 || pod.Containers[0].Name != "push" {
		t.Fatalf("contenedor principal: %v", initNames(pod.Containers))
	}
	credenciales := func(c corev1.Container) (tenant, plataforma bool) {
		return mountByName(c.VolumeMounts, "cache-docker-config") != nil, mountByName(c.VolumeMounts, "docker-config") != nil
	}
	for _, c := range append(slices.Clone(pod.InitContainers), pod.Containers...) {
		tenant, plataforma := credenciales(c)
		switch c.Name {
		case "git-clone", "cnb-detect", "cnb-build":
			if tenant || plataforma || hasEnvName(c.Env, "DOCKER_CONFIG") {
				t.Errorf("%s (código no confiable o git) monta una credencial del registry", c.Name)
			}
		case "cnb-analyze", "cnb-restore", "cnb-export", "cnb-pull":
			if !tenant || plataforma || !hasEnv(c.Env, "DOCKER_CONFIG", cacheDockerConfigDir) {
				t.Errorf("%s: credencial del tenant %v, de plataforma %v, env %v", c.Name, tenant, plataforma, c.Env)
			}
		case "push":
			if tenant || !plataforma || !hasEnv(c.Env, "DOCKER_CONFIG", pushDockerConfigDir) {
				t.Errorf("push: credencial del tenant %v, de plataforma %v, env %v", tenant, plataforma, c.Env)
			}
		}
		assertRestrictedRootless(t, c.SecurityContext)
	}

	analyze := containerByName(pod.InitContainers, "cnb-analyze")
	restore := containerByName(pod.InitContainers, "cnb-restore")
	export := containerByName(pod.InitContainers, "cnb-export")
	pull := containerByName(pod.InitContainers, "cnb-pull")
	push := &pod.Containers[0]
	if !hasEnv(analyze.Env, "DEST", spec.CNBIntermedia) || !hasEnv(export.Env, "DEST", spec.CNBIntermedia) {
		t.Errorf("el lifecycle no exporta a la intermedia: %v / %v", analyze.Env, export.Env)
	}
	if !strings.Contains(restore.Command[2], `-cache-image="$CACHE_IMAGE"`) || !hasEnv(restore.Env, "CACHE_IMAGE", spec.CacheImage) ||
		!strings.Contains(export.Command[2], `-cache-image="$CACHE_IMAGE"`) || !hasEnv(export.Env, "CACHE_IMAGE", spec.CacheImage) {
		t.Errorf("restorer/exporter sin la imagen de caché: %v / %v", restore.Command, export.Command)
	}
	if !strings.Contains(export.Command[2], "termination-log") {
		t.Errorf("el exporter no deja el digest: %v", export.Command)
	}
	if !slices.Equal(pull.Args, []string{"pull", "--format=oci", spec.CNBIntermedia, cnbLayout}) || pull.Image != "crane:test" {
		t.Errorf("cnb-pull: %s %v", pull.Image, pull.Args)
	}
	if !slices.Equal(push.Args, []string{"push", cnbLayout, req.Destination}) || push.Image != "crane:test" {
		t.Errorf("push: %s %v", push.Image, push.Args)
	}
	if m := mountByName(push.VolumeMounts, "transfer"); m == nil || !m.ReadOnly {
		t.Errorf("el push no lee el layout de solo lectura: %+v", push.VolumeMounts)
	}
	var vol bool
	for _, v := range pod.Volumes {
		if v.Name == "cache-docker-config" {
			vol = v.Secret != nil && v.Secret.SecretName == "build-cache-acme"
		}
	}
	if !vol {
		t.Errorf("el volumen de la credencial de caché no es el Secret del tenant: %+v", pod.Volumes)
	}
}

// TestLaIntermediaDeBuildpacksSeBorraAlAcabar: la imagen intermedia de la build (su
// etiqueta, el nombre del Job) se borra cuando el Job ya está limpio, haya salido bien o
// mal; y una build con Dockerfile no pide borrar nada. Visto en rojo sin el borrado.
func TestLaIntermediaDeBuildpacksSeBorraAlAcabar(t *testing.T) {
	for _, sale := range []bool{true, false} {
		jobs := &jobsFalsos{sale: sale}
		cache := &cacheFalsa{jobs: jobs}
		k := NewKubeRunner(config.Config{BuildNamespace: "sytue-builds"}, jobs, nil).ConCache(cache)
		res := k.Run(t.Context(), reqDeCache(true))
		if sale && (res.Err != nil || !strings.HasSuffix(res.ImageRef, "@sha256:abc")) {
			t.Fatalf("la build: %+v", res)
		}
		quiero := []string{"acme acme-web:" + jobs.spec.Name + " tras limpiar=true"}
		if !slices.Equal(cache.borradas, quiero) {
			t.Errorf("sale=%v: borradas %v, quiero %v", sale, cache.borradas, quiero)
		}
	}
	jobs := &jobsFalsos{sale: true}
	cache := &cacheFalsa{jobs: jobs}
	NewKubeRunner(config.Config{BuildNamespace: "sytue-builds"}, jobs, nil).ConCache(cache).Run(t.Context(), reqDeCache(false))
	if len(cache.borradas) != 0 {
		t.Errorf("una build con Dockerfile pidió borrar %v", cache.borradas)
	}
}

func hasEnvName(env []corev1.EnvVar, name string) bool {
	for _, e := range env {
		if e.Name == name {
			return true
		}
	}
	return false
}

func TestNombreDeImagen(t *testing.T) {
	for ref, quiero := range map[string]string{
		"rg.fr-par.scw.cloud/sytue-prod-paas/acme-web:abc": "acme-web",
		"rg/x:tag":         "x",
		"localhost:5000/a": "a",
		"reg/app@sha256:0": "app",
		"":                 "app",
	} {
		if got := nombreDeImagen(ref); got != quiero {
			t.Errorf("nombreDeImagen(%q) = %q, quiero %q", ref, got, quiero)
		}
	}
}
