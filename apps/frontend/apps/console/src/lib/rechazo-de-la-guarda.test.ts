/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que ve el navegador cuando la guarda para una ruta XHR de la consola: sin sesión,
 * el 401 de toda la suite (D25), que `sesionCaida` y `codigoDeError` leen como «vuelve
 * a entrar»; sin rol, el 403 `forbidden` que leen los paneles. Con la guarda de verdad
 * (`requireSession`), no con un 302 escrito a mano: lo que se traduce es lo que ella da.
 *
 * Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { codigoDeError, cuerpoDeError } from '@sytue/api-clients';
import { SIN_SESION, esSesionCaida, sesionCaida } from '@sytue/auth';
import { requireSession, type Bff, type BffContext } from '@sytue/auth/server';
import { rechazoDeLaGuarda } from '../server/rechazo-de-la-guarda.js';
import { pedirReautenticacion } from './reautenticar.js';

const ctx = (): BffContext => {
  const url = new URL('https://admin.sytue.eu/admin/api/admin/users');
  return {
    request: new Request(url),
    cookies: { get: () => undefined, set: () => {}, delete: () => {} },
    url,
  };
};

const bff = (roles: string[] | null): Bff =>
  ({
    basePath: '/admin',
    getSession: () =>
      Promise.resolve(
        roles === null
          ? null
          : {
              user: { id: 'u1', email: 'ana@acme.eu', name: 'Ana', roles, tenant: 'acme' },
              tokens: { accessToken: 'no-es-un-jwt', idToken: '', refreshToken: '', expiresAt: 0 },
            },
      ),
  }) as unknown as Bff;

async function rechazo(roles: string[] | null): Promise<Response> {
  const guard = await requireSession(bff(roles), ctx(), { roles: ['admin', 'owner'] });
  if (!(guard instanceof Response)) throw new Error('la guarda tenía que parar la petición');
  return rechazoDeLaGuarda(guard);
}

// VISTO EN ROJO (2026-12-14): con el `{ error: 'forbidden' }` y 401 que daban
// `migrations`, `audit-sink` o `compliance`, `esSesionCaida` con `codigoDeError` dice
// que no; con el `{ error: 'unauthenticated' }` de las demás rutas, `cuerpoDeError`
// no ve código; y devolviendo el estado de la guarda tal cual, como `rooms-channels`,
// sale 302 en vez de 401.
test('sin sesión, el 401 de la suite con el código en el sobre', async () => {
  const res = await rechazo(null);
  expect(res.status).toBe(401);
  expect(res.headers.get('cache-control')).toBe('no-store');
  expect(await sesionCaida(res)).toBe(true);
  const texto = await res.text();
  expect(esSesionCaida(res.status, codigoDeError(JSON.parse(texto)))).toBe(true);
  expect(cuerpoDeError(texto).code).toBe(SIN_SESION);
});

// VISTO EN ROJO (2026-12-14): devolviendo `respuestaSinSesion()` también con 403, el
// panel deja de ver `forbidden` y sale 401.
test('sin rol, el 403 forbidden de siempre, que no es una sesión caída', async () => {
  const res = await rechazo(['member']);
  expect(res.status).toBe(403);
  expect(await sesionCaida(res)).toBe(false);
  expect(await res.json()).toEqual({ error: 'forbidden' });
});

// VISTO EN ROJO (2026-12-14): comparando con `!==` invertido en `pedirReautenticacion`,
// el 401 sin sesión mandaba a identificarse otra vez en vez de dejarlo en el aviso.
test('el 401 sin sesión no se confunde con el de identificación reciente', async () => {
  expect(await pedirReautenticacion(await rechazo(null))).toBe(false);
});
