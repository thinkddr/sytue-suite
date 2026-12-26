/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL MENÚ DE CUENTA NO BORRA EL MENSAJE DE ESTADO. Publicaba «En línea» sin mensaje al
 * abrir cada app, así que «De vacaciones» puesto en una se borraba al entrar en otra.
 *
 * Visto en ROJO con el `setPresence('online')` de antes: el Hub acababa con ''.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { HubClient } from '@sytue/api-clients';
import type { SytueUser } from '@sytue/auth';
import type { ProductKey } from '@sytue/config';
import { I18nProvider } from '@sytue/i18n/preact';
import { ThemeProvider, ToastProvider } from '@sytue/ui';
import { AccountMenu } from './AccountMenu.js';
import { ShellContext } from './context.js';
import { guardarEstado, leerEstado } from './estado.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const user: SytueUser = {
  id: 'u1',
  email: 'ana@sytue.test',
  emailVerified: true,
  name: 'Ana García',
  preferredUsername: 'ana',
  roles: [],
  groups: [],
};

/** La presencia tal y como la guarda el Hub: un PUT la sustituye entera. */
let guardada: { state: string; status: string } | null;
let caido = false;
beforeEach(() => {
  guardada = null;
  caido = false;
  localStorage.clear();
});
const responder = (cuerpo: unknown): Response =>
  new Response(JSON.stringify(cuerpo), { headers: { 'content-type': 'application/json' } });
const hub = new HubClient({
  baseUrl: 'https://hub.test',
  auth: { getAccessToken: () => 'tok' },
  fetchImpl: ((_: string, init?: RequestInit) => {
    if (caido) return Promise.reject(new Error('sin red'));
    if (init?.method === 'PUT') {
      guardada = JSON.parse(String(init.body)) as typeof guardada;
      return Promise.resolve(responder({ ok: true }));
    }
    return Promise.resolve(responder({ presence: [guardada ?? { state: 'offline' }] }));
  }) as typeof fetch,
});

const quieto = () => act(() => new Promise((r) => setTimeout(r, 5)));

async function abrir(currentApp: ProductKey = 'mail'): Promise<() => void> {
  const host = document.body.appendChild(document.createElement('div'));
  act(() => {
    render(
      <I18nProvider locale="es">
        <ThemeProvider>
          <ToastProvider>
            <ShellContext.Provider
              value={{ currentApp, hub, hubBaseUrl: '/hub', user, accessToken: 'x' }}
            >
              <AccountMenu />
            </ShellContext.Provider>
          </ToastProvider>
        </ThemeProvider>
      </I18nProvider>,
      host,
    );
  });
  await quieto();
  act(() => host.querySelector('button')!.click());
  return () => {
    act(() => render(null, host));
    host.remove();
  };
}

const item = (texto: string): HTMLElement =>
  [...document.querySelectorAll<HTMLElement>('[role="menuitem"]')].find((e) =>
    e.textContent?.includes(texto),
  )!;

test('abrir otra app respeta la presencia y el mensaje que ya había', async () => {
  guardada = { state: 'busy', status: 'De viaje' };
  const cerrar = await abrir();
  expect(guardada).toEqual({ state: 'busy', status: 'De viaje' });
  expect(item('De viaje')).toBeDefined();
  // Y cambiar solo la presencia tampoco lo borra.
  act(() => item('Ausente').click());
  await quieto();
  expect(guardada).toEqual({ state: 'away', status: 'De viaje' });
  cerrar();
});

test('poner un mensaje con plazo, y al caducar con la app cerrada vuelve a quedar vacío', async () => {
  let cerrar = await abrir();
  act(() => item('Estado personalizado').click());
  const campo = document.querySelector<HTMLInputElement>('#sytue-estado-texto')!;
  const plazo = document.querySelector<HTMLSelectElement>('#sytue-estado-plazo')!;
  act(() => {
    campo.value = 'En una feria';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
    plazo.value = '1h';
    plazo.dispatchEvent(new Event('change', { bubbles: true }));
  });
  act(() => campo.form!.requestSubmit());
  await quieto();
  expect(guardada).toEqual({ state: 'online', status: 'En una feria' });
  expect(item('En una feria').textContent).toContain('Hasta');
  const suyo = leerEstado('u1')!;
  expect(suyo.caduca! - Date.now()).toBeGreaterThan(59 * 60_000);
  cerrar();

  // Pasa la hora con todo cerrado; el Hub aún lo tiene de otra app que lo renovaba.
  guardarEstado('u1', { ...suyo, caduca: Date.now() - 1 });
  guardada = null;
  cerrar = await abrir();
  expect(guardada).toEqual({ state: 'online', status: '' });
  expect(item('Estado personalizado')).toBeDefined();
  cerrar();
});

test('si el Hub no contesta, lo escrito no se pierde y se dice', async () => {
  const cerrar = await abrir();
  act(() => item('Estado personalizado').click());
  const campo = document.querySelector<HTMLInputElement>('#sytue-estado-texto')!;
  act(() => {
    campo.value = 'En una feria';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  caido = true;
  act(() => campo.form!.requestSubmit());
  await quieto();
  expect(document.querySelector<HTMLInputElement>('#sytue-estado-texto')?.value).toBe(
    'En una feria',
  );
  expect(document.body.textContent).toContain('No se pudo cambiar la presencia');
  expect(leerEstado('u1')).toBeNull();
  cerrar();
});

test('en Rooms no hay un segundo editor: se pone en su cabecera', async () => {
  const cerrar = await abrir('rooms');
  expect(item('Ausente')).toBeDefined();
  expect(item('Estado personalizado')).toBeUndefined();
  cerrar();
});
