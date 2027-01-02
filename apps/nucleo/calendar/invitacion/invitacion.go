// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package invitacion lee la invitación de calendario que trae un correo (iMIP, RFC 6047),
// para la tarjeta del lector de Mail: la de la suite y la de Sytue Office.
package invitacion

import (
	"bytes"
	"errors"
	"path"
	"strings"
	"time"

	"github.com/emersion/go-ical"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// Los METHOD de iTIP de una invitación y de lo que contesta un invitado.
const (
	metodoSolicitud = "REQUEST"
	MetodoRespuesta = "REPLY"
)

// ErrSin: no hay una invitación que se pueda contestar.
var ErrSin = errors.New("correo: el mensaje no trae una invitación")

// Invitacion es el resumen de la invitación que trae un correo.
type Invitacion struct {
	UID                            string
	Resumen, Lugar, Descripcion    string
	Organizador, NombreOrganizador string
	Inicio, Fin                    time.Time
	TodoElDia                      bool
	// Metodo es el METHOD del calendario: REQUEST es una invitación que se contesta;
	// CANCEL o PUBLISH solo se enseñan.
	Metodo string
	// ICS es el calendario tal como llegó.
	ICS []byte
}

// Contestable dice si se ofrece Sí/Quizá/No.
func (i Invitacion) Contestable() bool {
	return (i.Metodo == "" || i.Metodo == metodoSolicitud) && i.Organizador != ""
}

// EsRespuesta dice si el calendario del mensaje es la respuesta de un invitado (un REPLY),
// no una invitación: el lector no la enseña como tal.
func (i Invitacion) EsRespuesta() bool { return i.Metodo == MetodoRespuesta }

// EsCalendario dice si un adjunto es un iCalendar.
func EsCalendario(a eml.Adjunto) bool {
	t := strings.ToLower(a.Tipo)
	return t == "text/calendar" || t == "application/ics" || strings.EqualFold(path.Ext(a.Nombre), ".ics")
}

// Leer busca la invitación de un mensaje ya leído. Sin ninguna, false.
func Leer(m eml.Mensaje) (Invitacion, bool) {
	for _, a := range m.Adjuntos {
		if !EsCalendario(a) || len(a.Datos) == 0 {
			continue
		}
		if inv, err := Decodificar(a.Datos); err == nil {
			return inv, true
		}
	}
	return Invitacion{}, false
}

// Decodificar lee la de un iCalendar.
func Decodificar(datos []byte) (Invitacion, error) {
	cal, err := ical.NewDecoder(bytes.NewReader(datos)).Decode()
	if err != nil {
		return Invitacion{}, err
	}
	ev := Evento(cal)
	if ev == nil {
		return Invitacion{}, ErrSin
	}
	inv := Invitacion{ICS: datos}
	if p := cal.Props.Get(ical.PropMethod); p != nil {
		inv.Metodo = strings.ToUpper(strings.TrimSpace(p.Value))
	}
	texto := func(n string) string { t, _ := ev.Props.Text(n); return strings.TrimSpace(t) }
	inv.UID, inv.Resumen, inv.Lugar, inv.Descripcion = texto(ical.PropUID), texto(ical.PropSummary), texto(ical.PropLocation), texto(ical.PropDescription)
	if p := ev.Props.Get(ical.PropOrganizer); p != nil {
		inv.Organizador = Direccion(p.Value)
		inv.NombreOrganizador = p.Params.Get(ical.ParamCommonName)
	}
	// Outlook escribe la zona con su nombre de Windows, que go-ical no conoce: la tarjeta
	// salía sin hora. Solo para leerla: ICS se queda como llegó.
	for _, n := range []string{ical.PropDateTimeStart, ical.PropDateTimeEnd} {
		if p := ev.Props.Get(n); p != nil {
			if iana, ok := event.ZonaDeWindows(p.Params.Get(ical.ParamTimezoneID)); ok {
				p.Params.Set(ical.ParamTimezoneID, iana)
			}
		}
	}
	e := &ical.Event{Component: ev}
	if p := ev.Props.Get(ical.PropDateTimeStart); p != nil {
		inv.TodoElDia = p.ValueType() == ical.ValueDate
	}
	inv.Inicio, _ = e.DateTimeStart(time.Local)
	inv.Fin, _ = e.DateTimeEnd(time.Local)
	return inv, nil
}

// Evento es el VEVENT principal: el que no es una excepción (sin RECURRENCE-ID), o el
// primero.
func Evento(cal *ical.Calendar) *ical.Component {
	var primero *ical.Component
	for _, c := range cal.Children {
		if c.Name != ical.CompEvent {
			continue
		}
		if primero == nil {
			primero = c
		}
		if c.Props.Get(ical.PropRecurrenceID) == nil {
			return c
		}
	}
	return primero
}

// Direccion es el correo de una CAL-ADDRESS (`mailto:ana@example.org`).
func Direccion(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 7 && strings.EqualFold(v[:7], "mailto:") {
		v = v[7:]
	}
	return strings.ToLower(strings.TrimSpace(v))
}
