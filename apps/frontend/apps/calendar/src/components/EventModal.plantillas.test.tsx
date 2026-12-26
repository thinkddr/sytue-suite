/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO QUE AHORRA TECLEAR EN EL FORMULARIO: pegar una lista de correos, elegirlos de
 * Contactos, la duración de un toque, «cada N», la posición mensual y las plantillas. Lo
 * que importa es lo que viaja al guardar, y que elegir a alguien no guarde ni envíe nada.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
// `useT` no es un hook: devuelve el traductor ya atado a un idioma.
import { useT as traductor } from '../i18n/index.js';
import type { Calendar } from '../client/calendarApi.js';
import { leerPlantillas } from '../lib/preferencias.js';
import { EventModal, type EditingEvent } from './EventModal.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();

const calendarios = [
  { url: '/dav/cal/mio/', displayName: 'Mío', id: 'mio', isDefault: true },
  { url: '/dav/cal/otro/', displayName: 'Otro', id: 'otro' },
] as Calendar[];

let enviados: { url: string; method: string; body: Record<string, unknown> }[] = [];
const fetchOriginal = globalThis.fetch;
beforeEach(() => {
  localStorage.clear();
  enviados = [];
  globalThis.fetch = (async (url: string | URL | Request, init?: RequestInit) => {
    const u = String(url);
    enviados.push({
      url: u,
      method: init?.method ?? 'GET',
      body: typeof init?.body === 'string' ? JSON.parse(init.body) : {},
    });
    const cuerpo = u.includes('/api/contacts')
      ? { contacts: [{ name: 'Marta Ruiz', email: 'marta@x.eu' }] }
      : { ok: true, href: '/x.ics', uid: 'x' };
    return new Response(JSON.stringify(cuerpo), {
      headers: { 'content-type': 'application/json' },
    });
  }) as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');

async function abrir(editing: Partial<EditingEvent> = {}, porDefecto?: string): Promise<void> {
  await act(() => {
    render(
      <ToastProvider>
        <EventModal
          t={t}
          locale="es"
          open
          calendars={calendarios}
          calendarioPorDefecto={porDefecto}
          userId="ana"
          editing={{
            href: null,
            summary: 'Clase',
            // El segundo martes de enero de 2026.
            start: new Date(2026, 0, 13, 9, 0),
            end: new Date(2026, 0, 13, 10, 0),
            ...editing,
          }}
          onClose={() => {}}
          onSaved={() => {}}
        />
      </ToastProvider>,
      document.body,
    );
  });
}

const campo = <E extends HTMLElement = HTMLInputElement>(id: string): E => {
  const el = document.getElementById(id);
  if (!el) throw new Error(`sin #${id}`);
  return el as E;
};
async function poner(id: string, valor: string, evento: 'input' | 'change'): Promise<void> {
  await act(() => {
    const el = campo(id);
    el.value = valor;
    el.dispatchEvent(new Event(evento, { bubbles: true }));
  });
}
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
    await new Promise((r) => setTimeout(r, 0));
  }) as Promise<void>;
async function guardar(): Promise<{ input: Record<string, unknown>; calendarUrl: unknown }> {
  await pulsar('Guardar');
  const post = enviados.find((e) => e.url.endsWith('/api/event'));
  if (!post) throw new Error('no se guardó');
  return {
    input: (post.body['eventInput'] ?? {}) as Record<string, unknown>,
    calendarUrl: post.body['calendarUrl'],
  };
}

test('una lista pegada entra entera, y lo que no es un correo se queda para corregirlo', async () => {
  await abrir();
  await poner('ev-invitee', 'Ana <ana@x.eu>; luis@x.eu, pau', 'input');
  await act(() => {
    campo('ev-invitee').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }),
    );
  });
  expect(campo('ev-invitee').value).toBe('pau');
  await poner('ev-invitee', '', 'input');
  expect((await guardar()).input['attendees']).toEqual(['ana@x.eu', 'luis@x.eu']);
});

test('elegir a alguien de Contactos solo rellena: hasta «Guardar» no sale ninguna escritura', async () => {
  await abrir();
  await act(() => campo('ev-invitee').focus());
  await poner('ev-invitee', 'mar', 'input');
  // Lo que espera el campo antes de preguntar, y la respuesta.
  await act(() => new Promise<void>((r) => setTimeout(r, 260)));
  const opcion = document.querySelector<HTMLElement>('[role="option"]');
  expect(opcion?.textContent).toContain('Marta Ruiz');
  await act(() => {
    opcion!.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
    opcion!.click();
  });
  expect(document.body.textContent).toContain('marta@x.eu');
  expect(enviados.every((e) => e.method === 'GET')).toBe(true);
  expect((await guardar()).input['attendees']).toEqual(['marta@x.eu']);
});

test('la duración de un toque mueve el fin y se marca', async () => {
  await abrir();
  expect(boton('1 h').getAttribute('aria-pressed')).toBe('true');
  await pulsar('45 min');
  expect(campo('ev-end').value).toBe('2026-01-13T09:45');
  expect(boton('45 min').getAttribute('aria-pressed')).toBe('true');
});

test('«cada 2 meses, el 2.º martes» viaja con intervalo y posición', async () => {
  await abrir();
  await poner('ev-repeat', 'MONTHLY', 'change');
  expect([...campo<HTMLSelectElement>('ev-repeat-pos').options].map((o) => o.text)).toEqual([
    'El día 13 de cada mes',
    '2.º martes del mes',
  ]);
  await poner('ev-repeat-pos', '2TU', 'change');
  await poner('ev-repeat-interval', '2', 'input');
  expect((await guardar()).input['recurrence']).toEqual({
    freq: 'MONTHLY',
    interval: 2,
    posicion: '2TU',
  });
});

test('mover el inicio mueve la posición con él', async () => {
  await abrir();
  await poner('ev-repeat', 'MONTHLY', 'change');
  await poner('ev-repeat-pos', '2TU', 'change');
  await poner('ev-start', '2026-01-21T09:00', 'input');
  expect(campo<HTMLSelectElement>('ev-repeat-pos').value).toBe('3WE');
});

test('un evento se guarda como plantilla y otro nuevo la recupera, en la fecha del nuevo', async () => {
  await abrir({ location: 'Aula 3', invitees: ['ana@x.eu'], end: new Date(2026, 0, 13, 10, 30) });
  await pulsar('Guardar como plantilla');
  await pulsar('Guardar');
  expect(leerPlantillas('ana')).toMatchObject([
    { nombre: 'Clase', titulo: 'Clase', duracion: 90, lugar: 'Aula 3', invitados: ['ana@x.eu'] },
  ]);
  expect(enviados.filter((e) => e.method !== 'GET')).toHaveLength(0);

  render(null, document.body);
  await abrir({
    summary: '',
    start: new Date(2026, 1, 2, 16, 0),
    end: new Date(2026, 1, 2, 17, 0),
  });
  await poner('ev-plantilla', 'Clase', 'change');
  expect(campo('ev-summary').value).toBe('Clase');
  expect(campo('ev-location').value).toBe('Aula 3');
  expect(campo('ev-start').value).toBe('2026-02-02T16:00');
  expect(campo('ev-end').value).toBe('2026-02-02T17:30');
});

test('un evento nuevo nace en el calendario elegido en Ajustes', async () => {
  await abrir({}, '/dav/cal/otro/');
  expect((await guardar()).calendarUrl).toBe('/dav/cal/otro/');
});
