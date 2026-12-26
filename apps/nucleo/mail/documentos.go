// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// documentos recuerda, mientras el repositorio está abierto, los documentos ya leídos
// del almacén.
//
// Cada listado del buzón —una página de mensajes, un hilo, una búsqueda— lee el
// documento de TODOS los mensajes (list). El contenido de un documento no cambia nunca
// en su referencia: lo que cambia es el índice que apunta a él. Sin recordarlo, cada
// operación pedía al almacén un registro por mensaje; en la web, cada uno es un viaje
// del núcleo al anfitrión. Con un buzón de verdad, Mail no llegaba a pintarse.
//
// Solo en memoria y solo mientras dura el repositorio: Close lo borra (vaciar). Lo que
// entrega es siempre una copia, porque quien lee un documento lo borra al acabar.
type documentos struct {
	mu    sync.Mutex
	datos map[claveDocumento][]byte
	bytes int64
	// tope de bytes recordados; cero, topeDocumentos. Pasado, se vacía entero.
	tope int64
}

// claveDocumento es el documento exacto: el registro de contenido y lo que el índice
// dice que es. El mismo registro pedido como otro objeto u otra revisión no es el
// mismo documento, y se comprueba otra vez contra el almacén.
type claveDocumento struct {
	referencia storage.Reference
	objeto     string
	revision   string
}

// topeDocumentos: los documentos de un buzón son metadatos (unos cientos de bytes por
// mensaje); 64 MiB son cientos de miles.
const topeDocumentos = 64 << 20

func (d *documentos) leer(clave claveDocumento) ([]byte, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	dato, ok := d.datos[clave]
	if !ok {
		return nil, false
	}
	return bytes.Clone(dato), true
}

func (d *documentos) guardar(clave claveDocumento, dato []byte) {
	d.mu.Lock()
	defer d.mu.Unlock()
	tope := d.tope
	if tope == 0 {
		tope = topeDocumentos
	}
	largo := int64(len(dato))
	if largo > tope {
		return
	}
	if previo, ok := d.datos[clave]; ok {
		d.bytes -= int64(len(previo))
		clear(previo)
		delete(d.datos, clave)
	}
	if d.bytes+largo > tope {
		d.vaciarConCerrojo()
	}
	if d.datos == nil {
		d.datos = map[claveDocumento][]byte{}
	}
	d.datos[clave] = bytes.Clone(dato)
	d.bytes += largo
}

// quitar olvida los documentos de unos objetos que se eliminaron del todo.
func (d *documentos) quitar(objetos map[string]bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for clave, dato := range d.datos {
		if objetos[clave.objeto] {
			d.bytes -= int64(len(dato))
			clear(dato)
			delete(d.datos, clave)
		}
	}
}

// vaciar borra lo recordado, bytes incluidos.
func (d *documentos) vaciar() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.vaciarConCerrojo()
}

func (d *documentos) vaciarConCerrojo() {
	for clave, dato := range d.datos {
		clear(dato)
		delete(d.datos, clave)
	}
	d.bytes = 0
}
