// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendar

import (
	"bytes"
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
)

// # La instantánea guardada
//
// Leer Calendar es leer el catálogo entero del motor de registros y descodificar y
// validar cada fila, con el iCalendar de cada objeto (readCatalog). Se hacía en cada
// consulta —cada semana que pinta la pantalla, cada búsqueda— y al preparar cada
// escritura, así que guardar un evento crecía con el calendario entero y escribir N
// eventos seguidos era cuadrático: con 1.000 eventos, 60 ms por evento en la prueba de
// carga del almacén (PLAN-EDICION-LOCAL §5.6), y 20.000 no se llegaban a generar.
//
// Como en Contacts (contacts/foto.go), el repositorio guarda la última instantánea con
// la revisión del catálogo de la que salió (records.Repository.CatalogRevision), que
// sube con cada cabeza nueva: una escritura propia, la de otro repositorio sobre el
// mismo almacén (el «Traer» del Hub) o la de otro dispositivo en cuanto el motor la ve.
//
//   - Mientras la revisión no cambie, Snapshot devuelve la guardada.
//   - Abrir ya valida el catálogo entero (ValidateCatalog): lo leído es la primera.
//   - Tras una escritura propia que sale bien, la nueva es la que mutate ya compone y
//     valida para escribir, si el motor confirma que el catálogo es el de antes con esa
//     escritura y nada más (records.Repository.PublishedSince): es la que daría releer.
//   - Si la revisión cambió por otra cosa, se relee.
//
// Una model.Snapshot no cambia nunca, así que todos pueden compartir la guardada.

// foto es la instantánea del catálogo actual y su revisión: la guardada si sigue
// valiendo, o una leída ahora (que se guarda).
func (r *Repository) foto(parent context.Context) (uint64, *model.Snapshot, error) {
	if r.filas != nil {
		return r.fotoDeFilas(parent)
	}
	ctx, done, err := r.core.Start(parent)
	if err != nil {
		return 0, nil, err
	}
	defer done()
	// La revisión se mira ANTES de leer: si el catálogo cambia mientras se lee, lo leído
	// queda con una revisión vieja y la próxima vez se relee, nunca al revés.
	revision, err := r.core.CatalogRevision()
	if err != nil {
		return 0, nil, err
	}
	if s, ok := r.fotos.De(revision); ok {
		return revision, s, nil
	}
	catalog, err := r.core.Catalog()
	if err != nil {
		return 0, nil, err
	}
	s, err := readCatalog(ctx, r.scope, catalog)
	if err != nil {
		return 0, nil, err
	}
	r.fotos.Poner(revision, s)
	return revision, s, nil
}

// escritura es lo que vio y compuso la preparación de una escritura de un agregado.
type escritura struct {
	revision  uint64
	change    model.Aggregate
	candidate *model.Snapshot
	payload   []byte // copia: el motor borra el suyo al acabar
}

// anotarEscritura guarda la candidate como la instantánea de después de la escritura
// raw, si es exactamente la que daría releer (ver arriba). Si no, no guarda nada.
func (r *Repository) anotarEscritura(hecha *escritura, raw []byte) {
	if hecha == nil || !bytes.Equal(raw, hecha.payload) {
		// Sin preparación propia (el motor reanudó una escritura retenida) o con otra.
		return
	}
	if revision, ok := r.core.PublishedSince(hecha.revision, hecha.change.Kind, hecha.change.ID, raw); ok {
		r.fotos.Poner(revision, hecha.candidate)
	}
}
