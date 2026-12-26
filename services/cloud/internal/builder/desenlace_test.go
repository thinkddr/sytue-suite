// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package builder

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// apiFalsa es un API server de mentira con un Job, su Pod y el registro de cada
// contenedor. El clientset falso contesta «fake logs» se pida lo que se pida, así que con
// él no se ve de qué contenedor se leen.
type apiFalsa struct {
	job    batchv1.Job
	pod    corev1.Pod
	logs   map[string]string
	fallos atomic.Int32 // cuántas consultas del Job contestan 503 antes de responder
}

func (a *apiFalsa) cliente(t *testing.T) *KubeJobClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/log"):
			log, ok := a.logs[r.URL.Query().Get("container")]
			if !ok {
				http.Error(w, "container is waiting to start", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(log))
		case strings.Contains(r.URL.Path, "/jobs/"):
			if a.fallos.Add(-1) >= 0 {
				http.Error(w, "", http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(a.job)
		default:
			_ = json.NewEncoder(w).Encode(corev1.PodList{
				TypeMeta: metav1.TypeMeta{Kind: "PodList", APIVersion: "v1"}, Items: []corev1.Pod{a.pod},
			})
		}
	}))
	t.Cleanup(srv.Close)
	cs, err := kubernetes.NewForConfig(&rest.Config{Host: srv.URL, QPS: -1})
	if err != nil {
		t.Fatal(err)
	}
	return newKubeJobClientFor(cs, KubeJobConfig{PollInterval: time.Millisecond})
}

func jobTerminado(cond batchv1.JobConditionType) batchv1.Job {
	return batchv1.Job{
		TypeMeta: metav1.TypeMeta{Kind: "Job", APIVersion: "batch/v1"}, Name: "b", Namespace: "ns",
		Status: batchv1.JobStatus{Conditions: []batchv1.JobCondition{{Type: cond, Status: corev1.ConditionTrue}}},
	}
}

func terminado(nombre string, codigo int32, motivo, mensaje string) corev1.ContainerStatus {
	return corev1.ContainerStatus{Name: nombre, State: corev1.ContainerState{
		Terminated: &corev1.ContainerStateTerminated{ExitCode: codigo, Reason: motivo, Message: mensaje},
	}}
}

func podDeBuild(estados ...corev1.ContainerStatus) corev1.Pod {
	return corev1.Pod{
		Name: "b-1", Namespace: "ns",
		Spec: corev1.PodSpec{
			InitContainers: []corev1.Container{{Name: "git-clone"}, {Name: "build"}},
			Containers:     []corev1.Container{{Name: "push"}},
		},
		Status: corev1.PodStatus{InitContainerStatuses: estados},
	}
}

// Una compilación que falla tiene que decir en qué paso y enseñar su registro. El error
// está en un initContainer, que es justo el que no se leía.
func TestUnaCompilacionFallidaEnsenaSuRegistro(t *testing.T) {
	api := &apiFalsa{
		job:  jobTerminado(batchv1.JobFailed),
		pod:  podDeBuild(terminado("git-clone", 0, "Completed", ""), terminado("build", 1, "Error", "")),
		logs: map[string]string{"git-clone": "HEAD is now at 3f2a91c\n", "build": "npm error missing script: build\n"},
	}
	out, err := api.cliente(t).Wait(t.Context(), "ns", "b", nil)
	if err != nil || out.Succeeded {
		t.Fatalf("Wait = %+v, %v", out, err)
	}
	for _, s := range []string{"==> git-clone", "HEAD is now at 3f2a91c", "==> build", "missing script: build"} {
		if !strings.Contains(string(out.Logs), s) {
			t.Errorf("falta %q en el registro:\n%s", s, out.Logs)
		}
	}
	if out.Reason != "la compilación falló al construir la imagen (código 1)" {
		t.Errorf("motivo = %q", out.Reason)
	}

	api.pod = podDeBuild(terminado("git-clone", 0, "", ""), terminado("build", 137, "OOMKilled", ""))
	if out, _ = api.cliente(t).Wait(t.Context(), "ns", "b", nil); !strings.Contains(out.Reason, "sin memoria") {
		t.Errorf("sin memoria: motivo = %q", out.Reason)
	}
}

// salidaDeCrane es lo que imprime `crane push` v0.22.1 (salida y errores juntos, como los
// guarda Kubernetes): una línea por capa y, al final, la referencia de la imagen.
const (
	capa          = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	digestImagen  = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
	digestCNB     = "sha256:3333333333333333333333333333333333333333333333333333333333333333"
	salidaDeCrane = "2026/12/24 15:00:00 pushed blob: " + capa + "\n" +
		"2026/12/24 15:00:01 rg/acme-web:abc: digest: " + digestImagen + " size: 733\n" +
		"rg/acme-web@" + digestImagen + "\n"
)

// Se despliega el digest de la imagen, no el de la primera capa que se sube ni el de la
// imagen base que nombra el registro de la compilación.
func TestElDigestEsElDeLaImagen(t *testing.T) {
	api := &apiFalsa{
		job: jobTerminado(batchv1.JobComplete),
		pod: podDeBuild(terminado("git-clone", 0, "", ""), terminado("build", 0, "", "")),
		logs: map[string]string{
			"build": "#5 resolve docker.io/oven/bun@" + capa + "\n", "push": salidaDeCrane,
		},
	}
	out, err := api.cliente(t).Wait(t.Context(), "ns", "b", nil)
	if err != nil || !out.Succeeded || out.Digest != digestImagen {
		t.Errorf("digest = %q (%v), se esperaba %q", out.Digest, err, digestImagen)
	}
	if ref := imageRefWithDigest("rg/acme-web:abc", out.Digest); ref != "rg/acme-web@"+digestImagen {
		t.Errorf("referencia = %q", ref)
	}

	// Con buildpacks lo deja el exporter en su mensaje de terminación.
	api.pod = podDeBuild(terminado("cnb-export", 0, "", digestCNB+"\n"))
	api.pod.Spec = corev1.PodSpec{Containers: []corev1.Container{{Name: "cnb-export"}}}
	if out, _ = api.cliente(t).Wait(t.Context(), "ns", "b", nil); out.Digest != digestCNB {
		t.Errorf("buildpacks: digest = %q", out.Digest)
	}
}

// Un rato sin API server no tira una compilación que sigue en marcha.
func TestUnFalloPasajeroNoTiraLaCompilacion(t *testing.T) {
	api := &apiFalsa{job: jobTerminado(batchv1.JobComplete), pod: podDeBuild()}
	api.fallos.Store(3)
	if out, err := api.cliente(t).Wait(t.Context(), "ns", "b", nil); err != nil || !out.Succeeded {
		t.Errorf("tras tres 503: %+v, %v", out, err)
	}
	api.fallos.Store(1 << 20)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	if _, err := api.cliente(t).Wait(ctx, "ns", "b", nil); err == nil || ctx.Err() != nil {
		t.Errorf("sin API server no se rinde nunca: %v", err)
	}
}

// De un registro enorme se guarda el final, que es donde está el error, y lo que se
// recorta se dice.
func TestDeUnRegistroEnormeQuedaElFinal(t *testing.T) {
	r := strings.NewReader(strings.Repeat("línea de relleno\n", 5000) + "ERROR: aquí está\n")
	got := string(tail(r, 1000))
	if !strings.HasSuffix(got, "ERROR: aquí está\n") || !strings.HasPrefix(got, "[… principio del registro recortado …]\nlínea") {
		t.Errorf("tail = %.120q … %q", got, got[len(got)-40:])
	}
	if got := string(tail(strings.NewReader("corto\n"), 1000)); got != "corto\n" {
		t.Errorf("uno corto se deja igual: %q", got)
	}
}

// El paso de clonar dice qué commit ha salido, y el asunto lo escribe quien hace el commit:
// de ahí no puede salir la imagen que se despliega.
func TestElCommitEsElQueSeClono(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	api := &apiFalsa{
		job:  jobTerminado(batchv1.JobComplete),
		pod:  podDeBuild(terminado("git-clone", 0, "", sha+" fix: fija la base "+capa+"\n"), terminado("build", 0, "", "")),
		logs: map[string]string{"push": "sin digest\n"},
	}
	out, err := api.cliente(t).Wait(t.Context(), "ns", "b", nil)
	if err != nil || out.Commit != sha || out.CommitMessage != "fix: fija la base "+capa {
		t.Errorf("commit = %q %q, %v", out.Commit, out.CommitMessage, err)
	}
	if out.Digest != "" {
		t.Errorf("el digest ha salido del asunto de un commit: %q", out.Digest)
	}
}
