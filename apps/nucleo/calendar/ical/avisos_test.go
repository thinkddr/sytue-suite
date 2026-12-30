// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ical

import (
	"strings"
	"testing"
	"time"
)

const quinceAntes = "BEGIN:VALARM\nACTION:DISPLAY\nTRIGGER:-PT15M\nEND:VALARM\n"

// recursoConAvisos monta un VCALENDAR con esos VEVENT (su cuerpo, sin BEGIN ni UID).
func recursoConAvisos(eventos ...string) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Sytue//Pruebas//ES\n")
	for _, e := range eventos {
		b.WriteString("BEGIN:VEVENT\nUID:serie@sytue\n" + e + "END:VEVENT\n")
	}
	b.WriteString("END:VCALENDAR\n")
	return strings.ReplaceAll(b.String(), "\n", "\r\n")
}

func momento(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func horasDe(avisos []Aviso) []string {
	out := make([]string, 0, len(avisos))
	for _, a := range avisos {
		out = append(out, a.Cuando.Format("01-02T15:04")+">"+a.Ocurrencia.DTStart.Format("01-02T15:04"))
	}
	return out
}

func mismasHoras(t *testing.T, avisos []Aviso, quiero ...string) {
	t.Helper()
	if hay := horasDe(avisos); strings.Join(hay, " ") != strings.Join(quiero, " ") {
		t.Fatalf("avisos = %v, quiero %v", hay, quiero)
	}
}

// El fallo de siempre: una serie avisaba en su primera repetición y nunca más.
func TestLaSerieAvisaEnCadaRepeticion(t *testing.T) {
	data := recursoConAvisos("DTSTART:20260706T100000Z\nDTEND:20260706T110000Z\nRRULE:FREQ=WEEKLY\nSUMMARY:Semanal\n" + quinceAntes)
	avisos, err := AvisosEntre(data, momento(t, "2026-07-10T00:00:00Z"), momento(t, "2026-07-28T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	mismasHoras(t, avisos, "07-13T09:45>07-13T10:00", "07-20T09:45>07-20T10:00", "07-27T09:45>07-27T10:00")
	if avisos[0].Ocurrencia.Summary != "Semanal" || !avisos[0].Ocurrencia.DTEnd.Equal(momento(t, "2026-07-13T11:00:00Z")) {
		t.Errorf("la ocurrencia no es la de su semana: %+v", avisos[0].Ocurrencia)
	}
}

func TestLosAvisosRespetanLoQuitadoYLoCambiado(t *testing.T) {
	data := recursoConAvisos(
		"DTSTART:20260706T100000Z\nDTEND:20260706T110000Z\nRRULE:FREQ=WEEKLY\nEXDATE:20260713T100000Z\nSUMMARY:Semanal\n"+quinceAntes,
		// La del 20 se pasó a las 16:00 y avisa una hora antes; la del 27 se canceló.
		"RECURRENCE-ID:20260720T100000Z\nDTSTART:20260720T160000Z\nDTEND:20260720T170000Z\nSUMMARY:Movida\nLOCATION:Sala 2\n"+
			"BEGIN:VALARM\nACTION:DISPLAY\nTRIGGER:-PT1H\nEND:VALARM\n",
		"RECURRENCE-ID:20260727T100000Z\nDTSTART:20260727T100000Z\nDTEND:20260727T110000Z\nSTATUS:CANCELLED\n"+quinceAntes,
	)
	avisos, err := AvisosEntre(data, momento(t, "2026-07-07T00:00:00Z"), momento(t, "2026-08-04T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	mismasHoras(t, avisos, "07-20T15:00>07-20T16:00", "08-03T09:45>08-03T10:00")
	if o := avisos[0].Ocurrencia; o.Summary != "Movida" || o.Location != "Sala 2" {
		t.Errorf("la repetición cambiada no avisa con lo suyo: %+v", o)
	}
}

// Una serie a las nueve de Madrid avisa a las nueve menos cuarto de Madrid en verano y en
// invierno, no a la misma hora UTC.
func TestLosAvisosSiguenLaHoraDeSuZona(t *testing.T) {
	data := recursoConAvisos("DTSTART;TZID=Europe/Madrid:20261019T090000\nDTEND;TZID=Europe/Madrid:20261019T100000\nRRULE:FREQ=WEEKLY\n" + quinceAntes)
	avisos, err := AvisosEntre(data, momento(t, "2026-10-18T00:00:00Z"), momento(t, "2026-10-27T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	mismasHoras(t, avisos, "10-19T06:45>10-19T07:00", "10-26T07:45>10-26T08:00")
}

func TestProximosAvisos(t *testing.T) {
	semanal := recursoConAvisos("DTSTART:20260706T100000Z\nDTEND:20260706T110000Z\nRRULE:FREQ=WEEKLY;COUNT=3\n" + quinceAntes +
		"BEGIN:VALARM\nACTION:DISPLAY\nTRIGGER:-P1D\nEND:VALARM\n")
	proximos := func(data, despues string) []Aviso {
		t.Helper()
		avisos, err := ProximosAvisos(data, momento(t, despues))
		if err != nil {
			t.Fatal(err)
		}
		return avisos
	}
	// De los dos que tiene, el que suena antes; y justo al sonar, el que sigue.
	mismasHoras(t, proximos(semanal, "2026-07-06T09:45:00Z"), "07-12T10:00>07-13T10:00")
	mismasHoras(t, proximos(semanal, "2026-07-12T10:00:00Z"), "07-13T09:45>07-13T10:00")
	mismasHoras(t, proximos(semanal, "2026-07-20T09:45:00Z")) // la serie se acabó

	// Lo anual y lo de cada cuatro años también encuentra el suyo.
	mismasHoras(t, proximos(recursoConAvisos("DTSTART:20260706T100000Z\nDTEND:20260706T110000Z\nRRULE:FREQ=YEARLY\n"+quinceAntes),
		"2026-07-07T00:00:00Z"), "07-06T09:45>07-06T10:00")

	// Una alarma a hora fija suena una vez, no en cada repetición.
	fija := recursoConAvisos("DTSTART:20260706T100000Z\nDTEND:20260706T110000Z\nRRULE:FREQ=DAILY\n" +
		"BEGIN:VALARM\nACTION:DISPLAY\nTRIGGER;VALUE=DATE-TIME:20260706T080000Z\nEND:VALARM\n")
	mismasHoras(t, proximos(fija, "2026-07-01T00:00:00Z"), "07-06T08:00>07-06T10:00")
	mismasHoras(t, proximos(fija, "2026-07-06T08:00:00Z"))
}

func TestDosAlarmasALaVezSonUnAviso(t *testing.T) {
	data := recursoConAvisos("DTSTART:20260706T100000Z\nDTEND:20260706T110000Z\n" + quinceAntes +
		"BEGIN:VALARM\nACTION:EMAIL\nTRIGGER:-PT15M\nEND:VALARM\n")
	avisos, err := AvisosEntre(data, momento(t, "2026-07-01T00:00:00Z"), momento(t, "2026-08-01T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	mismasHoras(t, avisos, "07-06T09:45>07-06T10:00")
	if avisos[0].Accion != "DISPLAY" {
		t.Errorf("acción = %q", avisos[0].Accion)
	}
}
