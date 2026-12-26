/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «CONECTAR TUS DISPOSITIVOS» CUANDO HAY QUE VOLVER A ENTRAR (D21).
 *
 * El botón de un clic y el perfil de Apple crean una contraseña de aplicación, y
 * Sytue ID solo la crea en los cinco minutos siguientes a entrar. Se vigila:
 *
 * - que el 403 `app_password_reauth` del botón de un clic no se cuenta como «no se ha
 *   podido», sino con el aviso y el botón de volver a entrar, que pide `reauth=1` y
 *   vuelve a esta página con la plataforma;
 * - que el 401 de la sesión caída (`respuestaSinSesion`, D25) tampoco: reintentar no lo
 *   arregla, volver a entrar sí;
 * - que la vuelta del perfil de Apple (`?plataforma=iphone&volver_a_entrar=1`) abre el
 *   asistente en sus instrucciones con el aviso, y que el formulario lleva la
 *   plataforma para que su BFF sepa adónde volver.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { respuestaSinSesion } from '@sytue/auth/server';
import { catalogs } from '@sytue/i18n';
import { en } from '../i18n/messages/en.js';
import type { ClientEndpoints } from './ConnectDevices.js';

// El prefijo del portal, como en el build (`base: '/one'`).
process.env.BASE_URL ??= '/one/';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://one.sytue.test/one/dispositivos' });

const { ConnectDevices } = await import('./ConnectDevices.js');
const fetchOriginal = globalThis.fetch;

const ENDPOINTS: ClientEndpoints = {
  domain: 'sytue.test',
  imap: { host: 'imap.sytue.test', port: 993, tls: 'implicit' },
  smtp: { host: 'smtp.sytue.test', port: 465, tls: 'implicit' },
  caldav_url: 'https://calendar.sytue.test/dav',
  carddav_url: 'https://contacts.sytue.test/dav',
  webdav_url: 'https://drive.sytue.test/dav',
  apple_profile_url: 'https://id.sytue.test/account/apple.mobileconfig',
};

afterEach(() => {
  act(() => render(null, document.body));
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
});

afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

async function esperar(cond: () => boolean): Promise<void> {
  for (let i = 0; i < 50 && !cond(); i++) {
    await act(async () => {
      await new Promise((r) => setTimeout(r, 5));
    });
  }
  expect(cond()).toBe(true);
}

const boton = (texto: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto,
  );

const alertas = (): string[] =>
  [...document.querySelectorAll('[role="alert"]')].map((a) => a.textContent ?? '');

/** Pulsa «Volver a entrar» y devuelve adónde ha mandado. */
async function volverAEntrar(): Promise<URL> {
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    const b = boton(en['devices.reauth.action']);
    expect(b).toBeDefined();
    await act(async () => {
      b!.click();
    });
    expect(ir).toHaveBeenCalledTimes(1);
    return new URL(String(ir.mock.calls[0]![0]), window.location.origin);
  } finally {
    ir.mockRestore();
  }
}

/**
 * Pinta el asistente en Thunderbird, pulsa «Configurar Thunderbird» con `respuesta` como
 * lo que contesta el BFF y espera al aviso de volver a entrar.
 */
async function configurarYVerAviso(respuesta: () => Response): Promise<void> {
  globalThis.fetch = (async () => respuesta()) as unknown as typeof fetch;
  await act(async () => {
    render(
      <ConnectDevices
        locale="en"
        email="ana@sytue.test"
        endpoints={ENDPOINTS}
        plataforma="thunderbird"
      />,
      document.body,
    );
  });
  const configurar = boton(en['devices.oneClick.thunderbird']);
  expect(configurar).toBeDefined();
  await act(async () => {
    configurar!.click();
  });
  await esperar(
    () =>
      alertas().some((a) => a.includes(en['devices.reauth.body'])) ||
      (document.body.textContent ?? '').includes(en['devices.oneClick.failTitle']),
  );
  expect(document.body.textContent).not.toContain(en['devices.oneClick.failTitle']);
  expect(alertas().some((a) => a.includes(en['devices.reauth.body']))).toBe(true);
}

// VISTO EN ROJO (2026-12-13): sin mirar `pideVolverAEntrar` en el botón de un clic, salía
// «The app password could not be created» y no había botón de volver a entrar.
test('el botón de un clic con la sesión vieja ofrece volver a entrar, no un fallo', async () => {
  await configurarYVerAviso(() =>
    Response.json({ error: { code: 'app_password_reauth' } }, { status: 403 }),
  );

  const destino = await volverAEntrar();
  expect(destino.pathname.endsWith('/auth/login')).toBe(true);
  expect(destino.searchParams.get('reauth')).toBe('1');
  expect(destino.searchParams.get('returnTo')).toBe('/one/dispositivos?plataforma=thunderbird');
});

// VISTO EN ROJO (2026-12-14): sin mirar `sesionCaida`, el 401 sin sesión salía como «The app
// password could not be created» con «Try again in a moment», que no lo arregla nunca.
test('el botón de un clic con la sesión caída ofrece volver a entrar, no reintentar', async () => {
  await configurarYVerAviso(() => respuestaSinSesion());

  const destino = await volverAEntrar();
  expect(destino.searchParams.get('reauth')).toBe('1');
  expect(destino.searchParams.get('returnTo')).toBe('/one/dispositivos?plataforma=thunderbird');
});

// VISTO EN ROJO (2026-12-13): sin leer `volverAEntrar`, la vuelta del perfil de Apple abría las
// instrucciones sin aviso; sin la plataforma en las props, abría en «qué usas».
test('la vuelta del perfil de Apple abre sus instrucciones con el aviso', async () => {
  await act(async () => {
    render(
      <ConnectDevices
        locale="en"
        email="ana@sytue.test"
        endpoints={ENDPOINTS}
        plataforma="iphone"
        volverAEntrar
      />,
      document.body,
    );
  });
  expect(boton(en['devices.apple.download'])).toBeDefined();
  expect(alertas().some((a) => a.includes(en['devices.reauth.body']))).toBe(true);
  const campo = document.querySelector<HTMLInputElement>('form input[name="plataforma"]');
  expect(campo?.value).toBe('iphone');

  const destino = await volverAEntrar();
  expect(destino.searchParams.get('reauth')).toBe('1');
  expect(destino.searchParams.get('returnTo')).toBe('/one/dispositivos?plataforma=iphone');
});

// Con el correo en la bóveda el servidor rechaza IMAP y SMTP: se dice, y no salen ni sus
// servidores ni la contraseña de Outlook, que solo lleva el correo. El calendario y los
// contactos siguen.
test.each([
  ['iphone', true, true],
  ['thunderbird', true, true],
  ['android', true, true],
  ['outlook', false, true],
  ['drive', false, false],
] as const)(
  'con el correo en la bóveda, %s no ofrece IMAP ni SMTP',
  async (plataforma, dav, avisa) => {
    const pintar = (sinClientesDeCorreo: boolean) =>
      act(async () => {
        render(null, document.body);
        render(
          <ConnectDevices
            locale="en"
            email="ana@sytue.test"
            endpoints={ENDPOINTS}
            plataforma={plataforma}
            sinClientesDeCorreo={sinClientesDeCorreo}
          />,
          document.body,
        );
      });
    const enPantalla = (): string =>
      document.body.innerHTML + [...document.querySelectorAll('input')].map((i) => i.value).join();
    const aviso = catalogs.en['vault.mailClientsUnavailable'];

    await pintar(true);
    expect(document.body.textContent!.includes(aviso)).toBe(avisa);
    expect(enPantalla()).not.toContain(ENDPOINTS.imap.host);
    expect(enPantalla()).not.toContain(ENDPOINTS.smtp.host);
    expect(enPantalla().includes(ENDPOINTS.caldav_url)).toBe(dav);
    if (plataforma === 'outlook') expect(boton(en['devices.oneClick.outlook'])).toBeUndefined();

    await pintar(false);
    expect(document.body.textContent).not.toContain(aviso);
    expect(enPantalla().includes(ENDPOINTS.imap.host)).toBe(avisa);
  },
);
