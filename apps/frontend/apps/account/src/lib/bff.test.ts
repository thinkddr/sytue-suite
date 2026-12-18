/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * SIN SESIÓN, EL BFF LO DICE CON SU CÓDIGO.
 *
 * `proxyId` contestaba 401 con el cuerpo vacío, y un 401 es también lo que da Sytue
 * ID a la contraseña que no vale. La tarjeta de «Acceso y recuperación» tomaba
 * cualquier 401 por «la contraseña no es correcta», y a quien se le había caducado la
 * sesión le hacía reescribirla hasta el 429 (D25). Ahora es el 401 de la suite
 * (`respuestaSinSesion`), con `unauthenticated`, y no pregunta nada a Sytue ID.
 */
import { afterEach, expect, test } from 'bun:test';
import type { APIContext } from 'astro';
import { sesionCaida } from '@sytue/auth';

// lib/bff.ts monta su BFF al importarse y exige la configuración OIDC.
process.env.SYTUE_OIDC_ISSUER ??= 'https://id.ejemplo';
process.env.SYTUE_OIDC_CLIENT_ID ??= 'sytue-account';
process.env.SYTUE_OIDC_CLIENT_SECRET ??= 'secreto-de-prueba';
process.env.SYTUE_OIDC_REDIRECT_URI ??= 'https://id.ejemplo/account/auth/callback';
process.env.SYTUE_OIDC_POST_LOGOUT_URI ??= 'https://www.ejemplo/';
process.env.SYTUE_SESSION_SECRET ??= 'x'.repeat(32);

const { proxyId } = await import('./bff.js');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

// VISTO EN ROJO (2026-12-13): con el `new Response(null, { status: 401 })` de antes,
// `json()` lanzaba «Unexpected end of JSON input».
test('sin sesión contesta 401 con `unauthenticated` y no llama a Sytue ID', async () => {
  const pedidas: string[] = [];
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    pedidas.push(String(input));
    return new Response('{}');
  }) as unknown as typeof fetch;
  const url = new URL('https://id.ejemplo/account/api/username');
  const ctx = {
    request: new Request(url, { method: 'PUT' }),
    url,
    cookies: { get: () => undefined, set: () => {}, delete: () => {} },
  } as unknown as APIContext;

  const res = await proxyId(ctx, '/api/v1/me/username', { method: 'PUT' });
  expect(res.status).toBe(401);
  expect(await sesionCaida(res)).toBe(true);
  expect(await res.json()).toEqual({
    error: { code: 'unauthenticated', message: 'Sign in again.' },
  });
  expect(pedidas).toEqual([]);
});
