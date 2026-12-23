/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La lógica de «Misma organización», las relaciones enlazadas, el aviso de «ya existe»,
 * lo que recuerda el navegador y el .ics de los cumpleaños.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { beforeEach, expect, test } from 'bun:test';
import type { Contact } from '@sytue/api-clients';
import { proximosCumpleanos } from './cumpleanos.js';
import { icsDeCumpleanos } from './cumplesIcs.js';
import { companeros, contactoPorNombre, yaGuardado } from './entorno.js';
import {
  anotarDistintos,
  anotarVisto,
  claveDeGrupo,
  leerVistos,
  TOPE_VISTOS,
} from './recuerdos.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const contacto = (uid: string, mas: Partial<Contact> = {}, lineas = ''): Contact => ({
  href: `/${uid}.vcf`,
  uid,
  fullName: uid,
  emails: [],
  phones: [],
  vcard: `BEGIN:VCARD\r\nVERSION:4.0\r\nUID:${uid}\r\nFN:${uid}\r\n${lineas}END:VCARD`,
  ...mas,
});

beforeEach(() => localStorage.clear());

test('los compañeros son los de la misma organización, sin mirar tildes ni a uno mismo', () => {
  const ana = contacto('ana', { organization: 'Logística Sur' });
  const luis = contacto('luis', { organization: ' logistica sur ' });
  const marta = contacto('marta', { organization: 'Otra' });
  expect(companeros(ana, [ana, luis, marta])).toEqual([luis]);
  expect(companeros(contacto('sola'), [ana, contacto('x')])).toEqual([]);
});

test('una relación solo se enlaza si hay una única persona con ese nombre', () => {
  const ana = contacto('a1', { fullName: 'Ana García' });
  expect(contactoPorNombre('ana garcia', [ana])).toBe(ana);
  expect(contactoPorNombre('Ana García', [ana, { ...ana, href: '/a2.vcf' }])).toBeNull();
});

test('«ya existe» compara el teléfono con y sin prefijo, y no se avisa de uno mismo', () => {
  const ana = contacto('ana', { phones: ['+34 600 11 22 33'], emails: ['Ana@x.eu'] });
  expect(yaGuardado([], ['600112233'], [ana])).toBe(ana);
  expect(yaGuardado(['ana@X.eu'], [], [ana])).toBe(ana);
  expect(yaGuardado(['ana@x.eu'], [], [ana], ana.href)).toBeNull();
  expect(yaGuardado([''], ['112'], [ana])).toBeNull();
});

test('los vistos van del último al primero, sin repetir y con tope', () => {
  let v: string[] = [];
  for (let i = 0; i < TOPE_VISTOS + 3; i++) v = anotarVisto('u', v, `c${i}`);
  v = anotarVisto('u', v, 'c5');
  expect(v).toHaveLength(TOPE_VISTOS);
  expect(v[0]).toBe('c5');
  expect(new Set(v).size).toBe(v.length);
  expect(leerVistos('u')).toEqual(v);
  expect(leerVistos('otra')).toEqual([]);
});

test('un grupo descartado se reconoce en cualquier orden y deja de valer si cambia', () => {
  const [a, b, c] = [contacto('a'), contacto('b'), contacto('c')];
  const distintos = anotarDistintos('u', [], [b, a]);
  expect(distintos).toContain(claveDeGrupo([a, b]));
  expect(distintos).not.toContain(claveDeGrupo([a, b, c]));
});

test('el .ics repite cada año y el 29 de febrero se queda en febrero', () => {
  const hoy = new Date(2026, 0, 10);
  const lista = proximosCumpleanos(
    [contacto('ana', {}, 'BDAY:19900215\r\n'), contacto('leo', {}, 'BDAY:20000229\r\n')],
    hoy,
  );
  const ics = icsDeCumpleanos(lista, (c) => `Cumple, ${c.contact.fullName}`, hoy);
  expect(ics).toContain(
    'DTSTART;VALUE=DATE:20260215\r\nDTEND;VALUE=DATE:20260216\r\nRRULE:FREQ=YEARLY\r\n',
  );
  expect(ics).toContain('SUMMARY:Cumple\\, ana');
  expect(ics).toContain('DTSTART;VALUE=DATE:20260228');
  expect(ics).toContain('RRULE:FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=-1');
  for (const l of ics.split('\r\n'))
    expect(new TextEncoder().encode(l).length).toBeLessThanOrEqual(75);
});
