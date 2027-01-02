// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ical

import (
	"fmt"
	"sort"
	"time"

	"github.com/emersion/go-ical"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/alarm"
	domain "git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
)

// # Los avisos de una serie
//
// El VALARM de una serie suena en CADA repetición, no solo en la primera (RFC 5545
// 3.6.6). Aquí se resuelve qué ocurrencia avisa y cuándo, con el mismo motor que pinta el
// calendario (domain.ExpandEvents), para que lo usen el servidor, el almacén privado del
// dispositivo y lo que se deja programado en el sistema operativo.

// Aviso es un disparo de una ocurrencia concreta.
type Aviso struct {
	// Cuando suena, en UTC.
	Cuando time.Time
	// Accion es la ACTION del VALARM (DISPLAY, EMAIL, AUDIO); vacía si no la trae.
	Accion string
	// Ocurrencia es el evento con el inicio y el final de ESA repetición, y con lo suyo
	// (título, lugar) si es una excepción de la serie.
	Ocurrencia domain.Event
}

// ventanasDeBusqueda es cuánto se mira por delante para dar con el siguiente aviso: casi
// siempre basta la primera; la última cubre lo que se repite cada pocos años (un 29 de
// febrero).
var ventanasDeBusqueda = []time.Duration{40 * 24 * time.Hour, 400 * 24 * time.Hour, 9 * 366 * 24 * time.Hour}

// AvisosEntre son los avisos de un recurso que suenan en (despues, hasta], por orden:
// todas las repeticiones, con las quitadas (EXDATE) fuera y las cambiadas (RECURRENCE-ID)
// a su hora y con sus propios VALARM. Lo cancelado no avisa.
func AvisosEntre(data string, despues, hasta time.Time) ([]Aviso, error) {
	s, err := leerAvisos(data)
	if err != nil {
		return nil, err
	}
	return s.entre(despues, hasta), nil
}

// ProximosAvisos son los que suenan en el primer instante después de `despues` en que el
// recurso avisa: casi siempre uno. Vacío si ya no avisa más.
func ProximosAvisos(data string, despues time.Time) ([]Aviso, error) {
	s, err := leerAvisos(data)
	if err != nil {
		return nil, err
	}
	for _, v := range ventanasDeBusqueda {
		avisos := s.entre(despues, despues.Add(v))
		if len(avisos) == 0 {
			continue
		}
		n := 1
		for n < len(avisos) && avisos[n].Cuando.Equal(avisos[0].Cuando) {
			n++
		}
		return avisos[:n], nil
	}
	return nil, nil
}

// conAvisos es un recurso con las alarmas de cada uno de sus VEVENT, en el mismo orden.
type conAvisos struct {
	eventos []domain.Event
	alarmas [][]alarm.Alarma
}

func leerAvisos(data string) (conAvisos, error) {
	var s conAvisos
	cal, err := decodificar(data)
	if err != nil {
		return s, fmt.Errorf("ical: decodificar el recurso: %w", err)
	}
	for _, hijo := range cal.Children {
		if hijo.Name != ical.CompEvent {
			continue
		}
		in, err := eventInputFromICal(&ical.Event{Component: hijo})
		if err != nil {
			return s, err
		}
		s.eventos = append(s.eventos, domain.Event{
			UID: in.UID, Summary: in.Summary, Location: in.Location, ConferenceURL: in.ConferenceURL,
			DTStart: in.DTStart, DTEnd: in.DTEnd, TZID: in.TZID, AllDay: in.AllDay, Status: in.Status,
			RRule: in.RRule, RDate: in.RDate, ExDate: in.ExDate, RecurrenceID: in.RecurrenceID,
		})
		s.alarmas = append(s.alarmas, alarm.De(hijo))
	}
	return s, nil
}

func (s conAvisos) entre(despues, hasta time.Time) []Aviso {
	var out []Aviso
	pon := func(a alarm.Alarma, ev domain.Event) {
		if t := a.En(ev.DTStart, ev.DTEnd); t.After(despues) && !t.After(hasta) {
			out = append(out, Aviso{Cuando: t, Accion: a.Accion, Ocurrencia: ev})
		}
	}
	for i, ev := range s.eventos {
		if ev.Status == domain.StatusCancelled {
			continue
		}
		for _, a := range s.alarmas[i] {
			if a.Fija() || ev.RecurrenceID != nil || !ev.IsRecurring() {
				pon(a, ev)
				continue
			}
			// Los inicios cuyo aviso cae en el tramo: el tramo corrido lo que se adelanta
			// la alarma, con un segundo de más por cada lado (el corte exacto lo hace pon).
			adelanto := ev.DTStart.Sub(a.En(ev.DTStart, ev.DTEnd))
			for _, o := range domain.ExpandEvents(s.eventos, despues.Add(adelanto-time.Second), hasta.Add(adelanto+time.Second)) {
				if !o.IsOverride {
					pon(a, o.Event)
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Cuando.Equal(out[j].Cuando) {
			return out[i].Cuando.Before(out[j].Cuando)
		}
		return out[i].Ocurrencia.DTStart.Before(out[j].Ocurrencia.DTStart)
	})
	// Dos VALARM a la misma hora (DISPLAY y EMAIL, o repetidos por otro cliente) son un
	// solo aviso.
	unicos := out[:0]
	for _, a := range out {
		if n := len(unicos); n > 0 && unicos[n-1].Cuando.Equal(a.Cuando) && unicos[n-1].Ocurrencia.DTStart.Equal(a.Ocurrencia.DTStart) {
			continue
		}
		unicos = append(unicos, a)
	}
	return unicos
}
