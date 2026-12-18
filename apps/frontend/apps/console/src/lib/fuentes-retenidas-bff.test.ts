/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El BFF de las fuentes retenidas de quien se va (D6): qué llega a Sytue ID y qué
 * vuelve a la pantalla. Se prueba la ruta de Astro entera —guarda incluida— con la
 * sesión simulada y `fetch` capturando lo que sale, como en invitaciones-bff.test.ts.
 *
 * Ejecutar: `bun test`.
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

const { GET, POST } = await import('../pages/api/admin/retained-sources.js');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

interface Llamada {
  url: string;
  method: string;
  body: unknown;
}

/** Sustituye `fetch` por uno que contesta `upstream` y apunta lo que sale. */
function capturar(upstream: Response): Llamada[] {
  const llamadas: Llamada[] = [];
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
    const method = init?.method ?? (input instanceof Request ? input.method : 'GET');
    const raw = init?.body ?? (input instanceof Request ? await input.text() : undefined);
    llamadas.push({ url, method, body: raw ? JSON.parse(String(raw)) : undefined });
    return upstream;
  }) as unknown as typeof fetch;
  return llamadas;
}

const URL_BFF = new URL('https://admin.sytue.eu/admin/api/admin/retained-sources');

async function post(cuerpo: unknown, upstream: Response) {
  const llamadas = capturar(upstream);
  const request = new Request(URL_BFF, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(cuerpo),
  });
  const res = (await POST({
    request,
    url: URL_BFF,
    cookies: {},
  } as unknown as APIContext)) as Response;
  return { res, llamadas };
}

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

// VISTO EN ROJO (2026-12-13): reenviando `items` tal cual, el campo `owner` colado en
// un elemento llegaba a Sytue ID.
test('el POST reenvía solo la forma conocida y la casilla solo si es `true`', async () => {
  const { res, llamadas } = await post(
    {
      subject: 'ex-1',
      items: [{ product: 'calendar', epoch: 'e1', owner: 'otra' }, 'x'],
      discard_private_writes: 'true',
      tenant: 'otra-org',
    },
    json(200, {
      subject: 'ex-1',
      results: [
        { product: 'calendar', result: 'released', epoch: 'e1' },
        { product: 'drive', result: '???' },
      ],
    }),
  );
  expect(llamadas).toHaveLength(1);
  expect(llamadas[0]?.method).toBe('POST');
  expect(llamadas[0]?.url).toEndWith('/api/v1/admin/retained-sources/release');
  expect(llamadas[0]?.body).toEqual({
    subject: 'ex-1',
    items: [
      { product: 'calendar', epoch: 'e1' },
      { product: '', epoch: '' },
    ],
    discard_private_writes: false,
  });
  expect(res.status).toBe(200);
  // Un resultado que Sytue ID no dice es `error`, nunca «soltado».
  expect(await res.json()).toEqual({
    subject: 'ex-1',
    results: [
      { product: 'calendar', result: 'released', epoch: 'e1' },
      { product: 'drive', result: 'error' },
    ],
  });
});

// VISTO EN ROJO (2026-12-13): devolviendo `{ error: 'upstream' }` sin el `code`, la
// pantalla no podía llevar a confirmar la identidad ni decir que Mail no se suelta.
test('los rechazos de Sytue ID llegan con su código', async () => {
  const reauth = await post(
    {
      subject: 'ex-1',
      items: [{ product: 'calendar', epoch: 'e1' }],
      discard_private_writes: true,
    },
    json(401, { error: { code: 'insufficient_user_authentication', message: 'step-up' } }),
  );
  expect(reauth.res.status).toBe(401);
  expect(((await reauth.res.json()) as { code?: string }).code).toBe(
    'insufficient_user_authentication',
  );

  const mail = await post(
    { subject: 'ex-1', items: [{ product: 'mail', epoch: 'e1' }], discard_private_writes: true },
    json(400, { error: { code: 'retained_source_mail', message: 'Mail is never released' } }),
  );
  expect(mail.res.status).toBe(400);
  expect(((await mail.res.json()) as { code?: string }).code).toBe('retained_source_mail');
});

// VISTO EN ROJO (2026-12-13): sin la guarda del cuerpo, «hola» salía hacia Sytue ID
// con `items` vacío.
test('un cuerpo que no trae `items` no sale del BFF', async () => {
  const { res, llamadas } = await post('hola', json(200, {}));
  expect(res.status).toBe(400);
  expect(llamadas).toHaveLength(0);
});

// VISTO EN ROJO (2026-12-13): devolviendo `people` tal cual, la persona sin fuentes
// salía en la lista; y sin reenviar `more`, la pantalla no sabía que había más
// personas que las que caben en el listado.
test('el GET normaliza el listado de Sytue ID', async () => {
  const llamadas = capturar(
    json(200, {
      more: true,
      release_enabled: true,
      people: [
        {
          subject: 'ex-1',
          name: 'Ana',
          situation: 'former_member',
          sources: [{ product: 'notes', epoch: 'e1', mode: 'frozen', releasable: true }],
        },
        { subject: 'ex-2', situation: 'closed', sources: [] },
      ],
    }),
  );
  const res = (await GET({
    request: new Request(URL_BFF),
    url: URL_BFF,
    cookies: {},
  } as unknown as APIContext)) as Response;
  expect(llamadas[0]?.url).toEndWith('/api/v1/admin/retained-sources');
  expect(res.status).toBe(200);
  expect(await res.json()).toEqual({
    more: true,
    people: [
      {
        subject: 'ex-1',
        name: 'Ana',
        situation: 'former_member',
        sources: [
          { product: 'notes', epoch: 'e1', mode: 'frozen', started_at: '', releasable: true },
        ],
      },
    ],
  });
});
