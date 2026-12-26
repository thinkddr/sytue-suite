/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO QUE LA WEB Y FYNE ENTIENDEN IGUAL: las reglas de repetición, lo que se pega en
 * «Invitar», los ajustes guardados, la copia a otro día, el .ics importado y la semana.
 * Los casos están en UN fichero que leen las dos: `apps/fyne/calendario/comunes_test.go`.
 */
import { afterAll, describe, expect, test } from 'bun:test';
import {
  ajustarFechas,
  eventInstant,
  hourLabel,
  parseTzid,
  semanaDe,
  startOfWeek,
  timeLabel,
  toDatetimeLocal,
  weekGrid,
} from '../components/dates.js';
import { copiaEnDia } from './copias.js';
import {
  buildRRule,
  parseExdates,
  parseRecurrence,
  posicionesMensuales,
  rruleCruda,
} from './ical.js';
import { eventosDeFichero } from './importarIcs.js';
import { correosDe } from './invitados.js';
import { AJUSTES_POR_DEFECTO, normalizarAjustes } from './preferencias.js';
import { countBefore } from './recurrence.js';
import type { Locale } from '@sytue/i18n';

const fichero = (nombre: string) =>
  Bun.file(new URL(`../../../../../fyne/calendario/testdata/${nombre}`, import.meta.url)).json();
const casos = await fichero('comunes.json');
const horas = await fichero('horas12.json');

const dia = (s: string): Date => new Date(`${s}T00:00`);
const con = (regla: string): string =>
  `BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:x\r\nDTSTART:20260113T090000Z\r\nRRULE:${regla}\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n`;

afterAll(() => ajustarFechas(AJUSTES_POR_DEFECTO));

describe('los mismos casos que Fyne', () => {
  test('reglas: lo que entiende se escribe igual, y lo que no, se conserva tal cual', () => {
    for (const { regla, rec, sale } of casos.reglas) {
      const leida = parseRecurrence(con(regla));
      expect(leida).toEqual(rec);
      if (leida) expect(buildRRule(leida)).toBe(sale);
      else expect(rruleCruda(con(regla))).toBe(regla);
    }
  });

  test('posiciones mensuales de un inicio', () => {
    for (const c of casos.posiciones) expect(posicionesMensuales(dia(c.dia))).toEqual(c.son);
  });

  test('ocurrencias antes de una fecha', () => {
    for (const c of casos.antes)
      expect(
        countBefore(new Date(c.inicio), parseRecurrence(con(c.regla))!, new Date(c.fecha)),
      ).toBe(c.son);
  });

  test('correos pegados', () => {
    for (const { texto, correos, resto } of casos.correos)
      expect(correosDe(texto)).toEqual({ correos, resto });
  });

  test('ajustes', () => {
    for (const { json, queda } of casos.ajustes)
      expect(normalizarAjustes(json)).toMatchObject(queda);
  });

  test('copia en otro día', () => {
    // «Visto desde Europe/Madrid»: la zona es la del proceso. Se repone la que hubiera y
    // no se borra, que dejaría la del equipo a las pruebas que vienen detrás.
    const zona = Intl.DateTimeFormat().resolvedOptions().timeZone;
    process.env['TZ'] = 'Europe/Madrid';
    for (const c of casos.copias) {
      const z = c.tzid ? `;TZID=${c.tzid}` : '';
      const copia = copiaEnDia(
        {
          summary: 'x',
          start: c.inicio,
          end: c.fin,
          ical: `BEGIN:VEVENT\r\nUID:x\r\nDTSTART${z}:${c.inicio}\r\nDTEND${z}:${c.fin}\r\nATTENDEE:mailto:ana@x.eu\r\nRRULE:FREQ=DAILY\r\nEND:VEVENT`,
        },
        dia(c.dia),
      );
      expect([copia?.start, copia?.end]).toEqual(c.sale);
      // Ni invitados (se les escribiría) ni repetición, y es otro evento.
      for (const k of ['attendees', 'recurrence', 'rruleRaw', 'uid'])
        expect(copia).not.toHaveProperty(k);
    }
    process.env['TZ'] = zona;
  });

  test('importar un .ics', () => {
    for (const { ics, eventos } of casos.importar) {
      const leidos = eventosDeFichero(ics);
      const nombre = ({ uid, titulo }: { uid: string; titulo: string }) => ({ uid, titulo });
      expect(leidos.map(nombre)).toEqual(eventos.map(nombre));
      for (const [i, { ical }] of leidos.entries()) {
        expect(ical).toStartWith('BEGIN:VCALENDAR\r\n');
        expect(ical).not.toMatch(/^(ORGANIZER|ATTENDEE|METHOD|ACTION:EMAIL)/m);
        const { inicio, quitadas = [], fechas } = eventos[i];
        if (!fechas) continue;
        // Desde el VEVENT: las fechas de un VTIMEZONE son las del cambio de hora.
        const vevents = ical.slice(ical.indexOf('BEGIN:VEVENT'));
        expect(
          vevents.match(
            /^(?:DTSTART|DTEND|RECURRENCE-ID|EXDATE|RDATE)[;:].*(?:\r\n[ \t].*)*/gm,
          ) as string[],
        ).toEqual(fechas);
        const zona = parseTzid(vevents);
        const enUtc = (v: string): string =>
          eventInstant(v, zona)!.toISOString().replace('.000Z', 'Z');
        expect(enUtc(/^DTSTART[^:]*:(.*)$/m.exec(vevents)![1]!)).toBe(inicio);
        expect(parseExdates(vevents.replace(/\r\n /g, '')).map(enUtc)).toEqual(quitadas);
        expect(ical).not.toContain('Standard Time:');
        expect(ical).not.toMatch(/^TZID:.*Standard Time/m);
      }
    }
    const [serie] = eventosDeFichero(casos.importar[0].ics);
    expect(serie!.ical.match(/BEGIN:VEVENT/g)).toHaveLength(2);
    expect(serie!.ical).toContain('ACTION:DISPLAY');
  });

  test('primer día de la semana y su número', () => {
    for (const c of casos.primerDia) {
      ajustarFechas({ ...AJUSTES_POR_DEFECTO, primerDia: c.primerDia });
      expect(toDatetimeLocal(startOfWeek(dia(c.dia))).slice(0, 10)).toBe(c.empieza);
      expect(semanaDe(weekGrid(dia(c.dia)))).toBe(c.semana);
    }
    ajustarFechas(AJUSTES_POR_DEFECTO);
  });

  // La tabla de Fyne (que no tiene `Intl`) es la de `Intl`, y si CLDR cambia se ve aquí.
  // En macOS no: su ICU retoca CLDR, y de ahí salieron cuatro idiomas mal en la tabla.
  test.skipIf(process.platform === 'darwin')(
    'la hora de 12 en los 26 idiomas es la de Intl',
    () => {
      ajustarFechas({ ...AJUSTES_POR_DEFECTO, formatoHora: '12' });
      for (const [locale, c] of Object.entries(horas.casos as Record<string, string[]>)) {
        const l = locale as Locale;
        expect(
          [
            timeLabel(l, new Date(2026, 0, 5, 0, 7)),
            timeLabel(l, new Date(2026, 0, 5, 9, 30)),
            timeLabel(l, new Date(2026, 0, 5, 12, 0)),
            timeLabel(l, new Date(2026, 0, 5, 23, 59)),
            hourLabel(l, 9),
            hourLabel(l, 15),
          ].map((s) => s.replace(/[\u00A0\u202F]/g, ' ')),
        ).toEqual(c);
      }
      ajustarFechas(AJUSTES_POR_DEFECTO);
    },
  );
});
