// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package alarm extrae los disparos (TRIGGER) de los VALARM de un recurso
// iCalendar y los resuelve a instantes absolutos, para que el store precompute
// la cola de recordatorios (calendar_reminders) que consume el worker de avisos.
//
// Paquete hoja: solo depende de emersion/go-ical (MIT) y de la stdlib; no importa
// store ni caldav (evita ciclos). Clean-room sobre RFC 5545 3.6.6 / 3.8.6.3.
package alarm

import (
	"strings"
	"time"

	"github.com/emersion/go-ical"
)

// Trigger es el disparo absoluto de un VALARM: cuándo avisar y con qué ACTION
// (DISPLAY/EMAIL/AUDIO). At está en UTC.
type Trigger struct {
	At     time.Time
	Action string
}

// Alarma es un VALARM leído y sin resolver: cuándo suena depende de la ocurrencia, y en
// una serie hay una por repetición (ical.AvisosEntre).
type Alarma struct {
	// Accion es DISPLAY, EMAIL o AUDIO; vacía si el VALARM no la trae.
	Accion string
	// fija es el instante de un TRIGGER;VALUE=DATE-TIME; cero si es relativo.
	fija time.Time
	// desplazamiento es la DURATION, casi siempre negativa, desde el inicio o el final.
	desplazamiento time.Duration
	alFinal        bool
}

// Fija dice si suena a una hora puesta a mano y no respecto al evento: en una serie, una
// sola vez y no en cada repetición.
func (a Alarma) Fija() bool { return !a.fija.IsZero() }

// En es cuándo suena para una ocurrencia que va de `inicio` a `fin`, en UTC.
func (a Alarma) En(inicio, fin time.Time) time.Time {
	if a.Fija() {
		return a.fija
	}
	if a.alFinal {
		return fin.Add(a.desplazamiento).UTC()
	}
	return inicio.Add(a.desplazamiento).UTC()
}

// De lee los VALARM de un VEVENT. Los que no traen un TRIGGER legible se ignoran
// (best-effort): un recordatorio ilegible no debe impedir guardar el evento.
func De(evento *ical.Component) []Alarma {
	var out []Alarma
	for _, sub := range evento.Children {
		if sub.Name != ical.CompAlarm {
			continue
		}
		a, ok := leer(sub)
		if ok {
			out = append(out, a)
		}
	}
	return out
}

// leer interpreta un VALARM. El TRIGGER puede ser:
//   - una DURATION relativa (por defecto a DTSTART; a DTEND si RELATED=END), o
//   - un instante absoluto (VALUE=DATE-TIME).
func leer(alarma *ical.Component) (Alarma, bool) {
	p := alarma.Props.Get(ical.PropTrigger)
	if p == nil {
		return Alarma{}, false
	}
	var a Alarma
	if accion := alarma.Props.Get(ical.PropAction); accion != nil {
		a.Accion = strings.ToUpper(strings.TrimSpace(accion.Value))
	}
	if p.ValueType() == ical.ValueDateTime {
		t, err := p.DateTime(time.UTC)
		a.fija = t.UTC()
		return a, err == nil && a.Fija()
	}
	d, err := p.Duration()
	if err != nil {
		return Alarma{}, false
	}
	a.desplazamiento = d
	a.alFinal = strings.EqualFold(p.Params.Get(ical.ParamRelated), "END")
	return a, true
}

// Triggers resuelve los disparos de los VALARM del VEVENT maestro (el primero) del
// recurso, dados su DTSTART y DTEND: los de UNA ocurrencia. Los de una serie los da
// ical.AvisosEntre. Devuelve error solo si el propio VCALENDAR no decodifica.
func Triggers(icalData string, dtstart, dtend time.Time) ([]Trigger, error) {
	cal, err := ical.NewDecoder(strings.NewReader(icalData)).Decode()
	if err != nil {
		return nil, err
	}
	for _, comp := range cal.Children {
		if comp.Name != ical.CompEvent {
			continue
		}
		var out []Trigger
		for _, a := range De(comp) {
			out = append(out, Trigger{At: a.En(dtstart, dtend), Action: a.Accion})
		}
		return out, nil // solo el VEVENT maestro
	}
	return nil, nil
}
