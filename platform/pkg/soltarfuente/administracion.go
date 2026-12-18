// SPDX-License-Identifier: Apache-2.0

package soltarfuente

import (
	"fmt"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
)

// TipoAvisoAdministracion es el aviso de una fuente que NO soltó su dueña: la
// soltó la administración de una organización desde la consola, porque la
// persona ya no está en ella (D6, enmienda de la ADR 0091). Es otro tipo y no
// TipoAviso porque «ha vuelto a tus datos del servidor» contado a quien no hizo
// nada parece algo que hizo ella.
const TipoAvisoAdministracion = "security.storage.released_by_admin"

// Nombre es la marca del producto, sin traducir; el propio nombre si no es uno
// de los de registros.
func Nombre(producto string) string {
	if n := nombres[producto]; n != "" {
		return n
	}
	return producto
}

// AvisoDeAdministracion es el aviso a la persona cuya fuente soltó la
// administración. El título se entiende solo, para las apps publicadas que aún no
// conocen el tipo y enseñan el respaldo.
func AvisoDeAdministracion(scope storage.Scope) hubnotify.Notification {
	n := Aviso(scope)
	n.Type = TipoAvisoAdministracion
	n.Title = fmt.Sprintf("La administración de una organización ha devuelto %s a los datos del servidor", Nombre(scope.Product))
	return n
}
