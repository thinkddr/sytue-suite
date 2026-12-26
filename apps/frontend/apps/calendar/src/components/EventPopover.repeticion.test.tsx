/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): la vista rápida dice si el evento SE REPITE y de QUÉ
 * CALENDARIO es, en el panel y en la hoja del teléfono, como Fyne
 * (`calendario/vistarapida_repeticion_test.go`). Para saber si «Revisión» era una serie o
 * venía de «Trabajo» y no de «Personal» había que abrir el formulario entero.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useT as traductor } from '../i18n/index.js';
import { EventPopover, repeticionDe } from './EventPopover.js';
import type { GridEvent } from './CalendarGrid.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
const fetchOriginal = globalThis.fetch;
const matchMediaOriginal = globalThis.matchMedia;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  globalThis.matchMedia = matchMediaOriginal;
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');

const ics = (regla?: string): string =>
  [
    'BEGIN:VCALENDAR',
    'VERSION:2.0',
    'BEGIN:VEVENT',
    'UID:revision@calendar.sytue.eu',
    'SUMMARY:Revisión',
    'DTSTART:20261116T090000Z',
    'DTEND:20261116T100000Z',
    ...(regla ? [`RRULE:${regla}`] : []),
    'END:VEVENT',
    'END:VCALENDAR',
  ].join('\r\n');

const evento = (regla?: string): GridEvent =>
  ({
    uid: 'revision@calendar.sytue.eu',
    summary: 'Revisión',
    start: '20261116T090000Z',
    end: '20261116T100000Z',
    ical: ics(regla),
  }) as GridEvent;

async function pintar(ev: GridEvent, calendario?: string): Promise<void> {
  // Las notas vinculadas piden a Notes; aquí no hay Notes detrás.
  globalThis.fetch = (() =>
    Promise.resolve(new Response('{}', { status: 404 }))) as unknown as typeof fetch;
  await act(async () => {
    render(
      <EventPopover
        t={t}
        locale="es"
        event={ev}
        anchor={new DOMRect(10, 10, 100, 20)}
        accentColor="var(--color-accent)"
        onClose={() => {}}
        onEdit={() => {}}
        onDelete={() => {}}
        calendario={calendario}
      />,
      document.body,
    );
  });
}

const linea = (clave: string): string | null =>
  document.querySelector(`[data-linea="${clave}"]`)?.textContent ?? null;

const rotulos = (): string[] =>
  [...document.querySelectorAll('dt')].map((d) => d.textContent ?? '');

describe('repeticionDe', () => {
  test('llama a la regla como su opción del formulario', () => {
    expect(repeticionDe(t, 'es', ics())).toBeNull();
    expect(repeticionDe(t, 'es', undefined)).toBeNull();
    expect(repeticionDe(t, 'es', ics('FREQ=DAILY;COUNT=5'))).toBe('Diariamente');
    expect(repeticionDe(t, 'es', ics('FREQ=WEEKLY;BYDAY=MO,WE'))).toBe('Semanalmente');
    expect(repeticionDe(t, 'es', ics('FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR'))).toBe(
      'Cada día laborable (de lunes a viernes)',
    );
    expect(repeticionDe(t, 'es', ics('FREQ=MONTHLY'))).toBe('Mensualmente');
    expect(repeticionDe(t, 'es', ics('FREQ=YEARLY;UNTIL=20301231T235959Z'))).toBe('Anualmente');
  });

  test('lo que no es una opción del formulario es una pauta personalizada, no «Semanalmente»', () => {
    for (const regla of [
      'FREQ=MONTHLY;BYDAY=1MO,3MO',
      'FREQ=MONTHLY;BYDAY=MO;BYSETPOS=1',
      'FREQ=HOURLY',
    ]) {
      expect(repeticionDe(t, 'es', ics(regla))).toBe('Se repite con una pauta personalizada');
    }
  });

  test('cada cuántas y en qué posición del mes, como en el formulario', () => {
    expect(repeticionDe(t, 'es', ics('FREQ=WEEKLY;INTERVAL=2'))).toBe('Cada 2 semanas');
    expect(repeticionDe(t, 'es', ics('FREQ=MONTHLY;BYDAY=2MO'))).toBe(
      'Mensualmente · 2.º lunes del mes',
    );
    expect(repeticionDe(t, 'es', ics('FREQ=MONTHLY;INTERVAL=3;BYMONTHDAY=-1'))).toBe(
      'Cada 3 meses · Último día del mes',
    );
  });
});

test('el panel dice que se repite y de qué calendario es', async () => {
  await pintar(evento('FREQ=WEEKLY'), 'Trabajo');
  expect(linea('repeticion')).toBe('Semanalmente');
  expect(linea('calendario')).toBe('Trabajo');
  expect(rotulos()).toEqual(expect.arrayContaining(['Repetir', 'Calendario']));
  // El glifo va en la columna del punto: el texto empieza donde el del «cuándo».
  expect(document.querySelector('[data-linea="repeticion"]')?.className).toContain('-ml-[18px]');
});

test('sin repetición ni calendario que decir, el panel no añade nada', async () => {
  await pintar(evento());
  expect(linea('repeticion')).toBeNull();
  expect(linea('calendario')).toBeNull();
});

test('en la hoja del teléfono dice lo mismo', async () => {
  globalThis.matchMedia = ((q: string) => ({
    matches: q.includes('48rem'),
    media: q,
    addEventListener() {},
    removeEventListener() {},
  })) as unknown as typeof matchMedia;
  await pintar(evento('FREQ=MONTHLY;BYDAY=1MO,3MO'), 'Personal');
  expect(document.querySelector('[role="dialog"]')).not.toBeNull();
  expect(linea('repeticion')).toBe('Se repite con una pauta personalizada');
  expect(linea('calendario')).toBe('Personal');
  expect(document.querySelector('[data-linea="repeticion"]')?.className).not.toContain('-ml-');
});
