// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package libreta

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
)

// # Lo eliminado para siempre se va del disco
//
// «Eliminar para siempre» borra las filas del contacto, y la base (`secure_delete`)
// sobrescribe con ceros lo que ocupaban. Pero en modo WAL la página de antes sigue en el
// diario (`libreta.sqlite-wal`) hasta que se vuelca a la base y se vacía: eso se hace
// poco después de cada eliminación (vaciarPronto: vaciar la papelera son muchas seguidas
// y se juntan en una), sin esperar a cerrar la app (almacen.Vaciado, que es el mismo
// para Calendar).

// vaciarPronto vacía el diario dentro de almacen.EsperaVaciar.
func (x *Libreta) vaciarPronto(ctx context.Context) {
	x.vaciado.Pronto(ctx, x.vaciar)
}

// vaciar vuelca el diario a la base y lo deja vacío, sin ninguna escritura a medias.
func (x *Libreta) vaciar(ctx context.Context) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	return almacen.VaciarDiario(ctx, x.db, "libreta")
}
