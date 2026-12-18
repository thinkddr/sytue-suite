/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * /api/purge — el borrado definitivo — cuando el servicio de Mail no lo acepta: un 401
 * (el token revocado aunque la cookie siga viva) es una sesión caída y se dice con el 401
 * de la suite (`respuestaSinSesion`, D25); un 403 es una falta de permiso. Antes las dos
 * salían como `{ error: 'forbidden' }` con 403. Lo que se mira es lo que lee el navegador:
 * `postJson` (`mailApi.ts`) toma el código con `codigoDeError`. Ejecutar: `bun test`.
 */
import { afterEach, expect, mock, test } from 'bun:test';
import type { APIContext } from 'astro';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';
import { SIN_SESION, esSesionCaida } from '@sytue/auth';

mock.module('./session.js', () => ({
  getApiSession: () =>
    Promise.resolve({ accessToken: 't', user: { id: 'ada', name: 'Ada', email: 'ada@sytue.eu' } }),
}));

const { POST } = await import('../pages/api/purge.js');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

/** El servicio contesta `status` a cada DELETE. */
async function purgar(status: number): Promise<Response> {
  globalThis.fetch = (async () => new Response('{}', { status })) as unknown as typeof fetch;
  const request = new Request('https://mail.sytue.eu/api/purge', {
    method: 'POST',
    body: JSON.stringify({ ids: ['m1', 'm2'] }),
  });
  return POST({ request, url: new URL(request.url) } as unknown as APIContext) as Promise<Response>;
}

// VISTO EN ROJO (2026-12-14): el 401 del servicio salía como `{ error: 'forbidden' }` con
// 403, y el borrado con la sesión caída se contaba como una falta de permiso.
test('con el token rechazado por el servicio, el 401 de la suite', async () => {
  const res = await purgar(401);
  expect(res.status).toBe(401);
  const codigo = codigoDeError(await res.json());
  expect(codigo).toBe(SIN_SESION);
  expect(esSesionCaida(res.status, codigo)).toBe(true);
});

// VISTO EN ROJO (2026-12-14): con el cambio de arriba aplicado también al 403, un borrado
// sin permiso mandaba a volver a entrar, que no lo arregla.
test('sin permiso, el 403 forbidden de siempre', async () => {
  const res = await purgar(403);
  expect(res.status).toBe(403);
  expect(await res.json()).toEqual({ error: 'forbidden' });
});
