// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendar_test

import (
	"context"
	"reflect"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen/almacenprueba"
)

// # La instantánea guardada (foto.go)
//
// Estas pruebas fallan con una instantánea guardada mal invalidada: que no vea lo que
// escribe otro repositorio sobre el mismo almacén, que tome por buena la candidata de
// una escritura propia que otro cruzó, o que la de después de escribir no sea la que da
// leer el almacén de cero.

func almacenDeCalendario(t *testing.T) *almacen.Recursos {
	t.Helper()
	rec, err := almacen.Abrir(context.Background(), t.TempDir(), "calendar", "instalacion-1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rec.Cerrar)
	return rec
}

// abrirCalendarioCon abre Calendar como `local/apps/calendar` (sus tres opciones) con
// cfg: el almacén de otro, otro Crypto sobre el mismo puerto u otro diario.
func abrirCalendarioCon(t *testing.T, cfg calendar.Config) *calendar.Repository {
	t.Helper()
	repo, err := repositorioDeCarga(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := almacen.Preparar(t.Context(), repo); err != nil {
		t.Fatal("preparar:", err)
	}
	return repo
}

// otroCalendario es otro repositorio sobre el almacén de rec, con su diario, como el de
// otro proceso: lo que lee al abrir es el almacén leído de cero.
func otroCalendario(t *testing.T, rec *almacen.Recursos) *calendar.Repository {
	t.Helper()
	otro := rec.Config
	otro.Journal = almacenprueba.OtroDiario(t)
	return abrirCalendarioCon(t, otro)
}

func titulosDe(t *testing.T, repo *calendar.Repository, cal string, desde time.Time) []string {
	t.Helper()
	inst, err := repo.Instances(t.Context(), cal, desde, desde.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(inst))
	for _, i := range inst {
		out = append(out, i.Event.Summary)
	}
	slices.Sort(out)
	return out
}

func eventoDe(titulo string, empieza time.Time) api.EventInput {
	return api.EventInput{Summary: titulo, Start: empieza, End: empieza.Add(time.Hour), TZID: "Europe/Madrid"}
}

var lunesDePrueba = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

// VISTO EN ROJO con PorRevision.De sin mirar la revisión: «A no ve el alta de B tras
// refrescar: []».
//
// Otro repositorio sobre el mismo almacén escribe: el primero lo ve en cuanto su motor lo
// ve (un refresco o una escritura suya), no el calendario que tenía guardado.
func TestElCalendarioGuardadoVeLoQueEscribeOtroRepositorio(t *testing.T) {
	ctx := t.Context()
	rec := almacenDeCalendario(t)
	a := abrirCalendarioCon(t, rec.Config)
	cal, err := a.CreateCalendar(ctx, api.CalendarInput{Name: "personal", Timezone: "Europe/Madrid"})
	if err != nil {
		t.Fatal(err)
	}
	if got := titulosDe(t, a, cal.ID, lunesDePrueba); len(got) != 0 {
		t.Fatal(got)
	}
	b := otroCalendario(t, rec)
	dentista, err := b.CreateEvent(ctx, cal.ID, eventoDe("Dentista", lunesDePrueba))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.RefreshPrivateData(ctx); err != nil {
		t.Fatal(err)
	}
	if got := titulosDe(t, a, cal.ID, lunesDePrueba); !slices.Equal(got, []string{"Dentista"}) {
		t.Fatal("A no ve el alta de B tras refrescar:", got)
	}
	if _, err := b.UpdateEvent(ctx, dentista.ID, eventoDe("Dentista (revisión)", lunesDePrueba)); err != nil {
		t.Fatal(err)
	}
	// La escritura de A refresca su catálogo antes de preparar: ve el cambio de B.
	if _, err := a.CreateEvent(ctx, cal.ID, eventoDe("Clase de inglés", lunesDePrueba.Add(3*time.Hour))); err != nil {
		t.Fatal(err)
	}
	if got := titulosDe(t, a, cal.ID, lunesDePrueba); !slices.Equal(got, []string{"Clase de inglés", "Dentista (revisión)"}) {
		t.Fatal("A no ve el cambio de B tras escribir:", got)
	}
	visto, err := a.GetEvent(ctx, dentista.ID)
	if err != nil || visto.Summary != "Dentista (revisión)" {
		t.Fatal(visto, err)
	}
}

// VISTO EN ROJO con anotarEscritura guardando la candidata en la revisión que hubiera,
// sin preguntar a PublishedSince: «A se quedó con su candidata y no ve lo que B escribió
// en medio: [Ana]».
//
// Si otro escribe mientras A publica su alta, la candidata de A (sin lo del otro) no es el
// calendario de después: A lo relee y ve las dos altas.
func TestUnaEscrituraCruzadaNoDejaGuardadaLaCandidataDelCalendario(t *testing.T) {
	ctx := t.Context()
	rec := almacenDeCalendario(t)
	puerto := &almacenprueba.Cruce{Puerto: rec.Puerto}
	conCruce := rec.Config
	conCruce.Crypto = puerto
	a := abrirCalendarioCon(t, conCruce)
	b := otroCalendario(t, rec)
	cal, err := a.CreateCalendar(ctx, api.CalendarInput{Name: "personal", Timezone: "Europe/Madrid"})
	if err != nil {
		t.Fatal(err)
	}
	if got := titulosDe(t, a, cal.ID, lunesDePrueba); len(got) != 0 {
		t.Fatal(got)
	}
	if err := b.RefreshPrivateData(ctx); err != nil {
		t.Fatal(err)
	}
	var errB error
	puerto.Antes(func() { _, errB = b.CreateEvent(ctx, cal.ID, eventoDe("Bruno", lunesDePrueba)) })
	if _, err := a.CreateEvent(ctx, cal.ID, eventoDe("Ana", lunesDePrueba.Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
	if errB != nil {
		t.Fatal("B no escribió en medio:", errB)
	}
	if got := titulosDe(t, a, cal.ID, lunesDePrueba); !slices.Equal(got, []string{"Ana", "Bruno"}) {
		t.Fatal("A se quedó con su candidata y no ve lo que B escribió en medio:", got)
	}
}

// vistasDelCalendario es lo que la pantalla le lee a un repositorio: las filas tal cual,
// los calendarios, las ocurrencias de cada uno, cada evento, su exportación, los
// recordatorios que tocan y una búsqueda.
type vistasDelCalendario struct {
	Filas         []model.Row
	Calendarios   []api.Calendar
	Instancias    [][]api.Instance
	Eventos       []api.Event
	Exportado     []string
	Recordatorios []api.Reminder
	Busqueda      []api.Event
}

func leerCalendario(t *testing.T, repo *calendar.Repository, desde time.Time) vistasDelCalendario {
	t.Helper()
	ctx := t.Context()
	var v vistasDelCalendario
	foto, err := repo.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	v.Filas = foto.Rows()
	if v.Calendarios, err = repo.List(ctx); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Calendarios {
		inst, err := repo.Instances(ctx, c.ID, desde, desde.AddDate(0, 12, 0))
		if err != nil {
			t.Fatal(err)
		}
		v.Instancias = append(v.Instancias, inst)
		for _, i := range inst {
			ev, err := repo.GetEvent(ctx, i.Event.ID)
			if err != nil {
				t.Fatal(err)
			}
			v.Eventos = append(v.Eventos, ev)
		}
		ics, err := repo.ExportICS(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		v.Exportado = append(v.Exportado, string(ics))
	}
	if v.Recordatorios, err = repo.Reminders(ctx); err != nil {
		t.Fatal(err)
	}
	if v.Busqueda, err = repo.SearchEvents(ctx, "e", 100); err != nil {
		t.Fatal(err)
	}
	return v
}

// VISTO EN ROJO guardando tras cada escritura la instantánea de antes en lugar de la
// candidata: «crear los calendarios: la instantánea guardada no es la releída».
//
// Tras cualquier escritura, la instantánea guardada (la candidata de la escritura o la
// releída) es la misma que la que lee de cero otro repositorio sobre el mismo almacén:
// calendarios, altas con asistentes y recordatorios, series, cambiar un evento y una
// serie, partirla, recortarla, aplazar y descartar un recordatorio, importar, borrar un
// evento y un calendario entero.
func TestLaInstantaneaGuardadaEsLaMismaQueReleerla(t *testing.T) {
	ctx := t.Context()
	rec := almacenDeCalendario(t)
	repo := abrirCalendarioCon(t, rec.Config)
	// La ventana empieza un mes antes de hoy: el recordatorio de hoy entra en
	// Reminders, que solo da los de las últimas 24 horas.
	desde := time.Now().UTC().Truncate(time.Hour).AddDate(0, -1, 0)
	var salta time.Time // cuándo salta el recordatorio
	comprobar := func(paso string) {
		t.Helper()
		antes := time.Now()
		got, want := leerCalendario(t, repo, desde), leerCalendario(t, otroCalendario(t, rec), desde)
		// Si ha saltado entre las dos lecturas, una lo da y la otra no: se leen otra vez.
		if antes.Before(salta) && !time.Now().Before(salta) {
			got, want = leerCalendario(t, repo, desde), leerCalendario(t, otroCalendario(t, rec), desde)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: la instantánea guardada no es la releída\nguardada: %+v\nreleída:  %+v", paso, got, want)
		}
	}
	trabajo, err := repo.CreateCalendar(ctx, api.CalendarInput{Name: "trabajo", DisplayName: "Trabajo", Timezone: "Europe/Madrid"})
	if err != nil {
		t.Fatal(err)
	}
	casa, err := repo.CreateCalendar(ctx, api.CalendarInput{Name: "casa", DisplayName: "Casa", Timezone: "Europe/Madrid"})
	if err != nil {
		t.Fatal(err)
	}
	comprobar("crear los calendarios")

	equipo := eventoDe("Reunión de equipo", desde.AddDate(0, 0, 7))
	equipo.RRule = "FREQ=WEEKLY;COUNT=10"
	equipo.Attendees = []api.Attendee{
		{Email: "marta@ejemplo.org", CommonName: "Marta", Role: "REQ-PARTICIPANT", PartStat: "NEEDS-ACTION", RSVP: true},
		{Email: "luis@ejemplo.org", Role: "OPT-PARTICIPANT", PartStat: "ACCEPTED"},
	}
	serie, err := repo.CreateEvent(ctx, trabajo.ID, equipo)
	if err != nil {
		t.Fatal(err)
	}
	// Un recordatorio se crea si aún no ha saltado y Reminders lo da cuando ya ha
	// saltado: este salta dentro de un par de segundos, y se espera a que salte.
	salta = time.Now().Add(2 * time.Second).Truncate(time.Second)
	pronto := eventoDe("Llamada con la gestoría", salta.Add(10*time.Minute))
	pronto.Reminders = &[]int{10}
	llamada, err := repo.CreateEvent(ctx, trabajo.ID, pronto)
	if err != nil {
		t.Fatal(err)
	}
	dentista, err := repo.CreateEvent(ctx, casa.ID, eventoDe("Dentista", desde.AddDate(0, 0, 3)))
	if err != nil {
		t.Fatal(err)
	}
	comprobar("altas")

	equipo.Summary = "Reunión de equipo (sala 2)"
	equipo.Attendees = equipo.Attendees[:1]
	if _, err := repo.UpdateEvent(ctx, serie.ID, equipo); err != nil {
		t.Fatal(err)
	}
	comprobar("cambiar la serie y quitar un asistente")

	tercera := equipo.Start.AddDate(0, 0, 14)
	suelta := eventoDe("Reunión de equipo (solo esta)", tercera.Add(time.Hour))
	if _, err := repo.DividirSerie(ctx, trabajo.ID, serie.UID, tercera, api.RecorteExcluir, suelta); err != nil {
		t.Fatal(err)
	}
	comprobar("partir la serie")

	if err := repo.AmendRecurrence(ctx, trabajo.ID, serie.UID, equipo.Start.AddDate(0, 0, 49), api.RecorteHasta); err != nil {
		t.Fatal(err)
	}
	comprobar("recortar la serie")

	time.Sleep(time.Until(salta) + 50*time.Millisecond)
	avisos, err := repo.Reminders(ctx)
	if err != nil || len(avisos) != 1 || avisos[0].EventID != llamada.ID {
		t.Fatal("el recordatorio de la llamada no toca:", avisos, err)
	}
	if _, err := repo.SnoozeReminder(ctx, avisos[0].ID, 5); err != nil {
		t.Fatal(err)
	}
	comprobar("aplazar un recordatorio")
	if err := repo.DismissReminder(ctx, avisos[0].ID); err != nil {
		t.Fatal(err)
	}
	comprobar("descartar un recordatorio")

	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//prueba//ES\r\n" +
		"BEGIN:VEVENT\r\nUID:importado@prueba\r\nDTSTAMP:20260101T000000Z\r\nDTSTART:" + desde.AddDate(0, 0, 10).Format("20060102T150405Z") +
		"\r\nDURATION:PT1H\r\nSUMMARY:Entrega del proyecto\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	if _, err := repo.ImportICS(ctx, casa.ID, []byte(ics)); err != nil {
		t.Fatal(err)
	}
	comprobar("importar")

	if err := repo.DeleteEvent(ctx, dentista.ID); err != nil {
		t.Fatal(err)
	}
	comprobar("borrar un evento")
	if _, err := repo.UpdateCalendar(ctx, casa.ID, api.CalendarInput{DisplayName: "Hogar", Timezone: "Europe/Madrid"}); err != nil {
		t.Fatal(err)
	}
	comprobar("renombrar un calendario")
	if err := repo.DeleteCalendar(ctx, casa.ID); err != nil {
		t.Fatal(err)
	}
	comprobar("borrar un calendario")
}
