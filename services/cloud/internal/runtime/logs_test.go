// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package runtime

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/loglines"
)

// conPods es un API server de mentira con estos pods y su registro; el del que no tiene
// contesta como Kubernetes cuando el contenedor aún no arrancó.
func conPods(t *testing.T, logs map[string]string, pods ...corev1.Pod) *KubeLogStreamer {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if p, ok := strings.CutSuffix(r.URL.Path, "/log"); ok {
			txt, hay := logs[p[strings.LastIndexByte(p, '/')+1:]]
			if !hay {
				http.Error(w, "container is waiting to start", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(txt))
			return
		}
		items := pods
		if fase, ok := strings.CutPrefix(r.URL.Query().Get("fieldSelector"), "status.phase="); ok {
			items = slices.DeleteFunc(slices.Clone(pods), func(p corev1.Pod) bool { return string(p.Status.Phase) != fase })
		}
		_ = json.NewEncoder(w).Encode(corev1.PodList{TypeMeta: metav1.TypeMeta{Kind: "PodList", APIVersion: "v1"}, Items: items})
	}))
	t.Cleanup(srv.Close)
	cs, err := kubernetes.NewForConfig(&rest.Config{Host: srv.URL, QPS: -1})
	if err != nil {
		t.Fatal(err)
	}
	return &KubeLogStreamer{cs: cs}
}

func pod(nombre string, fase corev1.PodPhase, hace time.Duration) corev1.Pod {
	return corev1.Pod{
		Name: nombre, CreationTimestamp: metav1.NewTime(time.Now().Add(-hace)),
		Status: corev1.PodStatus{Phase: fase},
	}
}

// Con dos copias en marcha se ve lo de las dos, y se sabe de cuál es cada línea. Una que
// aún arranca no estropea el registro de las demás.
func TestElRegistroEnVivoEsDeTodasLasCopias(t *testing.T) {
	k := conPods(t, map[string]string{"app-1-aaaaa": "uno\n", "app-1-bbbbb": strings.Repeat("x", loglines.MaxLine+9) + "\ndos\n"},
		pod("app-1-aaaaa", corev1.PodRunning, time.Hour), pod("app-1-bbbbb", corev1.PodRunning, time.Hour), pod("app-1-ccccc", corev1.PodPending, 0))
	var out strings.Builder
	if err := k.StreamDeploymentLogs(t.Context(), domain.Deployment{Tenant: "acme"}, "", &out); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"[aaaaa] uno\n", "[bbbbb] dos\n"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("falta %q", s)
		}
	}
	k = conPods(t, map[string]string{"sola-x": "uno\n"}, pod("sola-x", corev1.PodRunning, 0))
	out.Reset()
	if err := k.StreamDeploymentLogs(t.Context(), domain.Deployment{Tenant: "acme"}, "", &out); err != nil || out.String() != "uno\n" {
		t.Errorf("con una sola no hace falta decir cuál: %q, %v", out.String(), err)
	}
	k = conPods(t, nil, pod("app-1-ccccc", corev1.PodPending, 0))
	if err := k.StreamDeploymentLogs(t.Context(), domain.Deployment{Tenant: "acme"}, "", &out); err == nil {
		t.Error("sin ningún registro que enseñar hay que decirlo")
	}
}

// Lo que se guarda para buscar es de todas las copias, por hora, y el tope no deja huecos:
// lo que se corta es lo último, que es lo que leerá la pasada siguiente.
func TestSeGuardaElRegistroDeTodasLasCopias(t *testing.T) {
	hora := func(s int) string { return "2026-12-24T10:00:0" + string(rune('0'+s)) + ".5Z " }
	logs := map[string]string{
		"a": hora(1) + "a1\n" + hora(3) + "a3\n" + hora(5) + "a5\n",
		"b": hora(2) + "b2\n" + hora(4) + "b4\n" + hora(6) + "b6\n",
	}
	k := conPods(t, logs, pod("a", corev1.PodRunning, time.Hour), pod("b", corev1.PodRunning, 0), pod("c", corev1.PodPending, 0))
	desde := time.Date(2026, 12, 24, 10, 0, 1, 500_000_000, time.UTC)
	for tope, quiero := range map[int][]string{100: {"b2", "a3", "b4", "a5", "b6"}, 3: {"b2", "a3", "b4"}} {
		got, err := k.CollectDeploymentLogs(t.Context(), "acme", uuid.New(), desde, tope)
		if err != nil {
			t.Fatal(err)
		}
		txt := make([]string, 0, len(got))
		for _, l := range got {
			txt = append(txt, l.Text)
		}
		if !slices.Equal(txt, quiero) {
			t.Errorf("tope %d: %v; se esperaba %v", tope, txt, quiero)
		}
	}
}

// Sin ninguna en marcha se lee la última que hubo, que es la que dice por qué se paró.
func TestSinCopiasEnMarchaSeLeeLaUltima(t *testing.T) {
	k := conPods(t, map[string]string{"vieja": "x\n", "nueva": "panic: sin DATABASE_URL\n"},
		pod("vieja", corev1.PodFailed, time.Hour), pod("nueva", corev1.PodFailed, time.Minute))
	var out strings.Builder
	if err := k.StreamDeploymentLogs(t.Context(), domain.Deployment{Tenant: "acme"}, "", &out); err != nil || out.String() != "panic: sin DATABASE_URL\n" {
		t.Errorf("%q, %v", out.String(), err)
	}
}

// La terminal se abre en una copia en marcha: en una que arranca no hay dónde.
func TestLaTerminalSeAbreEnUnaCopiaEnMarcha(t *testing.T) {
	k := conPods(t, nil, pod("arranca", corev1.PodPending, 0), pod("sirve", corev1.PodRunning, time.Hour))
	if got, err := k.findPod(t.Context(), "tenant-acme", "d"); err != nil || got != "sirve" {
		t.Errorf("se abriría en %q, %v", got, err)
	}
	k = conPods(t, nil, pod("arranca", corev1.PodPending, 0))
	if got, err := k.findPod(t.Context(), "tenant-acme", "d"); err == nil {
		t.Errorf("sin ninguna en marcha se abriría en %q", got)
	}
}
