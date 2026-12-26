// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import "context"

// # Lo que un DriveData puede añadir
//
// Interfaces OPCIONALES de la fachada privada (PLAN-EDICION-LOCAL §5.7 y Anexo A, DR-03):
// con `WithPrivateData`, Purge, CopyFolder, BatchMove, BatchTrash y Quota fallan cerrados
// porque `DriveData` no los tiene. Un repositorio que además cumpla una de estas se usa
// para ese método; uno que no, sigue fallando cerrado exactamente como antes. Las cumple
// el Drive de Sytue Office (`local/archivos`); el repositorio cifrado, las de borrar.

// DrivePurger borra de verdad lo que está en la papelera. Si depende de con qué se abrió
// (el repositorio cifrado sobre Matrix no puede), lo dice además con `PuedePurgar() bool`.
type DrivePurger interface {
	Purge(context.Context, DriveKind, string) error
}

// DriveBatchPurger lo borra en lote, en una sola operación, y dice cuánto se fue: lo que
// ya no estuviera en la papelera se queda como está.
type DriveBatchPurger interface {
	BatchPurge(ctx context.Context, ficheros, carpetas []string) (DriveLote, error)
}

// PuedePurgar dice si [Drive.Purge] borra de verdad con estos datos. Quien pinta la
// papelera lo pregunta antes de ofrecerlo.
func (d *Drive) PuedePurgar() bool {
	if !d.Privado() {
		return true
	}
	if x, ok := d.data.(interface{ PuedePurgar() bool }); ok {
		return x.PuedePurgar()
	}
	_, ok := d.data.(DrivePurger)
	return ok
}

// PuedePurgarEnLote dice si hay [Drive.BatchPurge]: el servicio borra de uno en uno.
func (d *Drive) PuedePurgarEnLote() bool {
	_, ok := d.data.(DriveBatchPurger)
	return ok && d.PuedePurgar()
}

// BatchPurge borra de verdad esos elementos de la papelera, en una sola operación.
// Falla cerrado donde no la hay: antes, [Drive.PuedePurgarEnLote].
func (d *Drive) BatchPurge(ctx context.Context, ficheros, carpetas []string) (DriveLote, error) {
	x, ok := d.data.(DriveBatchPurger)
	if !ok {
		return DriveLote{}, ErrPrivateDriveOperation
	}
	lote, err := x.BatchPurge(ctx, ficheros, carpetas)
	if lote.Total() > 0 {
		_ = d.avisado(nil)
	}
	return lote, err
}

// DriveFolderCopier copia una carpeta con su subárbol junto a la original.
type DriveFolderCopier interface {
	CopyFolder(context.Context, string) (Folder, error)
}

// DriveBatcher mueve y tira en lote. `destino` vacío es la raíz, como en el servicio.
type DriveBatcher interface {
	BatchMove(ctx context.Context, ficheros, carpetas []string, destino string) (DriveLote, error)
	BatchTrash(ctx context.Context, ficheros, carpetas []string) (DriveLote, error)
}

// DriveUploadDiscarder olvida una subida que se canceló: lo que un repositorio cifrado
// deja en su diario para terminarla más tarde. `subida` dice que ya estaba publicada.
type DriveUploadDiscarder interface {
	DiscardUpload(ctx context.Context, carpeta, nombre, tipo string, tamano int64, original *File) (subida bool, err error)
}

// DiscardUpload deja sin efecto una subida cancelada. Donde no hay diario (el servicio, el
// disco) una subida cortada ya no deja nada, y no hace nada.
func (d *Drive) DiscardUpload(ctx context.Context, carpeta, nombre, tipo string, tamano int64, original *File) (subida bool, err error) {
	x, ok := d.data.(DriveUploadDiscarder)
	if !ok {
		return false, nil
	}
	return x.DiscardUpload(ctx, carpeta, nombre, tipo, tamano, original)
}

// DriveQuotaReader dice cuánto espacio hay; en el dispositivo, el del disco.
type DriveQuotaReader interface {
	Quota(context.Context) (DriveQuota, error)
}
