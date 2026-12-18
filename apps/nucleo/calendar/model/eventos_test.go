// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # Lo de antes, como referencia
//
// La instantánea ya no recorre ni descodifica todas las filas para saber de quién es
// cada una, si está borrada o qué evento es (eventos.go, la prueba de carga del almacén).
// Estas pruebas comparan lo de ahora con lo que hacía antes, escrito aquí tal cual era,
// sobre un grafo con varios calendarios, objetos borrados, excepciones de una serie,
// asistentes borrados, recordatorios, invitaciones y avisos.

// objectRowsDeAntes es el objectRows de antes: recorre y descodifica todas las filas.
func objectRowsDeAntes(scope storage.Scope, rows map[string]Row, id string) (map[string]bool, error) {
	owned := map[string]bool{rowKey("object", id): true}
	events := map[string]bool{}
	for key, row := range rows {
		if row.Kind != "event" && row.Kind != "reminder" {
			continue
		}
		rel, err := decodeRow(scope, row)
		if err != nil {
			return nil, err
		}
		if rel.Object == id {
			owned[key] = true
			if row.Kind == "event" {
				events[row.ID] = true
			}
		}
	}
	for key, row := range rows {
		if row.Kind != "attendee" {
			continue
		}
		rel, err := decodeRow(scope, row)
		if err != nil {
			return nil, err
		}
		if events[rel.Event] {
			owned[key] = true
		}
	}
	return owned, nil
}

// borradaDeAntes es el Deleted de antes: descodifica la fila y las de sus padres.
func borradaDeAntes(s *Snapshot, row Row) bool {
	rel, err := decodeRow(s.scope, row)
	if err != nil || rel.DeletedAt != nil {
		return true
	}
	if row.Kind == "attendee" {
		parent, ok := s.rows[rowKey("event", rel.Event)]
		return !ok || borradaDeAntes(s, parent)
	}
	for _, padre := range []string{rowKey("calendar", rel.Calendar), rowKey("object", rel.Object)} {
		parent, ok := s.rows[padre]
		if !ok {
			continue
		}
		var v struct {
			DeletedAt *time.Time `json:"deleted_at"`
		}
		if json.Unmarshal(parent.JSON, &v) != nil || v.DeletedAt != nil {
			return true
		}
	}
	return false
}

// eventosDeAntes es lo que las consultas de Calendar leían de Rows: cada evento no
// borrado con sus asistentes no borrados, en el orden de Rows.
func eventosDeAntes(t *testing.T, s *Snapshot) map[string]event.Event {
	t.Helper()
	result := map[string]event.Event{}
	for _, row := range s.Rows() {
		if row.Kind != "event" || borradaDeAntes(s, row) {
			continue
		}
		var ev event.Event
		if err := json.Unmarshal(row.JSON, &ev); err != nil {
			t.Fatal(err)
		}
		ev.Attendees = nil
		result[row.ID] = ev
	}
	for _, row := range s.Rows() {
		if row.Kind != "attendee" || borradaDeAntes(s, row) {
			continue
		}
		var a struct {
			event.Attendee
			Event string `json:"event_id"`
		}
		if err := json.Unmarshal(row.JSON, &a); err != nil {
			t.Fatal(err)
		}
		if ev, ok := result[a.Event]; ok {
			ev.Attendees = append(ev.Attendees, a.Attendee)
			result[a.Event] = ev
		}
	}
	return result
}

// grafo es una instantánea con dos calendarios (el segundo, borrado) y objetos con
// eventos, excepciones, asistentes (alguno borrado), recordatorios, una invitación y un
// aviso; un objeto de cada cinco está borrado.
func grafo(t *testing.T, objetos int) (*Snapshot, []string) {
	t.Helper()
	n := 100
	siguiente := func() int { n++; return n }
	borrado := "2026-10-29T09:00:00Z"
	calendarios := []int{siguiente(), siguiente()}
	rows := []Row{
		fixtureRow(t, "calendar", calendarios[0], map[string]any{"owner_sub": "alice", "name": "personal", "ctag": fixtureID(siguiente()), "sync_token": 1}),
		fixtureRow(t, "calendar", calendarios[1], map[string]any{"owner_sub": "alice", "name": "trabajo", "ctag": fixtureID(siguiente()), "sync_token": 1, "deleted_at": borrado}),
	}
	ids := make([]string, 0, objetos)
	for i := range objetos {
		cal := fixtureID(calendarios[i%2])
		obj := siguiente()
		ids = append(ids, fixtureID(obj))
		uid := fmt.Sprintf("u%d", i)
		data := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:" + uid + "\r\nDTSTART;TZID=Europe/Madrid:20261030T090000\r\nRRULE:FREQ=WEEKLY;COUNT=10\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
		campos := map[string]any{"calendar_id": cal, "uid": uid, "resource_name": uid + ".ics", "component": "VEVENT", "data": data, "size_bytes": len(data), "etag": fixtureID(siguiente())}
		if i%5 == 4 {
			campos["deleted_at"] = borrado
		}
		rows = append(rows, fixtureRow(t, "object", obj, campos))
		inicio := time.Date(2026, 10, 1+i, 8, 0, 0, 0, time.UTC)
		evento := func(recurrencia *time.Time) int {
			ev := siguiente()
			campos := map[string]any{"calendar_id": cal, "object_id": fixtureID(obj), "uid": uid, "summary": fmt.Sprintf("Evento %d", i), "dtstart": inicio, "dtend": inicio.Add(time.Hour), "tzid": "Europe/Madrid", "all_day": false, "status": "CONFIRMED", "classification": "PUBLIC", "transp": "OPAQUE", "rrule": "FREQ=WEEKLY;COUNT=10", "rdate": []time.Time{inicio.AddDate(0, 3, 0)}}
			if recurrencia != nil {
				campos["recurrence_id"] = *recurrencia
				delete(campos, "rrule")
			}
			rows = append(rows, fixtureRow(t, "event", ev, campos))
			for j := range 2 {
				asistente := map[string]any{"event_id": fixtureID(ev), "email": fmt.Sprintf("p%d@example.invalid", j), "role": "REQ-PARTICIPANT", "partstat": "ACCEPTED", "cutype": "INDIVIDUAL", "rsvp": true}
				if j == 1 && i%4 == 0 {
					asistente["deleted_at"] = borrado
				}
				rows = append(rows, fixtureRow(t, "attendee", siguiente(), asistente))
			}
			return ev
		}
		maestro := evento(nil)
		if i%3 == 0 {
			r := inicio.AddDate(0, 0, 7)
			evento(&r)
		}
		if i%2 == 0 {
			rows = append(rows, fixtureRow(t, "reminder", siguiente(), map[string]any{"owner_sub": "alice", "calendar_id": cal, "object_id": fixtureID(obj), "event_id": fixtureID(maestro), "uid": uid, "trigger_at": inicio.Add(-15 * time.Minute), "action": "DISPLAY"}))
		}
		if i == 1 {
			rows = append(rows,
				fixtureRow(t, "invitation", siguiente(), map[string]any{"event_id": fixtureID(maestro), "uid": uid, "recipient": "bob@example.invalid", "recipient_sub": "bob", "method": "REQUEST", "status": "pending", "data": data}),
				fixtureRow(t, "outbox", siguiente(), map[string]any{"type": "calendar.reminder.due", "payload": map[string]any{"event_id": fixtureID(maestro)}}))
		}
	}
	s, err := NewSnapshot(fixtureScope(), rows)
	if err != nil {
		t.Fatal(err)
	}
	return s, ids
}

// porID son los eventos por su id (Eventos no los da en ningún orden).
func porID(eventos []event.Event) map[string]event.Event {
	m := map[string]event.Event{}
	for _, ev := range eventos {
		m[ev.ID.String()] = ev
	}
	return m
}

// VISTO EN ROJO con propiosDe sin los asistentes: «filas del objeto
// 11111111-1111-4111-8111-000000000105: 4, antes 8».
func TestPropiosDeEsLoQueDabaRecorrerLasFilas(t *testing.T) {
	s, ids := grafo(t, 12)
	for _, id := range append(ids, fixtureID(999)) {
		want, err := objectRowsDeAntes(s.scope, s.rows, id)
		if err != nil {
			t.Fatal(err)
		}
		got := s.filasDelAgregado("object", id)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("filas del objeto %s: %d, antes %d", id, len(got), len(want))
		}
	}
}

// VISTO EN ROJO con borrada sin mirar el evento de un asistente: «Deleted(attendee
// 11111111-1111-4111-8111-000000000117) = false, antes true»; con Eventos sin mirar si
// el asistente está borrado: «Eventos da 7 eventos y antes se leían 7, o alguno
// distinto»; y con RowsOf ordenado al revés: «RowsOf(calendar): 2 filas, antes 2 o en
// otro orden».
func TestEventosYDeletedSonLoQueDabaLeerLasFilas(t *testing.T) {
	s, _ := grafo(t, 12)
	for _, row := range s.Rows() {
		if got, want := s.Deleted(row), borradaDeAntes(s, row); got != want {
			t.Fatalf("Deleted(%s %s) = %v, antes %v", row.Kind, row.ID, got, want)
		}
	}
	want := eventosDeAntes(t, s)
	got := porID(s.Eventos())
	if len(want) == 0 || !reflect.DeepEqual(got, want) {
		t.Fatalf("Eventos da %d eventos y antes se leían %d, o alguno distinto", len(got), len(want))
	}
	for _, row := range s.RowsOf("event") {
		ev, ok := s.Evento(row.ID)
		antes, estaba := want[row.ID]
		if ok != estaba || ok && !reflect.DeepEqual(ev, antes) {
			t.Fatalf("Evento(%s) = %v, %v; antes %v, %v", row.ID, ev.Summary, ok, antes.Summary, estaba)
		}
	}
	if _, ok := s.Evento(fixtureID(999)); ok {
		t.Fatal("Evento da uno que no existe")
	}
	for _, kind := range []string{"calendar", "object", "event", "attendee", "reminder", "invitation", "outbox"} {
		var antes []Row
		for _, row := range s.Rows() {
			if row.Kind == kind {
				antes = append(antes, row)
			}
		}
		if got := s.RowsOf(kind); !reflect.DeepEqual(got, antes) {
			t.Fatalf("RowsOf(%s): %d filas, antes %d o en otro orden", kind, len(got), len(antes))
		}
	}
}

// Varios cambios a la vez dan lo mismo que aplicarlos uno a uno, cada uno sobre lo que
// dejó el anterior: las filas de cada objeto se toman de la instantánea de partida.
//
// VISTO EN ROJO con WithAggregates sin los asistentes del objeto: «calendar: invalid or
// incomplete private snapshot».
func TestVariosCambiosALaVezEsAplicarlosUnoAUno(t *testing.T) {
	s, ids := grafo(t, 12)
	quienes := []string{ids[0], ids[3], ids[6], ids[7]}
	cambios := make([]Aggregate, 0, len(quienes))
	for i, id := range quienes {
		a, err := s.Edit("object_state", id)
		if err != nil {
			t.Fatal(err)
		}
		for j, row := range a.Rows {
			switch {
			case row.Kind == "event":
				a.Rows[j] = rewrite(t, row, "summary", fmt.Sprintf("cambiado %d", i))
			case row.Kind == "attendee" && i == 1:
				a.Rows[j] = rewrite(t, row, "deleted_at", "2026-11-01T00:00:00Z")
			}
		}
		cambios = append(cambios, a)
	}
	juntos, err := s.WithAggregates(cambios)
	if err != nil {
		t.Fatal(err)
	}
	uno := s
	for _, a := range cambios {
		if uno, err = uno.WithAggregates([]Aggregate{a}); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(juntos.Rows(), uno.Rows()) {
		t.Fatal("aplicar los cambios juntos no da lo mismo que uno a uno")
	}
	if got, want := porID(juntos.Eventos()), eventosDeAntes(t, juntos); !reflect.DeepEqual(got, want) {
		t.Fatal("los eventos tras los cambios no son los que se leen de las filas")
	}
	// Un cambio que se deja una fila suya sigue sin valer, junto a otros o solo.
	corto := cambios[2]
	corto.Rows = slices.DeleteFunc(slices.Clone(corto.Rows), func(r Row) bool { return r.Kind == "attendee" })
	if _, err := s.WithAggregates([]Aggregate{cambios[0], corto}); err == nil {
		t.Fatal("un cambio que se deja a sus asistentes vale")
	}
}

// Componer una instantánea derivada no vuelve a descodificar las filas que no cambian:
// comparten lo ya leído de la de partida.
//
// VISTO EN ROJO componiendo sin lo ya leído (todo se descodifica otra vez):
// «"attendee\x0011111111-1111-4111-8111-000000000150" no cambió y se volvió a
// descodificar».
func TestComponerNoVuelveADescodificarLoQueNoCambia(t *testing.T) {
	s, ids := grafo(t, 12)
	a, err := s.Edit("object_state", ids[0])
	if err != nil {
		t.Fatal(err)
	}
	cambiadas := map[string]bool{}
	for j, row := range a.Rows {
		if row.Kind == "event" {
			a.Rows[j] = rewrite(t, row, "summary", "cambiado")
		}
		cambiadas[rowKey(row.Kind, row.ID)] = true
	}
	next, err := s.WithAggregates([]Aggregate{a})
	if err != nil {
		t.Fatal(err)
	}
	for key, rel := range next.rels {
		antes, ok := s.rels[key]
		if !ok {
			t.Fatalf("%q no estaba", key)
		}
		if cambiadas[key] && rel == antes {
			t.Fatalf("%q cambió y sigue con lo leído de antes", key)
		}
		if !cambiadas[key] && rel != antes {
			t.Fatalf("%q no cambió y se volvió a descodificar", key)
		}
	}
}

// Lo que dan las consultas son copias: cambiarlo no cambia la instantánea.
//
// VISTO EN ROJO con clonarEvento compartiendo las RDATE: «cambiar lo que dan las
// consultas cambia lo que vuelven a dar».
func TestLasConsultasDanCopias(t *testing.T) {
	s, _ := grafo(t, 6)
	antes := eventosDeAntes(t, s)
	for _, ev := range s.Eventos() {
		tocar(&ev)
	}
	for id := range antes {
		ev, _ := s.Evento(id)
		tocar(&ev)
	}
	for _, row := range s.RowsOf("event") {
		clear(row.JSON)
	}
	if !reflect.DeepEqual(eventosDeAntes(t, s), antes) {
		t.Fatal("cambiar lo que dan las consultas cambia las filas de la instantánea")
	}
	if !reflect.DeepEqual(porID(s.Eventos()), antes) {
		t.Fatal("cambiar lo que dan las consultas cambia lo que vuelven a dar")
	}
}

func tocar(ev *event.Event) {
	for i := range ev.RDate {
		ev.RDate[i] = time.Time{}
	}
	for i := range ev.ExDate {
		ev.ExDate[i] = time.Time{}
	}
	if ev.RecurrenceID != nil {
		*ev.RecurrenceID = time.Time{}
	}
	for i := range ev.Attendees {
		ev.Attendees[i].Email = "tocado"
	}
}

// Las claves únicas de cada fila son las de antes: dos filas vivas con la misma no
// componen, y una borrada no cuenta.
//
// VISTO EN ROJO sin comprobar las claves únicas: «dos asistentes vivos con el mismo
// correo componen».
func TestLasClavesUnicasSiguenSiendoLasDeAntes(t *testing.T) {
	s, ids := grafo(t, 6)
	a, err := s.Edit("object_state", ids[1])
	if err != nil {
		t.Fatal(err)
	}
	// Un segundo asistente con el correo del primero, en el mismo evento.
	var ev string
	for _, row := range a.Rows {
		if row.Kind == "event" {
			ev = row.ID
			break
		}
	}
	repetido := fixtureRow(t, "attendee", 9000, map[string]any{"event_id": ev, "email": "P0@example.invalid", "role": "REQ-PARTICIPANT", "partstat": "ACCEPTED"})
	a.Rows = append(a.Rows, repetido)
	if _, err := s.WithAggregates([]Aggregate{a}); err == nil {
		t.Fatal("dos asistentes vivos con el mismo correo componen")
	}
	a.Rows[len(a.Rows)-1] = rewrite(t, repetido, "deleted_at", "2026-11-01T00:00:00Z")
	if _, err := s.WithAggregates([]Aggregate{a}); err != nil {
		t.Fatal("uno borrado con el mismo correo no compone:", err)
	}
}

// Validar solo lo que pueden cambiar los objetos acepta y rechaza lo mismo que validarlo
// todo (NewSnapshot sobre las filas de después), y da las mismas filas. Cada caso dice
// además si se acepta, para que no pasen todos por rechazarse los dos por otro motivo.
//
// VISTO EN ROJO, siempre con «validando solo los objetos: …; validándolo todo: …»:
//   - sin revalidar invitaciones y outbox, en «cambiar el UID de un objeto con invitación»
//     (solo los objetos lo daba por bueno);
//   - sin el choque de claves únicas, en «repetir el UID de otro objeto vivo» (ídem);
//   - sin quitar las claves de lo reemplazado, en «tomar el UID que otro acaba de soltar»
//     (solo los objetos lo rechazaba y validándolo todo, no).
func TestValidarSoloLosObjetosEsValidarloTodo(t *testing.T) {
	s, ids := grafo(t, 12)
	conCampo := func(s *Snapshot, id, campo string, valor any) Aggregate {
		a, err := s.Edit("object_state", id)
		if err != nil {
			t.Fatal(err)
		}
		for j, row := range a.Rows {
			switch {
			case campo == "summary" && row.Kind != "event", row.Kind == "attendee":
				continue
			case campo == "uid" && row.Kind == "object":
				// El UID va también dentro del iCalendar, y tiene que coincidir.
				var campos struct {
					UID  string `json:"uid"`
					Data string `json:"data"`
				}
				if err := json.Unmarshal(row.JSON, &campos); err != nil {
					t.Fatal(err)
				}
				data := strings.Replace(campos.Data, "UID:"+campos.UID+"\r\n", "UID:"+valor.(string)+"\r\n", 1)
				row = rewrite(t, rewrite(t, row, "data", data), "size_bytes", len(data))
			}
			a.Rows[j] = rewrite(t, row, campo, valor)
		}
		return a
	}
	// El objeto 0 suelta su UID, para que otro del mismo calendario lo tome después.
	soltado, err := s.WithAggregates([]Aggregate{conCampo(s, ids[0], "uid", "x")})
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		nombre string
		base   *Snapshot
		cambio Aggregate
		vale   bool
	}{
		// El objeto 1 tiene una invitación a su evento con su UID.
		{"cambiar el UID de un objeto con invitación", s, conCampo(s, ids[1], "uid", "nuevo"), false},
		{"cambiar el UID de uno sin invitación", s, conCampo(s, ids[2], "uid", "nuevo"), true},
		// u0 está en el mismo calendario que el objeto 2 (los pares, en el primero).
		{"repetir el UID de otro objeto vivo", s, conCampo(s, ids[2], "uid", "u0"), false},
		// u4 está borrado: su UID no cuenta.
		{"repetir el UID de uno borrado", s, conCampo(s, ids[0], "uid", "u4"), true},
		{"tomar el UID que otro acaba de soltar", soltado, conCampo(soltado, ids[2], "uid", "u0"), true},
		{"mover un objeto a otro calendario", s, conCampo(s, ids[2], "calendar_id", s.RowsOf("calendar")[1].ID), true},
		{"cambiar el título", s, conCampo(s, ids[3], "summary", "otro"), true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, errSolo := c.base.WithAggregates([]Aggregate{c.cambio})
			// Las filas de después, sin pasar por WithAggregates: las de base sin las del
			// objeto (como las encontraba antes) y con las del cambio.
			suyas, err := objectRowsDeAntes(c.base.scope, c.base.rows, c.cambio.ID)
			if err != nil {
				t.Fatal(err)
			}
			var despues []Row
			for _, row := range c.base.Rows() {
				if !suyas[rowKey(row.Kind, row.ID)] {
					despues = append(despues, row)
				}
			}
			despues = append(despues, c.cambio.Rows...)
			want, errTodo := NewSnapshot(c.base.scope, despues)
			if (errSolo == nil) != (errTodo == nil) {
				t.Fatalf("validando solo los objetos: %v; validándolo todo: %v", errSolo, errTodo)
			}
			if (errTodo == nil) != c.vale {
				t.Fatalf("el caso no es el que se quería probar: %v", errTodo)
			}
			if errSolo == nil && !reflect.DeepEqual(got.Rows(), want.Rows()) {
				t.Fatal("las filas no son las mismas")
			}
		})
	}
}

// clavesUnicasDeAntes es clavesUnicas de antes, tal cual era: volvía a descodificar la
// fila para sacar sus claves únicas.
func clavesUnicasDeAntes(row Row) ([]string, error) {
	var v struct {
		Owner        string     `json:"owner_sub"`
		Name         string     `json:"name"`
		Calendar     string     `json:"calendar_id"`
		Object       string     `json:"object_id"`
		Event        string     `json:"event_id"`
		UID          string     `json:"uid"`
		Resource     string     `json:"resource_name"`
		Email        string     `json:"email"`
		GranteeEmail string     `json:"grantee_email"`
		GranteeSub   string     `json:"grantee_sub"`
		Default      bool       `json:"is_default"`
		DeletedAt    *time.Time `json:"deleted_at"`
		RecurrenceID *time.Time `json:"recurrence_id"`
	}
	if json.Unmarshal(row.JSON, &v) != nil {
		return nil, ErrSnapshot
	}
	if v.DeletedAt != nil {
		return nil, nil
	}
	keys := []string{}
	switch row.Kind {
	case "calendar":
		keys = append(keys, "calendar-name\x00"+v.Owner+"\x00"+strings.ToLower(v.Name))
		if v.Default {
			keys = append(keys, "calendar-default\x00"+v.Owner)
		}
	case "object":
		keys = append(keys, "object-uid\x00"+v.Calendar+"\x00"+v.UID, "object-resource\x00"+v.Calendar+"\x00"+v.Resource)
	case "event":
		instance := "master"
		if v.RecurrenceID != nil {
			instance = v.RecurrenceID.UTC().Format(time.RFC3339Nano)
		}
		keys = append(keys, "event-instance\x00"+v.Object+"\x00"+instance)
	case "attendee":
		keys = append(keys, "attendee\x00"+v.Event+"\x00"+strings.ToLower(v.Email))
	case "subscription":
		keys = append(keys, "subscription\x00"+v.Calendar)
	case "share":
		keys = append(keys, "share\x00"+v.Calendar+"\x00"+v.GranteeEmail+"\x00"+v.GranteeSub)
	case "resource":
		keys = append(keys, "resource\x00"+v.Calendar)
	}
	return keys, nil
}

// Las claves únicas que pone decodeRow, de la misma pasada que la relación, son las que
// daba volver a descodificar la fila (clavesUnicasDeAntes), en filas de todas las clases,
// vivas y borradas, con ocurrencias y con un calendario por defecto. Y una fila con un
// campo de las claves de otro tipo se rechaza como entonces, sea o no de las que lo usan.
//
// VISTO EN ROJO: sin pasar a minúsculas el correo de un asistente («attendee …: claves
// [… Bob@Example.INVALID] en vez de [… bob@example.invalid]»); sacándolo de otro campo,
// ya al construir el grafo («invalid or incomplete private snapshot»); y descodificando
// los campos de las claves aparte sin mirar si se puede («event …: con "name" de otro
// tipo se acepta», y lo mismo con los demás).
func TestLasClavesSalenDeLaMismaPasada(t *testing.T) {
	s, _ := grafo(t, 6)
	filas := fixtureRows(t)
	for _, row := range s.rows {
		filas = append(filas, row)
	}
	var vivo, conEmail Row
	for _, row := range filas {
		switch {
		case row.Kind == "calendar" && !strings.Contains(string(row.JSON), "deleted_at"):
			filas = append(filas, rewrite(t, row, "is_default", true))
		case row.Kind == "object":
			vivo = rewrite(t, row, "deleted_at", nil)
		case row.Kind == "attendee":
			conEmail = rewrite(t, row, "email", "Bob@Example.INVALID")
		}
	}
	filas = append(filas, vivo, conEmail)
	clases := map[string]bool{}
	for _, row := range filas {
		rel, err := decodeRow(s.scope, row)
		if err != nil {
			t.Fatalf("%s %s: %v", row.Kind, row.ID, err)
		}
		antes, err := clavesUnicasDeAntes(row)
		if err != nil {
			t.Fatalf("%s %s, como antes: %v", row.Kind, row.ID, err)
		}
		if !slices.Equal(rel.unicas, antes) || (rel.unicas == nil) != (antes == nil) {
			t.Errorf("%s %s: claves %q en vez de %q", row.Kind, row.ID, rel.unicas, antes)
		}
		clases[row.Kind] = true
	}
	if len(clases) != 11 {
		t.Fatalf("solo se han probado filas de %d clases: %v", len(clases), clases)
	}
	otroTipo := map[string]any{"name": 5, "resource_name": 5, "email": 5, "grantee_email": 5, "grantee_sub": 5, "is_default": "sí", "recurrence_id": "no es una fecha"}
	for _, row := range filas {
		if row.Kind != "event" && row.Kind != "attendee" && row.Kind != "reminder" {
			continue
		}
		for campo, valor := range otroTipo {
			mal := rewrite(t, row, campo, valor)
			if _, err := clavesUnicasDeAntes(mal); err == nil {
				t.Fatalf("%s %s: con %q de otro tipo, antes también se aceptaba", row.Kind, row.ID, campo)
			}
			if _, err := decodeRow(s.scope, mal); err == nil {
				t.Errorf("%s %s: con %q de otro tipo se acepta", row.Kind, row.ID, campo)
			}
		}
	}
}
