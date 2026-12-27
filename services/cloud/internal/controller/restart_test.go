// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	k8stesting "k8s.io/client-go/testing"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// Lo que hace que el reinicio sea RODANTE es que la anotación caiga dentro del
// pod template: en `metadata` del Deployment no crearía ReplicaSet nuevo y no
// reiniciaría nada, con la orden terminando sin error igual. Es exactamente el
// fallo que un patch mal anidado produce, así que se comprueba dónde aterriza y
// que otro Deployment del mismo namespace queda intacto.
func TestRestartAppTocaElPodTemplate(t *testing.T) {
	t.Parallel()
	p, cs := newTestPlatform()
	ctx := context.Background()

	id1 := "11111111-1111-1111-1111-111111111111"
	id2 := "22222222-2222-2222-2222-222222222222"
	for _, id := range []string{id1, id2} {
		dep := &appsv1.Deployment{
			Name:      "app-" + shortID(id),
			Namespace: "tenant-acme",
			Labels:    map[string]string{"sytue.eu/deployment": id},
			Spec: appsv1.DeploymentSpec{
				Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{"sytue.eu/deployment": id},
				}},
			},
		}
		if _, err := cs.AppsV1().Deployments("tenant-acme").Create(ctx, dep, metav1.CreateOptions{}); err != nil {
			t.Fatalf("crear deployment %s: %v", id, err)
		}
	}

	if err := p.RestartApp(ctx, "tenant-acme", id1); err != nil {
		t.Fatalf("RestartApp: %v", err)
	}

	got, err := cs.AppsV1().Deployments("tenant-acme").Get(ctx, "app-"+shortID(id1), metav1.GetOptions{})
	if err != nil {
		t.Fatalf("releer deployment reiniciado: %v", err)
	}
	ts := got.Spec.Template.Annotations[restartedAtAnnotation]
	if ts == "" {
		t.Fatal("la anotación no está en el pod template: el rollout no se dispararía")
	}
	if _, err := time.Parse(time.RFC3339Nano, ts); err != nil {
		t.Errorf("marca temporal inválida %q: %v", ts, err)
	}
	if got.Annotations[restartedAtAnnotation] != "" {
		t.Error("la anotación cayó en el Deployment, no en su plantilla de pod")
	}

	// El Deployment del OTRO proyecto en el mismo namespace no se toca:
	// reiniciar de más sería tirar producción ajena.
	otro, err := cs.AppsV1().Deployments("tenant-acme").Get(ctx, "app-"+shortID(id2), metav1.GetOptions{})
	if err != nil {
		t.Fatalf("releer otro deployment: %v", err)
	}
	if otro.Spec.Template.Annotations[restartedAtAnnotation] != "" {
		t.Error("se reinició otro deployment del mismo namespace")
	}
}

// Si el Deployment ya se retiró mientras la orden viajaba por el outbox, no es
// un fallo transitorio: reintentar no lo va a devolver.
func TestRestartAppSinDeploymentEsNoOp(t *testing.T) {
	t.Parallel()
	p, _ := newTestPlatform()
	if err := p.RestartApp(context.Background(), "tenant-acme", uuid.NewString()); err != nil {
		t.Fatalf("RestartApp sin Deployment: %v", err)
	}
}

func TestRestartAppIDVacioRechaza(t *testing.T) {
	t.Parallel()
	p, _ := newTestPlatform()
	if err := p.RestartApp(context.Background(), "tenant-acme", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("RestartApp con id vacío = %v, quiero ErrInvalidInput", err)
	}
}

// Un fallo del API server al parchear debe propagarse para que el dispatcher del
// outbox reintente la orden.
func TestRestartAppPropagaErrorDelCluster(t *testing.T) {
	t.Parallel()
	p, cs := newTestPlatform()
	boom := errors.New("api server unavailable")
	cs.PrependReactor("patch", "deployments", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, boom
	})
	if err := p.RestartApp(context.Background(), "tenant-acme", uuid.NewString()); !errors.Is(err, boom) {
		t.Fatalf("RestartApp = %v, quiero error envuelto %v", err, boom)
	}
}

// Una reconciliación posterior de la app (p. ej. cambio de dominio o variable) no
// debe borrar `sytue.eu/restarted-at` del pod template, porque quitarla dispararía
// un segundo reinicio rodante innecesario.
func TestApplyAppConservaAnotacionDeReinicio(t *testing.T) {
	t.Parallel()
	p, cs := newTestPlatform()
	ctx := context.Background()
	depID := uuid.NewString()
	spec := AppSpec{
		Tenant:       "acme",
		Namespace:    "tenant-acme",
		ProjectSlug:  "web",
		ProjectID:    uuid.NewString(),
		DeploymentID: depID,
		Target:       domain.TargetProduction,
		Image:        "rg.fr-par.scw.cloud/sytue/web:v1",
		Replicas:     1,
		Port:         8080,
		Hostnames:    []string{"web.apps.sytue.eu"},
	}

	if _, err := p.ApplyApp(ctx, spec); err != nil {
		t.Fatalf("ApplyApp inicial: %v", err)
	}
	if err := p.RestartApp(ctx, spec.Namespace, depID); err != nil {
		t.Fatalf("RestartApp: %v", err)
	}
	name := appResourceName(spec)
	afterRestart, err := cs.AppsV1().Deployments(spec.Namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("Get tras RestartApp: %v", err)
	}
	ts := afterRestart.Spec.Template.Annotations[restartedAtAnnotation]
	if ts == "" {
		t.Fatal("falta anotación tras RestartApp")
	}

	if _, err := p.ApplyApp(ctx, spec); err != nil {
		t.Fatalf("ApplyApp posterior: %v", err)
	}
	afterReapply, err := cs.AppsV1().Deployments(spec.Namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("Get tras reaplicar: %v", err)
	}
	if got := afterReapply.Spec.Template.Annotations[restartedAtAnnotation]; got != ts {
		t.Fatalf("ApplyApp alteró %s: got %q, quiero %q", restartedAtAnnotation, got, ts)
	}
}
