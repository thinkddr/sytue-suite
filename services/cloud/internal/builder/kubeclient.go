// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package builder

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"git.sytue.eu/sytue/one/platform/pkg/log"
)

// KubeJobClient es la implementación de producción de JobClient sobre Kapsule
// (Kubernetes) con client-go. Programa Jobs de Kaniko rootless, sigue su estado
// hasta terminación y recoge los logs del Pod. Es la contraparte real de la
// interfaz JobClient que el StubRunner simula en dev.
//
// Seguridad (CONVENTIONS §0.7): el Pod corre rootless con securityContext
// restrictivo (sin privilegios, sistema de ficheros raíz de solo lectura salvo
// los volúmenes de trabajo de Kaniko, capacidades eliminadas, seccomp
// RuntimeDefault) y sin montar el token de la ServiceAccount.
type KubeJobClient struct {
	cs kubernetes.Interface
	// pollInterval es la cadencia de sondeo del estado del Job.
	pollInterval time.Duration
	// buildkitImage es la imagen de BuildKit rootless (Apache-2.0), fijada por
	// digest en producción vía config.
	buildkitImage string
	// craneImage es la imagen de crane (go-containerregistry, Apache-2.0) del
	// contenedor de push, que empuja el tarball OCI construido sin credencial.
	craneImage string
	// cacheDir monta el directorio de cache de capas de Kaniko.
	cacheVolumeSize string
}

// KubeJobConfig parametriza el cliente de Jobs.
type KubeJobConfig struct {
	// KubeconfigPath vacío => configuración in-cluster (ServiceAccount montada).
	KubeconfigPath string
	BuildkitImage  string
	CraneImage     string
	PollInterval   time.Duration
}

// NewKubeJobClient construye el cliente de Jobs sobre Kapsule. Con
// KubeconfigPath vacío usa la configuración in-cluster (el pod del builder corre
// dentro de Kapsule con una ServiceAccount con permisos sobre Jobs/Pods en el
// namespace de builds).
func NewKubeJobClient(cfg KubeJobConfig) (*KubeJobClient, error) {
	restCfg, err := restConfig(cfg.KubeconfigPath)
	if err != nil {
		return nil, err
	}
	cs, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, fmt.Errorf("builder: crear clientset: %w", err)
	}
	return newKubeJobClientFor(cs, cfg), nil
}

// newKubeJobClientFor permite inyectar un clientset (fake en tests).
func newKubeJobClientFor(cs kubernetes.Interface, cfg KubeJobConfig) *KubeJobClient {
	poll := cfg.PollInterval
	if poll <= 0 {
		poll = 3 * time.Second
	}
	img := cfg.BuildkitImage
	if img == "" {
		img = "moby/buildkit:v0.35.1-rootless@sha256:7d02292556e66feea6d2d89b7ec143503b57e4f59a4efc6b7ece8547e4d3e5be"
	}
	crane := cfg.CraneImage
	if crane == "" {
		crane = "gcr.io/go-containerregistry/crane:v0.22.1@sha256:1f968817b95790bed063f71175aa6b8ff879fa17064020415f3e18bb6e6a36e1"
	}
	return &KubeJobClient{cs: cs, pollInterval: poll, buildkitImage: img, craneImage: crane, cacheVolumeSize: "6Gi"}
}

// restConfig deriva la configuración REST de Kubernetes: in-cluster si la ruta
// está vacía, o del kubeconfig indicado en caso contrario.
func restConfig(kubeconfigPath string) (*rest.Config, error) {
	if kubeconfigPath == "" {
		cfg, err := rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf("builder: config in-cluster: %w", err)
		}
		return cfg, nil
	}
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("builder: cargar kubeconfig %q: %w", kubeconfigPath, err)
	}
	return cfg, nil
}

// Submit crea el Job de build (Kaniko o lifecycle de CNB) y devuelve su nombre.
// Implementa JobClient.
func (c *KubeJobClient) Submit(ctx context.Context, spec JobSpec) (string, error) {
	job := c.jobFor(spec)
	created, err := c.cs.BatchV1().Jobs(spec.Namespace).Create(ctx, job, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("builder: crear Job de build: %w", err)
	}
	// Frameworks gestionados: materializa el Dockerfile generado en un ConfigMap
	// que el Pod monta en /workspace/Dockerfile.sytue. OwnerReference al Job para
	// que el recolector de basura lo elimine en cascada (vía TTL o Cleanup del Job).
	if spec.DockerfileContent != "" {
		cm := dockerfileConfigMap(spec, created)
		if _, err := c.cs.CoreV1().ConfigMaps(spec.Namespace).Create(ctx, cm, metav1.CreateOptions{}); err != nil {
			// Sin el ConfigMap el Pod no puede montar el Dockerfile: aborta y limpia el Job.
			_ = c.Cleanup(context.WithoutCancel(ctx), spec.Namespace, created.Name)
			return "", fmt.Errorf("builder: crear ConfigMap del Dockerfile: %w", err)
		}
	}
	if len(spec.BuildEnv) > 0 {
		cm := ownedConfigMap(buildEnvName(spec.Name), spec, created, spec.BuildEnv)
		if _, err := c.cs.CoreV1().ConfigMaps(spec.Namespace).Create(ctx, cm, metav1.CreateOptions{}); err != nil {
			_ = c.Cleanup(context.WithoutCancel(ctx), spec.Namespace, created.Name)
			return "", fmt.Errorf("builder: crear ConfigMap de variables: %w", err)
		}
	}
	if spec.GitSSHKeyContent != "" {
		sec := gitSSHSecret(spec, created)
		if _, err := c.cs.CoreV1().Secrets(spec.Namespace).Create(ctx, sec, metav1.CreateOptions{}); err != nil {
			_ = c.Cleanup(context.WithoutCancel(ctx), spec.Namespace, created.Name)
			return "", fmt.Errorf("builder: crear Secret de deploy key: %w", err)
		}
	}
	if spec.GitToken != "" {
		sec := gitTokenSecret(spec, created)
		if _, err := c.cs.CoreV1().Secrets(spec.Namespace).Create(ctx, sec, metav1.CreateOptions{}); err != nil {
			_ = c.Cleanup(context.WithoutCancel(ctx), spec.Namespace, created.Name)
			return "", fmt.Errorf("builder: crear Secret de token de GitHub App: %w", err)
		}
	}
	log.From(ctx).Info("Job de Kaniko creado", "job", created.Name, "namespace", spec.Namespace)
	return created.Name, nil
}

// Wait bloquea hasta que el Job termina (éxito o fallo) o se cancela el
// contexto, y devuelve el resultado junto con los logs del Pod. Implementa
// JobClient.
func (c *KubeJobClient) Wait(ctx context.Context, namespace, name string, isCanceled func() bool) (JobOutcome, error) {
	ticker := time.NewTicker(c.pollInterval)
	defer ticker.Stop()

	fails := 0
	for {
		if isCanceled != nil && isCanceled() {
			out := c.outcome(context.WithoutCancel(ctx), namespace, name)
			_ = c.Cleanup(context.WithoutCancel(ctx), namespace, name)
			return out, fmt.Errorf("build cancelada")
		}
		job, err := c.cs.BatchV1().Jobs(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			// El API server se reinicia, o un Get se pierde: dar la compilación por
			// fallida a la primera tiraba veinte minutos de trabajo que seguía en marcha.
			// Que el Job no exista sí es definitivo.
			fails++
			if apierrors.IsNotFound(err) || (fails > maxWaitFails && ctx.Err() == nil) {
				return JobOutcome{}, fmt.Errorf("builder: consultar Job %s: %w", name, err)
			}
		} else {
			fails = 0
			if done, ok := jobResult(job); ok {
				out := c.outcome(ctx, namespace, name)
				out.Succeeded = done
				if done {
					out.Reason = ""
				}
				return out, nil
			}
		}
		select {
		case <-ctx.Done():
			// Intenta capturar logs parciales antes de rendirse.
			return c.outcome(context.WithoutCancel(ctx), namespace, name), ctx.Err()
		case <-ticker.C:
		}
	}
}

// maxWaitFails son los fallos seguidos al consultar un Job que se toleran: con el sondeo
// de tres segundos, un minuto sin API server.
const maxWaitFails = 20

// Cleanup elimina el Job y sus Pods (propagación en segundo plano). Implementa
// JobClient.
func (c *KubeJobClient) Cleanup(ctx context.Context, namespace, name string) error {
	policy := metav1.DeletePropagationBackground
	err := c.cs.BatchV1().Jobs(namespace).Delete(ctx, name, metav1.DeleteOptions{PropagationPolicy: &policy})
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("builder: eliminar Job %s: %w", name, err)
	}
	return nil
}

// jobResult examina las condiciones del Job. ok=false si aún no ha terminado.
func jobResult(job *batchv1.Job) (succeeded, ok bool) {
	for _, cond := range job.Status.Conditions {
		if cond.Status != corev1.ConditionTrue {
			continue
		}
		switch cond.Type {
		case batchv1.JobComplete:
			return true, true
		case batchv1.JobFailed:
			return false, true
		default: // Suspended/FailureTarget/SuccessCriteriaMet: aún no terminal.
		}
	}
	return false, false
}

// maxStepLog es lo que se guarda del registro de cada paso. De un registro largo interesa
// el final, que es donde está el error.
const maxStepLog = 4 << 20

// outcome reúne lo que dejó el Pod de un Job: los registros de TODOS sus pasos, el digest
// de la imagen publicada y, si alguno falló, cuál y cómo (best-effort).
//
// Compilar ocurre en los initContainers y el contenedor principal solo publica. Leer solo
// el principal —lo que hace GetLogs sin decir cuál— dejaba sin registro justo a las
// compilaciones que fallan, porque ese contenedor no llega a arrancar.
func (c *KubeJobClient) outcome(ctx context.Context, namespace, jobName string) JobOutcome {
	pods, err := c.cs.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: "job-name=" + jobName,
	})
	if err != nil || len(pods.Items) == 0 {
		return JobOutcome{Reason: "la compilación no llegó a empezar"}
	}
	pod := pods.Items[len(pods.Items)-1] // backoffLimit 0: solo hay uno
	st := make(map[string]corev1.ContainerStatus)
	for _, cs := range slices.Concat(pod.Status.InitContainerStatuses, pod.Status.ContainerStatuses) {
		st[cs.Name] = cs
	}
	var out JobOutcome
	if pod.Status.Reason == "DeadlineExceeded" {
		out.Reason = "la compilación ha superado el tiempo máximo"
	}
	var logs bytes.Buffer
	for _, ct := range slices.Concat(pod.Spec.InitContainers, pod.Spec.Containers) {
		data := c.stepLog(ctx, namespace, pod.Name, ct.Name)
		if len(data) > 0 {
			fmt.Fprintf(&logs, "==> %s\n%s\n", ct.Name, bytes.TrimRight(data, "\n"))
		}
		end := st[ct.Name].State.Terminated
		if end != nil && end.ExitCode != 0 && out.Reason == "" {
			out.Reason = stepFailure(ct.Name, end)
		}
		// El digest lo dice el paso que publica: el exporter de CNB en su mensaje de
		// terminación, y crane al final de su salida. El de clonar dice el commit, con el
		// asunto que le puso su autor: de ahí no se saca nunca una imagen.
		if m := commitRe.FindStringSubmatch(terminationMessage(end)); m != nil && ct.Name == gitCloneStep {
			out.Commit, out.CommitMessage = m[1], m[2]
		} else if ct.Name != gitCloneStep {
			out.Digest = firstNonEmpty(digestRe.FindString(terminationMessage(end)), out.Digest)
		}
		if ct.Name == "push" {
			if m := pushedRe.FindAllSubmatch(data, -1); len(m) > 0 {
				out.Digest = string(m[len(m)-1][1])
			}
		}
	}
	out.Logs = logs.Bytes()
	return out
}

func terminationMessage(end *corev1.ContainerStateTerminated) string {
	if end == nil {
		return ""
	}
	return end.Message
}

// gitCloneStep es el paso que clona el repositorio.
const gitCloneStep = "git-clone"

var (
	commitRe = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64}) ?(.*)`)
	digestRe = regexp.MustCompile(`sha256:[0-9a-f]{64}`)
	// pushedRe es la referencia que crane imprime al acabar (`registro/app@sha256:…`).
	// Antes escribe una línea por cada capa que sube, también con su sha256: quedarse con
	// el primero que apareciera desplegaba el digest de una capa, que no es una imagen.
	pushedRe = regexp.MustCompile(`@(sha256:[0-9a-f]{64})`)
)

// stepLog lee el final del registro de un contenedor del Pod.
func (c *KubeJobClient) stepLog(ctx context.Context, namespace, pod, container string) []byte {
	rc, err := c.cs.CoreV1().Pods(namespace).GetLogs(pod, &corev1.PodLogOptions{Container: container}).Stream(ctx)
	if err != nil {
		return nil // el paso no llegó a empezar
	}
	defer rc.Close()
	return tail(rc, maxStepLog)
}

// tail lee r entero sin guardar más que sus últimos n bytes, desde un principio de línea.
func tail(r io.Reader, n int) []byte {
	buf := make([]byte, 0, 64<<10)
	chunk := make([]byte, 32<<10)
	cut := false
	for {
		k, err := r.Read(chunk)
		buf = append(buf, chunk[:k]...)
		if len(buf) > 2*n {
			buf, cut = append(buf[:0], buf[len(buf)-n:]...), true
		}
		if err != nil {
			break
		}
	}
	if len(buf) > n {
		buf, cut = buf[len(buf)-n:], true
	}
	if cut {
		if i := bytes.IndexByte(buf, '\n'); i >= 0 {
			buf = buf[i+1:]
		}
		buf = append([]byte("[… principio del registro recortado …]\n"), buf...)
	}
	return buf
}

// stepNames son los pasos de una compilación en palabras.
var stepNames = map[string]string{
	"git-clone":   "descargar el repositorio",
	"build":       "construir la imagen",
	"push":        "publicar la imagen",
	"cnb-detect":  "reconocer el tipo de proyecto",
	"cnb-build":   "construir la aplicación",
	"cnb-export":  "montar la imagen",
	"cnb-pull":    "publicar la imagen",
	"cnb-analyze": "preparar la imagen",
	"cnb-restore": "recuperar la caché",
}

func stepFailure(name string, end *corev1.ContainerStateTerminated) string {
	step := firstNonEmpty(stepNames[name], name)
	if end.Reason == "OOMKilled" {
		return "la compilación se quedó sin memoria al " + step
	}
	return fmt.Sprintf("la compilación falló al %s (código %d)", step, end.ExitCode)
}

// jobFor elige la forma del Job según la estrategia del JobSpec: el lifecycle de
// CNB (buildpacks) o Kaniko (Dockerfile). Ambos comparten el securityContext
// restrictivo, el Secret del Registry, los labels y el patrón de limpieza.
func (c *KubeJobClient) jobFor(spec JobSpec) *batchv1.Job {
	if spec.Buildpacks {
		return c.buildpacksJob(spec)
	}
	return c.buildJob(spec)
}

// restrictedContainerSecurityContext es el securityContext rootless y sin
// privilegios que comparten TODOS los contenedores de build (executor de Kaniko,
// lifecycle de CNB e initContainer de clonado): non-root uid 1000, rootfs de solo
// lectura, sin escalada de privilegios, todas las capabilities eliminadas y
// seccomp RuntimeDefault (CONVENTIONS §0.7). Un único origen para que las dos
// estrategias de build no puedan derivar en su postura de seguridad.
func restrictedContainerSecurityContext() *corev1.SecurityContext {
	runAsNonRoot := true
	readOnlyRoot := true
	allowPrivEsc := false
	runAsUser := int64(1000)
	return &corev1.SecurityContext{
		RunAsNonRoot:             &runAsNonRoot,
		RunAsUser:                &runAsUser,
		AllowPrivilegeEscalation: &allowPrivEsc,
		ReadOnlyRootFilesystem:   &readOnlyRoot,
		Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
		SeccompProfile:           &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
	}
}

// restrictedPodSecurityContext es el PodSecurityContext rootless compartido por
// los Jobs de build (non-root uid/fsGroup 1000, seccomp RuntimeDefault).
func restrictedPodSecurityContext() *corev1.PodSecurityContext {
	runAsNonRoot := true
	runAsUser := int64(1000)
	fsGroup := int64(1000)
	return &corev1.PodSecurityContext{
		RunAsNonRoot:   &runAsNonRoot,
		RunAsUser:      &runAsUser,
		FSGroup:        &fsGroup,
		SeccompProfile: &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
	}
}

// buildJob traduce el JobSpec declarativo a un batchv1.Job con securityContext
// restrictivo, sin token de ServiceAccount montado, límites de recursos y el
// Secret del Container Registry montado en /kaniko/.docker.
func (c *KubeJobClient) buildJob(spec JobSpec) *batchv1.Job {
	backoff := int32(0)           // sin reintentos: una build falla, se marca fallida
	ttl := int32(3600)            // recolector de basura del Job tras 1h
	activeDeadline := int64(1800) // 30 min máximo de ejecución del Pod
	automountSA := false

	labels := map[string]string{
		"app.kubernetes.io/part-of":    "sytue-one",
		"app.kubernetes.io/managed-by": "sytue-cloud",
		"sytue.eu/component":           "cloud-build",
		"sytue.eu/stack":               "go",
	}
	maps.Copy(labels, spec.Labels)

	// Primer initContainer: clona con la credencial efímera y host key fijada.
	// El builder que ejecuta código del tenant corre después sin credencial git.
	gitClone := corev1.Container{
		Name:            gitCloneStep,
		Image:           spec.GitImage,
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

	// Contenedor de BUILD (segundo initContainer): BuildKit ejecuta el RUN no
	// confiable del Dockerfile y escribe la imagen como tarball en /workspace. NO
	// monta la credencial del registry (registry-cred): un RUN malicioso no puede
	// leerla. El push lo hace después el contenedor `push` con la credencial.
	//
	// BuildKit y no Kaniko: Google archivó Kaniko en junio de 2025 —sin versiones
	// ni parches— y esto compila código de terceros, que es donde menos conviene
	// un motor sin mantener.
	//
	// `buildctl-daemonless.sh` levanta un buildkitd efímero para este único build
	// y termina con él; no hay demonio compartido entre tenants.
	//
	// --oci-worker-no-process-sandbox es OBLIGATORIO aquí: el modo rootless normal
	// exige seccomp/apparmor `unconfined`, que PodSecurity `restricted` prohíbe en
	// este namespace. Renuncia al sandbox de proceso DENTRO del contenedor, no al
	// aislamiento del contenedor: el pod sigue sin privilegios, sin capabilities y
	// con RuntimeDefault, y es exactamente la misma postura que tenía Kaniko, que
	// tampoco sandboxeaba el RUN. Cada build corre en su propio Job efímero.
	container := corev1.Container{
		Name:    "build",
		Image:   firstNonEmpty(spec.Image, c.buildkitImage),
		Command: []string{"buildctl-daemonless.sh"},
		Args:    spec.Args,
		Env: []corev1.EnvVar{
			{Name: "BUILDKITD_FLAGS", Value: "--oci-worker-no-process-sandbox"},
			// XDG_RUNTIME_DIR y HOME en su propio volumen: buildkitd guarda ahí todo su
			// estado. En /workspace, que es el contexto, cada build se mandaba a sí misma
			// las capas que iba creando.
			{Name: "XDG_RUNTIME_DIR", Value: "/cache/run"},
			{Name: "HOME", Value: "/cache"},
		},
		SecurityContext: restrictedContainerSecurityContext(),
		Resources:       buildResourceRequirements(),
		VolumeMounts: []corev1.VolumeMount{
			{Name: "workspace", MountPath: "/workspace"},
			{Name: "cache", MountPath: "/cache"},
			// buildctl-daemonless.sh crea ahí sus ficheros y el rootfs es de solo lectura.
			{Name: "tmp", MountPath: "/tmp"},
		},
	}

	volumes := []corev1.Volume{
		{
			Name:     "workspace",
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
				Items: []corev1.KeyToPath{
					{Key: ".dockerconfigjson", Path: "config.json"},
				},
			},
		})
	} else {
		volumes = append(volumes, corev1.Volume{
			Name:     "docker-config",
			EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: ptrQuantity("16Mi")},
		})
	}

	// La credencial del registry ACOTADA a la caché de este tenant (internal/buildcache):
	// buildctl la lee de DOCKER_CONFIG para importar y exportar la caché de capas. Es la
	// única credencial del contenedor que ejecuta el RUN del tenant, y no alcanza nada
	// que no sea su propia caché.
	if spec.CacheSecret != "" {
		volumes = append(volumes, volumenCredencialCache(spec.CacheSecret))
		container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
			Name: "cache-docker-config", MountPath: cacheDockerConfigDir, ReadOnly: true,
		})
		container.Env = append(container.Env, corev1.EnvVar{Name: "DOCKER_CONFIG", Value: cacheDockerConfigDir})
	}

	// Frameworks gestionados: el Dockerfile generado (ConfigMap creado en Submit)
	// se monta de solo lectura sobre el /workspace compartido en la ruta que Kaniko
	// espera. subPath monta solo ese fichero y no vuelve /workspace de solo lectura.
	if spec.DockerfileContent != "" {
		container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
			Name:      "dockerfile",
			MountPath: generatedDockerfilePath,
			SubPath:   generatedDockerfileName,
			ReadOnly:  true,
		})
		volumes = append(volumes, corev1.Volume{
			Name: "dockerfile",
			ConfigMap: &corev1.ConfigMapVolumeSource{
				Name: configMapNameFor(spec.Name),
			},
		})
	}
	if spec.GitSSHKeyContent != "" {
		gitClone.VolumeMounts = append(gitClone.VolumeMounts, corev1.VolumeMount{
			Name:      "git-ssh",
			MountPath: "/secret/git",
			ReadOnly:  true,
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
	// GitHub App: solo el initContainer de clone recibe el token HTTPS efímero.
	// Kaniko no lo monta ni lo recibe como env.
	if spec.GitToken != "" {
		secretRef := func(key string) *corev1.EnvVarSource {
			return &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
				Name: gitTokenSecretName(spec.Name),
				Key:  key,
			}}
		}
		gitClone.Env = append(gitClone.Env,
			corev1.EnvVar{Name: "GIT_TOKEN", ValueFrom: secretRef("password")})
	}

	// Contenedor de PUSH: crane empuja al Container Registry el tarball OCI que
	// Kaniko construyó en /workspace. ES el único que monta la credencial de push
	// (docker-config) — y NO ejecuta código de tenant, así que la credencial no es
	// alcanzable por el build. /workspace de solo lectura (solo lee el tarball);
	// /tmp escribible (crane hace streaming de capas). El digest lo escribió Kaniko
	// (init) en su termination-log (ver podTerminationDigest, que lee initContainers).
	push := corev1.Container{
		Name:            "push",
		Image:           c.craneImage,
		Args:            []string{"push", kanikoTarPath, spec.Destination},
		SecurityContext: restrictedContainerSecurityContext(),
		Resources:       buildResourceRequirements(),
		Env: []corev1.EnvVar{
			{Name: "DOCKER_CONFIG", Value: pushDockerConfigDir},
		},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "workspace", MountPath: "/workspace", ReadOnly: true},
			{Name: "tmp", MountPath: "/tmp"},
			{Name: "docker-config", MountPath: pushDockerConfigDir, ReadOnly: true},
		},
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
					// Clone con cred y build sin cred corren secuencialmente; el push
					// (con credencial de registry) solo empieza al terminar ambos.
					InitContainers: []corev1.Container{gitClone, container},
					Containers:     []corev1.Container{push},
					Volumes:        volumes,
				},
			},
		},
	}
}

// pushDockerConfigDir es donde el contenedor de push monta la credencial del
// registry; DOCKER_CONFIG apunta aquí para que crane autentique el push. NUNCA se
// monta en el contenedor de build no confiable.
const pushDockerConfigDir = "/push-docker-config"

// ptrQuantity parsea una cantidad de recursos y devuelve su puntero (nil si
// inválida, dejando el EmptyDir sin límite explícito).
func ptrQuantity(s string) *resource.Quantity {
	q, err := resource.ParseQuantity(s)
	if err != nil {
		return nil
	}
	return &q
}

// configMapNameFor deriva el nombre del ConfigMap que porta el Dockerfile
// generado, a partir del nombre del Job (determinista, para montaje y limpieza).
func configMapNameFor(jobName string) string { return jobName + "-dockerfile" }

// dockerfileConfigMap construye el ConfigMap con el Dockerfile generado. Lleva un
// OwnerReference al Job para que el recolector de basura de Kubernetes lo elimine
// en cascada cuando el Job desaparece (Cleanup o TTLSecondsAfterFinished), sin
// dejar ConfigMaps huérfanos a escala.
func dockerfileConfigMap(spec JobSpec, owner *batchv1.Job) *corev1.ConfigMap {
	return ownedConfigMap(configMapNameFor(spec.Name), spec, owner,
		map[string]string{generatedDockerfileName: spec.DockerfileContent})
}

// buildEnvName es el ConfigMap con las variables que ven los buildpacks.
func buildEnvName(jobName string) string { return jobName + "-env" }

func ownedConfigMap(name string, spec JobSpec, owner *batchv1.Job, data map[string]string) *corev1.ConfigMap {
	return &corev1.ConfigMap{
		Name:      name,
		Namespace: spec.Namespace,
		Labels: map[string]string{
			"app.kubernetes.io/managed-by": "sytue-cloud",
			"sytue.eu/component":           "cloud-build",
		},
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: "batch/v1",
			Kind:       "Job",
			Name:       owner.Name,
			UID:        owner.UID,
		}},
		Data: data,
	}
}

func gitSSHSecretName(jobName string) string { return jobName + "-git-ssh" }

func gitSSHSecret(spec JobSpec, owner *batchv1.Job) *corev1.Secret {
	return &corev1.Secret{
		Name:      gitSSHSecretName(spec.Name),
		Namespace: spec.Namespace,
		Labels: map[string]string{
			"app.kubernetes.io/managed-by": "sytue-cloud",
			"sytue.eu/component":           "cloud-build",
		},
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: "batch/v1",
			Kind:       "Job",
			Name:       owner.Name,
			UID:        owner.UID,
		}},
		Type: corev1.SecretTypeOpaque,
		StringData: map[string]string{
			"id_rsa":      spec.GitSSHKeyContent,
			"known_hosts": githubKnownHosts,
		},
	}
}

func gitTokenSecretName(jobName string) string { return jobName + "-git-token" }

// gitTokenSecret porta la credencial HTTPS efímera de la GitHub App (basic auth
// x-access-token:<installation-token>). OwnerReference al Job para que el GC de
// Kubernetes lo borre en cascada al desaparecer el Job (Cleanup / TTL): el token
// no sobrevive a la build.
func gitTokenSecret(spec JobSpec, owner *batchv1.Job) *corev1.Secret {
	return &corev1.Secret{
		Name:      gitTokenSecretName(spec.Name),
		Namespace: spec.Namespace,
		Labels: map[string]string{
			"app.kubernetes.io/managed-by": "sytue-cloud",
			"sytue.eu/component":           "cloud-build",
		},
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: "batch/v1",
			Kind:       "Job",
			Name:       owner.Name,
			UID:        owner.UID,
		}},
		Type: corev1.SecretTypeOpaque,
		StringData: map[string]string{
			"username": "x-access-token",
			"password": spec.GitToken,
		},
	}
}
