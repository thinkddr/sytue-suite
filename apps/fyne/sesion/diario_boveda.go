// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

// El diario de dispositivo propio de la bóveda directa (ADR 0086, «Drive nativo
// sobre la bóveda»). Las subidas pendientes y las intenciones de la bóveda no
// viven en el diario de Matrix: los dos usan los mismos espacios de nombres
// (`storage-file-uploads-v1`, `drive-private-migration-v1`…) con su destino dentro,
// y en el mismo almacén una intención de un backend bloquearía la del otro. Cada
// app instalada tiene su diario de la bóveda en un directorio aparte, junto al
// suyo de Matrix:
//
//	<ajustes>/private-work/<app>/pq-vault
//
// Esos directorios se cuentan al salir y se borran con el descarte explícito
// igual que los de Matrix (directoriosAlmacenPrivado), y la limpieza de la salida
// los vacía de todo lo que no es trabajo duradero (vaciarAlmacenCon).

import (
	"context"
	"path/filepath"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// productosConDiarioBoveda son los productos cuyo trabajo guarda una app en su diario
// de la bóveda (DiarioBoveda): Drive, el de la app Drive y el de sus consumidoras
// (Photos, PDF, la ofimática, «Guardar en Drive» y «Adjuntar de Drive» de Mail), y
// Mail, que va sobre la bóveda desde la 0087. Es la lista que el intermediario de
// Android cuenta, con la de Matrix, en SesionTrabajo.PRODUCTOS_CON_DIARIO.
var productosConDiarioBoveda = []string{"drive", "mail"}

// ProductoConDiarioBoveda dice si las apps nativas guardan trabajo de `product` en su
// diario de la bóveda. DiarioBoveda no abre el de ningún otro: lo que escribiera no lo
// contaría ni lo borraría el intermediario de Android al salir desde otra app.
func ProductoConDiarioBoveda(product string) bool {
	return storage.Product(product) && slices.Contains(productosConDiarioBoveda, product)
}

// ProductoConDiario dice si las apps nativas de `product` escriben un diario en el
// dispositivo, el de Matrix o el de la bóveda: lo que el intermediario de Android cuenta
// antes de dejar salir (SesionTrabajo.PRODUCTOS_CON_DIARIO, que
// TestElIntermediarioCuentaLosMismosDiariosQueGo compara con esta).
func ProductoConDiario(product string) bool {
	return ProductoConMatrix(product) || ProductoConDiarioBoveda(product)
}

// directorioDiarioBoveda es el diario de la bóveda de una app instalada.
func directorioDiarioBoveda(app string) (string, error) {
	if !storage.Product(app) {
		return "", auth.ErrTrabajoSesion
	}
	base, err := ajustes.Carpeta()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "private-work", app, "pq-vault"), nil
}

// directorioDiarioBovedaConjunto es el diario de la bóveda de la sección `app` cuando
// corre dentro del binario conjunto `host` (p. ej. Drive/Photos/CertiPDF dentro de
// Sytue One, cuyo grupo privado del Keychain es el de `host`, no el de la app suelta).
func directorioDiarioBovedaConjunto(host, app string) (string, error) {
	if !storage.Product(host) || !storage.Product(app) || host == app {
		return "", auth.ErrTrabajoSesion
	}
	base, err := ajustes.Carpeta()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "private-work", host, "pq-vault-"+app), nil
}

// DirectorioEspejoBoveda es la carpeta donde las apps guardan, entre aperturas, lo ya
// descifrado de las bóvedas (pqvault.Config.Espejo, ADR 0098): una para todas las del
// dispositivo, porque lo de dentro lo sella una clave de cada bóveda y no la de una app.
// Vacía si el sistema no deja: la bóveda abre igual, sin recordar nada.
//
// No es un diario: no guarda trabajo de nadie, no cuenta como pendiente y la salida lo
// borra entero (vaciarAlmacenCon).
func DirectorioEspejoBoveda() string {
	base, err := ajustes.Carpeta()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "pq-vault-mirror")
}

// anfitrionesConjunto son los productos cuyos binarios alojan secciones de otros
// productos (Sytue One y Sytue Mail).
var anfitrionesConjunto = []string{"hub", "mail"}

// productosDeApp son los productos cuyo trabajo puede guardar una app: el suyo y
// aquellos de los que es consumidora (photos y certipdf guardan el de Drive).
func productosDeApp(app string) []string {
	products := []string{app}
	for _, product := range storage.Products() {
		if product != app && storage.NativeReturnApp(product, app) != "" {
			products = append(products, product)
		}
	}
	return products
}

// directoriosDiarioBoveda son los diarios de la bóveda de todas las apps, tanto las
// sueltas como las secciones dentro de un conjunto. Un directorio que no existe se
// cuenta como vacío.
func directoriosDiarioBoveda() ([]almacenPrivado, error) {
	products := storage.Products()
	dirs := make([]almacenPrivado, 0, len(products)*(1+len(anfitrionesConjunto)))
	for _, app := range products {
		dir, err := directorioDiarioBoveda(app)
		if err != nil {
			return nil, err
		}
		prods := productosDeApp(app)
		dirs = append(dirs, almacenPrivado{ruta: dir, productos: prods, boveda: true})
		for _, host := range anfitrionesConjunto {
			if host == app {
				continue
			}
			cdir, err := directorioDiarioBovedaConjunto(host, app)
			if err != nil {
				return nil, err
			}
			dirs = append(dirs, almacenPrivado{ruta: cdir, productos: prods, boveda: true})
		}
	}
	return dirs, nil
}

// PendientesPrivadosDe cuenta el trabajo duradero sin terminar de un producto de
// una cuenta, solo en los diarios de Matrix (boveda=false) o solo en los de la
// bóveda (boveda=true), en todas las apps del dispositivo. Lee solo rutas
// cifradas: no necesita ninguna clave. Un error es un error, nunca un cero.
func (s *Suite) PendientesPrivadosDe(ctx context.Context, identity auth.IdentitySnapshot, product string, boveda bool) (int, error) {
	return s.PendientesPrivadosEn(ctx, identity, product, boveda, append(storage.PrivateJournalNamespaces(product), storage.PendingUploadsNamespace)...)
}

// PendientesPrivadosEn es PendientesPrivadosDe solo en `namespaces` (por ejemplo,
// la copia de Drive de Matrix a la bóveda, `drive-vault-migration-v1`).
func (s *Suite) PendientesPrivadosEn(ctx context.Context, identity auth.IdentitySnapshot, product string, boveda bool, namespaces ...string) (int, error) {
	if !storage.Product(product) || identity.Subject == "" || identity.Organization == "" || len(namespaces) == 0 {
		return 0, auth.ErrTrabajoSesion
	}
	dirs, err := s.directoriosAlmacenPrivado(ctx)
	if err != nil {
		return 0, err
	}
	owner := identity.Organization + "\x00" + identity.Subject + "\x00" + product
	total := 0
	for _, dir := range dirs {
		if dir.boveda != boveda {
			continue
		}
		count, err := offline.CountDirectoryOwner(dir.ruta, owner, namespaces...)
		if err != nil {
			return total, err
		}
		total += count
	}
	return total, nil
}
