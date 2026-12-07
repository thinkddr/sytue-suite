// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"git.sytue.eu/sytue/one/platform/pkg/purgatenant"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/cloud/internal/buildcache"
	"git.sytue.eu/sytue/one/services/cloud/internal/config"
)

// LO QUE CLOUD TIENE FUERA DE SU BASE, AL PURGAR UN TENANT (ADR 0054, enmienda del
// 2026-12-04).
//
// Sytue ID borra las filas y deja la orden en la cola de la base de Cloud
// (platform/pkg/purgatenant). Este almacén es lo que el trabajador del controlador
// usa para cumplirla, porque el controlador es quien tiene las credenciales del
// clúster, del Object Storage y de Scaleway:
//
//   - el namespace `tenant-<slug>`, y con él las apps, sus Postgres con sus
//     volúmenes, sus secretos, sus certificados y sus tareas;
//   - la caché de builds del tenant en Scaleway (buildcache.Provisioner.Retirar);
//   - los objetos de la plataforma: los logs de build que anotó el gancho de la base
//     (mig. 0051) y las copias de sus Postgres (`backups/<slug>/`, PrefijosDePurga);
//   - el bucket de cada servicio de almacenamiento, con su credencial IAM, que el
//     gancho anota como `bucket:<nombre>`.
//
// Las imágenes del registry no pasan por aquí: el gancho deja cada slug retenido y
// reconcilePurge las borra como las de un proyecto borrado.

// prefijoBucket marca, en las claves de la orden, el bucket de un servicio de
// almacenamiento (el gancho de la mig. 0051).
const prefijoBucket = "bucket:"

// reBucketDeServicio es el único nombre de bucket que la purga borra:
// storageBucketName. Una clave con otro nombre —el bucket de la plataforma, el de
// otro servicio— no se toca, aunque esté en la orden.
var reBucketDeServicio = regexp.MustCompile(`^sytue-app-[0-9a-f]{32}$`)

// prefijoLogsDeBuild es de donde cuelgan los logs de build (builder.S3LogSink): las
// claves sueltas de la orden solo pueden ser de ahí.
const prefijoLogsDeBuild = "build-logs/"

// borradorDeNamespaces borra el namespace de un tenant (*KubePlatform).
type borradorDeNamespaces interface {
	BorrarNamespaceDeTenant(ctx context.Context, tenant string) (borrado bool, err error)
}

// retiradorDeCache retira la caché de builds de un tenant (*buildcache.Provisioner).
type retiradorDeCache interface {
	Retirar(ctx context.Context, tenant string) error
}

// AlmacenDePurga es el purgatenant.Almacen de Cloud. Cada pieza puede faltar
// (nil) cuando el despliegue no la tiene: sin clúster (modo stub) no hay namespaces,
// sin IAM de Scaleway no hay caché por registry ni buckets por servicio, y entonces
// tampoco se crearon.
type AlmacenDePurga struct {
	Objetos    purgatenant.Almacen
	Namespaces borradorDeNamespaces
	Buckets    BucketProvisioner
	Cache      retiradorDeCache
	// Espera es cuánto se espera a que el namespace termine de borrarse, mirando cada
	// Cada; cero = dos minutos cada cinco segundos. Si no ha terminado, la orden
	// vuelve con error y el trabajador la reintenta.
	Espera, Cada time.Duration
}

var _ purgatenant.Almacen = AlmacenDePurga{}

// PrefijosDePurga son los prefijos del tenant en el bucket de la plataforma que no
// cuelgan de `tenants/<slug>/`: las copias de sus Postgres (ensurePostgresBackup).
func PrefijosDePurga(slug string) []string {
	return []string{"backups/" + slug + "/"}
}

// NewAlmacenDePurga junta las piezas del despliegue. kp nil es el modo stub.
func NewAlmacenDePurga(cfg config.Config, kp *KubePlatform, buckets BucketProvisioner, objetos purgatenant.Almacen) AlmacenDePurga {
	a := AlmacenDePurga{Objetos: objetos}
	if kp == nil {
		return a
	}
	a.Namespaces, a.Buckets = kp, buckets
	// La caché solo existe si se pudo acuñar (builder.ProvisionerDeCache, con las mismas
	// condiciones): IAM de Scaleway y un registry de Scaleway del que sacar la región.
	if region := buildcache.RegionDeRegistry(cfg.RegistryURL); cfg.SCWSecretKey != "" && cfg.SCWOrgID != "" && region != "" {
		a.Cache = buildcache.NewProvisioner(
			buildcache.NewScaleway(cfg.SCWAPIURL, region, cfg.SCWSecretKey, cfg.SCWOrgID),
			buildcache.NewSecretosKube(kp.cs, cfg.BuildNamespace), buildcache.HostDeRegistry(cfg.RegistryURL))
	}
	return a
}

func (a AlmacenDePurga) objetos() purgatenant.Almacen {
	if a.Objetos == nil {
		return purgatenant.SinAlmacen{}
	}
	return a.Objetos
}

// BorrarTenant implementa purgatenant.Almacen: el namespace, la caché y lo que el
// tenant tenga bajo `tenants/<slug>/`. Sigue con lo demás aunque una pieza falle,
// y devuelve los errores juntos: la orden se reintenta entera, y lo hecho no falla
// al repetirse.
func (a AlmacenDePurga) BorrarTenant(ctx context.Context, t tenancy.Tenant) (int, error) {
	var errs []error
	if a.Namespaces != nil {
		errs = append(errs, a.borrarNamespace(ctx, t.Slug))
	}
	if a.Cache != nil {
		errs = append(errs, a.Cache.Retirar(ctx, t.Slug))
	}
	n, err := a.objetos().BorrarTenant(ctx, t)
	return n, errors.Join(append(errs, err)...)
}

// borrarNamespace pide el borrado y espera a que termine: Kubernetes borra lo de
// dentro en segundo plano, y hasta que no acaba siguen ahí los volúmenes y los
// secretos.
func (a AlmacenDePurga) borrarNamespace(ctx context.Context, slug string) error {
	espera, cada := a.Espera, a.Cada
	if espera <= 0 {
		espera = 2 * time.Minute
	}
	if cada <= 0 {
		cada = 5 * time.Second
	}
	limite := time.Now().Add(espera)
	for {
		borrado, err := a.Namespaces.BorrarNamespaceDeTenant(ctx, slug)
		if err != nil || borrado {
			return err
		}
		if time.Now().After(limite) {
			return fmt.Errorf("controller: el namespace tenant-%s sigue borrándose; se reintenta", slug)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(cada):
		}
	}
}

// BorrarPrefijo implementa purgatenant.Almacen sobre el bucket de la plataforma.
func (a AlmacenDePurga) BorrarPrefijo(ctx context.Context, prefijo string) (int, error) {
	return a.objetos().BorrarPrefijo(ctx, prefijo)
}

// BorrarClave implementa purgatenant.Almacen: un bucket de servicio, o un log de
// build del bucket de la plataforma. Cualquier otra clave es un error, y no se
// toca: lo que borra la purga lo decide este código, no lo que diga una fila.
func (a AlmacenDePurga) BorrarClave(ctx context.Context, clave string) error {
	if bucket, ok := strings.CutPrefix(clave, prefijoBucket); ok {
		if !reBucketDeServicio.MatchString(bucket) {
			return fmt.Errorf("controller: la purga no borra el bucket %q: no es el de un servicio", bucket)
		}
		if a.Buckets == nil {
			// Sin S3 de clientes no se creó ninguno.
			return nil
		}
		return a.Buckets.DeleteBucket(ctx, bucket, "")
	}
	if !strings.HasPrefix(clave, prefijoLogsDeBuild) || strings.Contains(clave, "..") {
		return fmt.Errorf("controller: la purga no borra %q: no es un log de build", clave)
	}
	return a.objetos().BorrarClave(ctx, clave)
}

// BorrarNamespaceDeTenant borra `tenant-<slug>` al purgar la organización y dice si
// ya no existe. Solo uno que sea de ESE tenant y que haya creado Cloud
// (ownedTenantNamespace): el permiso de borrar namespaces es de clúster, y esta es
// la primera cerradura; la segunda, la ValidatingAdmissionPolicy del chart, que no
// deja a esta cuenta borrar ningún namespace que no sea un `tenant-*` de tenant.
func (p *KubePlatform) BorrarNamespaceDeTenant(ctx context.Context, tenant string) (bool, error) {
	t, err := tenancy.New(tenant)
	if err != nil {
		return false, fmt.Errorf("controller: namespace de tenant: %w", err)
	}
	if validateTenantNamespace(t.Namespace(), tenant) != nil {
		// Un slug demasiado largo para un nombre de namespace nunca tuvo uno.
		return true, nil //nolint:nilerr // sin nombre válido no hay namespace que borrar: hecho
	}
	ns, err := p.cs.CoreV1().Namespaces().Get(ctx, t.Namespace(), metav1.GetOptions{})
	switch {
	case apierrors.IsNotFound(err):
		return true, nil
	case err != nil:
		return false, fmt.Errorf("controller: consultar namespace %s: %w", t.Namespace(), err)
	case ns.DeletionTimestamp != nil:
		return false, nil
	}
	if err := ownedTenantNamespace(ns, tenant); err != nil {
		return false, err
	}
	uid := ns.UID
	err = p.cs.CoreV1().Namespaces().Delete(ctx, ns.Name, metav1.DeleteOptions{Preconditions: &metav1.Preconditions{UID: &uid}})
	if err != nil && !apierrors.IsNotFound(err) {
		return false, fmt.Errorf("controller: borrar namespace %s: %w", ns.Name, err)
	}
	return false, nil
}
