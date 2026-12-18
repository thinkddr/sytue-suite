// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
)

// # Consultas sin recorrer todo
//
// Las consultas de Calendar recorrían Rows —una copia de TODAS las filas, ordenada— y
// descodificaban cada evento cada vez: buscar uno por su id descodificaba todos, y así
// guardar un evento crecía con el calendario entero (77 ms con 4.000 eventos en la
// prueba de carga del almacén). La instantánea ya descodificó cada evento y cada
// asistente al validarlos; estas lo dan desde ahí, como copias.

// RowsOf son las filas de un tipo, copias e independientes como las de Rows y en su
// mismo orden, sin copiar ni ordenar las de los demás tipos.
func (s *Snapshot) RowsOf(kind string) []Row {
	rows := []Row{}
	for _, row := range s.rows {
		if row.Kind == kind {
			row.JSON = slices.Clone(row.JSON)
			rows = append(rows, row)
		}
	}
	slices.SortFunc(rows, func(a, b Row) int { return strings.Compare(a.ID, b.ID) })
	return rows
}

// Evento es el evento id que no está borrado (Deleted), como lo descodifica su fila, con
// sus asistentes no borrados en el orden de Rows; false si no está o está borrado.
func (s *Snapshot) Evento(id string) (event.Event, bool) {
	rel, ok := s.rels[rowKey("event", id)]
	if !ok || rel.evento == nil || s.borrada(rel) {
		return event.Event{}, false
	}
	return s.conAsistentes(rel), true
}

// Eventos son los eventos que no están borrados, cada uno con sus asistentes no
// borrados en el orden de Rows, sin ordenar. Son copias: cambiarlos no cambia s.
func (s *Snapshot) Eventos() []event.Event { return s.EventosDonde(nil) }

// EventosDonde es Eventos con solo los que cumplen f. f mira cada evento como se
// descodificó, sin copiarlo —no lo cambia—, y texto da su texto de búsqueda plegado
// (buscar.Plegar de su título, descripción, lugar y organizador y del correo y el nombre
// de cada asistente no borrado, en ese orden y separados por espacios). Solo se copian
// los que la cumplen: la semana de la pantalla copiaba los 20.000 eventos de la prueba de
// carga para quedarse con los suyos, y buscar los plegaba todos.
func (s *Snapshot) EventosDonde(f func(ev *event.Event, texto func() string) bool) []event.Event {
	result := []event.Event{}
	for _, rel := range s.rels {
		if rel.kind != "event" || rel.evento == nil || s.borrada(rel) {
			continue
		}
		if f != nil && !f(rel.evento, func() string { return s.textoDe(rel) }) {
			continue
		}
		result = append(result, s.conAsistentes(rel))
	}
	return result
}

// asistentesDe son las claves de los asistentes no borrados del evento rel, en el orden
// de Rows.
func (s *Snapshot) asistentesDe(rel *relation) []string {
	var claves []string
	for _, key := range s.propiosDe(rel.Object) {
		if a, ok := s.rels[key]; ok && a.kind == "attendee" && a.Event == rel.ID && !s.borrada(a) {
			claves = append(claves, key)
		}
	}
	slices.Sort(claves)
	return claves
}

// conAsistentes es una copia del evento rel con sus asistentes no borrados.
func (s *Snapshot) conAsistentes(rel *relation) event.Event {
	ev := clonarEvento(*rel.evento)
	for _, key := range s.asistentesDe(rel) {
		ev.Attendees = append(ev.Attendees, *s.rels[key].asistente)
	}
	return ev
}

// textoDe es el texto de búsqueda plegado del evento rel (EventosDonde).
func (s *Snapshot) textoDe(rel *relation) string {
	claves := s.asistentesDe(rel)
	if len(claves) == 0 {
		return rel.plegado
	}
	var b strings.Builder
	b.WriteString(rel.plegado)
	for _, key := range claves {
		b.WriteString(s.rels[key].plegado)
	}
	return b.String()
}

// clonarEvento es una copia de ev que no comparte nada con él, sin asistentes (los de
// una consulta son los de sus filas attendee, no los que traiga la fila del evento).
func clonarEvento(ev event.Event) event.Event {
	ev.RDate = slices.Clone(ev.RDate)
	ev.ExDate = slices.Clone(ev.ExDate)
	if ev.RecurrenceEnd != nil {
		t := *ev.RecurrenceEnd
		ev.RecurrenceEnd = &t
	}
	if ev.RecurrenceID != nil {
		t := *ev.RecurrenceID
		ev.RecurrenceID = &t
	}
	ev.Attendees = nil
	return ev
}
