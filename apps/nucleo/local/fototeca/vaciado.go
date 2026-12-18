// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fototeca

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
)

// # Lo sustituido y lo borrado se van también del diario
//
// La base sobrescribe con ceros lo que se sustituye o se borra (secure_delete), pero en
// modo WAL la página de antes sigue en el diario (`fototeca.sqlite-wal`) hasta que se
// vuelca a la base y se vacía: una descripción cambiada, lo que dejó una foto al
// borrarla para siempre (Purgar) o el título de un álbum borrado seguían legibles en el
// diario hasta cerrar Photos. Ahora se vacía poco después de cada escritura
// (almacen.Vaciado, el mismo que el de Contacts, Calendar, Notepads y Bases): muchas
// seguidas —vaciar la papelera, importar una carpeta— se juntan en un solo vaciado, que
// llega cuando hay medio segundo sin escribir. Al cerrar lo vacía SQLite.
//
// Va después de CADA escritura (Fototeca.tx), no solo de las que sustituyen algo: así
// una escritura nueva no puede olvidarlo. Medido con 300 fotos en el peor caso, un
// vaciado 1 ms después de cada escritura frente a ninguno: importar, igual (5,1-5,6 ms
// por foto frente a 4,8-5,8); describir una, 0,5-0,6 ms frente a 0,3-0,4; llevarlas a la
// papelera y vaciarla, 0,54-0,57 s frente a 0,40-0,41. Con la espera de verdad, lo que
// va seguido se vacía una vez al final.

// vaciarPronto vacía el diario dentro de almacen.EsperaVaciar.
func (f *Fototeca) vaciarPronto(ctx context.Context) {
	f.vaciado.Pronto(ctx, f.vaciar)
}

// vaciar vuelca el diario a la base y lo deja vacío. Si una escritura está a medias en
// otra conexión, SQLite espera a que acabe (su cerrojo de escritura), así que nunca vacía
// a mitad de una.
func (f *Fototeca) vaciar(ctx context.Context) bool {
	return almacen.VaciarDiario(ctx, f.db, "fototeca")
}
