// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

func version(id string, port int) AppSpec {
	return AppSpec{
		Tenant: "acme", Namespace: "tenant-acme", ProjectSlug: "tienda", ProjectID: "p1", DeploymentID: id,
		Target: domain.TargetProduction, Image: "rg/tienda@sha256:abc", Replicas: 2, AutoscaleMax: 10, Port: port,
		Hostnames: []string{"tienda.apps.sytue.eu"},
	}
}

// plataformaConEstado es una plataforma cuyo clúster, como el de verdad, no deja que una
// escritura corriente toque el `status`: el clientset falso lo pisa con lo que se le mande.
func plataformaConEstado() (*KubePlatform, *fake.Clientset) {
	p, cs := newTestPlatform()
	cs.PrependReactor("update", "deployments", func(a k8stesting.Action) (bool, runtime.Object, error) {
		up, ok := a.(k8stesting.UpdateAction)
		if !ok || a.GetSubresource() != "" {
			return false, nil, nil
		}
		nuevo, _ := up.GetObject().(*appsv1.Deployment)
		if viejo, err := cs.Tracker().Get(a.GetResource(), a.GetNamespace(), nuevo.Name); err == nil {
			nuevo.Status = viejo.(*appsv1.Deployment).Status
		}
		return false, nil, nil
	})
	return p, cs
}

// pon escribe lo que pondría Kubernetes en el Deployment de una versión.
func pon(t *testing.T, cs *fake.Clientset, id string, cambia func(*appsv1.Deployment)) {
	t.Helper()
	api := cs.AppsV1().Deployments("tenant-acme")
	d, err := api.Get(t.Context(), "app-"+shortID(id), metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cambia(d)
	if _, err := api.UpdateStatus(t.Context(), d, metav1.UpdateOptions{}); err != nil {
		t.Fatal(err)
	}
}

func ingresses(t *testing.T, cs *fake.Clientset) []string {
	t.Helper()
	l, err := cs.NetworkingV1().Ingresses("tenant-acme").List(t.Context(), metav1.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(l.Items))
	for _, i := range l.Items {
		out = append(out, i.Name)
	}
	slices.Sort(out)
	return out
}

// La versión nueva no recibe visitas hasta que está en marcha; la primera de todas sí tiene
// su dirección desde el principio, para que el certificado se vaya pidiendo.
func TestLasVisitasNoVanAUnaVersionQueNoHaArrancado(t *testing.T) {
	p, cs := plataformaConEstado()
	const v1, v2 = "11111111-0000-0000-0000-000000000000", "22222222-0000-0000-0000-000000000000"
	aplica := func(id string) bool {
		t.Helper()
		ok, err := p.ApplyApp(t.Context(), version(id, 8080))
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if aplica(v1) || !slices.Equal(ingresses(t, cs), []string{"app-" + shortID(v1)}) {
		t.Fatalf("la primera versión: ingresses = %v", ingresses(t, cs))
	}
	pon(t, cs, v1, func(d *appsv1.Deployment) { d.Status.AvailableReplicas = 2 })
	if !aplica(v1) {
		t.Fatal("la primera versión no llega a lista")
	}
	if aplica(v2) || len(ingresses(t, cs)) != 1 {
		t.Errorf("la segunda sin arrancar ya tiene su Ingress: %v", ingresses(t, cs))
	}
	pon(t, cs, v2, func(d *appsv1.Deployment) { d.Status.AvailableReplicas = 2 })
	if !aplica(v2) || len(ingresses(t, cs)) != 2 {
		t.Errorf("la segunda en marcha: ingresses = %v", ingresses(t, cs))
	}
}

// Cambiar una variable o un dominio no devuelve a su mínimo una app que el autoescalado ha
// hecho crecer.
func TestReaplicarNoEncogeLaApp(t *testing.T) {
	p, cs := newTestPlatform()
	const id = "11111111-0000-0000-0000-000000000000"
	replicas := func(spec AppSpec) int32 {
		t.Helper()
		if _, err := p.ApplyApp(t.Context(), spec); err != nil {
			t.Fatal(err)
		}
		d, _ := cs.AppsV1().Deployments("tenant-acme").Get(t.Context(), "app-"+shortID(id), metav1.GetOptions{})
		return *d.Spec.Replicas
	}
	spec := version(id, 8080)
	if n := replicas(spec); n != 2 {
		t.Fatalf("empieza con %d", n)
	}
	for vivas, quiero := range map[int32]int32{7: 7, 40: 10, 1: 2} {
		pon(t, cs, id, func(d *appsv1.Deployment) { d.Spec.Replicas = new(vivas) })
		if n := replicas(spec); n != quiero {
			t.Errorf("con %d en marcha, reaplicar deja %d; se esperaban %d", vivas, n, quiero)
		}
	}
	spec.Paused = true
	if n := replicas(spec); n != 0 {
		t.Errorf("en pausa quedan %d", n)
	}
	spec.Paused = false
	if n := replicas(spec); n != 2 {
		t.Errorf("al reanudar, %d", n)
	}
}

// El puerto del proyecto se abre también en la red. Si no, la app sale «lista» y su
// dirección no contesta.
func TestElPuertoDelProyectoSeAbreEnLaRed(t *testing.T) {
	p, cs := newTestPlatform()
	const id = "11111111-0000-0000-0000-000000000000"
	politica := func() *networkingv1.NetworkPolicy {
		np, err := cs.NetworkingV1().NetworkPolicies("tenant-acme").Get(t.Context(), "app-"+shortID(id), metav1.GetOptions{})
		if err != nil {
			return nil
		}
		return np
	}
	if _, err := p.ApplyApp(t.Context(), version(id, 3000)); err != nil {
		t.Fatal(err)
	}
	np := politica()
	if np == nil {
		t.Fatal("nadie abre el 3000")
	}
	in := np.Spec.Ingress[0]
	if !hasPorts(in.Ports, 3000) || len(in.From) != 1 || in.From[0].NamespaceSelector == nil ||
		np.Spec.PodSelector.MatchLabels["sytue.eu/deployment"] != id {
		t.Errorf("la política abre de más o de menos: %+v", np.Spec)
	}
	if _, err := p.ApplyApp(t.Context(), version(id, 8080)); err != nil || politica() != nil {
		t.Errorf("con el puerto de siempre sobra la política (%v)", err)
	}
	if _, err := p.ApplyApp(t.Context(), version(id, 3000)); err != nil {
		t.Fatal(err)
	}
	if err := p.RetireApp(t.Context(), "tenant-acme", id); err != nil || politica() != nil {
		t.Errorf("al retirar la app se queda la política (%v)", err)
	}
}

// Si no se pudo borrar algo, se dice: quien llama marca el deployment como desmontado.
func TestRetirarDiceLoQueNoPudoBorrar(t *testing.T) {
	p, cs := newTestPlatform()
	const id = "11111111-0000-0000-0000-000000000000"
	if _, err := p.ApplyApp(t.Context(), version(id, 8080)); err != nil {
		t.Fatal(err)
	}
	falla := true
	cs.PrependReactor("delete", "ingresses", func(k8stesting.Action) (bool, runtime.Object, error) {
		return falla, nil, apierrors.NewServiceUnavailable("reiniciando")
	})
	if err := p.RetireApp(t.Context(), "tenant-acme", id); err == nil {
		t.Error("el Ingress sigue ahí y se da por retirada")
	}
	if l, _ := cs.AppsV1().Deployments("tenant-acme").List(t.Context(), metav1.ListOptions{}); len(l.Items) != 0 {
		t.Error("lo demás sí se borra")
	}
	falla = false
	if err := p.RetireApp(t.Context(), "tenant-acme", id); err != nil || len(ingresses(t, cs)) != 0 {
		t.Errorf("a la segunda: %v, %v", err, ingresses(t, cs))
	}
}

// Con el Certificate vivo, cert-manager vuelve a crear el Secret que se acaba de borrar.
func TestQuitarUnDominioDiceQueQuedaElCertificado(t *testing.T) {
	p, _ := newTestPlatform()
	falla := true
	p.dyn.(*dynfake.FakeDynamicClient).PrependReactor("delete", "certificates",
		func(k8stesting.Action) (bool, runtime.Object, error) {
			return falla, nil, apierrors.NewServiceUnavailable("reiniciando")
		})
	if err := p.RemoveDomainTLS(t.Context(), "acme", "www.acme.example"); err == nil {
		t.Error("el Certificate sigue ahí y se da por quitado")
	}
	falla = false
	if err := p.RemoveDomainTLS(t.Context(), "acme", "www.acme.example"); err != nil {
		t.Errorf("a la segunda: %v", err)
	}
}

// Una versión que no arranca acaba en error y dice por qué.
func TestUnaVersionQueNoArrancaAcabaEnError(t *testing.T) {
	const id = "11111111-0000-0000-0000-000000000000"
	atascada := func(d *appsv1.Deployment) {
		d.Status.Conditions = []appsv1.DeploymentCondition{{
			Type: appsv1.DeploymentProgressing, Status: corev1.ConditionFalse, Reason: "ProgressDeadlineExceeded", Message: "sin avance",
		}}
	}
	for _, c := range []struct {
		nombre  string
		cambia  func(*appsv1.Deployment)
		cont    corev1.ContainerStatus
		quiero  string
		sinPods bool
	}{
		{"termina sola", atascada, corev1.ContainerStatus{LastTerminationState: corev1.ContainerState{
			Terminated: &corev1.ContainerStateTerminated{ExitCode: 3},
		}}, "termina con código 3", false},
		{"sin memoria", atascada, corev1.ContainerStatus{LastTerminationState: corev1.ContainerState{
			Terminated: &corev1.ContainerStateTerminated{ExitCode: 137, Reason: "OOMKilled"},
		}}, "sin memoria", false},
		{"no contesta", atascada, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}}, "no contesta en su puerto", false},
		{"imagen que no está", atascada, corev1.ContainerStatus{State: corev1.ContainerState{
			Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "not found"},
		}}, "ImagePullBackOff: not found", false},
		{"no cabe", func(d *appsv1.Deployment) {
			atascada(d)
			d.Status.Conditions = append(d.Status.Conditions, appsv1.DeploymentCondition{
				Type: appsv1.DeploymentReplicaFailure, Status: corev1.ConditionTrue, Message: "exceeded quota",
			})
		}, corev1.ContainerStatus{}, "exceeded quota", true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			p, cs := plataformaConEstado()
			spec := version(id, 8080)
			if ok, err := p.ApplyApp(t.Context(), spec); ok || err != nil {
				t.Fatalf("recién creada: %v, %v", ok, err)
			}
			pon(t, cs, id, c.cambia)
			if !c.sinPods {
				_, err := cs.CoreV1().Pods("tenant-acme").Create(t.Context(), &corev1.Pod{
					Name: "x", Labels: map[string]string{"sytue.eu/deployment": id},
					Status: corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{c.cont}},
				}, metav1.CreateOptions{})
				if err != nil {
					t.Fatal(err)
				}
			}
			_, err := p.ApplyApp(t.Context(), spec)
			if err == nil || !strings.Contains(err.Error(), c.quiero) || !definitive(err) {
				t.Errorf("err = %v; se esperaba %q", err, c.quiero)
			}
		})
	}
}

// fallaAlAplicar es una plataforma cuyo ApplyApp devuelve siempre el mismo error.
type fallaAlAplicar struct {
	recPlatform
	err error
}

func (p *fallaAlAplicar) ApplyApp(context.Context, AppSpec) (bool, error) { return false, p.err }

func tienda() (domain.Project, domain.Deployment) {
	proj := domain.Project{ID: uuid.New(), Tenant: "acme", Slug: "tienda"}
	return proj, domain.Deployment{
		ID: uuid.New(), Tenant: "acme", ProjectID: proj.ID, Target: domain.TargetProduction, Status: domain.DeployQueued,
		URL: "https://tienda.apps.sytue.eu", ImageRef: "rg/tienda@sha256:abc",
	}
}

// Un fallo pasajero del clúster no da por fallido el despliegue de nadie; uno que repetir
// no arregla, sí.
func TestUnFalloDelClusterNoTiraElDespliegue(t *testing.T) {
	gr := schema.GroupResource{Resource: "deployments"}
	for _, c := range []struct {
		nombre string
		err    error
		quiero domain.DeployStatus
	}{
		{"otro lo tocó a la vez", apierrors.NewConflict(gr, "x", errors.New("cambió")), domain.DeployDeploying},
		{"sin API server", errors.New("dial tcp: connection refused"), domain.DeployDeploying},
		{"no cabe en el cupo", apierrors.NewForbidden(gr, "x", errors.New("exceeded quota")), domain.DeployError},
		{"variable que no vale", apierrors.NewInvalid(schema.GroupKind{Kind: "Secret"}, "x", nil), domain.DeployError},
		{"no arranca", &notStartingError{reason: "x"}, domain.DeployError},
	} {
		fs := &fakeCtrlStore{}
		proj, dep := tienda()
		newTestController(fs, &fallaAlAplicar{err: c.err}, nil).reconcileDeployment(t.Context(), dep, proj)
		if got := fs.statusSet[len(fs.statusSet)-1]; got.status != c.quiero || got.errMsg == "" {
			t.Errorf("%s: acaba en %s %q; se esperaba %s", c.nombre, got.status, got.errMsg, c.quiero)
		}
	}
}

// Si se canceló mientras tanto, no se aplica nada.
func TestUnDespliegueCanceladoNoSeAplica(t *testing.T) {
	fs := &fakeCtrlStore{statusErr: domain.ErrInvalidState}
	plat := &recPlatform{applyReady: true}
	proj, dep := tienda()
	newTestController(fs, plat, nil).reconcileDeployment(t.Context(), dep, proj)
	if len(plat.applied) != 0 || len(fs.promoted) != 0 {
		t.Errorf("aplicado %v, promocionado %v", plat.applied, fs.promoted)
	}
}

// Sin poder leer los dominios propios no se toca el enrutador.
func TestSinLeerLosDominiosNoSeQuitan(t *testing.T) {
	fs := &fakeCtrlStore{domainsErr: errors.New("sin base de datos")}
	plat := &recPlatform{applyReady: true}
	proj, dep := tienda()
	dep.Status = domain.DeployReady
	c := newTestController(fs, plat, nil)
	c.applyDesiredProduction(t.Context(), dep, proj)
	c.reconcileDeployment(t.Context(), dep, proj)
	if len(plat.applied) != 0 {
		t.Error("se ha reaplicado sin los dominios del cliente")
	}
}

type sirviendo struct {
	recPlatform
	sirve bool
}

func (p *sirviendo) AppServing(context.Context, string, string) (bool, error) { return p.sirve, nil }

// La producción sustituida sigue en pie hasta que la que manda sirve, con un tope.
func TestLaProduccionAnteriorEsperaALaNueva(t *testing.T) {
	_, actual := tienda()
	vieja := store.RetirableDeployment{
		ID: uuid.New(), Tenant: "acme", ProjectID: actual.ProjectID, Target: domain.TargetProduction,
		Status: domain.DeployRetired, UpdatedAt: time.Now().Add(-time.Minute),
	}
	desmonta := func(sirve bool, actual *domain.Deployment, v store.RetirableDeployment) bool {
		t.Helper()
		fs := &fakeCtrlStore{retirable: []store.RetirableDeployment{v}, current: actual}
		plat := &sirviendo{sirve: sirve}
		if err := newTestController(fs, plat, nil).reconcileTeardown(t.Context()); err != nil {
			t.Fatal(err)
		}
		return len(plat.retired) == 1 && len(fs.tornDown) == 1
	}
	if desmonta(false, &actual, vieja) {
		t.Error("se desmonta la que servía sin que la otra haya arrancado: el sitio se cae")
	}
	if !desmonta(true, &actual, vieja) || !desmonta(false, nil, vieja) {
		t.Error("con la nueva sirviendo, o sin ninguna, no hay que esperar")
	}
	vieja.UpdatedAt = time.Now().Add(-time.Hour)
	if !desmonta(false, &actual, vieja) {
		t.Error("pasado el tope se desmonta igual: si no caben las dos, la nueva no arrancaría nunca")
	}
}

// Volver a una versión que tarda en arrancar: se sigue mirando hasta que sirve.
func TestLaVueltaAtrasSeSigueHastaQueSirve(t *testing.T) {
	proj, dep := tienda()
	dep.Status = domain.DeployReady
	for _, sirve := range []bool{false, true} {
		fs := &fakeCtrlStore{}
		newTestController(fs, &recPlatform{applyReady: sirve}, nil).applyDesiredProduction(t.Context(), dep, proj)
		if (len(fs.touched) == 1) == sirve {
			t.Errorf("sirve=%v: renovada %d veces", sirve, len(fs.touched))
		}
	}
}

// Un paso previo que Kubernetes da por terminado sin que su pod llegara a crearse no deja el
// despliegue esperando para siempre.
func TestElPasoPrevioQueVenceCuentaComoFallido(t *testing.T) {
	job := &batchv1.Job{Status: batchv1.JobStatus{Conditions: []batchv1.JobCondition{{Type: batchv1.JobFailed, Status: corev1.ConditionTrue}}}}
	if s := releaseStateOf(job); s != ReleaseFailed {
		t.Errorf("estado = %s", s)
	}
}

// El motivo de un servicio que no se puede aprovisionar llega a quien lo pidió.
func TestElMotivoDeUnServicioAtascadoSeGuarda(t *testing.T) {
	fs := &fakeCtrlStore{pendingServices: []domain.ManagedService{{
		ID: uuid.New(), Tenant: "acme", Kind: domain.ServicePostgres, Status: domain.ServiceProvisioning,
		Config: map[string]string{"pvc_size": "grande"},
	}}}
	if err := newTestController(fs, &recPlatform{}, &panicProvisioner{}).reconcileServices(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(fs.serviceErrs) != 1 || !strings.Contains(fs.serviceErrs[0], "quantities") || strings.Contains(fs.serviceErrs[0], "\n") {
		t.Errorf("motivos = %q; uno, sin la traza", fs.serviceErrs)
	}
}
