// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendar

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
	calendarical "git.sytue.eu/sytue/one/apps/nucleo/calendar/ical"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
)

// # Los recordatorios de las series en el almacén privado
//
// Al guardar un evento se escribe una fila por recordatorio (projectReminders), pero solo
// los de su primera ocurrencia: la segunda y las que siguen no avisaban nunca. Escribir
// una fila por repetición no tiene fin, y rearmar la siguiente al sonar haría que LEER
// los recordatorios escribiera en el almacén cifrado —desde cada dispositivo—, así que se
// calculan al leer.
//
// Solo se escribe cuando la persona toca uno: descartar o posponer guarda UNA fila por
// serie (idDeSerie) que dice hasta qué aviso está vista (`seen_until`) y, si se pospuso,
// cuándo vuelve. Descartar uno se lleva los anteriores de esa serie, que ya son viejos.

// ventanaVencidos es cuánto se enseña un recordatorio vencido, como en el servicio.
const ventanaVencidos = 24 * time.Hour

// avisoDeSerie es el recordatorio de una repetición que no tiene fila propia.
type avisoDeSerie struct {
	api.Reminder
	objeto, calendario string
	// visto es el disparo que tenía antes de posponerlo; el suyo si no se pospuso.
	visto time.Time
}

func idDeSerie(objeto string) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("sytue:calendar:reminder-series:"+objeto)).String()
}

func idDeAviso(objeto string, inicio, cuando time.Time) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("sytue:calendar:reminder:"+objeto+":"+
		inicio.UTC().Format(time.RFC3339)+":"+cuando.UTC().Format(time.RFC3339))).String()
}

// avisosDeSeries son los de las series que suenan en (desde, hasta], sin los ya vistos.
// No avisan las suscripciones ni lo que sonó antes de guardarse el evento.
func avisosDeSeries(s *model.Snapshot, desde, hasta time.Time) ([]avisoDeSerie, error) {
	var out []avisoDeSerie
	for _, ev := range s.EventosDonde(func(ev *event.Event, _ func() string) bool {
		return ev.RecurrenceID == nil && ev.IsRecurring() && ev.Status != event.StatusCancelled &&
			(ev.RecurrenceEnd == nil || ev.RecurrenceEnd.After(desde))
	}) {
		if _, err := ownCalendar(s, ev.CalendarID.String(), true); err != nil {
			continue
		}
		objeto := ev.ObjectID.String()
		row, ok := s.Row("object", objeto)
		if !ok || s.Deleted(row) {
			continue
		}
		data, err := objectData(row)
		if err != nil {
			return nil, err
		}
		if !strings.Contains(data, "BEGIN:VALARM") {
			continue
		}
		vista, pospuesto, err := estadoDeSerie(s, objeto)
		if err != nil {
			return nil, err
		}
		base := avisoDeSerie{objeto: objeto, calendario: ev.CalendarID.String()}
		base.EventID, base.UID = ev.ID.String(), ev.UID
		pon := func(r api.Reminder, visto time.Time) {
			a := base
			a.Summary, a.Location, a.AllDay, a.DTStart, a.TriggerAt, a.Action = r.Summary, r.Location, r.AllDay, r.DTStart, r.TriggerAt, r.Action
			a.ID, a.visto = idDeAviso(objeto, r.DTStart, r.TriggerAt), visto
			out = append(out, a)
		}
		if pospuesto != nil && pospuesto.TriggerAt.After(desde) && !pospuesto.TriggerAt.After(hasta) {
			pospuesto.Location, pospuesto.AllDay = ev.Location, ev.AllDay
			pon(*pospuesto, vista)
		}
		avisos, err := calendarical.AvisosEntre(data, desde, hasta)
		if err != nil {
			continue // un recurso ilegible no deja a los demás sin avisar
		}
		for _, a := range avisos {
			o := a.Ocurrencia
			if !a.Cuando.After(vista) || !a.Cuando.After(ev.UpdatedAt) || o.DTStart.Equal(ev.DTStart) {
				continue // visto, anterior a guardarlo, o el de la primera, que tiene su fila
			}
			pon(api.Reminder{Summary: o.Summary, Location: o.Location, AllDay: o.AllDay, DTStart: o.DTStart, TriggerAt: a.Cuando, Action: a.Accion}, a.Cuando)
		}
	}
	return out, nil
}

// estadoDeSerie es hasta dónde se han visto los avisos de una serie y, si el último se
// pospuso, ese.
func estadoDeSerie(s *model.Snapshot, objeto string) (time.Time, *api.Reminder, error) {
	row, ok := s.Row("reminder", idDeSerie(objeto))
	if !ok || s.Deleted(row) {
		return time.Time{}, nil, nil
	}
	var v struct {
		api.Reminder
		Vista     time.Time  `json:"seen_until"`
		Dismissed *time.Time `json:"dismissed_at"`
	}
	if json.Unmarshal(row.JSON, &v) != nil {
		return time.Time{}, nil, model.ErrSnapshot
	}
	if v.Dismissed != nil {
		return v.Vista, nil, nil
	}
	return v.Vista, &v.Reminder, nil
}

// tocarSerie guarda que la persona ha descartado (`pospuesto` cero) o pospuesto hasta
// `pospuesto` el aviso `id` de una serie. Falso si no es de ninguna.
func (r *Repository) tocarSerie(s *model.Snapshot, id string, pospuesto time.Time) (model.Aggregate, bool, error) {
	ahora := time.Now().UTC()
	// Los que se ven ahora, y los que vienen que ya se puedan estar enseñando: el
	// dispositivo deja programados los de un mes.
	lista, err := avisosDeSeries(s, ahora.Add(-ventanaVencidos), ahora.Add(ventanaVencidos))
	if err != nil {
		return model.Aggregate{}, false, err
	}
	i := slices.IndexFunc(lista, func(a avisoDeSerie) bool { return a.ID == id })
	if i < 0 {
		return model.Aggregate{}, false, nil
	}
	aviso := lista[i]
	campos := map[string]any{
		"owner_sub": r.scope.Subject, "calendar_id": aviso.calendario, "object_id": aviso.objeto, "event_id": aviso.EventID,
		"uid": aviso.UID, "summary": aviso.Summary, "dtstart": aviso.DTStart, "action": aviso.Action,
		"trigger_at": aviso.TriggerAt, "seen_until": aviso.visto, "dismissed_at": ahora, "deleted_at": nil,
	}
	if !pospuesto.IsZero() {
		campos["trigger_at"], campos["dismissed_at"] = pospuesto, nil
	}
	a, err := s.Edit("object_state", aviso.objeto)
	if err != nil {
		return a, true, err
	}
	fila := idDeSerie(aviso.objeto)
	for j, row := range a.Rows {
		if row.Kind == "reminder" && row.ID == fila {
			a.Rows[j], err = patch(row, campos)
			return a, true, err
		}
	}
	campos["created_at"] = ahora
	row, err := newRow(r.scope, "reminder", fila, campos)
	if err != nil {
		return a, true, err
	}
	a.Rows = append(a.Rows, row)
	return a, true, nil
}

// recordatoriosEntre son los no descartados que suenan en (desde, hasta]: los que tienen
// fila y los de las repeticiones, sin orden.
func (r *Repository) recordatoriosEntre(s *model.Snapshot, desde, hasta time.Time) ([]api.Reminder, error) {
	result := []api.Reminder{}
	for _, row := range s.RowsOf("reminder") {
		if s.Deleted(row) {
			continue
		}
		var value struct {
			api.Reminder
			Owner     string     `json:"owner_sub"`
			Object    string     `json:"object_id"`
			Dismissed *time.Time `json:"dismissed_at"`
		}
		if json.Unmarshal(row.JSON, &value) != nil {
			return nil, model.ErrSnapshot
		}
		if value.Owner != r.scope.Subject || value.Dismissed != nil || value.TriggerAt.After(hasta) || !value.TriggerAt.After(desde) ||
			row.ID == idDeSerie(value.Object) {
			continue
		}
		ev, err := findEvent(s, value.EventID)
		if err != nil {
			continue
		}
		value.Location, value.AllDay = ev.Location, ev.AllDay
		result = append(result, value.Reminder)
	}
	series, err := avisosDeSeries(s, desde, hasta)
	if err != nil {
		return nil, err
	}
	for _, a := range series {
		result = append(result, a.Reminder)
	}
	return result, nil
}

// Reminders son los vencidos en el último día, del más reciente al más antiguo.
func (r *Repository) Reminders(ctx context.Context) ([]api.Reminder, error) {
	s, err := r.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	result, err := r.recordatoriosEntre(s, now.Add(-ventanaVencidos), now)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(result, func(a, b api.Reminder) int {
		if n := b.TriggerAt.Compare(a.TriggerAt); n != 0 {
			return n
		}
		return strings.Compare(b.ID, a.ID)
	})
	return result[:min(len(result), 50)], nil
}

// UpcomingReminders son los que sonarán en los próximos `dias` días, del más cercano al
// más lejano (api.CalendarProximosData).
func (r *Repository) UpcomingReminders(ctx context.Context, dias int) ([]api.Reminder, error) {
	if dias < 1 || dias > api.MaxDiasProximos {
		return nil, invalid()
	}
	s, err := r.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	result, err := r.recordatoriosEntre(s, now, now.AddDate(0, 0, dias))
	if err != nil {
		return nil, err
	}
	slices.SortFunc(result, func(a, b api.Reminder) int {
		if n := a.TriggerAt.Compare(b.TriggerAt); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	return result[:min(len(result), 100)], nil
}
