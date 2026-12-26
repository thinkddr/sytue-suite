// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package builder

import (
	"maps"
	"slices"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Estrategia de build alternativa a Dockerfile+Kaniko: Cloud Native Buildpacks
// (CNB). El Job corre el lifecycle de CNB (binario `creator`) con un builder de
// Paketo (Apache-2.0), que AUTO-DETECTA el lenguaje y produce la imagen OCI SIN
// Dockerfile (paridad DigitalOcean App Platform / Heroku / Coolify Nixpacks). No
// se usa kpack (controller pesado): es un Job directo, reusando el patrón del Job
// de Kaniko (mismo Secret del Registry, SC restrictivo rootless, logs, GC por TTL).
//
// El lifecycle NO clona git: opera sobre un directorio local. Un initContainer
// con git prepara el contexto en /workspace (emptyDir compartido) y luego el
// contenedor `creator` construye y empuja al Container Registry con las mismas
// credenciales que Kaniko (Secret sytue-registry, montado donde el keychain de
// go-containerregistry lo lee: $DOCKER_CONFIG/config.json).

const (
	// cnbDockerConfigDir es donde se monta el Secret del Registry; DOCKER_CONFIG
	// apunta aquí para que el lifecycle (go-containerregistry) autentique el push.
	cnbDockerConfigDir = "/cnb-docker-config"

	// GitHub is the sole temporary non-EU forge exception. Pinning its published
	// Ed25519 host key prevents a stolen DNS route from turning an SSH deploy key
	// into a man-in-the-middle credential. When the EU forge is enabled it gets a
	// separately reviewed key; never replace this with ssh-keyscan at runtime.
	githubKnownHosts = "github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl\n"

	// registry-cred: el lifecycle de CNB NO se corre como un único `creator` (que
	// fundía build no confiable + push con la credencial en el mismo contenedor).
	// Se parte en dos: las fases que ejecutan código de buildpack no confiable
	// (detector + builder) corren en un initContainer SIN la credencial del
	// registry; y las fases de confianza que la necesitan (analyzer read + exporter
	// write) corren en el contenedor principal CON la credencial. Así un buildpack
	// malicioso en la fase build no puede leer la credencial de push del registry
	// compartido (que permitiría empujar a repos de otros tenants).
	//
	// Las fases del lifecycle, una por línea. detector (produce group.toml/plan.toml)
	// y builder (ejecuta los build scripts de los buildpacks) corren código del tenant:
	// NUNCA con credencial. analyzer (analyzed.toml con la run image; lee la imagen
	// previa si existe), restorer (trae la caché) y exporter (ensambla y EMPUJA la
	// imagen OCI) son del lifecycle y son los que hablan con el registry.
	// ponytail: la superficie exacta de flags/fases del lifecycle depende de la
	// versión del builder de Paketo pinneado (CNB_BUILDER_IMAGE); se valida contra un
	// build vivo en go-live, igual que se re-pinnea KANIKO_IMAGE por digest.
	faseDetector = `/cnb/lifecycle/detector -app="$APP" -layers=/layers -group=/layers/group.toml -plan=/layers/plan.toml -log-level=info`
	faseBuilder  = `/cnb/lifecycle/builder -app="$APP" -layers=/layers -group=/layers/group.toml -plan=/layers/plan.toml -log-level=info`
	faseAnalyzer = `RUN_FLAG=""
[ -z "$RUN_IMAGE" ] || RUN_FLAG="-run-image=$RUN_IMAGE"
/cnb/lifecycle/analyzer -layers=/layers -analyzed=/layers/analyzed.toml $RUN_FLAG "$DEST"`
	faseRestorer = `/cnb/lifecycle/restorer -layers=/layers -group=/layers/group.toml -analyzed=/layers/analyzed.toml -cache-image="$CACHE_IMAGE" -log-level=info`
	faseExporter = `/cnb/lifecycle/exporter -app="$APP" -layers=/layers -group=/layers/group.toml -analyzed=/layers/analyzed.toml -report=/tmp/report.toml`
	// digestATerminacion extrae el digest de report.toml a /dev/termination-log — la
	// MISMA vía que Kaniko (--digest-file) para que podTerminationDigest lo recoja. El
	// grep es best-effort (|| true): sin digest, el deploy cae a la tag por-commit.
	digestATerminacion = `grep -o 'sha256:[a-f0-9]*' /tmp/report.toml | head -n1 > /dev/termination-log || true`

	// SIN caché en el registry: el build no confiable (detector + builder, sin
	// credencial) y luego analyzer + exporter, que empujan con la de plataforma. La
	// caché se queda en el emptyDir de la build y se pierde con ella.
	cnbBuildScript  = "set -e\n" + faseDetector + "\n" + faseBuilder
	cnbExportScript = "set -e\n" + faseAnalyzer + "\n" + faseExporter + ` "$DEST"` + "\n" + digestATerminacion

	// CON caché en el registry (buildpacksConCache): cada fase en su contenedor, en el
	// orden canónico del lifecycle, y las que hablan con el registry con la credencial
	// ACOTADA a la caché del tenant.
	cnbAnalyzeScript     = "set -e\n" + faseAnalyzer
	cnbDetectScript      = "set -e\n" + faseDetector
	cnbRestoreScript     = "set -e\n" + faseRestorer
	cnbBuilderScript     = "set -e\n" + faseBuilder
	cnbExportCacheScript = "set -e\n" + faseExporter + ` -cache-image="$CACHE_IMAGE" "$DEST"` + "\n" + digestATerminacion

	// gitCloneScript clona EXACTAMENTE el ref/commit pedido en /workspace, con
	// las mismas 3 modalidades de auth para Dockerfile y CNB: deploy-key SSH, token HTTPS
	// efímero de la GitHub App (credential helper por env, NUNCA en args/URL) o
	// clone público. La rama SSH usa una clave de host fijada, nunca TOFU ni
	// StrictHostKeyChecking=no. Todo lo escribible queda en /workspace.
	//
	// Lo primero es pedir solo ese commit. Si el servidor no lo entrega así —un commit
	// escrito a medias («3f2a91c», que es como se copia de cualquier sitio), o una forja
	// que no sirve commits sueltos—, se baja el historial y se busca en él.
	gitCloneScript = `set -eu
cd "${WORKSPACE:-/workspace}"
git init -q
if [ -f /secret/git/id_rsa ]; then
  export GIT_SSH_COMMAND="ssh -i /secret/git/id_rsa -o StrictHostKeyChecking=yes -o UserKnownHostsFile=/secret/git/known_hosts -o IdentitiesOnly=yes"
  git remote add origin "$SSH_REPO"
else
  git remote add origin "$HTTPS_REPO"
  [ -z "${GIT_TOKEN:-}" ] || git config credential.helper '!f(){ echo username=x-access-token; echo "password=$GIT_TOKEN"; };f'
fi
if git -c protocol.version=2 fetch --no-tags --depth 1 origin "$GIT_REF"; then
  git checkout -q --detach FETCH_HEAD
else
  echo "Buscando $GIT_REF en el historial del repositorio" >&2
  git -c protocol.version=2 fetch --no-tags origin '+refs/heads/*:refs/remotes/origin/*'
  commit="$(git rev-parse --verify --quiet "$GIT_REF^{commit}")" || {
    echo "No existe $GIT_REF en el repositorio" >&2
    exit 1
  }
  git checkout -q --detach "$commit"
fi
# El helper solo referencia una variable efímera, pero tampoco debe quedar en el
# contexto que ejecutará código de tenant.
git config --unset-all credential.helper 2>/dev/null || true
# Qué commit ha salido: «desplegar main» no lo dice al pedirlo.
git log -1 --format='%H %s' 2>/dev/null | head -c 1000 > "${TERMINATION_LOG:-/dev/termination-log}" || true`
)

// buildpacksJob traduce el JobSpec a un Job que corre el lifecycle de CNB. Espeja
// el Job de Kaniko en seguridad (rootless uid 1000, rootfs de solo lectura, sin
// escalada, sin token de SA) y en el montaje del Secret del Registry, pero con la
// forma del lifecycle: un initContainer clona el contexto y el contenedor
// `creator` construye y empuja. Todas las rutas escribibles son emptyDir (rootfs
// de solo lectura): /workspace (fuente), /layers, /cache y /tmp (report.toml).
func (c *KubeJobClient) buildpacksJob(spec JobSpec) *batchv1.Job {
	backoff := int32(0)
	ttl := int32(3600)
	activeDeadline := int64(1800)
	automountSA := false

	labels := map[string]string{
		"app.kubernetes.io/part-of":    "sytue-one",
		"app.kubernetes.io/managed-by": "sytue-cloud",
		"sytue.eu/component":           "cloud-build",
		"sytue.eu/strategy":            "buildpacks",
	}
	maps.Copy(labels, spec.Labels)

	volumes := []corev1.Volume{
		{
			Name:     "workspace",
			EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: ptrQuantity("4Gi")},
		},
		{
			Name:     "layers",
			EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: ptrQuantity("4Gi")},
		},
		{
			Name:     "cache",
			EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: ptrQuantity(firstNonEmpty(c.cacheVolumeSize, "8Gi"))},
		},
		{
			Name:     "tmp",
			EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: ptrQuantity("1Gi")},
		},
	}
	if spec.RegistrySecret != "" {
		volumes = append(volumes, corev1.Volume{
			Name: "docker-config",
			Secret: &corev1.SecretVolumeSource{
				SecretName: spec.RegistrySecret,
				Items:      []corev1.KeyToPath{{Key: ".dockerconfigjson", Path: "config.json"}},
			},
		})
	} else {
		volumes = append(volumes, corev1.Volume{
			Name:     "docker-config",
			EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: ptrQuantity("16Mi")},
		})
	}

	// Volúmenes de trabajo del lifecycle, compartidos entre las fases (initContainer
	// de build y contenedor de export): /workspace (fuente), /layers, /cache, /tmp.
	buildMounts := []corev1.VolumeMount{
		{Name: "workspace", MountPath: "/workspace"},
		{Name: "layers", MountPath: "/layers"},
		{Name: "cache", MountPath: "/cache"},
		{Name: "tmp", MountPath: "/tmp"},
	}

	// Las variables del proyecto, un fichero por variable en /platform/env, que es de donde
	// las leen los buildpacks. Con subPath: montar el ConfigMap entero metería también los
	// directorios `..data` de Kubernetes.
	if len(spec.BuildEnv) > 0 {
		volumes = append(volumes, corev1.Volume{Name: "build-env", ConfigMap: &corev1.ConfigMapVolumeSource{Name: buildEnvName(spec.Name)}})
		for _, k := range slices.Sorted(maps.Keys(spec.BuildEnv)) {
			buildMounts = append(buildMounts, corev1.VolumeMount{
				Name: "build-env", MountPath: "/platform/env/" + k, SubPath: k, ReadOnly: true,
			})
		}
	}

	// Las fases del lifecycle. Sin la caché del tenant, como siempre: build no confiable
	// en un initContainer y export con la credencial de plataforma. Con ella, cada fase en
	// su contenedor y el push aparte (fasesConCache).
	var fases []corev1.Container
	var principal corev1.Container
	if spec.CacheSecret != "" && spec.CNBIntermedia != "" {
		volumes = append(volumes, volumenCredencialCache(spec.CacheSecret), corev1.Volume{
			Name:     "transfer",
			EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: ptrQuantity("4Gi")},
		})
		fases, principal = c.fasesConCache(spec, buildMounts)
	} else {
		fases, principal = fasesSinCache(spec, buildMounts)
	}

	// initContainer de clonado: prepara el contexto git en /workspace. Reusa los
	// Secrets de credenciales git (deploy-key SSH / token HTTPS) que Submit crea.
	gitClone := corev1.Container{
		Name:            gitCloneStep,
		Image:           spec.GitImage, // imagen mínima con git (CNB_GIT_IMAGE), pinneada
		Command:         []string{"/bin/sh", "-c", gitCloneScript},
		SecurityContext: restrictedContainerSecurityContext(),
		Resources:       buildResourceRequirements(),
		Env: []corev1.EnvVar{
			{Name: "HOME", Value: "/workspace"},
			{Name: "GIT_REF", Value: spec.GitRef},
			{Name: "HTTPS_REPO", Value: spec.RepoURL},
			{Name: "SSH_REPO", Value: sshRepoURL(spec.RepoURL)},
		},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "workspace", MountPath: "/workspace"},
			{Name: "tmp", MountPath: "/tmp"},
		},
	}

	// Credenciales git para el clonado (espejan el Job de Kaniko):
	//   - deploy-key SSH montada en /secret/git/id_rsa (el script usa GIT_SSH_COMMAND).
	//   - token HTTPS efímero de la GitHub App como env GIT_TOKEN desde un Secret
	//     (SecretKeyRef): NUNCA en args, URL ni logs; el credential helper lo lee.
	if spec.GitSSHKeyContent != "" {
		gitClone.VolumeMounts = append(gitClone.VolumeMounts, corev1.VolumeMount{
			Name: "git-ssh", MountPath: "/secret/git", ReadOnly: true,
		})
		volumes = append(volumes, corev1.Volume{
			Name: "git-ssh",
			Secret: &corev1.SecretVolumeSource{
				SecretName:  gitSSHSecretName(spec.Name),
				DefaultMode: new(int32(0o400)),
				Items: []corev1.KeyToPath{
					{Key: "id_rsa", Path: "id_rsa", Mode: new(int32(0o400))},
					{Key: "known_hosts", Path: "known_hosts", Mode: new(int32(0o444))},
				},
			},
		})
	}
	if spec.GitToken != "" {
		gitClone.Env = append(gitClone.Env, corev1.EnvVar{
			Name: "GIT_TOKEN",
			ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
				Name: gitTokenSecretName(spec.Name),
				Key:  "password",
			}},
		})
	}

	return &batchv1.Job{
		Name:        spec.Name,
		Namespace:   spec.Namespace,
		Labels:      labels,
		Annotations: spec.Annotations,
		Spec: batchv1.JobSpec{
			BackoffLimit:            &backoff,
			TTLSecondsAfterFinished: &ttl,
			ActiveDeadlineSeconds:   &activeDeadline,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					RestartPolicy:                corev1.RestartPolicyNever,
					AutomountServiceAccountToken: &automountSA,
					ImagePullSecrets:             registryImagePullSecrets(spec.RegistrySecret),
					SecurityContext:              restrictedPodSecurityContext(),
					// Clonado y fases del lifecycle como initContainers, en orden; el
					// export o el push (con la credencial de plataforma), tras ellos.
					InitContainers: append([]corev1.Container{gitClone}, fases...),
					Containers:     []corev1.Container{principal},
					Volumes:        volumes,
				},
			},
		},
	}
}

// cnbLayout es donde la fase cnb-pull deja la imagen de la app como layout OCI, en el
// emptyDir `transfer`, para que el push la suba al destino sin tocar el registry de la
// caché.
const cnbLayout = "/transfer/imagen"

// faseCNB es un contenedor del lifecycle con el builder de Paketo: el mismo
// securityContext restrictivo y los mismos límites en todas las fases.
func faseCNB(nombre, imagen, script string, env []corev1.EnvVar, mounts []corev1.VolumeMount) corev1.Container {
	return corev1.Container{
		Name:            nombre,
		Image:           imagen, // builder de Paketo (CNB_BUILDER_IMAGE), pinneado en config
		Command:         []string{"/bin/sh", "-c", script},
		SecurityContext: restrictedContainerSecurityContext(),
		Resources:       buildResourceRequirements(),
		Env:             env,
		VolumeMounts:    mounts,
	}
}

// conMontaje es mounts más uno, sin tocar el slice compartido.
func conMontaje(mounts []corev1.VolumeMount, m corev1.VolumeMount) []corev1.VolumeMount {
	return append(append([]corev1.VolumeMount{}, mounts...), m)
}

// fasesSinCache es el montaje sin la caché del tenant: el build no confiable
// (detector + builder) en un initContainer SIN credencial, y el export (analyzer +
// exporter) como contenedor principal, único con la credencial de push. La caché del
// lifecycle se queda en el emptyDir y muere con la build.
func fasesSinCache(spec JobSpec, buildMounts []corev1.VolumeMount) ([]corev1.Container, corev1.Container) {
	app := corev1.EnvVar{Name: "APP", Value: firstNonEmpty(spec.AppDir, "/workspace")}
	build := faseCNB("cnb-build", spec.Image, cnbBuildScript, []corev1.EnvVar{app}, buildMounts)
	export := faseCNB("cnb-export", spec.Image, cnbExportScript, []corev1.EnvVar{
		app,
		{Name: "DEST", Value: spec.Destination},
		{Name: "RUN_IMAGE", Value: spec.RunImage},
		{Name: "DOCKER_CONFIG", Value: cnbDockerConfigDir},
	}, conMontaje(buildMounts, corev1.VolumeMount{Name: "docker-config", MountPath: cnbDockerConfigDir, ReadOnly: true}))
	return []corev1.Container{build}, export
}

// fasesConCache es el montaje con la caché de builds del tenant en el registry
// (internal/buildcache), que es lo que la reutiliza de una build a otra.
//
// El exporter tendría que empujar la imagen al destino (credencial de plataforma) y la
// caché a la del tenant (su credencial), y un config.json no admite dos credenciales
// para el mismo host del registry. Así que el lifecycle trabaja ENTERO con la del
// tenant, contra una imagen intermedia de su proyecto de caché (CNBIntermedia, con una
// etiqueta por build), y crane la copia después al destino: la baja a un layout OCI con
// la credencial del tenant y la sube con la de plataforma, que solo monta el push. El
// manifiesto viaja tal cual, así que el digest que dejó el exporter es el del destino.
//
// Orden canónico del lifecycle, cada fase en su initContainer:
//
//	cnb-analyze  credencial del tenant  analyzed.toml (run image pública, sin imagen previa)
//	cnb-detect   SIN credencial         código del buildpack
//	cnb-restore  credencial del tenant  trae la caché de la imagen de caché
//	cnb-build    SIN credencial         código del buildpack
//	cnb-export   credencial del tenant  imagen intermedia + caché; digest a termination-log
//	cnb-pull     credencial del tenant  crane: la intermedia a /transfer, como layout OCI
//	push         credencial plataforma  crane: el layout al destino (contenedor principal)
//
// La credencial del tenant solo alcanza su propia caché, como en BuildKit; la de
// plataforma no la ve ningún contenedor del lifecycle. La intermedia la borra el
// runner al acabar (BorrarIntermedia).
func (c *KubeJobClient) fasesConCache(spec JobSpec, buildMounts []corev1.VolumeMount) ([]corev1.Container, corev1.Container) {
	app := corev1.EnvVar{Name: "APP", Value: firstNonEmpty(spec.AppDir, "/workspace")}
	dest := corev1.EnvVar{Name: "DEST", Value: spec.CNBIntermedia}
	cache := corev1.EnvVar{Name: "CACHE_IMAGE", Value: spec.CacheImage}
	cred := corev1.EnvVar{Name: "DOCKER_CONFIG", Value: cacheDockerConfigDir}
	montajeCred := corev1.VolumeMount{Name: "cache-docker-config", MountPath: cacheDockerConfigDir, ReadOnly: true}
	conCred := conMontaje(buildMounts, montajeCred)

	pull := corev1.Container{
		Name:            "cnb-pull",
		Image:           c.craneImage,
		Args:            []string{"pull", "--format=oci", spec.CNBIntermedia, cnbLayout},
		SecurityContext: restrictedContainerSecurityContext(),
		Resources:       buildResourceRequirements(),
		Env:             []corev1.EnvVar{cred},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "transfer", MountPath: "/transfer"},
			{Name: "tmp", MountPath: "/tmp"},
			montajeCred,
		},
	}
	push := corev1.Container{
		Name:            "push",
		Image:           c.craneImage,
		Args:            []string{"push", cnbLayout, spec.Destination},
		SecurityContext: restrictedContainerSecurityContext(),
		Resources:       buildResourceRequirements(),
		Env:             []corev1.EnvVar{{Name: "DOCKER_CONFIG", Value: pushDockerConfigDir}},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "transfer", MountPath: "/transfer", ReadOnly: true},
			{Name: "tmp", MountPath: "/tmp"},
			{Name: "docker-config", MountPath: pushDockerConfigDir, ReadOnly: true},
		},
	}
	return []corev1.Container{
		faseCNB("cnb-analyze", spec.Image, cnbAnalyzeScript, []corev1.EnvVar{dest, {Name: "RUN_IMAGE", Value: spec.RunImage}, cred}, conCred),
		faseCNB("cnb-detect", spec.Image, cnbDetectScript, []corev1.EnvVar{app}, buildMounts),
		faseCNB("cnb-restore", spec.Image, cnbRestoreScript, []corev1.EnvVar{cache, cred}, conCred),
		faseCNB("cnb-build", spec.Image, cnbBuilderScript, []corev1.EnvVar{app}, buildMounts),
		faseCNB("cnb-export", spec.Image, cnbExportCacheScript, []corev1.EnvVar{app, dest, cache, cred}, conCred),
		pull,
	}, push
}

// volumenCredencialCache es el Secret con la credencial del registry ACOTADA a la caché
// del tenant (internal/buildcache), montado como el config.json que lee DOCKER_CONFIG.
func volumenCredencialCache(secret string) corev1.Volume {
	return corev1.Volume{
		Name: "cache-docker-config",
		Secret: &corev1.SecretVolumeSource{
			SecretName: secret,
			Items:      []corev1.KeyToPath{{Key: ".dockerconfigjson", Path: "config.json"}},
		},
	}
}

func registryImagePullSecrets(secretName string) []corev1.LocalObjectReference {
	if secretName == "" {
		return nil
	}
	return []corev1.LocalObjectReference{{Name: secretName}}
}

// buildResourceRequirements son los requests/limits compartidos por los Jobs de
// build (Kaniko y CNB): límites acotados para no dejar que una build agote el nodo.
func buildResourceRequirements() corev1.ResourceRequirements {
	return corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:              resource.MustParse("500m"),
			corev1.ResourceMemory:           resource.MustParse("1Gi"),
			corev1.ResourceEphemeralStorage: resource.MustParse("512Mi"),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:              resource.MustParse("2"),
			corev1.ResourceMemory:           resource.MustParse("4Gi"),
			corev1.ResourceEphemeralStorage: resource.MustParse("8Gi"),
		},
	}
}
