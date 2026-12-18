// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import "context"

// ServerItem es una entrada de «Lo que sigue en el servidor» (ADR 0091, D7): algo del
// Drive del servidor de quien ya está en la bóveda que la bóveda no tiene, o no tiene
// igual. Lo compartido (por un share suyo o de una carpeta por encima), lo cambiado
// allí desde la captura y la raíz con un share vivo, para poder retirarlo.
//
// Es la vista que deja ver y dejar de compartir lo que la persona comparte aunque no
// pueda abrir la bóveda, y la que hace falta en cada app antes de encender la fase 2
// de D7 (PRIVATE_STORAGE_SKIP_SHARED): desde entonces lo compartido ya no se captura,
// solo está aquí.
type ServerItem struct {
	ID string `json:"id"`
	// Kind es "file" o "folder"; Clase lo da como lo piden el resto de rutas.
	Kind string `json:"kind"`
	Name string `json:"name"`
	// Path es su ruta en el Drive del servidor, para enseñarla. Vacía si el servicio
	// no pudo resolver su carpeta: entonces no se ofrece abrirlo.
	Path string `json:"path"`
	// Shared: él o una carpeta por encima tiene un share vivo, así que el servidor lo
	// sigue sirviendo a otros.
	Shared bool `json:"shared"`
	// Shares son los shares vivos de ESTE elemento (no los heredados), para
	// revocarlos con Revoke(ID). Solo traen ID, Kind, Permission y Subject: ni la
	// fecha ni si tiene contraseña.
	Shares []DriveShare `json:"shares"`
	// EnBoveda: se capturó en la época vigente, así que la bóveda tiene una copia de
	// cuando empezó. La de aquí es la que ven quienes colaboran.
	EnBoveda bool `json:"en_boveda"`
	// Cambiado: capturado, pero hoy distinto de la captura en nombre, carpeta o
	// contenido; la versión nueva solo está aquí.
	Cambiado bool `json:"cambiado"`
}

// Clase es el segmento de ruta de la entrada (DriveFile o DriveFolder), para pedir
// sus shares o descargarla.
func (i ServerItem) Clase() DriveKind {
	if i.Kind == "folder" {
		return DriveFolder
	}
	return DriveFile
}

// ServerItems lista «Lo que sigue en el servidor» (GET /private-storage/server-items).
// Va al Drive del SERVIDOR: llámalo con el cliente original (NewDrive con la sesión
// de la cuenta), no con el de los datos privados, que no deja salir nada por HTTP
// (WithPrivateData) y aquí contesta ErrPrivateDriveOperation. Para quien no está en la
// bóveda la lista sale vacía. Revocar es Revoke con el ID de un share; las peticiones
// de edición de una entrada compartida, Peticiones(ID).Pendientes, y concederlas o
// rechazarlas, Resolver. Las tres pasan con la fuente congelada (la puerta de
// escrituras de Drive las exime); compartir algo nuevo, no.
//
// Lo que NO está en la bóveda (EnBoveda false) en una época capturada sin lo
// compartido (fase 2) lo puede además gestionar su dueña: Rename, Delete, Restore y
// Purge con Clase() pasan también después de dejar de compartirlo, para «Traer a la
// bóveda» (descargarlo, importarlo y quitarlo de aquí) o «Quitar del servidor». No
// pasan Move a algo que no esté compartido, ni subir nada nuevo, ni nada sobre lo
// que sí está en la bóveda: eso sigue en 409 (private_storage_migration_required).
func (d *Drive) ServerItems(ctx context.Context) ([]ServerItem, error) {
	r, err := JSON[struct {
		Items []ServerItem `json:"items"`
	}](ctx, d.c, Request{Path: "/private-storage/server-items"})
	return r.Items, err
}
