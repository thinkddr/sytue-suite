// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// Reminder es el recordatorio de UNA persona sobre una nota (0014).
type Reminder struct {
	NoteID     uuid.UUID `json:"note_id"`
	NotebookID uuid.UUID `json:"notebook_id"`
	// DueAt es el instante en UTC; TZID, la zona en que se calcula la repetición.
	DueAt  time.Time `json:"due_at"`
	AllDay bool      `json:"all_day"`
	// RRule es una RRULE de RFC 5545 sin DTSTART: el DTSTART es DTStart.
	RRule string `json:"rrule,omitempty"`
	// AfterDays es la repetición «flexible»: N días después de completar la tarea.
	AfterDays int    `json:"after_days,omitempty"`
	TZID      string `json:"tzid"`
	// DTStart es el primer vencimiento, del que cuenta la RRULE; no cambia al avanzar
	// DueAt. Cero: se cuenta desde DueAt. Lo lee el dispositivo, que deja puestas en el
	// sistema las próximas repeticiones.
	DTStart time.Time `json:"dtstart,omitzero"`
	// WaitsDone: es de una tarea sin hacer, y la siguiente vez no se sabe hasta que se
	// complete.
	WaitsDone bool `json:"waits_done,omitempty"`
}

// ReminderInput es lo que llega al poner un recordatorio.
type ReminderInput struct {
	DueAt     time.Time `json:"due_at"`
	AllDay    bool      `json:"all_day"`
	RRule     string    `json:"rrule"`
	AfterDays int       `json:"after_days"`
	TZID      string    `json:"tzid"`
}

// Normalize valida un recordatorio: zona que exista, una sola forma de repetir, y una
// RRULE que se pueda calcular y que no repita más de una vez al día —cada hora sería
// llenar la campana de alguien, y nadie lo ha pedido—. Por eso tampoco BYHOUR,
// BYMINUTE ni BYSECOND: la hora es la del vencimiento, y con ellos un FREQ=DAILY
// sonaba cada pocos minutos.
func (in *ReminderInput) Normalize() error {
	var err error
	in.RRule, in.TZID, in.DueAt, err = model.NormalizarRecordatorio(in.RRule, in.TZID, in.DueAt, in.AfterDays)
	return err
}

// Repite dice si el recordatorio vuelve a sonar.
func (r Reminder) Repite() bool { return r.RRule != "" || r.AfterDays > 0 }

// Siguiente es el próximo vencimiento de un recordatorio que repite, estrictamente
// después de `ahora` y del vencimiento actual (model.Repeticion). false: no repite, o su
// RRULE se agotó.
func Siguiente(r Reminder, ahora time.Time) (time.Time, bool) {
	return model.Repeticion{Vence: r.DueAt, Inicio: r.DTStart, Regla: r.RRule, Zona: r.TZID, DespuesDias: r.AfterDays}.Siguiente(ahora)
}
