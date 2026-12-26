// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// VersionDeMiniatura es la parte de la clave y del ETag de la miniatura que INVALIDA la
// caché: el checksum del fichero (cambia con cada subida) MÁS el lado máximo con el que
// se generó. Si faltara el checksum (datos heredados), cae al número de versión.
//
// La dimensión va aquí y no es un adorno: sin ella, subir DriveThumbnailSide no habría
// servido de nada. La derivada cacheada se seguiría sirviendo al tamaño viejo —misma
// clave— y el navegador que ya la tuviera recibiría un 304 con el mismo ETag.
func (f File) VersionDeMiniatura() string {
	base := f.Checksum
	if base == "" {
		base = "v" + strconv.Itoa(f.Version)
	}
	return base + "-" + strconv.Itoa(storage.DriveThumbnailSide)
}

// ClaveDeMiniatura es la clave del object store de la miniatura guardada. Estable por
// (fichero, contenido); no lleva prefijo de tenant (lo añade objectstore).
func (f File) ClaveDeMiniatura() string {
	return "thumbs/" + f.ID.String() + "/" + f.VersionDeMiniatura()
}
