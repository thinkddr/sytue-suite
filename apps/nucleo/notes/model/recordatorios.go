// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"time"

	"github.com/teambition/rrule-go"
)

// NormalizarRecordatorio son las reglas de un recordatorio de nota, las MISMAS en el
// servicio (`domain.ReminderInput.Normalize`) y en Sytue Office: una zona que exista
// (vacía, UTC), una sola forma de repetir (RRULE o «a los N días», no las dos) y una RRULE
// calculable que no repita más de una vez al día; el vencimiento, en UTC y al minuto.
// Devuelve los valores ya limpios, o ErrInvalidInput.
func NormalizarRecordatorio(regla, zona string, vence time.Time, despuesDias int) (string, string, time.Time, error) {
	regla = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(regla), "RRULE:"))
	zona = strings.TrimSpace(zona)
	if zona == "" {
		zona = "UTC"
	}
	if vence.IsZero() || len(zona) > 64 || despuesDias < 0 || despuesDias > 365 ||
		(regla != "" && despuesDias > 0) || len(regla) > 200 {
		return regla, zona, vence, ErrInvalidInput
	}
	if _, err := time.LoadLocation(zona); err != nil {
		return regla, zona, vence, ErrInvalidInput
	}
	if regla != "" {
		if strings.ContainsAny(regla, "\r\n") || strings.Contains(strings.ToUpper(regla), "DTSTART") {
			return regla, zona, vence, ErrInvalidInput
		}
		opt, err := rrule.StrToROption(regla)
		if err != nil || opt.Freq > rrule.DAILY || len(opt.Byhour) > 0 || len(opt.Byminute) > 0 || len(opt.Bysecond) > 0 {
			return regla, zona, vence, ErrInvalidInput
		}
	}
	return regla, zona, vence.UTC().Truncate(time.Minute), nil
}

// Repeticion es lo que hace falta para saber cuándo vuelve a sonar un recordatorio.
type Repeticion struct {
	// Vence es el vencimiento actual; Inicio, el primero, del que cuenta Regla (cero: Vence).
	Vence, Inicio time.Time
	// Regla es una RRULE sin DTSTART, y Zona, aquella en que se calcula.
	Regla, Zona string
	// DespuesDias es la «flexible»: N días después de completar la tarea.
	DespuesDias int
}

// Siguiente es el próximo vencimiento, estrictamente después de `ahora` y del actual.
// false: no repite, o su RRULE se agotó (COUNT o UNTIL).
//
// Se calcula en la zona de quien lo puso: «cada lunes a las 9» son las 9 de su lunes
// también al cambiar la hora. La flexible cuenta N días desde HOY en esa zona, a la
// misma hora del reloj que tenía.
//
// «Cada mes» puesto un día que no todos los meses tienen (29, 30 o 31) cae el último
// del mes que no lo tiene, y vuelve a su día en el siguiente: RFC 5545 se SALTA esos
// meses, y quien eligió «cada mes» no se entera de que en cinco no le avisa.
func (r Repeticion) Siguiente(ahora time.Time) (time.Time, bool) {
	loc, err := time.LoadLocation(r.Zona)
	if err != nil {
		loc = time.UTC
	}
	due := r.Vence.In(loc)
	switch {
	case r.DespuesDias > 0:
		hoy := ahora.In(loc)
		return time.Date(hoy.Year(), hoy.Month(), hoy.Day()+r.DespuesDias, due.Hour(), due.Minute(), 0, 0, loc).UTC(), true
	case r.Regla != "":
		opt, err := rrule.StrToROption(r.Regla)
		if err != nil {
			return time.Time{}, false
		}
		inicio := r.Inicio
		if inicio.IsZero() {
			inicio = r.Vence
		}
		opt.Dtstart = inicio.In(loc)
		if dia := opt.Dtstart.Day(); dia > 28 && opt.Freq == rrule.MONTHLY && len(opt.Bymonthday) == 0 &&
			len(opt.Byweekday) == 0 && len(opt.Bysetpos) == 0 && len(opt.Bymonth) == 0 &&
			len(opt.Byyearday) == 0 && len(opt.Byweekno) == 0 {
			opt.Bymonthday, opt.Bysetpos = []int{dia, -1}, []int{1}
		}
		rr, err := rrule.NewRRule(*opt)
		if err != nil {
			return time.Time{}, false
		}
		desde := due
		if ahora.After(desde) {
			desde = ahora
		}
		sig := rr.After(desde, false)
		return sig.UTC(), !sig.IsZero()
	}
	return time.Time{}, false
}
