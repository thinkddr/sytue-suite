// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"sync"
	"sync/atomic"
)

// # El índice de la historia por referencia
//
// AcceptedAtomicObject con una referencia solo mira las versiones de History con esa
// referencia, pero para encontrarlas recorría la historia entera en cada llamada, y
// quien resuelve muchas sobre un mismo catálogo pagaba n veces n. La primera carga de
// «Del servidor, sin enviar» (archivosRetenidos, en Mail) resuelve una por envío
// retenido: MEDIDO el 2026-12-13 con 5.000 envíos, el 77 % de la CPU de esa carga
// (0,49 de 0,64 s; con 1.000, 27 ms). Con el índice, MEDIDO el 2026-12-14 en el mismo
// banco (BenchmarkRetenidosDeUnaCuentaGrande), 0,06 de 0,21 s.
//
// Cada resultado de LoadAtomicCatalogFrom, cargado entero o extendido, lleva su propio
// índice: en qué posición de su History está cada referencia, o que sale más de una
// vez. Se construye en la primera búsqueda que pasa de acceptedWalksFirst (abajo), una
// sola vez aunque varias goroutines compartan el resultado (sync.Once; después solo se
// lee), y no se hereda: un resultado extendido empieza con uno vacío, aunque no se le
// haya añadido nada.
//
// El índice solo dice dónde mirar. Lo que se comprueba de la versión encontrada (su
// entrada, la sala, el objeto, la revisión) se comprueba en cada llamada como al
// recorrer, contra lo que tenga el resultado entonces, así que da lo mismo que el
// recorrido (TestElIndiceDaLoMismoQueRecorrerLaHistoria). Solo vale para la History
// de la que se hizo, y lo comprueba en cada llamada (el mismo array, la misma
// longitud): una copia del resultado con otra History (las pruebas lo hacen para
// falsearla) se recorre como antes. Lo que no ve es que alguien cambie en su sitio la
// referencia de una versión de History; el contrato de AcceptedAtomicObject ya pide no
// tocar el resultado.
type acceptedIndex struct {
	history []ObjectVersion
	lookups atomic.Int64
	once    sync.Once
	at      acceptedPositions
}

// acceptedPositions es la posición en History de cada referencia que sale una vez, y
// -1 de las que salen más.
type acceptedPositions map[Reference]int

func newAcceptedIndex(history []ObjectVersion) *acceptedIndex {
	return &acceptedIndex{history: history}
}

// positions es el índice de history si x se hizo para ella, construyéndolo la primera
// vez; false si no (x nil, otra History) o si aún no compensa (acceptedWalksFirst).
func (x *acceptedIndex) positions(history []ObjectVersion) (acceptedPositions, bool) {
	if x == nil || len(history) != len(x.history) || len(history) > 0 && &history[0] != &x.history[0] {
		return nil, false
	}
	if x.lookups.Add(1) <= acceptedWalksFirst {
		return nil, false
	}
	x.once.Do(func() {
		at := make(acceptedPositions, len(x.history))
		for i := range x.history {
			ref := x.history[i].Reference
			if _, repeated := at[ref]; repeated {
				at[ref] = -1
				continue
			}
			at[ref] = i
		}
		x.at = at
	})
	return x.at, true
}

// acceptedWalksFirst son las búsquedas de un resultado que recorren la historia antes
// de construir su índice. Muchos resultados se consultan una vez o pocas (cada
// escritura del motor carga uno nuevo y resuelve lo que acaba de escribir), y para
// esos construirlo sería más caro que recorrer: MEDIDO el 2026-12-14 con 5.000
// versiones (BenchmarkAcceptedAtomicObject), construirlo y buscar una vez son 0,5 ms,
// un recorrido 33 µs y una búsqueda con el índice 5,6 µs (casi todo, descodificar la
// entrada para comprobarla). Construirlo cuesta unos 15 recorridos, así que recorriendo
// las 16 primeras quien consulta poco no lo paga, y quien consulta mucho paga de más,
// como mucho, lo que cuesta construirlo.
const acceptedWalksFirst = 16
