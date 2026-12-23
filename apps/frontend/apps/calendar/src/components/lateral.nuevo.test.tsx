/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO NUEVO DEL LATERAL: los puntos del mini-mes (y su semana según Ajustes), los conjuntos
 * de calendarios y la importación de un .ics, que no pisa lo que ya estaba ni pierde lo
 * que falló.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render, type JSX } from 'preact';
import { act } from 'preact/test-utils';
import { I18nProvider } from '@sytue/i18n/preact';
import { ToastProvider } from '@sytue/ui';
import type { Calendar } from '../client/calendarApi.js';
// `useT` no es un hook: devuelve el traductor ya atado a un idioma.
import { useT as traductor } from '../i18n/index.js';
import { AJUSTES_POR_DEFECTO, leerConjuntos } from '../lib/preferencias.js';
import { MiniMonth } from './CalendarApp.js';
import type { GridEvent } from './CalendarGrid.js';
import { Conjuntos } from './Conjuntos.js';
import { ajustarFechas } from './dates.js';
import { ImportarIcs } from './ImportarIcs.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
const fetchOriginal = globalThis.fetch;
beforeEach(() => localStorage.clear());
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  ajustarFechas(AJUSTES_POR_DEFECTO);
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');
const pintar = (hijo: JSX.Element): Promise<void> =>
  act(() =>
    render(
      <I18nProvider locale="es">
        <ToastProvider>{hijo}</ToastProvider>
      </I18nProvider>,
      document.body,
    ),
  ) as unknown as Promise<void>;
const boton = (texto: string): HTMLButtonElement => {
  const b = [...document.querySelectorAll('button')].find(
    (x) => x.textContent?.trim() === texto || x.getAttribute('aria-label') === texto,
  );
  if (!b) throw new Error(`sin botón «${texto}»`);
  return b;
};
const pulsar = (texto: string): Promise<void> =>
  act(async () => {
    boton(texto).click();
    await new Promise((r) => setTimeout(r, 20));
  }) as Promise<void>;

const ev = (start: string, color: string, end?: string): GridEvent =>
  ({
    href: `/${start}${color}`,
    summary: 'x',
    start,
    end,
    color,
    ical: '',
  }) as unknown as GridEvent;

function MiniMes({ semana = false }: { semana?: boolean }): JSX.Element {
  return (
    <MiniMonth
      locale="es"
      cursor={new Date(2026, 10, 11)}
      onPick={() => {}}
      onShift={() => {}}
      semana={semana}
      finesDeSemana={false}
      events={[
        ev('20261112T090000', '#111111'),
        ev('20261112T100000', '#222222'),
        ev('20261112T110000', '#333333'),
        ev('20261112T120000', '#444444'),
        ev('20261116', '#555555', '20261118'),
      ]}
    />
  );
}
const puntos = (dia: string): number => boton(dia).querySelectorAll('[data-punto]').length;

test('el mini-mes pone hasta tres puntos en los días con algo', async () => {
  await pintar(<MiniMes />);
  expect(puntos('12 de noviembre de 2026')).toBe(3);
  expect(puntos('16 de noviembre de 2026')).toBe(1);
  expect(puntos('17 de noviembre de 2026')).toBe(1);
  expect(puntos('18 de noviembre de 2026')).toBe(0);
});

test('con la semana en domingo, la rejilla y la banda de lunes a viernes se corren', async () => {
  ajustarFechas({ ...AJUSTES_POR_DEFECTO, primerDia: 0 });
  await pintar(<MiniMes semana />);
  const cabecera = document.querySelector('[aria-hidden="true"].grid')!;
  expect(cabecera.textContent).toBe('DLMXJVS');
  const banda = document.querySelector<HTMLElement>('[data-franja-semana]')!;
  expect(Number.parseFloat(banda.style.left)).toBeCloseTo(100 / 7, 1);
  expect(Number.parseFloat(banda.style.width)).toBeCloseTo(500 / 7, 1);
});

test('un conjunto se guarda, se pone, se corrige con el mismo nombre y se quita con vuelta atrás', async () => {
  const puestos: (readonly string[])[] = [];
  const lateral = (ids: string[]): JSX.Element => (
    <Conjuntos t={t} userId="ana" aLaVista={ids} onPoner={(x) => puestos.push(x)} />
  );
  const guardar = async (nombre: string): Promise<void> => {
    await pulsar('Guardar los calendarios a la vista como conjunto');
    await act(() => {
      const el = document.getElementById('conjunto-nombre') as HTMLInputElement;
      el.value = nombre;
      el.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(() => {
      document
        .getElementById('form-conjunto')!
        .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
  };
  await pintar(lateral(['a', 'b']));
  await guardar('Trabajo');
  await pintar(lateral(['a']));
  await pulsar('Trabajo');
  expect(puestos).toEqual([['a', 'b']]);
  await guardar('trabajo');
  expect(leerConjuntos('ana')).toEqual([{ nombre: 'trabajo', calendarios: ['a'] }]);
  await pulsar('Quitar el conjunto «trabajo»');
  expect(leerConjuntos('ana')).toEqual([]);
  await pulsar('Deshacer');
  expect(leerConjuntos('ana')).toHaveLength(1);
});

const ICS = ['uno', 'dos', 'tres']
  .map((u) => `BEGIN:VEVENT\r\nUID:${u}\r\nDTSTART:20261102T090000Z\r\nSUMMARY:${u}\r\nEND:VEVENT`)
  .join('\r\n');

test('importar: lo que ya estaba no se pisa, lo que falla se queda para reintentar', async () => {
  const puestos: string[] = [];
  let caido = true;
  globalThis.fetch = (async (_: string, init?: RequestInit) => {
    const { href } = JSON.parse(String(init?.body)) as { href: string };
    puestos.push(`${init?.method} ${href}`);
    const estado = href.includes('dos') ? 412 : href.includes('tres') && caido ? 503 : 200;
    return new Response('{}', { status: estado });
  }) as unknown as typeof fetch;
  let importados = 0;
  let cerrado = 0;
  await pintar(
    <ImportarIcs
      t={t}
      open
      calendars={[{ url: '/dav/a/', displayName: 'Trabajo' } as Calendar]}
      onClose={() => cerrado++}
      onImported={() => importados++}
    />,
  );
  const elegir = (texto: string): Promise<void> =>
    act(async () => {
      const input = document.querySelector<HTMLInputElement>('input[type="file"]')!;
      Object.defineProperty(input, 'files', {
        configurable: true,
        value: [new File([texto], 'agenda.ics')],
      });
      input.dispatchEvent(new Event('change', { bubbles: true }));
      await new Promise((r) => setTimeout(r, 20));
    }) as Promise<void>;
  await elegir('hola');
  expect(document.querySelector('p[role="alert"]')?.textContent).toContain('no tiene eventos');
  expect(boton('Importar').disabled).toBe(true);
  await elegir(`BEGIN:VCALENDAR\r\n${ICS}\r\nEND:VCALENDAR`);
  expect(document.querySelector('p[role="status"]')?.textContent).toBe('Eventos encontrados: 3');
  await pulsar('Importar');
  expect(puestos.toSorted()).toEqual([
    'PUT /dav/a/dos.ics',
    'PUT /dav/a/tres.ics',
    'PUT /dav/a/uno.ics',
  ]);
  expect(document.body.textContent).toContain('Eventos importados: 1');
  expect(document.body.textContent).toContain('Ya estaban: 1');
  expect(document.body.textContent).toContain('Sin importar: 1');
  expect([importados, cerrado]).toEqual([1, 0]);
  caido = false;
  await pulsar('Importar');
  expect(puestos.at(-1)).toBe('PUT /dav/a/tres.ics');
  expect([importados, cerrado]).toEqual([2, 1]);
});
