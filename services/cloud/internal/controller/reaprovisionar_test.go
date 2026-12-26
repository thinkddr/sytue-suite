// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"testing"

	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// clienteConData es el clientset falso con lo que hace el API server de verdad y el
// falso no: pasar StringData a Data al guardar un Secret.
func clienteConData() *fake.Clientset {
	cs := fake.NewSimpleClientset()
	pasar := func(o runtime.Object) {
		if sec, ok := o.(*corev1.Secret); ok && len(sec.StringData) > 0 {
			data := maps.Clone(sec.Data)
			if data == nil {
				data = map[string][]byte{}
			}
			for k, v := range sec.StringData {
				data[k] = []byte(v)
			}
			sec.Data, sec.StringData = data, nil
		}
	}
	cs.PrependReactor("create", "secrets", func(a ktesting.Action) (bool, runtime.Object, error) {
		pasar(a.(ktesting.CreateAction).GetObject())
		return false, nil, nil
	})
	cs.PrependReactor("update", "secrets", func(a ktesting.Action) (bool, runtime.Object, error) {
		pasar(a.(ktesting.UpdateAction).GetObject())
		return false, nil, nil
	})
	return cs
}

// Cambiar el nombre o el horario de copia de una base devuelve el servicio a la cola,
// y Provision vuelve a pasar por una base VIVA: el volumen ya tiene fijadas las
// contraseñas de sus roles. Si aquí salen otras, la app, PostgREST y las copias se
// quedan fuera para siempre.
func TestReaprovisionarPostgresNoCambiaSusContraseñas(t *testing.T) {
	cs := clienteConData()
	p := newKubeProvisionerFor(cs, testCfg(), nil, nil)
	ctx := context.Background()
	svc := domain.ManagedService{
		ID: uuid.New(), Tenant: "acme", ProjectID: uuid.New(), Kind: domain.ServicePostgres,
	}
	antes, err := p.Provision(ctx, svc)
	if err != nil {
		t.Fatalf("primera pasada: %v", err)
	}
	secreto := func() map[string][]byte {
		sec, gerr := cs.CoreV1().Secrets("tenant-acme").Get(ctx, svcResourceName(svc)+"-creds", metav1.GetOptions{})
		if gerr != nil {
			t.Fatalf("leer el Secret: %v", gerr)
		}
		return maps.Clone(sec.Data)
	}
	original := secreto()

	svc.HasCredentials = true
	svc.Config = map[string]string{"backup_schedule": "0 5 * * *"}
	despues, err := p.Provision(ctx, svc)
	if err != nil {
		t.Fatalf("segunda pasada: %v", err)
	}
	ahora := secreto()
	for _, k := range []string{"POSTGRES_PASSWORD", authPasswordKey, "PGRST_JWT_SECRET", restDSNKey} {
		if len(original[k]) == 0 || !bytes.Equal(original[k], ahora[k]) {
			t.Errorf("%s cambió al reaprovisionar (o estaba vacía)", k)
		}
	}
	var a, b map[string]string
	if json.Unmarshal(antes.Credentials, &a) != nil || json.Unmarshal(despues.Credentials, &b) != nil {
		t.Fatal("credenciales ilegibles")
	}
	if !maps.Equal(a, b) {
		t.Error("las credenciales entregadas a la app no son las mismas tras reaprovisionar")
	}
}

// El script de roles solo corre al estrenar el volumen. Volver a pasar por una base de
// una versión anterior no puede darla por puesta al día: la reparación la saltaría.
func TestReaprovisionarNoDaPorPuestosLosRolesNuevos(t *testing.T) {
	cs := clienteConData()
	p := newKubeProvisionerFor(cs, testCfg(), nil, nil)
	svc := domain.ManagedService{
		ID: uuid.New(), Tenant: "acme", ProjectID: uuid.New(), Kind: domain.ServicePostgres,
	}
	secreto := func() *corev1.Secret {
		sec, err := cs.CoreV1().Secrets("tenant-acme").Get(t.Context(), svcResourceName(svc)+"-creds", metav1.GetOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return sec
	}
	provisionar := func() {
		if _, err := p.Provision(t.Context(), svc); err != nil {
			t.Fatal(err)
		}
	}
	provisionar()
	sec := secreto()
	if got := sec.Annotations[pgRolesAnnotation]; got != pgRolesVersion {
		t.Errorf("una base nueva nace con la marca %q", got)
	}
	sec.Annotations[pgRolesAnnotation] = "v1"
	if _, err := cs.CoreV1().Secrets("tenant-acme").Update(t.Context(), sec, metav1.UpdateOptions{}); err != nil {
		t.Fatal(err)
	}
	provisionar()
	if got := secreto().Annotations[pgRolesAnnotation]; got != "v1" {
		t.Errorf("la base con roles v1 quedó marcada %q sin que nadie los pusiera", got)
	}
}

// Un tropiezo de la API al leer el Secret no es «no hay Secret»: seguir adelante
// generaría contraseñas nuevas sobre una base que ya tiene las suyas.
func TestSinPoderLeerElSecretNoSeInventanContraseñas(t *testing.T) {
	cs := clienteConData()
	p := newKubeProvisionerFor(cs, testCfg(), nil, nil)
	svc := domain.ManagedService{
		ID: uuid.New(), Tenant: "acme", ProjectID: uuid.New(), Kind: domain.ServicePostgres,
	}
	caida := errors.New("etcd: tiempo agotado")
	leidos := 0 // solo falla la primera lectura: el tropiezo es pasajero
	cs.PrependReactor("get", "secrets", func(ktesting.Action) (bool, runtime.Object, error) {
		leidos++
		return leidos == 1, nil, caida
	})
	if _, err := p.Provision(context.Background(), svc); !errors.Is(err, caida) {
		t.Fatalf("err = %v; se esperaba el fallo de la API", err)
	}
	for _, a := range cs.Actions() {
		if (a.GetVerb() == "create" || a.GetVerb() == "update") && a.GetResource().Resource == "secrets" {
			t.Error("se escribió un Secret sin haber podido leer el anterior")
		}
	}
}

// Acuñar la clave de un bucket ROTA la que había, y el client_secret de Sytue ID es
// otro en cada pasada: la app desplegada sigue con el anterior.
func TestReaprovisionarNoAcuñaOtrasCredenciales(t *testing.T) {
	storage := &fakeBucketProv{}
	p := newKubeProvisionerFor(fake.NewSimpleClientset(), testCfg(), storage, nil)
	for _, kind := range []domain.ServiceKind{domain.ServiceStorage, domain.ServiceAuth} {
		svc := domain.ManagedService{ID: uuid.New(), Tenant: "acme", ProjectID: uuid.New(), Kind: kind}
		primera, err := p.Provision(context.Background(), svc)
		if err != nil || len(primera.Credentials) == 0 {
			t.Fatalf("%s: primera pasada: err=%v credenciales=%d", kind, err, len(primera.Credentials))
		}
		storage.created = ""
		svc.HasCredentials = true
		segunda, err := p.Provision(context.Background(), svc)
		if err != nil {
			t.Fatalf("%s: segunda pasada: %v", kind, err)
		}
		if segunda.Credentials != nil || storage.created != "" {
			t.Errorf("%s: se acuñaron credenciales nuevas al reaprovisionar", kind)
		}
		if !maps.Equal(primera.Config, segunda.Config) {
			t.Errorf("%s: la configuración pública cambió: %v → %v", kind, primera.Config, segunda.Config)
		}
	}
}

// Apagar public_rest tiene que quitar de Internet la base, no solo dejar de publicarla.
func TestApagarPublicRESTRetiraElIngress(t *testing.T) {
	cs := clienteConData()
	p := newKubeProvisionerFor(cs, testCfg(), nil, nil)
	ctx := context.Background()
	svc := domain.ManagedService{
		ID: uuid.New(), Tenant: "acme", ProjectID: uuid.New(), Kind: domain.ServicePostgres,
		Config: map[string]string{"public_rest": "true"},
	}
	ing := cs.NetworkingV1().Ingresses("tenant-acme")
	if _, err := p.Provision(ctx, svc); err != nil {
		t.Fatalf("Provision: %v", err)
	}
	if _, err := ing.Get(ctx, svcResourceName(svc)+"-postgrest", metav1.GetOptions{}); err != nil {
		t.Fatalf("con public_rest debe haber Ingress: %v", err)
	}
	svc.Config = map[string]string{"public_rest": "false"}
	if _, err := p.Provision(ctx, svc); err != nil {
		t.Fatalf("Provision sin public_rest: %v", err)
	}
	if _, err := ing.Get(ctx, svcResourceName(svc)+"-postgrest", metav1.GetOptions{}); !apierrors.IsNotFound(err) {
		t.Errorf("la base sigue publicada tras apagar public_rest (err=%v)", err)
	}
}

// El host público de una app del catálogo sale del proyecto y de la app, no de su
// configuración: con el `web_host` de otra organización ahí dentro, el Ingress se
// publicaba en la dirección de ella.
func TestLaAppNoSePublicaEnElHostDeOtro(t *testing.T) {
	app := appDePrueba()
	svc := domain.ManagedService{ProjectID: uuid.New(), Config: map[string]string{"web_host": "tienda-de-otro.apps.sytue.eu"}}
	if h := appWebHost(app, svc, "apps.sytue.eu"); h != "" {
		t.Errorf("sin web se publica en %q", h)
	}
	app.WebPort = 7700
	if h := appWebHost(app, svc, "apps.sytue.eu"); h != domain.HostnameDeApp(svc.ProjectID, app.ID, "apps.sytue.eu") {
		t.Errorf("publicada en %q", h)
	}
	svc.Config["web_host"] = ""
	if h := appWebHost(app, svc, "apps.sytue.eu"); h != "" {
		t.Errorf("una app creada antes de que fuera publicable no se publica sola: %q", h)
	}
}
