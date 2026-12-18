// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// objetosAnotados es el bucket de la plataforma en memoria: apunta lo que se borra.
type objetosAnotados struct{ tenants, prefijos, claves []string }

func (o *objetosAnotados) BorrarTenant(_ context.Context, t tenancy.Tenant) (int, error) {
	o.tenants = append(o.tenants, t.Slug)
	return 0, nil
}

func (o *objetosAnotados) BorrarPrefijo(_ context.Context, p string) (int, error) {
	o.prefijos = append(o.prefijos, p)
	return 0, nil
}

func (o *objetosAnotados) BorrarClave(_ context.Context, k string) error {
	o.claves = append(o.claves, k)
	return nil
}

type cacheAnotada struct {
	retirados []string
	falla     error
}

func (c *cacheAnotada) Retirar(_ context.Context, tenant string) error {
	c.retirados = append(c.retirados, tenant)
	return c.falla
}

func namespaceDeTenant(tenant string) *corev1.Namespace {
	return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "tenant-" + tenant, Labels: map[string]string{
		"app.kubernetes.io/part-of": "sytue-one", "sytue.eu/namespace-kind": "tenant", "sytue.eu/tenant": tenant,
	}}}
}

// Al purgar un tenant se borra SU namespace, se espera a que desaparezca y se retira
// su caché; un fallo de la caché vuelve (para reintentar) sin dejar el namespace a
// medias. Los demás namespaces no se tocan, y uno que lleva el nombre pero no es de
// Cloud tampoco: eso es un error, no un borrado. Visto en rojo sin la comprobación de
// propiedad (borraba el `tenant-ajeno` sin etiquetas).
func TestLaPurgaBorraElNamespaceDelTenantYSoloEse(t *testing.T) {
	p, cs := newTestPlatform()
	ctx := context.Background()
	ajeno := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "tenant-ajeno"}}
	for _, ns := range []*corev1.Namespace{
		namespaceDeTenant("acme"), namespaceDeTenant("otra"), ajeno,
		{ObjectMeta: metav1.ObjectMeta{Name: "kube-system"}},
	} {
		if _, err := cs.CoreV1().Namespaces().Create(ctx, ns, metav1.CreateOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	cache := &cacheAnotada{falla: errors.New("proyecto ocupado")}
	obj := &objetosAnotados{}
	a := AlmacenDePurga{Objetos: obj, Namespaces: p, Cache: cache, Cada: time.Millisecond}

	if _, err := a.BorrarTenant(ctx, tenancy.Tenant{Slug: "acme"}); err == nil {
		t.Fatal("el fallo de la caché no volvió: la orden se cerraría sin borrarla")
	}
	quedan, _ := cs.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	nombres := make([]string, 0, len(quedan.Items))
	for _, ns := range quedan.Items {
		nombres = append(nombres, ns.Name)
	}
	slices.Sort(nombres)
	if !slices.Equal(nombres, []string{"kube-system", "tenant-ajeno", "tenant-otra"}) {
		t.Fatalf("namespaces tras la purga de acme: %v", nombres)
	}
	if !slices.Equal(cache.retirados, []string{"acme"}) || !slices.Equal(obj.tenants, []string{"acme"}) {
		t.Fatalf("caché retirada %v, objetos %v", cache.retirados, obj.tenants)
	}

	// Repetir con la caché ya bien: el namespace ya no está y no es un error.
	cache.falla = nil
	if _, err := a.BorrarTenant(ctx, tenancy.Tenant{Slug: "acme"}); err != nil {
		t.Fatalf("repetir la purga: %v", err)
	}

	// Un namespace con el nombre de un tenant que no creó Cloud no se borra.
	if _, err := a.BorrarTenant(ctx, tenancy.Tenant{Slug: "ajeno"}); err == nil {
		t.Fatal("se aceptó un tenant-* que no es de Cloud")
	}
	if _, err := cs.CoreV1().Namespaces().Get(ctx, "tenant-ajeno", metav1.GetOptions{}); err != nil {
		t.Fatalf("el namespace ajeno desapareció: %v", err)
	}
}

// Las claves de la orden: un bucket de servicio va a su borrador; un log de build, al
// bucket de la plataforma. Lo que no es ni lo uno ni lo otro —el bucket de la propia
// plataforma, una copia de otro tenant, un `..`— no se toca y vuelve como error.
// Visto en rojo sin la comprobación del nombre del bucket.
func TestLasClavesDeLaPurgaSoloBorranLoSuyo(t *testing.T) {
	ctx := context.Background()
	buckets := &fakeBucketProv{}
	obj := &objetosAnotados{}
	a := AlmacenDePurga{Objetos: obj, Buckets: buckets}
	const bucket = "sytue-app-0123456789abcdef0123456789abcdef"
	if err := a.BorrarClave(ctx, "bucket:"+bucket); err != nil || buckets.deleted != bucket {
		t.Fatalf("bucket del servicio: err=%v borrado=%q", err, buckets.deleted)
	}
	if err := a.BorrarClave(ctx, "build-logs/b1.log"); err != nil || !slices.Equal(obj.claves, []string{"build-logs/b1.log"}) {
		t.Fatalf("log de build: err=%v claves=%v", err, obj.claves)
	}
	buckets.deleted = ""
	for _, mala := range []string{"bucket:sytue-prod-build-cache", "backups/otra/x.sql.gz", "build-logs/../backups/otra/x", "tenants/otra/y"} {
		if err := a.BorrarClave(ctx, mala); err == nil {
			t.Errorf("la clave %q se aceptó", mala)
		}
	}
	if buckets.deleted != "" || len(obj.claves) != 1 {
		t.Fatalf("se borró algo que no era suyo: bucket=%q claves=%v", buckets.deleted, obj.claves)
	}
	// Sin S3 de clientes no se creó ningún bucket: nada que borrar.
	if err := (AlmacenDePurga{}).BorrarClave(ctx, "bucket:"+bucket); err != nil {
		t.Fatalf("sin buckets por servicio: %v", err)
	}
	if got := PrefijosDePurga("acme"); !slices.Equal(got, []string{"backups/acme/"}) {
		t.Fatalf("prefijos = %v", got)
	}
}
