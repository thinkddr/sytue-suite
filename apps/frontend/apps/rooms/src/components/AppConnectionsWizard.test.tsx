/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El asistente de conexiones (Slack, Teams, Google Chat) con la sesión caída
 * (`AppConnectionsWizard.tsx`): ni al cargar, ni al autorizar, ni al pedir los destinos,
 * conectar o desconectar dice «No se pudo…» (ni «Sin canales»): dice que hay que volver
 * a entrar, en una pestaña nueva, y lo elegido se queda para repetir. Contra un BFF
 * falso. Ejecutar: `bun test`.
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

const { AppConnectionsWizard } = await import('./AppConnectionsWizard.js');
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
/** Las acciones (`action` del cuerpo) de los POST que han llegado al BFF. */
let acciones: string[] = [];

/**
 * El BFF: el GET da las conexiones (o `alCargar()`); el GET con `?instance=`, los
 * destinos (`alPedirDestinos()`); el POST, `alPedir()`; /auth/session, `sesionActual`.
 */
function bff(
  alCargar: () => Response,
  alPedir: () => Response = () => respuestaSinSesion(),
  alPedirDestinos: () => Response = () => Response.json({ items: [] }),
) {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  sesionActual = { id: 'ana', tenant: 'acme' };
  acciones = [];
  globalThis.fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
    const ruta = String(url);
    if (ruta.endsWith('/auth/session'))
      return sesionActual
        ? Response.json({ authenticated: true, user: sesionActual })
        : Response.json({ authenticated: false }, { status: 401 });
    if ((init?.method ?? 'GET') === 'GET')
      return ruta.includes('?instance=') ? alPedirDestinos() : alCargar();
    acciones.push((JSON.parse(String(init?.body ?? '{}')) as { action?: string }).action ?? '');
    return alPedir();
  }) as unknown as typeof fetch;
}

async function esperar(): Promise<void> {
  for (let i = 0; i < 6; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
}

let conectado = '';

/** Monta el asistente con Slack elegido y devuelve dónde pinta su pie. */
async function montar(): Promise<HTMLElement> {
  conectado = '';
  host = document.createElement('div');
  document.body.appendChild(host);
  const pie = document.createElement('div');
  host.appendChild(pie);
  const cuerpo = document.createElement('div');
  host.appendChild(cuerpo);
  await act(async () =>
    render(
      <I18nProvider locale="en">
        <AppConnectionsWizard
          initialProvider="slack"
          channels={[{ id: 'c1', name: 'general' }] as never}
          activeChannelId="c1"
          footerTarget={pie}
          onClose={() => undefined}
          onConnected={(canal) => {
            conectado = canal;
          }}
          t={t}
        />
      </I18nProvider>,
      cuerpo,
    ),
  );
  await esperar();
  return pie;
}

const conexiones = (): Response =>
  Response.json({
    available: true,
    providers: [{ key: 'slack', name: 'Slack', scopes: [], connected: false, available: true }],
    items: [],
  });

/** Slack ya autorizado: el asistente abre directamente en el paso de los canales. */
const conectadas = (): Response =>
  Response.json({
    available: true,
    providers: [
      {
        key: 'slack',
        name: 'Slack',
        scopes: [],
        connected: true,
        available: true,
        instance_id: 'i1',
      },
    ],
    items: [{ id: 'i1', template_key: 'slack', name: 'Acme Slack', connected: true }],
  });

const destinos = (): Response => Response.json({ items: [{ id: 'r1', name: 'equipo' }] });

const boton = (donde: ParentNode, texto: string) =>
  [...donde.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto,
  );

/** El aviso de la sesión caída con su enlace a una pestaña nueva. */
function avisoDeOtraPestana(): void {
  expect(host!.textContent).toContain(comun['session.endedKeepWork']);
  const enlace = host!.querySelector<HTMLAnchorElement>('a[target="_blank"]');
  expect(enlace?.textContent?.trim()).toBe(comun['session.signInNewTab']);
}

// VISTO EN ROJO (2026-12-14): con el código anterior, la sesión caída al cargar decía
// «appConnection.failed» con un «Reintentar» que no podía salir bien. Y con el botón de
// esta misma pestaña («session.ended»), el enlace a una nueva no estaba.
test('con la sesión caída al cargar, ofrece entrar en otra pestaña y reintentar', async () => {
  bff(() => respuestaSinSesion());
  await montar();
  avisoDeOtraPestana();
  expect(host!.textContent).not.toContain('appConnection.failed');
  expect(boton(host!, 'action.retry')).toBeDefined();
});

// VISTO EN ROJO (2026-12-14): con el código anterior, la sesión caída al autorizar leía
// `error` como texto de un sobre de httpx y decía «appConnection.failed». Y con el botón
// de esta misma pestaña, el enlace a una nueva no estaba.
test('con la sesión caída al autorizar, ofrece entrar en otra pestaña y sigue en el paso', async () => {
  bff(conexiones);
  const pie = await montar();
  const seguir = boton(pie, 'appConnection.continue');
  expect(seguir).toBeDefined();
  await act(async () => seguir!.click());
  await esperar();
  avisoDeOtraPestana();
  expect(host!.textContent).not.toContain('appConnection.failed');
  expect(boton(pie, 'appConnection.continue')).toBeDefined();
});

// El código del proveedor caído se sigue leyendo, ahora con `codigoDeError`.
// VISTO EN ROJO (2026-12-14): comparando con otro código, salía «appConnection.failed».
test('el proveedor caído se sigue diciendo como tal', async () => {
  bff(conexiones, () => Response.json({ error: 'oauth_provider_unavailable' }, { status: 503 }));
  const pie = await montar();
  await act(async () => boton(pie, 'appConnection.continue')!.click());
  await esperar();
  expect(host!.querySelector('[role="alert"]')?.textContent).toBe('external.unavailable');
});

// VISTO EN ROJO (2026-12-14): con el código anterior, los destinos con la sesión caída
// dejaban el desplegable de destinos, vacío, como si Slack no tuviera canales; y el aviso
// era el de esta misma pestaña.
test('con la sesión caída al pedir los destinos, no dice que no hay canales', async () => {
  bff(conectadas, undefined, () => respuestaSinSesion());
  await montar();
  avisoDeOtraPestana();
  expect(document.getElementById('app-remote-channel')).toBeNull();
  expect(boton(host!, 'action.retry')).toBeDefined();
});

// VISTO EN ROJO (2026-12-14): con el código anterior, el aviso al conectar era el de
// esta misma pestaña («session.ended»), que al entrar tiraba lo elegido.
test('con la sesión caída al conectar, lo elegido se queda y se conecta al volver', async () => {
  let caida = true;
  bff(conectadas, () => (caida ? respuestaSinSesion() : Response.json({ ok: true })), destinos);
  const pie = await montar();
  // Un solo destino: viene elegido. Al repaso, y a conectar.
  await act(async () => boton(pie, comun['ui.wizard.next'])!.click());
  await esperar();
  await act(async () => boton(pie, 'appConnection.connect')!.click());
  await esperar();
  avisoDeOtraPestana();
  expect(host!.textContent).not.toContain('appConnection.failed');
  expect(conectado).toBe('');

  // En la otra pestaña se ha vuelto a entrar con la misma cuenta: se repite y sale.
  caida = false;
  await act(async () => boton(pie, 'appConnection.connect')!.click());
  await esperar();
  expect(acciones).toEqual(['connect-bridge', 'connect-bridge']);
  expect(conectado).toBe('c1');
});

// VISTO EN ROJO (2026-12-14): con `disconnectAccount` en `fetch` y el aviso de esta misma
// pestaña, faltaba el enlace a una nueva.
test('con la sesión caída al desconectar, la cuenta sigue y se dice por qué', async () => {
  bff(conectadas, () => respuestaSinSesion(), destinos);
  await montar();
  await act(async () => boton(host!, 'integrations.bridgeDisconnect')!.click());
  const confirmar = [...host!.querySelectorAll<HTMLButtonElement>('button')].filter(
    (b) => b.textContent?.trim() === 'integrations.bridgeDisconnect',
  );
  await act(async () => confirmar[confirmar.length - 1]!.click());
  await esperar();
  avisoDeOtraPestana();
  expect(acciones).toEqual(['disconnect']);
  expect(host!.textContent).not.toContain('appConnection.disconnected');
  expect(host!.textContent).toContain('Acme Slack');
});
