// SPDX-License-Identifier: Apache-2.0
package calendar

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
	calendarical "git.sytue.eu/sytue/one/apps/nucleo/calendar/ical"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
)

func missing() error {
	return &api.Error{Status: http.StatusNotFound, Body: "private_calendar_resource_not_found"}
}

func invalid() error {
	return &api.Error{Status: http.StatusBadRequest, Body: "private_calendar_input_invalid"}
}

func ownCalendar(s *model.Snapshot, id string, writable bool) (model.Row, error) {
	row, ok := s.Row("calendar", id)
	if !ok || s.Deleted(row) {
		return model.Row{}, missing()
	}
	var value event.Calendar
	if json.Unmarshal(row.JSON, &value) != nil {
		return model.Row{}, model.ErrSnapshot
	}
	if value.OwnerSub != s.Scope().Subject {
		return model.Row{}, missing()
	}
	if writable && value.ReadOnly {
		return model.Row{}, event.ErrReadOnly
	}
	return row, nil
}

func calendarView(row model.Row) (api.Calendar, error) {
	var result api.Calendar
	if json.Unmarshal(row.JSON, &result) != nil {
		return result, model.ErrSnapshot
	}
	return result, nil
}

func (r *Repository) List(ctx context.Context) ([]api.Calendar, error) {
	s, err := r.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	result := []api.Calendar{}
	for _, row := range s.RowsOf("calendar") {
		if s.Deleted(row) {
			continue
		}
		if _, err := ownCalendar(s, row.ID, false); err != nil {
			continue
		}
		v, err := calendarView(row)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	slices.SortFunc(result, func(a, b api.Calendar) int {
		if a.IsDefault != b.IsDefault {
			if a.IsDefault {
				return -1
			}
			return 1
		}
		if n := strings.Compare(a.Name, b.Name); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	return result, nil
}

// events son los eventos no borrados de los calendarios propios (o solo de calendar),
// con sus asistentes, por su inicio y su id. Los da la instantánea ya descodificados
// (model.Snapshot.Eventos); cada calendario se comprueba una vez y no una por evento.
func events(s *model.Snapshot, calendar string) ([]event.Event, error) {
	return eventsDonde(s, calendar, nil)
}

// eventsDonde es events con solo los eventos que cumplen f (model.EventosDonde): se mira
// cada uno sin copiarlo y se copian solo los que la cumplen.
func eventsDonde(s *model.Snapshot, calendar string, f func(ev *event.Event, texto func() string) bool) ([]event.Event, error) {
	var deEse uuid.UUID
	if calendar != "" {
		id, ok := uuidExacto(calendar)
		if !ok {
			// Ningún evento es de ese calendario: el suyo se escribe así (ev.CalendarID.String()).
			return []event.Event{}, nil
		}
		deEse = id
	}
	propio := map[uuid.UUID]bool{}
	result := s.EventosDonde(func(ev *event.Event, texto func() string) bool {
		if calendar != "" && ev.CalendarID != deEse {
			return false
		}
		ok, visto := propio[ev.CalendarID]
		if !visto {
			_, err := ownCalendar(s, ev.CalendarID.String(), false)
			ok = err == nil
			propio[ev.CalendarID] = ok
		}
		return ok && (f == nil || f(ev, texto))
	})
	// Por el id en bytes: el mismo orden que su texto (hexadecimal en minúsculas, con los
	// guiones siempre en el mismo sitio), sin escribirlo en cada comparación.
	slices.SortFunc(result, func(a, b event.Event) int {
		if n := a.DTStart.Compare(b.DTStart); n != 0 {
			return n
		}
		return bytes.Compare(a.ID[:], b.ID[:])
	})
	return result, nil
}

// uuidExacto es el UUID que se escribe exactamente como s, si lo hay: antes se comparaba
// el calendario como texto, y un UUID en mayúsculas o entre llaves no era el de ningún
// evento aunque uuid.Parse lo acepte.
func uuidExacto(s string) (uuid.UUID, bool) {
	id, err := uuid.Parse(s)
	return id, err == nil && id.String() == s
}

func eventView(ev event.Event) (api.Event, error) {
	raw, err := json.Marshal(ev)
	if err != nil {
		return api.Event{}, err
	}
	defer clear(raw)
	var v api.Event
	if json.Unmarshal(raw, &v) != nil {
		return v, model.ErrSnapshot
	}
	return v, nil
}

// findEvent es el evento id de events(s, ""), sin leer los demás.
func findEvent(s *model.Snapshot, id string) (event.Event, error) {
	ev, ok := s.Evento(id)
	if !ok {
		return event.Event{}, missing()
	}
	if _, err := ownCalendar(s, ev.CalendarID.String(), false); err != nil {
		return event.Event{}, missing()
	}
	return ev, nil
}

func objectData(row model.Row) (string, error) {
	var value struct {
		Data string `json:"data"`
	}
	if json.Unmarshal(row.JSON, &value) != nil || value.Data == "" {
		return "", model.ErrSnapshot
	}
	return value.Data, nil
}

func (r *Repository) GetEvent(ctx context.Context, id string) (api.Event, error) {
	s, err := r.Snapshot(ctx)
	if err != nil {
		return api.Event{}, err
	}
	ev, err := findEvent(s, id)
	if err != nil {
		return api.Event{}, err
	}
	result, err := eventView(ev)
	if err != nil {
		return result, err
	}
	row, ok := s.Row("object", ev.ObjectID.String())
	if !ok {
		return result, model.ErrSnapshot
	}
	data, err := objectData(row)
	if err != nil {
		return result, err
	}
	reminders := calendarical.Recordatorios(data)
	result.Reminders = &reminders
	return result, nil
}

// EventICS es el recurso iCalendar del evento tal cual se guardó: «Descargar .ics».
func (r *Repository) EventICS(ctx context.Context, id string) ([]byte, error) {
	s, err := r.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	ev, err := findEvent(s, id)
	if err != nil {
		return nil, err
	}
	row, ok := s.Row("object", ev.ObjectID.String())
	if !ok {
		return nil, model.ErrSnapshot
	}
	data, err := objectData(row)
	if err != nil {
		return nil, err
	}
	return []byte(data), nil
}

func validWindow(from, to time.Time) bool {
	return !from.IsZero() && to.After(from) && to.Sub(from) <= 366*24*time.Hour
}

func (r *Repository) Instances(ctx context.Context, calendar string, from, to time.Time) ([]api.Instance, error) {
	if !validWindow(from, to) {
		return nil, event.ErrInvalidRange
	}
	s, err := r.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := ownCalendar(s, calendar, false); err != nil {
		return nil, err
	}
	// Solo los que cuentan en la ventana: lo mismo que expandirlos todos.
	all, err := eventsDonde(s, calendar, func(ev *event.Event, _ func() string) bool { return ev.CuentaEnLaVentana(from, to) })
	if err != nil {
		return nil, err
	}
	result := []api.Instance{}
	for _, instance := range event.ExpandEvents(all, from, to) {
		v, err := eventView(instance.Event)
		if err != nil {
			return nil, err
		}
		result = append(result, api.Instance{Event: v, Start: instance.Start, End: instance.End})
	}
	return result, nil
}

func (r *Repository) SearchEvents(ctx context.Context, text string, limit int) ([]api.Event, error) {
	page, err := r.SearchEventsPage(ctx, text, limit, "")
	return page.Events, err
}

func (r *Repository) SearchEventsPage(ctx context.Context, text string, limit int, cursor string) (api.Busqueda, error) {
	s, err := r.Snapshot(ctx)
	if err != nil {
		return api.Busqueda{}, err
	}
	text = buscar.Plegar(strings.TrimSpace(text))
	if len(text) < 2 {
		if cursor != "" {
			return api.Busqueda{}, invalid()
		}
		return api.Busqueda{Events: []api.Event{}}, nil
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	// Solo se copian los que casan, mirando su texto ya plegado (model.EventosDonde), y
	// las excepciones de una serie no salen: casa la serie.
	matches, err := eventsDonde(s, "", func(ev *event.Event, texto func() string) bool {
		return ev.RecurrenceID == nil && strings.Contains(texto(), text)
	})
	if err != nil {
		return api.Busqueda{}, err
	}

	sum := sha256.Sum256([]byte(r.scope.Tenant + "\x00" + r.scope.Subject + "\x00" + text))
	binding := hex.EncodeToString(sum[:]) + ":"
	start := 0
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || len(raw) > 256 || !strings.HasPrefix(string(raw), binding) {
			return api.Busqueda{}, invalid()
		}
		id := strings.TrimPrefix(string(raw), binding)
		found := false
		for i, ev := range matches {
			if ev.ID.String() == id {
				start = i + 1
				found = true
				break
			}
		}
		if !found {
			return api.Busqueda{}, invalid()
		}
	}
	result := api.Busqueda{Events: []api.Event{}}
	end := min(start+limit, len(matches))
	for _, ev := range matches[start:end] {
		v, err := eventView(ev)
		if err != nil {
			return api.Busqueda{}, err
		}
		result.Events = append(result.Events, v)
	}
	if end < len(matches) {
		result.Siguiente = base64.RawURLEncoding.EncodeToString([]byte(binding + matches[end-1].ID.String()))
	}
	return result, nil
}

func (r *Repository) ExportICS(ctx context.Context, calendar string) ([]byte, error) {
	s, err := r.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	row, err := ownCalendar(s, calendar, false)
	if err != nil {
		return nil, err
	}
	v, err := calendarView(row)
	if err != nil {
		return nil, err
	}
	objects := []string{}
	for _, row := range s.RowsOf("object") {
		if s.Deleted(row) {
			continue
		}
		var rel struct {
			Calendar string `json:"calendar_id"`
		}
		if json.Unmarshal(row.JSON, &rel) != nil {
			return nil, model.ErrSnapshot
		}
		if rel.Calendar != calendar {
			continue
		}
		data, err := objectData(row)
		if err != nil {
			return nil, err
		}
		objects = append(objects, data)
	}
	return []byte(event.UnirICS(v.Title(), objects)), nil
}

func (r *Repository) SuggestSlots(ctx context.Context, from, to time.Time, minutes int, zone, start, end string, weekdays bool) ([]api.Hueco, error) {
	if !validWindow(from, to) || minutes <= 0 || minutes > 1440 {
		return nil, event.ErrInvalidRange
	}
	if zone == "" {
		zone = "UTC"
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, invalid()
	}

	ws, err := parseClock(start)
	if err != nil {
		return nil, err
	}
	we, err := parseClock(end)
	if err != nil || we <= ws {
		return nil, invalid()
	}
	s, err := r.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	all, err := events(s, "")
	if err != nil {
		return nil, err
	}
	// UID is unique per calendar, so expand independently to keep overrides in
	// calendars with the same UID from suppressing each other's occurrences.
	byCalendar := map[string][]event.Event{}
	for _, ev := range all {
		id := ev.CalendarID.String()
		byCalendar[id] = append(byCalendar[id], ev)
	}
	busy := []event.FreeBusyPeriod{}
	for _, list := range byCalendar {
		busy = append(busy, event.FreeBusy(event.ExpandEvents(list, from, to), from, to)...)
	}
	slots := event.SuggestFreeSlots(busy, from, to, loc, event.WorkingHours{StartMin: ws, EndMin: we, WeekdaysOnly: weekdays}, time.Duration(minutes)*time.Minute, 50)
	result := make([]api.Hueco, len(slots))
	for i, v := range slots {
		result[i] = api.Hueco{Start: v.Start, End: v.End}
	}
	return result, nil
}

func parseClock(value string) (int, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, invalid()
	}
	h, e := strconv.Atoi(parts[0])
	if e != nil || h < 0 || h > 23 {
		return 0, invalid()
	}
	m, e := strconv.Atoi(parts[1])
	if e != nil || m < 0 || m > 59 {
		return 0, invalid()
	}
	return h*60 + m, nil
}
