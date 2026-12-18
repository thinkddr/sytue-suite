// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

// LOS DIARIOS DE MATRIX DE LOS PRODUCTOS RETIRADOS (decisión del dueño, 2026-12-06).
// Las apps nativas dejan Matrix, salvo Rooms y, hasta que pase su prueba en
// producción, Mail. Lo que quede en el diario de Matrix de cualquier otro producto
// (una subida de Drive a medias, una publicación de Notes sin confirmar…) no se va a
// enviar nunca: la app que lo enviaría ya no arranca Matrix. Si siguiera contando,
// bloquearía la salida de la sesión (ErrTrabajoPendiente) para siempre, y la única
// salida sería descartarlo todo, también lo que sí se puede enviar. Así que no cuenta
// (pendientesPrivados) y, al salir, se borra.
//
// Solo los diarios de Matrix: los de la bóveda directa (diario_boveda.go) siguen
// contando y bloqueando como siempre, porque su trabajo sí se termina. Las cachés de
// Notes que viven en el mismo directorio (notas.EspacioCapturas y
// notas.EspacioBorradores) no se tocan: no son de Matrix ni van por dueño de producto.

import (
	"context"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// ProductoConMatrix dice si las apps nativas de `product` siguen usando Matrix: solo
// Mail y Rooms. Su diario de Matrix sigue contando y solo se borra con el descarte
// explícito; el de los demás ya no se enviará.
//
// La lista es la de storage (apps/nucleo/storage/matrix-products.txt), la misma que
// sigue Rooms para abrir Matrix: con una copia aquí, quitar Mail en la fase D en un
// sitio y no en el otro dejaría a la app contando un diario que el servidor ya no
// deja enviar. El intermediario de Android la cuenta con la de la bóveda
// (ProductoConDiario), y TestElIntermediarioCuentaLosMismosDiariosQueGo las compara.
func ProductoConMatrix(product string) bool {
	return storage.ProductoConMatrix(product)
}

// DescartarDiarioMatrix borra lo que `owner` tiene de `product` en los diarios de
// Matrix de este dispositivo (directoriosDiarioMatrix): el de siempre y el de cada
// app instalada. Ni toca el diario de la bóveda ni las cuentas de otras personas. Es
// para los productos que ya no usan Matrix: con Mail o Rooms se niega
// (auth.ErrTrabajoSesion), porque su diario sí se envía y borrarlo perdería trabajo.
func (s *Suite) DescartarDiarioMatrix(ctx context.Context, owner auth.IdentitySnapshot, product string) error {
	if !storage.Product(product) || ProductoConMatrix(product) || owner.Subject == "" || owner.Organization == "" {
		return auth.ErrTrabajoSesion
	}
	dirs, err := s.directoriosDiarioMatrix(ctx)
	if err != nil {
		return err
	}
	return descartarDiarioMatrixEn(ctx, dirs, owner, product)
}

// DescartarCopiaMatrixEnBoveda borra, de los diarios de la bóveda de todas las apps
// de este dispositivo, lo que `owner` dejó de `product` a medias al copiar de Matrix a
// la bóveda: el plan de la copia (`plan`, drive.VaultMigrationNamespace) y las
// subidas que iba haciendo (storage.PendingUploadsNamespace), lo mismo que quita
// drive.DiscardVaultMigration. Sin abrir ningún diario ni pedir claves, como el
// descarte de la salida, porque la copia pudo hacerla otra app (Drive o Sytue One).
//
// Es para después de soltar la fuente: esa copia ya no la termina nadie, y la bóveda
// se vacía o importa desde `legacy`, así que una subida suya apuntaría a una bóveda
// que ya no existe y, mientras tanto, bloquearía la salida. Con Mail o Rooms se niega.
func (s *Suite) DescartarCopiaMatrixEnBoveda(ctx context.Context, owner auth.IdentitySnapshot, product, plan string) error {
	if !storage.Product(product) || ProductoConMatrix(product) || owner.Subject == "" || owner.Organization == "" || plan == "" {
		return auth.ErrTrabajoSesion
	}
	dirs, err := directoriosDiarioBoveda()
	if err != nil {
		return err
	}
	for _, dir := range dirs {
		if !slices.Contains(dir.productos, product) {
			continue
		}
		if err := offline.DiscardDirectoryOwnerContext(ctx, dir.ruta, duenoDiario(owner, product), plan, storage.PendingUploadsNamespace); err != nil {
			return err
		}
	}
	return nil
}

// descartarDiariosMatrixRetirados es lo de la salida: el diario de Matrix de
// `identity` de cada producto que ya no lo usa. Sin organización no hay dueño que
// borrar (nada se escribió con él).
func (s *Suite) descartarDiariosMatrixRetirados(ctx context.Context, identity auth.IdentitySnapshot) error {
	if identity.Subject == "" || identity.Organization == "" {
		return nil
	}
	dirs, err := s.directoriosDiarioMatrix(ctx)
	if err != nil {
		return err
	}
	for _, product := range storage.Products() {
		if ProductoConMatrix(product) {
			continue
		}
		if err := descartarDiarioMatrixEn(ctx, dirs, identity, product); err != nil {
			return err
		}
	}
	return nil
}

func descartarDiarioMatrixEn(ctx context.Context, dirs []almacenPrivado, owner auth.IdentitySnapshot, product string) error {
	for _, dir := range dirs {
		if dir.boveda || !slices.Contains(dir.productos, product) {
			continue
		}
		if err := offline.DiscardDirectoryOwnerContext(ctx, dir.ruta, duenoDiario(owner, product), espaciosDiarioPrivado(product)...); err != nil {
			return err
		}
	}
	return nil
}

// duenoDiario es la clave de dueño de un diario privado: organización, sujeto y
// producto. Los diarios solo guardan su resumen, así que contar y borrar por dueño no
// descifra nada.
func duenoDiario(identity auth.IdentitySnapshot, product string) string {
	return identity.Organization + "\x00" + identity.Subject + "\x00" + product
}

// espaciosDiarioPrivado son los espacios de nombres de un producto que borra un
// descarte: su trabajo duradero, lo que guarda de paso y las subidas pendientes.
func espaciosDiarioPrivado(product string) []string {
	namespaces := append(storage.PrivateJournalNamespaces(product), storage.PrivateStagingNamespaces(product)...)
	return append(namespaces, storage.PendingUploadsNamespace)
}
