/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): «Copiar detalles» en la vista rápida deja el evento en
 * el portapapeles en texto plano —título, cuándo, repetición, lugar, videollamada y, tras
 * una línea en blanco, la descripción—, como Fyne (`calendario/copiardetalles_test.go`).
 * Para pasarle a alguien «cuándo y dónde» había que copiar cada línea a mano desde el
 * formulario.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { useT as traductor } from '../i18n/index.js';
import { EventPopover, textoDetalles } from './EventPopover.js';
import type { GridEvent } from './CalendarGrid.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
const fetchOriginal = globalThis.fetch;
const matchMediaOriginal = globalThis.matchMedia;
const portapapelesOriginal = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  globalThis.matchMedia = matchMediaOriginal;
  if (portapapelesOriginal) Object.defineProperty(navigator, 'clipboard', portapapelesOriginal);
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');

const COMPLETO: GridEvent = {
  uid: 'producto@calendar.sytue.eu',
  summary: 'Reunión de producto',
  start: '20261118T090000Z',
  end: '20261118T100000Z',
  location: 'Sala Azul, planta 2',
  conferenceUrl: 'https://meet.sytue.eu/producto',
  description: 'Orden del día:\n1. Hoja de ruta',
  ical: [
    'BEGIN:VCALENDAR',
    'BEGIN:VEVENT',
    'UID:producto@calendar.sytue.eu',
    'DTSTART:20261118T090000Z',
    'DTEND:20261118T100000Z',
    'RRULE:FREQ=WEEKLY',
    'END:VEVENT',
    'END:VCALENDAR',
  ].join('\r\n'),
} as GridEvent;

/** Lo que el portapapeles recibe; `fallar` lo hace rechazar, como sin permiso. */
function portapapeles(fallar = false): string[] {
  const escrito: string[] = [];
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: {
      writeText: (s: string) => {
        if (fallar) return Promise.reject(new Error('sin permiso'));
        escrito.push(s);
        return Promise.resolve();
      },
    },
  });
  return escrito;
}

async function pintar(ev: GridEvent): Promise<void> {
  // Las notas vinculadas piden a Notes; aquí no hay Notes detrás.
  globalThis.fetch = (() =>
    Promise.resolve(new Response('{}', { status: 404 }))) as unknown as typeof fetch;
  await act(async () => {
    render(
      <ToastProvider>
        <EventPopover
          t={t}
          locale="es"
          event={ev}
          anchor={new DOMRect(10, 10, 100, 20)}
          accentColor="var(--color-accent)"
          onClose={() => {}}
          onEdit={() => {}}
          onDelete={() => {}}
        />
      </ToastProvider>,
      document.body,
    );
  });
}

const boton = (): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) =>
      b.getAttribute('aria-label') === 'Copiar detalles' ||
      b.textContent?.trim() === 'Copiar detalles',
  );

test('el texto lleva lo que tiene el evento, una cosa por línea', () => {
  const lineas = textoDetalles(t, 'es', COMPLETO).split('\n');
  expect(lineas[1]).toContain('18 de noviembre');
  expect(lineas).toEqual([
    'Reunión de producto',
    lineas[1]!,
    'Semanalmente',
    'Sala Azul, planta 2',
    'https://meet.sytue.eu/producto',
    '',
    'Orden del día:',
    '1. Hoja de ruta',
  ]);
  // Sin lugar, ni videollamada, ni descripción: sin líneas vacías.
  const pelado = { uid: 'x', summary: '', start: '20261118T090000Z', ical: '' } as GridEvent;
  const solas = textoDetalles(t, 'es', pelado).split('\n');
  expect(solas).toHaveLength(2);
  expect(solas[0]).toBe('(sin título)');
  expect(solas[1]).toContain('18 de noviembre');
});

test('el panel copia los detalles y lo dice', async () => {
  const escrito = portapapeles();
  await pintar(COMPLETO);
  const b = boton();
  expect(b).toBeDefined();
  await act(async () => b!.click());
  expect(escrito).toEqual([textoDetalles(t, 'es', COMPLETO)]);
  expect(document.body.textContent).toContain('Detalles copiados');
  // El panel sigue abierto.
  expect(document.querySelector('[role="dialog"]')).not.toBeNull();
});

test('si el portapapeles no deja, lo dice en vez de callar', async () => {
  portapapeles(true);
  await pintar(COMPLETO);
  await act(async () => boton()!.click());
  expect(document.body.textContent).toContain('No se han podido copiar los detalles.');
});

test('en la hoja del teléfono también se copia', async () => {
  globalThis.matchMedia = ((q: string) => ({
    matches: q.includes('48rem'),
    media: q,
    addEventListener() {},
    removeEventListener() {},
  })) as unknown as typeof matchMedia;
  const escrito = portapapeles();
  await pintar(COMPLETO);
  const b = boton();
  expect(b?.textContent?.trim()).toBe('Copiar detalles');
  await act(async () => b!.click());
  expect(escrito).toHaveLength(1);
});
