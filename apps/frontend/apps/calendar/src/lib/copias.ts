/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Duplicar en otro día» desde la vista rápida: la misma cita en otra fecha, sin abrir
 * el formulario. Fyne: `CopiaEnDia` en `apps/fyne/calendario/copias.go`.
 *
 * Va SIN las personas invitadas (guardarla con ellas les mandaría una invitación por un
 * clic) y sin la repetición: se copia el día que se está mirando, no la serie.
 */
import type { EventInput } from '../client/calendarApi.js';
import {
  addDays,
  eventInstant,
  parseIcalDate,
  parseTzid,
  startOfDay,
  toDatetimeLocal,
} from '../components/dates.js';
import { browserZone } from '@sytue/api-clients/zonas';
import type { EventoDeshacible } from './deshacer.js';
import { parseAlarms, parseColor, parseTransp } from './ical.js';

/** El evento en el día `dia` (de quien mira), listo para guardarlo; null si no se lee. */
export function copiaEnDia(event: EventoDeshacible, dia: Date): EventInput | null {
  const ical = event.ical ?? '';
  const tzid = parseTzid(ical);
  const visto = eventInstant(event.start, tzid);
  const inicio = parseIcalDate(event.start);
  if (!visto || !inicio) return null;
  // Se mueven los días que hay desde donde se VE, no desde la fecha escrita: una reunión
  // de Tokio a las 08:00 se ve en Madrid el día anterior. Y se mueve la hora de pared, para
  // que siga siendo a las 08:00 al otro lado de un cambio de hora.
  const dias = Math.round((startOfDay(dia).getTime() - startOfDay(visto).getTime()) / 86_400_000);
  const allDay = /^\d{8}$/.test(event.start);
  const fin =
    (event.end ? parseIcalDate(event.end) : null) ??
    (allDay ? addDays(inicio, 1) : new Date(inicio.getTime() + 3_600_000));
  // Un aviso a una fecha fija avisaría de la copia el día del original.
  const alarms = parseAlarms(ical).filter((a) => !/^TRIGGER[^:]*VALUE=DATE-TIME/im.test(a));
  const color = parseColor(ical);
  return {
    summary: event.summary,
    start: toDatetimeLocal(addDays(inicio, dias)),
    end: toDatetimeLocal(addDays(fin, dias)),
    ...(allDay ? { allDay: true } : { tzid: tzid ?? browserZone() }),
    ...(event.location ? { location: event.location } : {}),
    ...(event.description ? { description: event.description } : {}),
    ...(color ? { color } : {}),
    ...(event.conferenceUrl ? { conferenceUrl: event.conferenceUrl } : {}),
    ...(alarms.length ? { alarms } : {}),
    transp: parseTransp(ical),
  };
}
