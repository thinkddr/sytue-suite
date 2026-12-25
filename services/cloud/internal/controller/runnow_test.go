// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

func cronServicio() domain.ManagedService {
	return domain.ManagedService{
		ID: uuid.New(), Tenant: "acme", Kind: domain.ServiceCron,
		Config: map[string]string{"schedule": "0 3 * * *", "image": "img:1"},
	}
}

// La ejecución manual tiene que correr EXACTAMENTE lo que corre la automática:
// si se recompusiera el pod a mano, probar la tarea dejaría de probar nada.
func TestRunServiceNowClonaLaPlantillaDelCron(t *testing.T) {
	t.Parallel()
	svc := cronServicio()
	name := svcResourceName(svc)
	cron := &batchv1.CronJob{
		Name: name + "-cron", Namespace: "tenant-acme",
		Spec: batchv1.CronJobSpec{
			JobTemplate: batchv1.JobTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"sytue.eu/service-id": svc.ID.String()}},
				Spec: batchv1.JobSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
					Containers: []corev1.Container{{Name: "task", Image: "img:1"}},
				}}},
			},
		},
	}
	cs := fake.NewSimpleClientset(cron)
	p := &KubeProvisioner{cs: cs}

	if err := p.RunServiceNow(context.Background(), svc); err != nil {
		t.Fatalf("RunServiceNow: %v", err)
	}
	jobs, err := cs.BatchV1().Jobs("tenant-acme").List(context.Background(), metav1.ListOptions{})
	if err != nil {
		t.Fatalf("listar jobs: %v", err)
	}
	if len(jobs.Items) != 1 {
		t.Fatalf("jobs creados = %d, quiero 1", len(jobs.Items))
	}
	j := jobs.Items[0]
	if !strings.HasPrefix(j.Name, name+"-run-") {
		t.Errorf("nombre = %q; el sufijo con la hora es lo que lo hace único y legible", j.Name)
	}
	if img := j.Spec.Template.Spec.Containers[0].Image; img != "img:1" {
		t.Errorf("imagen = %q, quiero la de la plantilla del cron", img)
	}
	// La etiqueta del servicio es por donde el visor encuentra el registro de esta
	// ejecución: sin ella, correr la tarea a mano no se puede ni mirar.
	if j.Labels["sytue.eu/service-id"] != svc.ID.String() {
		t.Error("el Job manual no hereda la etiqueta del servicio")
	}
}

// «Ejecutar otra vez» un job corre lo que tiene configurado AHORA. Clonar el Job del
// alta fallaba de dos formas: editar la tarea no cambiaba nada, y pasadas 24 h de
// terminar —cuando Kubernetes lo recoge— decía que no existía.
func TestRunServiceNowCorreLaTareaComoEstaConfigurada(t *testing.T) {
	t.Parallel()
	svc := cronServicio()
	svc.Kind = domain.ServiceJob
	svc.Config = map[string]string{"image": "img:1", "command": "node viejo.js"}
	cs := fake.NewSimpleClientset()
	p := newKubeProvisionerFor(cs, testCfg(), nil, nil)
	ctx := context.Background()
	if _, err := p.Provision(ctx, svc); err != nil {
		t.Fatalf("Provision: %v", err)
	}
	jobs := cs.BatchV1().Jobs("tenant-acme")

	svc.Config = map[string]string{"image": "img:2", "command": "node nuevo.js", "parallelism": "3"}
	if err := jobs.Delete(ctx, svcResourceName(svc)+"-job", metav1.DeleteOptions{}); err != nil {
		t.Fatalf("recoger el Job terminado: %v", err)
	}
	if err := p.RunServiceNow(ctx, svc); err != nil {
		t.Fatalf("RunServiceNow: %v", err)
	}
	lista, _ := jobs.List(ctx, metav1.ListOptions{})
	if len(lista.Items) != 1 || !strings.Contains(lista.Items[0].Name, "-run-") {
		t.Fatalf("Jobs = %d; se esperaba solo la ejecución manual", len(lista.Items))
	}
	j := lista.Items[0]
	c := j.Spec.Template.Spec.Containers[0]
	if c.Image != "img:2" || c.Command[len(c.Command)-1] != "node nuevo.js" || *j.Spec.Parallelism != 3 {
		t.Errorf("corrió %q %v; se esperaba lo editado", c.Image, c.Command)
	}
	if j.Labels["sytue.eu/service-id"] != svc.ID.String() || j.Spec.Template.Labels["sytue.eu/service-id"] != svc.ID.String() {
		t.Error("sin la etiqueta del servicio, el visor no encuentra su registro")
	}
}

// Un Postgres o un bucket no son tareas: no hay nada que «ejecutar», y la
// respuesta tiene que decirlo en vez de crear un Job vacío.
func TestRunServiceNowRechazaLoQueNoEsTarea(t *testing.T) {
	t.Parallel()
	svc := cronServicio()
	svc.Kind = domain.ServicePostgres
	p := &KubeProvisioner{cs: fake.NewSimpleClientset()}
	if err := p.RunServiceNow(context.Background(), svc); err == nil {
		t.Fatal("un servicio que no es tarea debe rechazarse")
	}
}
