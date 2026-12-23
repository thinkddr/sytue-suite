/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las zonas de un .ics ajeno. Lo que la web y Fyne importan igual está en
 * `comunes.test.ts`, con los casos de Outlook.
 */
import { expect, test } from 'bun:test';
import { eventosDeFichero } from './importarIcs.js';
import ZONAS from '../../../../packages/api-clients/src/calendar/zonasWindows.json';

test('`Intl` conoce la IANA de cada zona de Windows', () => {
  for (const timeZone of Object.values(ZONAS))
    expect(() => new Intl.DateTimeFormat('en', { timeZone })).not.toThrow();
});

test('una zona que no es IANA ni de Windows se queda como está, con su VTIMEZONE', () => {
  for (const zona of ['Customized Time Zone', 'constructor']) {
    const vtimezone = `BEGIN:VTIMEZONE\r\nTZID:${zona}\r\nEND:VTIMEZONE`;
    const inicio = `DTSTART;TZID=${zona}:20260715T100000`;
    const [ev] = eventosDeFichero(
      `BEGIN:VCALENDAR\r\n${vtimezone}\r\nBEGIN:VEVENT\r\nUID:x\r\n${inicio}\r\nEND:VEVENT\r\nEND:VCALENDAR`,
    );
    expect(ev!.ical).toContain(vtimezone);
    expect(ev!.ical).toContain(inicio);
  }
});
