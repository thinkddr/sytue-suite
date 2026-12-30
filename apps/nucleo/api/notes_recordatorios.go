// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// NoteReminder es MI recordatorio en una nota (`domain.Reminder` de services/notes). DueAt
// es el instante; TZID, la zona en que el servicio calcula la repetición. Repite con una
// RRULE sin DTSTART o, «flexible», AfterDays días después de completar la tarea.
type NoteReminder struct {
	NoteID     string    `json:"note_id"`
	NotebookID string    `json:"notebook_id"`
	DueAt      time.Time `json:"due_at"`
	AllDay     bool      `json:"all_day"`
	RRule      string    `json:"rrule,omitempty"`
	AfterDays  int       `json:"after_days,omitempty"`
	TZID       string    `json:"tzid"`
	// DTStart es el primer vencimiento, del que cuenta RRule. Vacío en un servicio que
	// todavía no lo dice.
	DTStart time.Time `json:"dtstart,omitzero"`
	// WaitsDone: es de una tarea sin hacer, y la siguiente vez no se sabe hasta que se
	// complete.
	WaitsDone bool `json:"waits_done,omitempty"`
}

// Vencimientos son las veces que suena en (desde, hasta]: la que toca y, si repite por
// calendario, las siguientes. Es lo que el dispositivo deja puesto en el sistema.
func (r NoteReminder) Vencimientos(desde, hasta time.Time) []time.Time {
	repeticion := model.Repeticion{Vence: r.DueAt, Inicio: r.DTStart, Regla: r.RRule, Zona: r.TZID}
	expande := r.RRule != "" && !r.WaitsDone && !r.DTStart.IsZero()
	vence, hay := r.DueAt, true
	if expande && !vence.After(desde) {
		vence, hay = repeticion.Siguiente(desde)
	}
	var out []time.Time
	for hay && vence.After(desde) && !vence.After(hasta) {
		out = append(out, vence)
		if !expande {
			break
		}
		vence, hay = repeticion.Siguiente(vence)
	}
	return out
}

// Repite dice si vuelve a sonar.
func (r NoteReminder) Repite() bool { return r.RRule != "" || r.AfterDays > 0 }

// NoteReminderInput es lo que se manda al ponerlo (`domain.ReminderInput`).
type NoteReminderInput struct {
	DueAt     time.Time `json:"due_at"`
	AllDay    bool      `json:"all_day"`
	RRule     string    `json:"rrule"`
	AfterDays int       `json:"after_days"`
	TZID      string    `json:"tzid"`
}

// ListReminders son mis recordatorios pendientes: el indicador de cada fila.
func (n *Notes) ListReminders(ctx context.Context) ([]NoteReminder, error) {
	if n.data != nil {
		if views, ok := n.data.(NotesViewsData); ok {
			return views.ListReminders(ctx)
		}
		return nil, ErrPrivateNotesOperation
	}
	r, err := JSON[struct {
		Reminders []NoteReminder `json:"reminders"`
	}](ctx, n.c, Request{Path: "/reminders"})
	return r.Reminders, err
}

// SetReminder pone (o rearma) mi recordatorio en una nota.
func (n *Notes) SetReminder(ctx context.Context, nota string, in NoteReminderInput) (NoteReminder, error) {
	if g, privada, ok := notesGrupo[NotesRemindersData](n); privada {
		if !ok {
			return NoteReminder{}, ErrPrivateNotesOperation
		}
		return g.SetReminder(ctx, nota, in)
	}
	cuerpo, err := json.Marshal(in)
	if err != nil {
		return NoteReminder{}, err
	}
	return JSON[NoteReminder](ctx, n.c, Request{
		Method: http.MethodPut, Path: "/notes/" + url.PathEscape(nota) + "/reminder", Body: cuerpo,
		Header: http.Header{"Content-Type": {"application/json"}},
	})
}

// DeleteReminder quita mi recordatorio de una nota.
func (n *Notes) DeleteReminder(ctx context.Context, nota string) error {
	if g, privada, ok := notesGrupo[NotesRemindersData](n); privada {
		if !ok {
			return ErrPrivateNotesOperation
		}
		return g.DeleteReminder(ctx, nota)
	}
	return n.sinCuerpo(ctx, http.MethodDelete, "/notes/"+url.PathEscape(nota)+"/reminder", nil)
}
