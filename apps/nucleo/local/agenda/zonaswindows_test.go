// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package agenda

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-ical"
)

// Un evento de Outlook lleva el nombre de Windows de su zona, y go-ical no lo conoce: la
// agenda lo lee con [calical.FechaDe], como Calendar, y no se queda sin su hora ni al
// mandarlo, ni al subirlo, ni al apuntar la respuesta a una de sus ocurrencias.
func TestLosEventosDeOutlookConSuZonaDeWindows(t *testing.T) {
	const datos = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Microsoft Corporation//Outlook 16.0 MIMEDIR//EN\r\nBEGIN:VEVENT\r\nUID:o@x\r\nDTSTAMP:20260701T000000Z\r\n" +
		"DTSTART;TZID=Romance Standard Time:20260713T100000\r\nDTEND;TZID=Romance Standard Time:20260713T110000\r\nRRULE:FREQ=DAILY;COUNT=5\r\n" +
		"EXDATE;TZID=Romance Standard Time:20260714T100000\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	r, err := leerReunion(datos)
	if err != nil {
		t.Fatal(err)
	}
	las := func(dia, hora int) time.Time { return time.Date(2026, 7, dia, hora, 0, 0, 0, time.UTC) }
	if !r.inicio.Equal(las(13, 8)) || r.zona != "Europe/Paris" {
		t.Errorf("la invitación empieza %v en %q", r.inicio, r.zona)
	}
	maestro := principal(r.cal)
	ev := ical.Event{Component: maestro}
	if m, err := momentoDe(ev, ical.PropDateTimeEnd); err != nil || !m.T.Equal(las(13, 9)) || m.Zona != "Europe/Paris" {
		t.Errorf("acaba en %+v (%v)", m, err)
	}
	if f := fechasDe(ev); len(f) != 1 || !f[0].Equal(las(14, 8)) {
		t.Errorf("quitadas: %v", f)
	}
	ex := excepcionDe(maestro, las(15, 8))
	if ex == nil {
		t.Fatal("la del 15 no es una de sus ocurrencias")
	}
	for prop, quiero := range map[string]string{ical.PropRecurrenceID: "20260715T100000", ical.PropDateTimeStart: "20260715T100000", ical.PropDateTimeEnd: "20260715T110000"} {
		if got := ex.Props.Get(prop).Value; got != quiero {
			t.Errorf("%s de la excepción: %s, quiero %s", prop, got, quiero)
		}
	}
	respuesta := strings.NewReplacer("VERSION:2.0", "VERSION:2.0\r\nMETHOD:REPLY", "DTSTART", "ORGANIZER:mailto:a@x.eu\r\nATTENDEE;PARTSTAT=ACCEPTED:mailto:b@x.eu\r\nRECURRENCE-ID;TZID=Romance Standard Time:20260715T100000\r\nDTSTART").Replace(datos)
	if rs, err := leerRespuestas([]byte(respuesta)); err != nil || len(rs) != 1 || rs[0].recurrencia == nil || !rs[0].recurrencia.Equal(las(15, 8)) {
		t.Errorf("la respuesta a la del 15: %+v (%v)", rs, err)
	}
}
