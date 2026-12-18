/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El PATCH de la BFF de ajustes de una organización: un «no» de Sytue ID vuelve con
 * su status, su código y su mensaje. Suspender espera a Rooms (D1), y con Rooms caído
 * es un 503 `matrix_revocation_unconfirmed` que el panel tiene que poder nombrar. Se
 * prueba la ruta de Astro entera —guarda incluida— con la sesión simulada y `fetch`
 * haciendo de Sytue ID. Ejecutar: `bun test`.
 */
import { afterEach, expect, mock, test } from 'bun:test';
import type { APIContext } from 'astro';

// lib/auth.ts monta su BFF al importarse y exige la configuración OIDC.
process.env.SYTUE_OIDC_ISSUER = 'https://id.ejemplo';
process.env.SYTUE_OIDC_CLIENT_ID = 'sytue-console';
process.env.SYTUE_OIDC_CLIENT_SECRET = 'secreto-de-prueba';
process.env.SYTUE_OIDC_REDIRECT_URI = 'https://admin.ejemplo/auth/callback';
process.env.SYTUE_OIDC_POST_LOGOUT_URI = 'https://www.ejemplo/';
process.env.SYTUE_SESSION_SECRET = 'x'.repeat(32);

mock.module('../server/bff.js', () => ({
  getBff: () => ({
    basePath: '/admin',
    getSession: () =>
      Promise.resolve({
        tokens: { accessToken: 'x.e30.y' },
        user: { id: 'u1', roles: ['admin'], orgKind: 'org' },
      }),
  }),
  toBffContext: (ctx: APIContext) => ({ request: ctx.request, cookies: ctx.cookies, url: ctx.url }),
}));

const { PATCH } = await import('../pages/api/admin/tenants/[slug].js');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

async function patch(cuerpo: unknown, upstream: Response): Promise<Response> {
  globalThis.fetch = (async () => upstream) as unknown as typeof fetch;
  const url = new URL('https://admin.sytue.eu/admin/api/admin/tenants/acme');
  const request = new Request(url, {
    method: 'PATCH',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(cuerpo),
  });
  const cookies = { get: () => undefined };
  return (await PATCH({
    request,
    url,
    cookies,
    params: { slug: 'acme' },
  } as unknown as APIContext)) as Response;
}

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

// VISTO EN ROJO (2026-12-13): con el `{ error: 'upstream' }` de antes, el cuerpo
// llegaba al panel sin `code` ni `message` y solo podía decir «inténtalo en unos
// segundos».
test('el 503 de Rooms caído vuelve con su código y su mensaje', async () => {
  const message =
    'Rooms did not confirm that the members of this organisation lost access to Rooms, so nothing was changed. Try again when Rooms is back.';
  const res = await patch(
    { name: 'Acme', status: 'suspended' },
    json(503, { error: { code: 'matrix_revocation_unconfirmed', message } }),
  );
  expect(res.status).toBe(503);
  expect(await res.json()).toEqual({
    error: 'upstream',
    code: 'matrix_revocation_unconfirmed',
    message,
  });
});

test('un 404 de Sytue ID sigue siendo un 404', async () => {
  const res = await patch(
    { name: 'Acme' },
    json(404, { error: { code: 'not_found', message: 'Resource not found.' } }),
  );
  expect(res.status).toBe(404);
  expect((await res.json()).error).toBe('upstream');
});
