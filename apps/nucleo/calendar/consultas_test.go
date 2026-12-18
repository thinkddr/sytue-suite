// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendar

import (
	"context"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
)

// # Las consultas filtradas son las de recorrerlo todo
//
// La semana de la pantalla y las dos búsquedas copiaban todos los eventos y se quedaban
// con los suyos; ahora miran cada evento sin copiarlo (eventsDonde) y la búsqueda mira su
// texto ya plegado. Estas pruebas comparan con lo de antes, que se queda aquí como
// referencia.

// matchingEventsDeAntes es como buscaba SearchEventsPage antes: plegando el texto de
// cada evento en cada búsqueda.
func matchingEventsDeAntes(all []event.Event, text string) []event.Event {
	matches := []event.Event{}
	for _, ev := range all {
		if ev.RecurrenceID != nil {
			continue
		}
		terms := ev.Summary + " " + ev.Description + " " + ev.Location + " " + ev.Organizer
		for _, a := range ev.Attendees {
			terms += " " + a.Email + " " + a.CommonName
		}
		if strings.Contains(buscar.Plegar(terms), text) {
			matches = append(matches, ev)
		}
	}
	return matches
}

// eventsDeAntes es como leía events los eventos de un calendario (o de todos): copiándolos
// todos y quedándose con los de los calendarios propios.
func eventsDeAntes(s *model.Snapshot, calendar string) []event.Event {
	result := []event.Event{}
	for _, ev := range s.Eventos() {
		id := ev.CalendarID.String()
		if calendar != "" && id != calendar {
			continue
		}
		if _, err := ownCalendar(s, id, false); err == nil {
			result = append(result, ev)
		}
	}
	slices.SortFunc(result, func(a, b event.Event) int {
		if n := a.DTStart.Compare(b.DTStart); n != 0 {
			return n
		}
		return strings.Compare(a.ID.String(), b.ID.String())
	})
	return result
}

const icsDeConsultas = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//prueba//ES\r\n" +
	// Una serie semanal con una ocurrencia movida a otra semana: la excepción tiene que
	// quitarle esa ocurrencia aunque ya no caiga en la semana que se pide.
	"BEGIN:VEVENT\r\nUID:serie@prueba\r\nDTSTAMP:20260101T000000Z\r\nDTSTART;TZID=Europe/Madrid:20260105T090000\r\nDTEND;TZID=Europe/Madrid:20260105T100000\r\n" +
	"RRULE:FREQ=WEEKLY;COUNT=20\r\nSUMMARY:Reunión de equipo\r\nLOCATION:Sala 2\r\nORGANIZER;CN=Jefa:mailto:jefa@ejemplo.org\r\n" +
	"ATTENDEE;CN=José Álvarez;PARTSTAT=ACCEPTED:mailto:jose@ejemplo.org\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:serie@prueba\r\nDTSTAMP:20260101T000000Z\r\nRECURRENCE-ID;TZID=Europe/Madrid:20260119T090000\r\n" +
	"DTSTART;TZID=Europe/Madrid:20260302T150000\r\nDTEND;TZID=Europe/Madrid:20260302T160000\r\nSUMMARY:Reunión movida\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:rdate@prueba\r\nDTSTAMP:20260101T000000Z\r\nDTSTART:20260210T120000Z\r\nDTEND:20260210T130000Z\r\n" +
	"RDATE:20260310T120000Z,20260415T120000Z\r\nSUMMARY:Revisión del presupuesto\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:vacaciones@prueba\r\nDTSTAMP:20260101T000000Z\r\nDTSTART;VALUE=DATE:20260330\r\nDTEND;VALUE=DATE:20260406\r\nSUMMARY:Vacaciones de Semana Santa\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:guardia@prueba\r\nDTSTAMP:20260101T000000Z\r\nDTSTART:20260111T230000Z\r\nDTEND:20260112T010000Z\r\nSUMMARY:Guardia\r\nEND:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

// repositorioDeConsultas son tres calendarios: uno con el .ics de arriba y eventos
// sueltos, otro con más (algunos borrados, con asistentes con tildes) y uno borrado con
// los suyos.
func repositorioDeConsultas(t *testing.T) *Repository {
	t.Helper()
	ctx := t.Context()
	rec, err := almacen.Abrir(context.Background(), t.TempDir(), "calendar", "instalacion-1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rec.Cerrar)
	r, err := New(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := almacen.Preparar(ctx, r); err != nil {
		t.Fatal(err)
	}
	nombres := []string{"trabajo", "casa", "viejo"}
	cals := make([]api.Calendar, 0, len(nombres))
	for _, nombre := range nombres {
		c, err := r.CreateCalendar(ctx, api.CalendarInput{Name: nombre, Timezone: "Europe/Madrid"})
		if err != nil {
			t.Fatal(err)
		}
		cals = append(cals, c)
	}
	if _, err := r.ImportICS(ctx, cals[0].ID, []byte(icsDeConsultas)); err != nil {
		t.Fatal(err)
	}
	gente := []api.Attendee{{Email: "ana@ejemplo.org", CommonName: "Ana Núñez"}, {Email: "luis@ejemplo.org", CommonName: "Luis"}}
	azar := rand.New(rand.NewPCG(5, 6)) //nolint:gosec // G404: datos de prueba repetibles
	titulos := []string{"Comida con Marta", "Clase de inglés", "Dentista", "Llamada a la gestoría", "ÑOQUIS en casa"}
	for i := range 120 {
		c := cals[i%3]
		empieza := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC).Add(time.Duration(azar.IntN(24*180)) * time.Hour)
		in := api.EventInput{Summary: titulos[azar.IntN(len(titulos))], Start: empieza, End: empieza.Add(time.Duration(1+azar.IntN(30)) * time.Hour), TZID: "Europe/Madrid"}
		if i%4 == 0 {
			in.Attendees = gente[:1+azar.IntN(2)]
		}
		if i%10 == 0 {
			in.RRule = "FREQ=DAILY;COUNT=5"
		}
		if i%7 == 0 {
			in.AllDay = true
			in.Start = time.Date(empieza.Year(), empieza.Month(), empieza.Day(), 0, 0, 0, 0, time.UTC)
			in.End = in.Start.AddDate(0, 0, 1+azar.IntN(3))
		}
		ev, err := r.CreateEvent(ctx, c.ID, in)
		if err != nil {
			t.Fatal(fmt.Errorf("evento %d: %w", i, err))
		}
		if i%9 == 0 {
			if err := r.DeleteEvent(ctx, ev.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := r.DeleteCalendar(ctx, cals[2].ID); err != nil {
		t.Fatal(err)
	}
	return r
}

// VISTO EN ROJO, siempre en «… ocurrencias; expandiéndolo todo, …»: sin las excepciones
// en CuentaEnLaVentana («trabajo, 2026-01-19…: 3 ocurrencias; expandiéndolo todo, 2»: la
// movida a marzo dejaba de quitar la suya), sin las series («casa, 2026-01-19…: 4; …, 7»)
// y sin filtrar el calendario en eventsDonde («casa, 2025-12-29…: 2; …, 0»).
//
// La semana (y cualquier ventana) sale igual mirando solo los eventos que cuentan en ella
// (event.CuentaEnLaVentana) que expandiéndolos todos: con una serie con una ocurrencia
// movida fuera, una con RDATE, días completos de varios días, eventos que cruzan la
// medianoche y el cambio de hora, borrados y un calendario borrado.
func TestLaSemanaEsLaDeExpandirloTodo(t *testing.T) {
	r := repositorioDeConsultas(t)
	ctx := t.Context()
	s, err := r.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cals, err := r.List(ctx)
	if err != nil || len(cals) != 2 {
		t.Fatal(len(cals), err)
	}
	var ventanas [][2]time.Time
	for lunes := time.Date(2025, 12, 29, 0, 0, 0, 0, time.UTC); lunes.Before(time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC)); lunes = lunes.AddDate(0, 0, 7) {
		ventanas = append(ventanas, [2]time.Time{lunes, lunes.AddDate(0, 0, 7)})
	}
	ventanas = append(ventanas,
		[2]time.Time{time.Date(2026, 3, 29, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 30, 0, 0, 0, 0, time.UTC)},
		[2]time.Time{time.Date(2026, 1, 12, 0, 30, 0, 0, time.UTC), time.Date(2026, 1, 12, 0, 45, 0, 0, time.UTC)},
		[2]time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)},
	)
	vistas := 0
	for _, c := range cals {
		todos := eventsDeAntes(s, c.ID)
		for _, v := range ventanas {
			want := event.ExpandEvents(todos, v[0], v[1])
			got, err := r.Instances(ctx, c.ID, v[0], v[1])
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(want) {
				t.Fatalf("%s, %s–%s: %d ocurrencias; expandiéndolo todo, %d", c.Name, v[0], v[1], len(got), len(want))
			}
			for i := range want {
				vista, err := eventView(want[i].Event)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got[i], api.Instance{Event: vista, Start: want[i].Start, End: want[i].End}) {
					t.Fatalf("%s, %s–%s: la ocurrencia %d es otra:\n%+v\nexpandiéndolo todo:\n%+v", c.Name, v[0], v[1], i, got[i], want[i])
				}
			}
			vistas += len(want)
		}
	}
	if vistas < 200 {
		t.Fatal("la prueba casi no ve ocurrencias:", vistas)
	}
}

// VISTO EN ROJO con el texto sin los asistentes («"jose": 0; plegándolo todo, 1») y con
// el de cada asistente sin el espacio de delante («"jefa@ejemplo.org jose": 0; plegándolo
// todo, 1»).
//
// Buscar da lo mismo mirando el texto ya plegado que plegándolo todo en cada búsqueda: en
// títulos, lugares, el organizador y los asistentes, con tildes y eñes, en mayúsculas, a
// caballo entre dos campos, y con el tramo y el calendario de la búsqueda filtrada.
func TestBuscarEsLoDePlegarloTodo(t *testing.T) {
	r := repositorioDeConsultas(t)
	ctx := t.Context()
	s, err := r.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cals, err := r.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	todos := eventsDeAntes(s, "")
	vistos := 0
	for _, texto := range []string{"reunion", "REUNIÓN", "jose", "álvarez", "nunez", "ñoquis", "sala 2", "jefa@ejemplo.org jose", "ana@ejemplo.org ana", "ejemplo", "marta", "zz", "de"} {
		plegado := buscar.Plegar(strings.TrimSpace(texto))
		want := matchingEventsDeAntes(todos, plegado)
		got, err := r.SearchEventsPage(ctx, texto, 100, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Events) != min(len(want), 100) {
			t.Fatalf("%q: %d; plegándolo todo, %d", texto, len(got.Events), len(want))
		}
		for i, ev := range got.Events {
			if ev.ID != want[i].ID.String() {
				t.Fatalf("%q: el %d.º es %s; plegándolo todo, %s", texto, i, ev.Summary, want[i].Summary)
			}
		}
		vistos += len(want)
		// La filtrada: por calendario y por tramo.
		for _, c := range append([]string{""}, cals[0].ID, cals[1].ID) {
			f := api.FiltroBusqueda{Calendario: c, Desde: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Hasta: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)}
			deEse := eventsDeAntes(s, c)
			var wantF []event.Event
			for _, ev := range matchingEventsDeAntes(deEse, plegado) {
				if dentroDelTramo(ev, f.Desde, f.Hasta) {
					wantF = append(wantF, ev)
				}
			}
			gotF, err := r.SearchEventsFiltrada(ctx, texto, f, 100, "")
			if err != nil {
				t.Fatal(err)
			}
			if len(gotF.Events) != min(len(wantF), 100) {
				t.Fatalf("%q en %q: %d; plegándolo todo, %d", texto, c, len(gotF.Events), len(wantF))
			}
			for i, ev := range gotF.Events {
				if ev.ID != wantF[i].ID.String() {
					t.Fatalf("%q en %q: el %d.º es otro", texto, c, i)
				}
			}
		}
	}
	if vistos < 50 {
		t.Fatal("la prueba casi no encuentra nada:", vistos)
	}
}
