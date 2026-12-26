/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las rutas de la consola que no pasaban por `rechazoDeLaGuarda` y contestaban la sesión
 * caída como si fuera una falta de permiso: los tokens SCIM y el editor de documentos
 * (un 403 `forbidden` fijo para cualquier rechazo de la guarda) y las conexiones con
 * terceros (un 401 `forbidden` cuando Sytue ID rechaza el token). Se prueba la ruta de
 * Astro entera —guarda incluida— con la sesión simulada y `fetch` haciendo de Sytue ID y
 * de Drive. Lo que se mira es lo que lee el navegador: `esSesionCaida` con
 * `codigoDeError`. Ejecutar: `bun test`.
 */
import { afterEach, expect, mock, test } from 'bun:test';
import type { APIContext } from 'astro';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';
import { SIN_SESION, esSesionCaida } from '@sytue/auth';

/** `null`: sin sesión. Si no, los roles de quien pide. */
let roles: string[] | null = ['admin'];
mock.module('../server/bff.js', () => ({
  getBff: () => ({
    basePath: '/admin',
    getSession: () =>
      Promise.resolve(
        roles === null
          ? null
          : {
              tokens: { accessToken: 'x.e30.y' },
              user: { id: 'u1', email: 'ana@acme.eu', roles, orgKind: 'org' },
            },
      ),
  }),
  toBffContext: (ctx: APIContext) => ({ request: ctx.request, cookies: ctx.cookies, url: ctx.url }),
}));

const scim = await import('../pages/api/admin/scim-tokens.js');
const editor = await import('../pages/api/document-editor.js');
const conexiones = await import('../pages/api/platform-connections/[...path].js');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
  roles = ['admin'];
});

/** Lo que contesta el servicio a cualquier petición. */
function servicio(status: number, cuerpo: unknown = {}): void {
  globalThis.fetch = (async () =>
    new Response(JSON.stringify(cuerpo), {
      status,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch;
}

function contexto(
  ruta: string,
  method = 'GET',
  cuerpo?: unknown,
  params: Record<string, string> = {},
): APIContext {
  const url = new URL(`https://admin.sytue.eu/admin${ruta}`);
  const request = new Request(url, {
    method,
    ...(cuerpo === undefined
      ? {}
      : { headers: { 'content-type': 'application/json' }, body: JSON.stringify(cuerpo) }),
  });
  // `get`: la página de «sin permiso» lee la cookie de idioma.
  return { request, url, params, cookies: { get: () => undefined } } as unknown as APIContext;
}

/** ¿El navegador lo lee como una sesión caída (y no como una falta de permiso)? */
async function sesionCaida(res: Response): Promise<boolean> {
  const cuerpo: unknown = await res.json().catch(() => null);
  return esSesionCaida(res.status, codigoDeError(cuerpo)) && codigoDeError(cuerpo) === SIN_SESION;
}

// VISTO EN ROJO (2026-12-14): las dos rutas contestaban `{ error: 'forbidden' }` con 403
// a cualquier rechazo de la guarda, también al de «no hay sesión»: crear o revocar un
// token SCIM con la sesión caducada se leía como falta de permiso.
test('tokens SCIM: sin sesión, el 401 de la suite; sin permiso, el 403', async () => {
  roles = null;
  expect(await sesionCaida(await scim.POST(contexto('/api/admin/scim-tokens', 'POST', {})))).toBe(
    true,
  );
  expect(
    await sesionCaida(await scim.DELETE(contexto('/api/admin/scim-tokens?id=t1', 'DELETE'))),
  ).toBe(true);

  roles = ['member'];
  const res = await scim.POST(contexto('/api/admin/scim-tokens', 'POST', {}));
  expect(res.status).toBe(403);
  expect(await res.json()).toEqual({ error: 'forbidden' });
});

// VISTO EN ROJO (2026-12-14): el GET contestaba `{ editor: null, host_enabled: false }`
// con 403 y el POST `{ error: 'forbidden' }` con 403, con sesión o sin ella.
test('editor de documentos: sin sesión, el 401 de la suite; sin permiso, el 403 de siempre', async () => {
  roles = null;
  expect(await sesionCaida(await editor.GET(contexto('/api/document-editor')))).toBe(true);
  expect(
    await sesionCaida(
      await editor.POST(contexto('/api/document-editor', 'POST', { remove: true })),
    ),
  ).toBe(true);

  roles = ['member'];
  const lectura = await editor.GET(contexto('/api/document-editor'));
  expect(lectura.status).toBe(403);
  expect(await lectura.json()).toEqual({ editor: null, host_enabled: false });
  const escritura = await editor.POST(contexto('/api/document-editor', 'POST', { remove: true }));
  expect(escritura.status).toBe(403);
  expect(await escritura.json()).toEqual({ error: 'forbidden' });
});

const OAUTH = { path: 'oauth-clients' };

// VISTO EN ROJO (2026-12-14): con el token revocado, Sytue ID contesta 401 a `/usage` y la
// ruta lo traducía a `{ error: 'forbidden' }` con 401, que `esSesionCaida` no reconoce.
test('conexiones con terceros: el token rechazado por Sytue ID es una sesión caída', async () => {
  servicio(401, { error: { code: 'unauthorized', message: 'invalid token' } });
  const res = await conexiones.GET(
    contexto('/api/platform-connections/oauth-clients', 'GET', undefined, OAUTH),
  );
  expect(res.status).toBe(401);
  expect(await sesionCaida(res)).toBe(true);
});

// VISTO EN ROJO (2026-12-14): con el 401 de arriba aplicado también al 403, quien no
// administra la plataforma salía mandado a volver a entrar.
test('conexiones con terceros: sin administración de plataforma, el 403 forbidden', async () => {
  servicio(403, { error: { code: 'platform_admin_required' } });
  const res = await conexiones.GET(
    contexto('/api/platform-connections/oauth-clients', 'GET', undefined, OAUTH),
  );
  expect(res.status).toBe(403);
  expect(await res.json()).toEqual({ error: 'forbidden' });
});

// VISTO EN ROJO (2026-12-14): con Sytue ID caído (`platformFetch` da 503), la ruta
// contestaba un 403 «forbidden»: falta de permiso de algo que no se había podido preguntar.
test('conexiones con terceros: con Sytue ID caído, no se dice que falte permiso', async () => {
  globalThis.fetch = (() => Promise.reject(new Error('ECONNREFUSED'))) as unknown as typeof fetch;
  const res = await conexiones.GET(
    contexto('/api/platform-connections/oauth-clients', 'GET', undefined, OAUTH),
  );
  expect(res.status).toBe(502);
  expect(codigoDeError(await res.json())).not.toBe('forbidden');
});

// VISTO EN ROJO (2026-12-14): la ruta reenviaba tal cual el 401 `unauthorized` de la
// superficie de operador, y el navegador lo leía como sesión caída.
test('conexiones con terceros: el token de operador rechazado es una avería, no la sesión', async () => {
  const habia = process.env.SYTUE_INTEGRATIONS_OPERATOR_TOKEN;
  process.env.SYTUE_INTEGRATIONS_OPERATOR_TOKEN = 'token-mal-desplegado';
  // Sytue ID sí lo da por admin de plataforma; lo que rechaza es Integrations.
  globalThis.fetch = (async (url: string | URL | Request) =>
    String(url).includes('/operator/')
      ? new Response(JSON.stringify({ error: { code: 'unauthorized', message: 'm' } }), {
          status: 401,
          headers: { 'content-type': 'application/json' },
        })
      : new Response('{}', { status: 200 })) as unknown as typeof fetch;
  try {
    const res = await conexiones.GET(
      contexto('/api/platform-connections/oauth-clients', 'GET', undefined, OAUTH),
    );
    expect(res.status).toBe(503);
    const cuerpo: unknown = await res.json();
    expect(codigoDeError(cuerpo)).toBe('operator_token_invalid');
    expect(esSesionCaida(res.status, codigoDeError(cuerpo))).toBe(false);
  } finally {
    if (habia === undefined) delete process.env.SYTUE_INTEGRATIONS_OPERATOR_TOKEN;
    else process.env.SYTUE_INTEGRATIONS_OPERATOR_TOKEN = habia;
  }
});
