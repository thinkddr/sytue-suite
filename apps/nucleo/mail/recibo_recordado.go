// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// reciboRecordado es el último recibo de la importación leído, comprobado y
// entendido, mientras el repositorio está abierto.
//
// El recibo de una cuenta grande pasa de storage.MaxRecordBytes/2 y va en un fichero
// (useFile), que documentos no recuerda: cada operación que lo miraba lo volvía a
// bajar (Info y Download), a comprobar y a descodificar entero. Con lo retenido
// pendiente eran 21 bajadas por carga de «Del servidor, sin enviar» con 20 pendientes
// (una por asunto, en OpenRetainedSource), y con 1.000 filas el 29 % de la CPU de la
// carga (BenchmarkRetenidosDeUnaCuentaGrande). También lo bajaba cada página de la
// exportación (RetainedSourcePage), cada OpenRetainedSource y cada carga con el índice
// ya hecho.
//
// No cambia: el contenido de una referencia, para un objeto y una revisión, es
// siempre el mismo (la misma regla que documentos). Lo que cambia es qué versión del
// catálogo es la cabeza, y eso se mira cada vez. Una referencia, un objeto, una
// revisión o un tipo de puntero distintos no son este recibo, y se leen y se
// comprueban otra vez contra el almacén.
//
// Solo uno, en memoria y mientras dura el repositorio: Close lo olvida. Ocupa lo que
// el recibo descodificado, que ya se tenía entero en memoria en cada lectura y que
// readDocument no deja pasar del límite de un mensaje. Lo que entrega es una copia de
// sus listas, para que nadie cambie el recordado sin querer.
type reciboRecordado struct {
	mu     sync.Mutex
	clave  claveRecibo
	recibo *ImportReceipt
}

// claveRecibo es el contenido exacto del recibo: su puntero (registro o fichero) y lo
// que el índice dice que es.
type claveRecibo struct {
	tipo      string
	documento claveDocumento
}

// claveDeRecibo es la clave del contenido de version. Sin ok, version no se puede
// leer (readDocument falla con ella) y no se recuerda nada.
func claveDeRecibo(version storage.ObjectVersion) (claveRecibo, bool) {
	pointer := version.Commit.Content
	if _, err := decodeHeader(version); err != nil || version.Commit.State != "live" || pointer == nil || pointer.Kind != "record" && pointer.Kind != "file" {
		return claveRecibo{}, false
	}
	return claveRecibo{tipo: pointer.Kind, documento: claveDocumento{referencia: pointer.Reference, objeto: version.ObjectID, revision: pointer.RevisionID}}, true
}

func (c *reciboRecordado) leer(clave claveRecibo) (ImportReceipt, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.recibo == nil || c.clave != clave {
		return ImportReceipt{}, false
	}
	return copiaDeRecibo(*c.recibo), true
}

func (c *reciboRecordado) guardar(clave claveRecibo, recibo ImportReceipt) {
	c.mu.Lock()
	defer c.mu.Unlock()
	copia := copiaDeRecibo(recibo)
	c.clave, c.recibo = clave, &copia
}

func (c *reciboRecordado) olvidar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clave, c.recibo = claveRecibo{}, nil
}

func copiaDeRecibo(recibo ImportReceipt) ImportReceipt {
	recibo.Records = slices.Clone(recibo.Records)
	recibo.Sources = slices.Clone(recibo.Sources)
	return recibo
}
