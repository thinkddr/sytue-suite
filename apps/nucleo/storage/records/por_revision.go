// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package records

import "sync"

// PorRevision guarda lo último que un dominio leyó o compuso del catálogo (su
// instantánea validada, una proyección) con la revisión de la que salió
// (Repository.CatalogRevision). Mientras la revisión no cambie, lo guardado es lo que
// daría volver a leer el catálogo, así que el dominio no lo relee en cada consulta ni en
// cada escritura; cuando cambia, lo relee, o deja guardado lo que compuso una escritura
// propia si PublishedSince confirma que no cambió nada más.
//
// Lo usan Contacts y Calendar, que validan el catálogo entero como un grafo: releerlo en
// cada consulta hacía que escribir creciera con todo lo guardado, y que una importación
// fila a fila fuera cuadrática (la prueba de carga del almacén de Sytue Office).
//
// El valor no se copia: quien guarda algo que se pueda modificar entrega copias.
type PorRevision[T any] struct {
	mu       sync.Mutex
	hay      bool
	revision uint64
	valor    T
}

// De es lo guardado si es de esa revisión.
func (p *PorRevision[T]) De(revision uint64) (T, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.hay && p.revision == revision {
		return p.valor, true
	}
	var nada T
	return nada, false
}

// Poner guarda valor como el de revision, salvo que ya haya uno de una revisión
// posterior: quien leyó antes y acaba después no tapa lo más nuevo.
func (p *PorRevision[T]) Poner(revision uint64, valor T) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.hay || revision >= p.revision {
		p.hay, p.revision, p.valor = true, revision, valor
	}
}

// Olvidar suelta lo guardado (al cerrar el repositorio).
func (p *PorRevision[T]) Olvidar() {
	p.mu.Lock()
	defer p.mu.Unlock()
	var nada T
	p.hay, p.revision, p.valor = false, 0, nada
}
