/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Mi cuenta» pide la lista de passkeys CON lo que abre los datos cifrados
 * (`?unlock_ways=1`, el `last_unlock_way` de cada una), que es lo que decide el aviso
 * al quitar una. Sytue ID solo lee los sobres si se lo piden: la misma lista la carga la
 * portada del portal en cada visita, y ahí no hace falta.
 */
import { afterEach, expect, test } from 'bun:test';
import type { APIContext } from 'astro';

// lib/bff.ts monta su BFF al importarse y exige la configuración OIDC.
process.env.SYTUE_OIDC_ISSUER ??= 'https://id.ejemplo';
process.env.SYTUE_OIDC_CLIENT_ID ??= 'sytue-account';
process.env.SYTUE_OIDC_CLIENT_SECRET ??= 'secreto-de-prueba';
process.env.SYTUE_OIDC_REDIRECT_URI ??= 'https://id.ejemplo/account/auth/callback';
process.env.SYTUE_OIDC_POST_LOGOUT_URI ??= 'https://www.ejemplo/';
process.env.SYTUE_SESSION_SECRET ??= 'x'.repeat(32);

const { bff } = await import('./bff.js');
const { GET } = await import('../pages/api/passkeys.js');

const fetchReal = globalThis.fetch;
const sesionReal = bff.getSession;
afterEach(() => {
  globalThis.fetch = fetchReal;
  bff.getSession = sesionReal;
});

// VISTO EN ROJO (2026-12-14): con la ruta pidiendo `/api/v1/webauthn/credentials` a
// secas, «Expected: "https://id.ejemplo/api/v1/webauthn/credentials?unlock_ways=1"».
test('la lista de passkeys de «Mi cuenta» pide lo que abre los datos cifrados', async () => {
  const pedidas: string[] = [];
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    pedidas.push(String(input));
    return Response.json({ credentials: [] });
  }) as unknown as typeof fetch;
  bff.getSession = (async () => ({
    tokens: { accessToken: 'token' },
  })) as unknown as typeof bff.getSession;
  const url = new URL('https://id.ejemplo/account/api/passkeys');
  const ctx = {
    request: new Request(url),
    url,
    cookies: { get: () => undefined, set: () => {}, delete: () => {} },
  } as unknown as APIContext;

  const res = await GET(ctx);
  expect(res.status).toBe(200);
  expect(pedidas).toEqual(['https://id.ejemplo/api/v1/webauthn/credentials?unlock_ways=1']);
});
