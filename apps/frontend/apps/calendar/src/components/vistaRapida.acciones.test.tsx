/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO QUE LA VISTA RÁPIDA HACE SIN ABRIR EL FORMULARIO: enlaces pulsables, duplicar en otro
 * día y cambiar el color. Y lo que NO: un evento de solo lectura no cambia de color, y
 * recorrer la paleta con las flechas no guarda ocho veces.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { I18nProvider } from '@sytue/i18n/preact';
import { ToastProvider } from '@sytue/ui';
// `useT` no es un hook: devuelve el traductor ya atado a un idioma.
import { useT as traductor } from '../i18n/index.js';
import type { GridEvent } from './CalendarGrid.js';
import { toDatetimeLocal } from './dates.js';
import { EventPopover } from './EventPopover.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
const fetchOriginal = globalThis.fetch;
globalThis.fetch = (async () => new Response('{}', { status: 404 })) as unknown as typeof fetch;
afterEach(() => render(null, document.body));
afterAll(async () => {
  globalThis.fetch = fetchOriginal;
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');
const EVENTO = {
  href: '/e.ics',
  uid: 'e',
  summary: 'Tenis',
  start: '20261111T090000',
  end: '20261111T100000',
  location: 'https://mapa.eu/pista',
  description: 'Reserva en www.club.eu, y no olvides la raqueta',
  ical: 'BEGIN:VEVENT\r\nUID:e\r\nDTSTART:20261111T090000\r\nDTEND:20261111T100000\r\nATTENDEE:mailto:ana@x.eu\r\nEND:VEVENT',
} as unknown as GridEvent;

interface Llamadas {
  copias: string[];
  colores: string[];
}
async function abrir(extra: Partial<GridEvent> = {}): Promise<Llamadas> {
  const llamadas: Llamadas = { copias: [], colores: [] };
  await act(() => {
    render(
      <I18nProvider locale="es">
        <ToastProvider>
          <EventPopover
            t={t}
            locale="es"
            event={{ ...EVENTO, ...extra }}
            anchor={new DOMRect(10, 10, 100, 30)}
            accentColor="#123456"
            onClose={() => {}}
            onEdit={() => {}}
            onDelete={() => {}}
            onDuplicarEn={(_, d) => llamadas.copias.push(toDatetimeLocal(d).slice(0, 10))}
            onColor={(_, c) => llamadas.colores.push(c)}
          />
        </ToastProvider>
      </I18nProvider>,
      document.body,
    );
  });
  return llamadas;
}
const boton = (texto: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === texto);
const pulsar = (texto: string): Promise<void> =>
  act(() => boton(texto)!.click()) as unknown as Promise<void>;

test('las direcciones del lugar y de la descripción se abren aparte', async () => {
  await abrir();
  const enlaces = [...document.querySelectorAll<HTMLAnchorElement>('dd a')];
  expect(enlaces.map((a) => a.getAttribute('href'))).toEqual([
    'https://mapa.eu/pista',
    'https://www.club.eu',
  ]);
  for (const a of enlaces) {
    expect(a.target).toBe('_blank');
    expect(a.rel).toContain('noopener');
  }
});

test('duplicar: mañana, en una semana o en la fecha elegida, y dice que va sin invitados', async () => {
  const { copias } = await abrir();
  expect(document.getElementById('copia-fecha')).toBeNull();
  await pulsar('Duplicar en otro día');
  expect(document.body.textContent).toContain('no se avisa a nadie');
  await pulsar('Día siguiente (12 de noviembre)');
  await pulsar('Una semana después (18 de noviembre)');
  await act(() => {
    const el = document.getElementById('copia-fecha') as HTMLInputElement;
    el.value = '2026-12-01';
    el.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(() => {
    document
      .getElementById('copia-fecha')!
      .closest('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  });
  expect(copias).toEqual(['2026-11-12', '2026-11-18', '2026-12-01']);
});

test('el color se elige y luego se guarda, una vez', async () => {
  const { colores } = await abrir();
  await pulsar('Cambiar el color');
  const radios = [...document.querySelectorAll<HTMLButtonElement>('[role="radio"]')];
  expect(boton('Guardar')!.disabled).toBe(true);
  await act(() => radios[2]!.click());
  await act(() => radios[3]!.click());
  expect(colores).toEqual([]);
  await pulsar('Guardar');
  expect(colores).toHaveLength(1);
  expect(colores[0]).toMatch(/^#[0-9a-f]{6}$/i);
});

test('uno de solo lectura se copia, pero no cambia de color', async () => {
  await abrir({ readOnly: true });
  expect(boton('Duplicar en otro día')).toBeDefined();
  expect(boton('Cambiar el color')).toBeUndefined();
});
