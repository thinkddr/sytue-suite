/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las rutas del BFF que dan de baja, paran lotes, editan una app SAML y sacan las
 * direcciones: quién puede, qué llega a Sytue ID y cómo vuelve su «no». La ruta de Astro
 * entera, guarda incluida, con la sesión simulada y `fetch` capturado.
 */
import { afterEach, describe, expect, mock, test } from 'bun:test';
import type { APIContext, APIRoute } from 'astro';

process.env.SYTUE_OIDC_ISSUER = 'https://id.ejemplo';
process.env.SYTUE_OIDC_CLIENT_ID = 'sytue-console';
process.env.SYTUE_OIDC_CLIENT_SECRET = 'secreto-de-prueba';
process.env.SYTUE_OIDC_REDIRECT_URI = 'https://admin.ejemplo/auth/callback';
process.env.SYTUE_OIDC_POST_LOGOUT_URI = 'https://www.ejemplo/';
process.env.SYTUE_SESSION_SECRET = 'x'.repeat(32);

let roles = ['admin'];
let perms: string[] = [];
mock.module('../server/bff.js', () => ({
  getBff: () => ({
    basePath: '/admin',
    getSession: () =>
      Promise.resolve({
        tokens: {
          accessToken: `x.${Buffer.from(JSON.stringify({ perms })).toString('base64url')}.y`,
        },
        user: { id: 'u1', roles, orgKind: 'org' },
      }),
  }),
  toBffContext: (ctx: APIContext) => ({ request: ctx.request, cookies: ctx.cookies, url: ctx.url }),
}));

const { POST: cerrar } = await import('../pages/api/admin/users/[id]/close.js');
const { POST: parar } = await import('../pages/api/admin/jobs/[id].js');
const { PATCH: editarSp } = await import('../pages/api/admin/apps/saml-sps/[id].js');
const { GET: direcciones } = await import('../pages/api/admin/mailboxes/directory.js');
const { GET: direccionesCsv } = await import('../pages/api/admin/mailboxes/export.csv.js');
const { POST: contrasena } = await import('../pages/api/admin/users/[id]/password.js');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
  roles = ['admin'];
  perms = [];
});

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

interface Llamada {
  url: string;
  method: string;
  body: unknown;
}

async function llamar(
  ruta: APIRoute,
  cuerpo: unknown,
  responde: (url: string) => Response,
): Promise<{ res: Response; llamadas: Llamada[] }> {
  const llamadas: Llamada[] = [];
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = input instanceof Request ? input.url : String(input);
    const raw = init?.body ?? (input instanceof Request ? await input.text() : undefined);
    const method = init?.method ?? (input instanceof Request ? input.method : 'GET');
    // Las búsquedas (QUERY) no llevan JSON.
    const texto = raw ? String(raw) : '';
    llamadas.push({ url, method, body: texto.startsWith('{') ? JSON.parse(texto) : undefined });
    return responde(url);
  }) as unknown as typeof fetch;
  const url = new URL('https://admin.sytue.eu/admin/api/admin/x');
  const request = new Request(url, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(cuerpo),
  });
  const cookies = { get: () => undefined };
  const res = await ruta({ request, url, cookies, params: { id: 'p 1' } } as unknown as APIContext);
  return { res: res as Response, llamadas };
}

describe('cerrar una cuenta', () => {
  test('el motivo llega recortado y vuelve hasta cuándo se puede restaurar', async () => {
    const { res, llamadas } = await llamar(cerrar, { reason: '  se fue ' }, () =>
      json(200, { id: 'p 1', status: 'closed', restorable_until: '2027-01-21T10:00:00Z' }),
    );
    expect(res.status).toBe(200);
    expect(await res.json()).toMatchObject({ restorable_until: '2027-01-21T10:00:00Z' });
    expect(llamadas).toHaveLength(1);
    expect(llamadas[0]?.url).toEndWith('/api/v1/admin/users/p%201/close');
    expect(llamadas[0]?.body).toEqual({ reason: 'se fue' });
  });

  test('sin motivo, o con uno que Sytue ID cortaría, no sale de la BFF', async () => {
    for (const reason of ['', '   ', 'x'.repeat(501), 7, undefined]) {
      const { res, llamadas } = await llamar(cerrar, { reason }, () => json(200, {}));
      expect(res.status).toBe(400);
      expect(llamadas).toHaveLength(0);
    }
  });

  test('la reautenticación que pide Sytue ID vuelve con su código', async () => {
    const { res } = await llamar(cerrar, { reason: 'x' }, () =>
      json(401, {
        error: { code: 'insufficient_user_authentication', message: 'Confirm your identity.' },
      }),
    );
    expect(res.status).toBe(401);
    expect(await res.json()).toMatchObject({ code: 'insufficient_user_authentication' });
  });
});

test('restablecer una contraseña también trae el código de la reautenticación', async () => {
  const { res } = await llamar(contrasena, { new_password: 'larga-de-verdad' }, () =>
    json(401, { error: { code: 'insufficient_user_authentication', message: 'x' } }),
  );
  expect(res.status).toBe(401);
  expect(await res.json()).toMatchObject({ code: 'insufficient_user_authentication' });
});

describe('parar un lote', () => {
  test('va a la cancelación de ese lote', async () => {
    const { res, llamadas } = await llamar(parar, { action: 'cancel' }, () =>
      json(200, { id: 'p 1', status: 'ejecutando', cancel_requested: true }),
    );
    expect(res.status).toBe(200);
    expect(llamadas).toHaveLength(1);
    expect(llamadas[0]?.method).toBe('POST');
    expect(llamadas[0]?.url).toContain('/api/v1/admin/jobs/p%201');
    expect(llamadas[0]?.url).toContain('cancel');
  });

  test('otra acción es un 400, y el 409 (ya había acabado) vuelve tal cual', async () => {
    const mal = await llamar(parar, { action: 'borrar' }, () => json(200, {}));
    expect(mal.res.status).toBe(400);
    expect(mal.llamadas).toHaveLength(0);
    const tarde = await llamar(parar, { action: 'cancel' }, () =>
      json(409, { error: { code: 'conflict', message: 'x' } }),
    );
    expect(tarde.res.status).toBe(409);
  });
});

describe('editar una app SAML', () => {
  test('solo llega lo que cambia', async () => {
    const { res, llamadas } = await llamar(editarSp, { name: ' Gastos ' }, () =>
      json(200, { id: 'p 1', name: 'Gastos' }),
    );
    expect(res.status).toBe(200);
    expect(llamadas[0]?.method).toBe('PATCH');
    expect(llamadas[0]?.body).toEqual({ name: 'Gastos' });
  });

  test('encender o apagar sigue mandando solo el estado', async () => {
    const { llamadas } = await llamar(editarSp, { enabled: false }, () => json(200, { id: 'p 1' }));
    expect(llamadas[0]?.body).toEqual({ enabled: false });
  });

  test('un ACS sin cifrar y un cuerpo vacío se quedan en la BFF', async () => {
    const acs = await llamar(editarSp, { acs_url: 'http://gastos.acme.es/acs' }, () =>
      json(200, {}),
    );
    expect(acs.res.status).toBe(400);
    expect(await acs.res.json()).toMatchObject({ code: 'acsInsecure' });
    expect(acs.llamadas).toHaveLength(0);
    const vacio = await llamar(editarSp, {}, () => json(200, {}));
    expect(vacio.res.status).toBe(400);
    expect(vacio.llamadas).toHaveLength(0);
  });
});

describe('las direcciones de la organización', () => {
  const servicio = (url: string) =>
    url.includes('/mailboxes')
      ? json(200, {
          mailboxes: [
            { user_id: 'ana', address: 'ana@acme.test', primary: true },
            { user_id: 'ana', address: 'facturas@acme.test', primary: false },
            { user_id: 'otra', address: '=cmd@acme.test', primary: false },
          ],
        })
      : json(200, {
          items: [{ id: 'ana', email: 'ana@casa.test', name: 'Ana Ruiz' }],
          nextCursor: '',
        });

  test('cada dirección sale con su persona, y la de alguien sin ficha también', async () => {
    const { res } = await llamar(direcciones, undefined, servicio);
    expect(res.status).toBe(200);
    const { items } = (await res.json()) as { items: { address: string; name: string }[] };
    expect(items.map((d) => [d.address, d.name])).toEqual([
      ['ana@acme.test', 'Ana Ruiz'],
      ['facturas@acme.test', 'Ana Ruiz'],
      ['=cmd@acme.test', ''],
    ]);
  });

  test('el CSV neutraliza las fórmulas', async () => {
    const { res } = await llamar(direccionesCsv, undefined, servicio);
    expect(res.headers.get('content-type')).toContain('text/csv');
    const texto = await res.text();
    expect(texto).toContain('facturas@acme.test');
    expect(texto).toContain("'=cmd@acme.test");
  });

  test('un rol delegado las ve, pero no se las baja', async () => {
    roles = ['member'];
    perms = ['users.manage'];
    expect((await llamar(direcciones, undefined, servicio)).res.status).toBe(200);
    const csv = await llamar(direccionesCsv, undefined, servicio);
    expect(csv.res.status).toBe(403);
    expect(csv.llamadas).toHaveLength(0);
  });
});

test('sin rol de administración ninguna de estas rutas llega a Sytue ID', async () => {
  roles = ['member'];
  for (const [ruta, cuerpo] of [
    [cerrar, { reason: 'x' }],
    [parar, { action: 'cancel' }],
    [editarSp, { name: 'x' }],
    [direcciones, undefined],
    [direccionesCsv, undefined],
  ] as const) {
    const { res, llamadas } = await llamar(ruta, cuerpo, () => json(200, {}));
    expect(res.status).toBe(403);
    expect(llamadas).toHaveLength(0);
  }
});

test('ninguna página ofrece para elegir a las personas de demostración', async () => {
  const { paraElegir, personasParaElegir } = await import('./admin.js');
  const data = { items: [{ id: 'demo' }], nextCursor: '' } as never;
  expect(personasParaElegir({ live: false, data })).toEqual([]);
  expect(personasParaElegir({ live: true, data })).toHaveLength(1);
  expect(paraElegir({ live: false, data: ['demo'] })).toEqual([]);

  // Las que cargan el directorio para un selector piden la página entera.
  const paginas = new URL('../pages/', import.meta.url).pathname;
  const conSelector: string[] = [];
  for (const f of new Bun.Glob('**/*.astro').scanSync(paginas)) {
    const fuente = await Bun.file(paginas + f).text();
    if (!/loadUsers\([^)]*limit: 200/.test(fuente)) continue;
    conSelector.push(f);
    expect([f, /\w+\.data\.items/.test(fuente)]).toEqual([f, false]);
    expect([f, fuente.includes('personasParaElegir(')]).toEqual([f, true]);
  }
  expect(conSelector.length).toBeGreaterThanOrEqual(7);
});
