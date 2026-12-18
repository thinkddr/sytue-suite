/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LOS BFF QUE CREAN UNA CONTRASEÑA DE APLICACIÓN, CON SYTUE ID PIDIENDO VOLVER A ENTRAR.
 *
 * Desde D21 Sytue ID solo la crea en los cinco minutos siguientes a entrar y, pasado
 * el plazo, contesta 403 `app_password_reauth`. Se vigila que ese 403 no acaba en el
 * 502 de «algo ha fallado», que es lo único que la pantalla no sabe arreglar:
 *
 * - el botón de un clic (`/api/app-passwords`) recibe el 403 con su código;
 * - el perfil de Apple, que es un formulario y no un `fetch`, vuelve a «Conectar tus
 *   dispositivos» en la organización, con la plataforma y `volver_a_entrar=1`.
 *
 * Y sin sesión (D25): los dos contestan el 401 de `respuestaSinSesion`, con su código,
 * y el botón de un clic también cuando es Sytue ID quien ya no acepta el token.
 */
import { afterEach, expect, mock, test } from 'bun:test';
import type { APIContext } from 'astro';
import { SIN_SESION } from '@sytue/auth';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';

const SESION = { user: { tenant: 'acme' }, accessToken: 'tok' };
/** La sesión que ve el BFF; `null` es la cookie que ya no vale. */
let sesion: typeof SESION | null = SESION;

mock.module('../../lib/auth', () => ({
  bff: { basePath: '/one/' },
  getApiSession: async () => sesion,
  idBaseUrl: () => 'https://id.sytue.test',
}));

const { POST: crearContrasena } = await import('./app-passwords.js');
const { POST: perfilApple } = await import('./apple-profile.js');

const fetchOriginal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  sesion = SESION;
});

/** Sytue ID contesta siempre esto. */
function sytueId(estado: number, cuerpo: unknown): void {
  globalThis.fetch = (async () =>
    Response.json(cuerpo, { status: estado })) as unknown as typeof fetch;
}

const contexto = (request: Request): APIContext => ({ request }) as unknown as APIContext;

const REAUTH = { error: { code: 'app_password_reauth', message: 'x' } };

// VISTO EN ROJO (2026-12-13): el 403 salía como un 502 sin cuerpo.
test('el botón de un clic recibe el 403 de volver a entrar con su código', async () => {
  sytueId(403, REAUTH);
  const res = await crearContrasena(
    contexto(
      new Request('https://one.sytue.test/one/api/app-passwords', {
        method: 'POST',
        body: JSON.stringify({ label: 'Thunderbird' }),
      }),
    ),
  );
  expect(res.status).toBe(403);
  expect(((await res.json()) as { error: { code: string } }).error.code).toBe(
    'app_password_reauth',
  );

  // Cualquier otro fallo sigue siendo un 502: no hay nada que hacer con él.
  sytueId(500, {});
  const otro = await crearContrasena(
    contexto(
      new Request('https://one.sytue.test/one/api/app-passwords', {
        method: 'POST',
        body: JSON.stringify({ label: 'Thunderbird' }),
      }),
    ),
  );
  expect(otro.status).toBe(502);
});

// VISTO EN ROJO (2026-12-13): el formulario acababa en un 502, una página en blanco.
test('el perfil de Apple vuelve a la página con la plataforma y el aviso', async () => {
  sytueId(403, REAUTH);
  const form = new FormData();
  form.set('plataforma', 'mac');
  const res = await perfilApple(
    contexto(
      new Request('https://one.sytue.test/one/api/apple-profile', { method: 'POST', body: form }),
    ),
  );
  expect(res.status).toBe(303);
  expect(res.headers.get('location')).toBe(
    '/one/acme/dispositivos?plataforma=mac&volver_a_entrar=1',
  );

  // Sin plataforma (o una que no es `mac`), la del iPhone.
  const sinNada = await perfilApple(
    contexto(new Request('https://one.sytue.test/one/api/apple-profile', { method: 'POST' })),
  );
  expect(sinNada.headers.get('location')).toBe(
    '/one/acme/dispositivos?plataforma=iphone&volver_a_entrar=1',
  );
});

/** El código de error de una respuesta, o `undefined` si no trae ninguno (ni cuerpo). */
async function codigo(res: Response): Promise<string | undefined> {
  return codigoDeError(await res.json().catch(() => null));
}

const pedirContrasena = (): Promise<Response> =>
  Promise.resolve(
    crearContrasena(
      contexto(
        new Request('https://one.sytue.test/one/api/app-passwords', {
          method: 'POST',
          body: JSON.stringify({ label: 'Thunderbird' }),
        }),
      ),
    ),
  );

// VISTO EN ROJO (2026-12-14): sin sesión, el botón de un clic recibía un 401 sin cuerpo
// (código `undefined`), y con el token rechazado por Sytue ID, un 502.
test('el botón de un clic sin sesión recibe el 401 con su código, también si Sytue ID lo rechaza', async () => {
  sesion = null;
  const sinSesion = await pedirContrasena();
  expect(sinSesion.status).toBe(401);
  expect(await codigo(sinSesion)).toBe(SIN_SESION);

  // La cookie vale, pero Sytue ID ya no acepta el token (revocado, sesión cerrada en
  // otro sitio): reintentar no lo arregla, volver a entrar sí.
  sesion = SESION;
  sytueId(401, { error: { code: 'unauthorized', message: 'x' } });
  const rechazado = await pedirContrasena();
  expect(rechazado.status).toBe(401);
  expect(await codigo(rechazado)).toBe(SIN_SESION);
});

// VISTO EN ROJO (2026-12-14): sin sesión, el perfil de Apple contestaba un 401 sin cuerpo.
test('el perfil de Apple sin sesión contesta el 401 con su código', async () => {
  sesion = null;
  const res = await perfilApple(
    contexto(new Request('https://one.sytue.test/one/api/apple-profile', { method: 'POST' })),
  );
  expect(res.status).toBe(401);
  expect(await codigo(res)).toBe(SIN_SESION);
});
