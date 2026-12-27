// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/ical"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	icstexto "git.sytue.eu/sytue/one/apps/nucleo/ics"
)

// Leer un .ics para importarlo (`lib/importarIcs.ts`): lo que exporta otro calendario o lo
// que llega adjunto.
//
// Entra SIN invitados ni organizador: guardar un evento con ellos puede mandar
// invitaciones (el servicio, o la cuenta con la que se sincroniza), y traerse el
// calendario viejo no puede escribir a cien personas. Por lo mismo se quitan los avisos
// por correo (VALARM con ACTION:EMAIL).
//
// Las fechas entran con su zona IANA: Outlook las exporta con el nombre de Windows
// («TZID=Romance Standard Time»), que solo se entiende junto a su VTIMEZONE.

// EventoDeFichero es un evento del fichero, o una serie con sus excepciones: lo que
// comparte UID.
type EventoDeFichero struct {
	UID, Titulo string
	// ICS es su VCALENDAR, ya sin a quién avisar.
	ICS string
	obj ical.ParsedObject
}

const (
	// MaxICSImportado son los bytes: diez años de agenda pesan menos.
	MaxICSImportado = 10 << 20
	// MaxEventosImportados acota los eventos de un fichero.
	MaxEventosImportados = 5000
)

var (
	icsSobra     = expresion.Perezosa(`(?i)^(?:ORGANIZER|ATTENDEE)[;:]`)
	icsPorCorreo = expresion.Perezosa(`(?i)^ACTION:EMAIL\s*$`)
	icsUID       = expresion.Perezosa(`(?i)^UID(?:;[^:]*)?:(.*)$`)
	icsSaltos    = expresion.Perezosa(`\r\n|\n|\r`)
	// icsZona es una fecha del evento hasta su TZID (1), que va entre comillas (2) o no (3).
	icsZona        = expresion.Perezosa(`(?i)^((?:DTSTART|DTEND|RECURRENCE-ID|EXDATE|RDATE)(?:;[^=;:"]+=(?:"[^"]*"|[^";:])*)*?;TZID=)(?:"([^"]*)"|([^";:]*))`)
	icsDesplegador = strings.NewReplacer("\r\n ", "", "\r\n\t", "")
)

// EventosDeFichero son los eventos de un .ics, uno por UID y en su orden, y cuántos no se
// han podido leer. Vacío si no es un calendario o no trae ninguno.
func EventosDeFichero(texto string) (eventos []EventoDeFichero, ilegibles int) {
	porUID := map[string][]string{}
	var orden []string
	for _, bruto := range bloquesICS(lineasICS(texto), "VEVENT") {
		vevent := sinAvisar(bruto)
		uid := ""
		for _, l := range vevent {
			if m := icsUID.FindStringSubmatch(icsDesplegador.Replace(l)); m != nil {
				uid = strings.TrimSpace(m[1])
				break
			}
		}
		if uid == "" {
			uid = nuevoUID()
			vevent = slices.Insert(vevent, 1, "UID:"+uid)
		}
		if porUID[uid] == nil {
			orden = append(orden, uid)
		}
		porUID[uid] = append(porUID[uid], vevent...)
	}
	for _, uid := range orden[:min(len(orden), MaxEventosImportados)] {
		ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sytue//Calendar//ES\r\n" + strings.Join(porUID[uid], "\r\n") + "\r\nEND:VCALENDAR\r\n"
		obj, err := ical.DecodeCalendarObject(ics, "")
		if err != nil {
			ilegibles++
			continue
		}
		eventos = append(eventos, EventoDeFichero{UID: uid, Titulo: obj.Master.Summary, ICS: ics, obj: obj})
	}
	return eventos, ilegibles
}

// lineasICS son las líneas lógicas (RFC 5545 §3.1), cada una con sus continuaciones tal
// cual venían.
func lineasICS(texto string) []string {
	var out []string
	for _, l := range icsSaltos.Split(strings.TrimPrefix(texto, "\uFEFF"), -1) {
		switch {
		case l == "":
		case (l[0] == ' ' || l[0] == '\t') && len(out) > 0:
			out[len(out)-1] += "\r\n" + l
		default:
			out = append(out, l)
		}
	}
	return out
}

// bloquesICS son los BEGIN:X…END:X de `nombre`, con todo lo de dentro. Uno sin cerrar (un
// fichero cortado) no se cuenta.
func bloquesICS(lineas []string, nombre string) [][]string {
	var out [][]string
	desde := -1
	for i, l := range lineas {
		switch s := strings.TrimSpace(l); {
		case strings.EqualFold(s, "BEGIN:"+nombre):
			desde = i
		case strings.EqualFold(s, "END:"+nombre) && desde >= 0:
			out = append(out, slices.Clone(lineas[desde:i+1]))
			desde = -1
		}
	}
	return out
}

// conZonaIANA es la línea con el TZID de Windows de una fecha cambiado por su IANA. Las
// demás, y las de una zona que no se conoce, tal cual.
func conZonaIANA(l string) string {
	plana := icsDesplegador.Replace(l)
	m := icsZona.FindStringSubmatch(plana)
	if m == nil {
		return l
	}
	iana, ok := event.ZonaDeWindows(strings.TrimSpace(m[2] + m[3]))
	if !ok {
		return l
	}
	return icstexto.Plegar(m[1] + iana + plana[len(m[0]):])
}

// sinAvisar es el VEVENT sin a quién avisar —ni personas invitadas, ni avisos por
// correo— y con sus fechas en zonas IANA.
func sinAvisar(vevent []string) []string {
	var out, alarma []string
	for _, l := range vevent {
		l = conZonaIANA(l)
		s := strings.TrimSpace(l)
		if strings.EqualFold(s, "BEGIN:VALARM") {
			alarma = []string{l}
			continue
		}
		if alarma == nil {
			if !icsSobra.MatchString(l) {
				out = append(out, l)
			}
			continue
		}
		if !icsSobra.MatchString(l) {
			alarma = append(alarma, l)
		}
		if strings.EqualFold(s, "END:VALARM") {
			if !slices.ContainsFunc(alarma, func(x string) bool { return icsPorCorreo.MatchString(icsDesplegador.Replace(x)) }) {
				out = append(out, alarma...)
			}
			alarma = nil
		}
	}
	return out
}
