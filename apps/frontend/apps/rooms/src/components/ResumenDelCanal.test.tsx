/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ponme al día» con la sesión caída (`ResumenDelCanal.tsx`): no es «no se ha podido
 * resumir», es volver a entrar. Y el asistente apagado se reconoce venga su código como
 * texto en la raíz o en el sobre de httpx. Contra un BFF falso. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { respuestaSinSesion } from '@sytue/auth/server';
import { catalogs } from '@sytue/i18n';
import { I18nProvider } from '@sytue/i18n/preact';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
const fetchOriginal = globalThis.fetch;
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const { pedirResumen, ResumenDelCanal } = await import('./ResumenDelCanal.js');
const { olvidarSesionDeLaPagina, publicarIdentidad } = await import('@sytue/shell/sesion');

const t = ((k: string) => k) as never;
const comun = catalogs.en;

let host: HTMLElement | null = null;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  if (host) render(null, host);
  host?.remove();
  host = null;
  olvidarSesionDeLaPagina();
});

/** Con quién está la sesión que contesta /auth/session; `null` = sin sesión. */
let sesionActual: { id: string; tenant: string } | null = null;

/** El BFF: `respuesta` contesta al resumen; /auth/session, con `sesionActual`. */
function bff(respuesta: () => Response): void {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  sesionActual = { id: 'ana', tenant: 'acme' };
  globalThis.fetch = (async (url: RequestInfo | URL) =>
    String(url).endsWith('/auth/session')
      ? sesionActual
        ? Response.json({ authenticated: true, user: sesionActual })
        : Response.json({ authenticated: false }, { status: 401 })
      : respuesta()) as unknown as typeof fetch;
}

async function pintar(resumen: Parameters<typeof ResumenDelCanal>[0]['resumen']): Promise<void> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () =>
    render(
      <I18nProvider locale="en">
        <ResumenDelCanal resumen={resumen} t={t} />
      </I18nProvider>,
      host!,
    ),
  );
}

// VISTO EN ROJO (2026-12-14): sin mirar `sesionCaida`, la sesión caída salía como
// `{ tipo: 'fallo' }`, o sea «No se ha podido resumir el canal», sin botón. Y con el
// `ResumenDelCanal.tsx` de antes, volvía sin su estado y con el botón de esta pestaña.
test('con la sesión caída ofrece entrar en otra pestaña, no «no se ha podido resumir»', async () => {
  bff(() => respuestaSinSesion());
  const resumen = await pedirResumen('c1');
  expect(resumen).toEqual({ tipo: 'sinSesion', estado: 'caida' });

  await pintar(resumen);
  expect(host!.textContent).toContain(comun['session.endedKeepWork']);
  expect(host!.textContent).not.toContain('channel.summaryError');
  const enlace = host!.querySelector<HTMLAnchorElement>('a[target="_blank"]');
  expect(enlace?.textContent?.trim()).toBe(comun['session.signInNewTab']);
});

// VISTO EN ROJO (2026-12-14): con `pedirResumen` en `fetch` a pelo, el segundo resumen se
// pedía con la sesión de la otra organización y salía su texto.
test('si la sesión vuelve con otra organización, no se pide y se dice por qué', async () => {
  bff(() => respuestaSinSesion());
  await pedirResumen('c1');
  bff(() => Response.json({ texto: 'lo de globex' }));
  sesionActual = { id: 'ana', tenant: 'globex' };

  const resumen = await pedirResumen('c1');
  expect(resumen).toEqual({ tipo: 'sinSesion', estado: 'otra' });
  await pintar(resumen);
  expect(host!.textContent).toContain(comun['session.otherAccount']);
  expect(host!.textContent).not.toContain('lo de globex');
});

// VISTO EN ROJO (2026-12-14): leyendo `error` como texto, el código en el sobre de httpx
// salía como fallo genérico y no como asistente apagado.
test('el asistente apagado se reconoce en la raíz y en el sobre', async () => {
  bff(() => Response.json({ error: 'ai_not_configured' }, { status: 503 }));
  expect(await pedirResumen('c1')).toEqual({ tipo: 'apagado' });
  bff(() =>
    Response.json({ error: { code: 'ai_not_configured', message: 'off' } }, { status: 503 }),
  );
  expect(await pedirResumen('c1')).toEqual({ tipo: 'apagado' });
  bff(() => Response.json({ texto: 'Ana: pendiente' }));
  expect(await pedirResumen('c1')).toEqual({ tipo: 'texto', texto: 'Ana: pendiente' });
  bff(() => new Response('no es JSON', { status: 502 }));
  expect(await pedirResumen('c1')).toEqual({ tipo: 'fallo' });
});
