/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las rutas del BFF que cambian algo en marcha o leen otro proyecto: qué rechazan, qué llega
 * al control-plane y cómo vuelve su «no». La ruta entera, con la sesión simulada y `fetch`
 * capturado.
 */
import { afterEach, describe, expect, mock, test } from 'bun:test';
import type { APIContext, APIRoute } from 'astro';

let conSesion = true;
mock.module('../src/lib/auth.js', () => ({
  bff: {
    getSession: () =>
      Promise.resolve(conSesion ? { tokens: { accessToken: 'tok' }, user: { id: 'u1' } } : null),
  },
  toBffContext: () => ({}),
  cloudBaseUrl: () => 'https://cloud.sytue.test',
}));

const { POST: ajustes } = await import('../src/pages/api/project-runtime.js');
const { POST: alertas } = await import('../src/pages/api/alerts.js');
const { POST: explicar } = await import('../src/pages/api/db/explain.js');
const { POST: consultar } = await import('../src/pages/api/db/query.js');
const { POST: desplegar } = await import('../src/pages/api/deploy.js');
const { POST: dominios } = await import('../src/pages/api/domains.js');
const { POST: limite } = await import('../src/pages/api/billing/spend-limit.js');
const { GET: variables } = await import('../src/pages/api/env.js');
const { GET: objetos } = await import('../src/pages/api/storage.js');
const { POST: tokens } = await import('../src/pages/api/tokens.js');
const { POST: servicio } = await import('../src/pages/api/services/update.js');
const { GET: despliegues } = await import('../src/pages/api/deployments.js');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
  conSesion = true;
});

interface Llamada {
  metodo: string;
  ruta: string;
  cuerpo: unknown;
}

/** Llama a la ruta; el control-plane contesta `estado` y `datos` a todo menos a la lista. */
async function llamar(
  ruta: APIRoute,
  entrada: Record<string, unknown> | string,
  datos: unknown = {},
  estado = 200,
): Promise<{ estado: number; json: Record<string, unknown>; llamadas: Llamada[] }> {
  const llamadas: Llamada[] = [];
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const u = new URL(req.url);
    const texto = await req.text();
    const camino = u.pathname.replace('/api/v1', '') + u.search;
    if (req.method === 'GET' && camino === '/projects') {
      return Response.json({ projects: [{ id: 'P1', slug: 'web', name: 'Web' }] });
    }
    llamadas.push({ metodo: req.method, ruta: camino, cuerpo: texto ? JSON.parse(texto) : null });
    return Response.json(datos, { status: estado });
  }) as unknown as typeof fetch;
  const url = new URL(
    `https://cloud.sytue.test/api/x${typeof entrada === 'string' ? entrada : ''}`,
  );
  const request = new Request(url, {
    method: typeof entrada === 'string' ? 'GET' : 'POST',
    ...(typeof entrada === 'string' ? {} : { body: JSON.stringify(entrada) }),
  });
  const res = (await ruta({
    request,
    url,
    locals: { locale: 'en' },
  } as unknown as APIContext)) as Response;
  return { estado: res.status, json: (await res.json()) as Record<string, unknown>, llamadas };
}

test('sin sesión no se llama al control-plane', async () => {
  conSesion = false;
  for (const r of [ajustes, alertas, explicar, consultar, desplegar, tokens]) {
    const { estado, llamadas } = await llamar(r, { project: 'web' });
    expect(estado).toBe(401);
    expect(llamadas).toEqual([]);
  }
  for (const r of [variables, objetos]) {
    expect((await llamar(r, '?project=web')).estado).toBe(401);
  }
});

test('el historial de despliegues va por páginas', async () => {
  const datos = { deployments: [{ id: 'd1', env: 'production' }], next_cursor: 'dos' };
  const { json, llamadas } = await llamar(
    despliegues,
    '?project=web&list=1&cursor=uno%26limit%3D1',
    datos,
  );
  expect(llamadas.map((l) => l.ruta)).toEqual([
    '/projects/P1/deployments?limit=30&cursor=uno%26limit%3D1',
  ]);
  expect(json).toMatchObject({ live: true, nextCursor: 'dos', deployments: [{ id: 'd1' }] });
  // Un cursor que el control-plane no entiende es un error, no un historial vacío.
  const mal = await llamar(despliegues, '?project=web&list=1&cursor=x', { error: 'invalid' }, 400);
  expect(mal.estado).toBe(400);
});

test('de un servicio solo viaja lo que se edita, y abrir la base a Internet es una de esas', async () => {
  const { estado, llamadas } = await llamar(servicio, {
    service: 's1',
    config: { public_rest: 'true', rest_url: 'https://otra.example' },
  });
  expect(estado).toBe(200);
  expect(llamadas).toEqual([
    { metodo: 'PATCH', ruta: '/services/s1', cuerpo: { config: { public_rest: 'true' } } },
  ]);
});

describe('ajustes de un proyecto en marcha', () => {
  test('manda solo lo que llega, y vaciar un comando es quitarlo', async () => {
    const { estado, llamadas } = await llamar(ajustes, {
      project: 'web',
      name: ' Tienda ',
      root_dir: 'apps/web',
      build_command: '',
      autoscale_max_count: 0,
    });
    expect(estado).toBe(200);
    expect(llamadas).toEqual([
      {
        metodo: 'PATCH',
        ruta: '/projects/P1',
        cuerpo: {
          name: 'Tienda',
          root_dir: 'apps/web',
          build_command: '',
          autoscale_max_count: 0,
        },
      },
    ]);
  });

  test('rechaza lo que se sale de rango sin llamar a nadie', async () => {
    for (const malo of [
      { name: '  ' },
      { framework: 'cobol' },
      { root_dir: '/etc' },
      { root_dir: 'a/../../b' },
      { output_dir: 'a\nb' },
      { install_command: 7 },
      { autoscale_max_count: 51 },
      { autoscale_cpu_target: 5 },
      {},
    ]) {
      const { estado, llamadas } = await llamar(ajustes, { project: 'web', ...malo });
      expect([JSON.stringify(malo), estado]).toEqual([JSON.stringify(malo), 400]);
      expect(llamadas).toEqual([]);
    }
  });

  test('el 403 de quien no es admin llega tal cual', async () => {
    const { estado, json } = await llamar(
      ajustes,
      { project: 'web', build_command: 'x' },
      { error: 'forbidden' },
      403,
    );
    expect(estado).toBe(403);
    expect(json.ok).toBeUndefined();
  });
});

describe('alertas', () => {
  const guardada = { id: 'a1', event: 'uptime.down', channel_url: 'https://x', enabled: false };

  test('se puede crear la de CPU y la de memoria', async () => {
    for (const event of ['metric.cpu_high', 'metric.memory_high']) {
      const { estado, llamadas } = await llamar(
        alertas,
        { event, channel_url: 'https://avisos.example/x' },
        guardada,
        201,
      );
      expect(estado).toBe(200);
      expect(llamadas[0]?.cuerpo).toMatchObject({ event });
    }
  });

  test('pausar manda solo `enabled`', async () => {
    const { llamadas } = await llamar(alertas, { policy_id: 'a1', enabled: false }, guardada);
    expect(llamadas).toEqual([{ metodo: 'PATCH', ruta: '/alerts/a1', cuerpo: { enabled: false } }]);
  });

  test('al editar vale la misma validación que al crear', async () => {
    for (const malo of [
      { event: 'inventado' },
      { channel_url: 'ftp://avisos.example' },
      { enabled: 'no' },
      {},
    ]) {
      const { estado, llamadas } = await llamar(alertas, { policy_id: 'a1', ...malo });
      expect(estado).toBe(400);
      expect(llamadas).toEqual([]);
    }
  });
});

test('quitar el límite de gasto llega como `null`; sin decir nada, no se toca', async () => {
  const { estado, llamadas } = await llamar(limite, { spend_limit_eur: null });
  expect(estado).toBe(200);
  expect(llamadas).toEqual([
    { metodo: 'PUT', ruta: '/billing/spend-limit', cuerpo: { spend_limit_eur: null } },
  ]);
  expect((await llamar(limite, {})).estado).toBe(400);
});

describe('dominios', () => {
  test('el nombre lo juzga el control-plane: con acentos vale, y pegado con https también', async () => {
    const creado = { domain: { id: 'D1', hostname: 'www.xn--jardn-0sa.example' }, dns: {} };
    for (const hostname of ['www.jardín.example', ' https://www.jardín.example/contacto?a=1 ']) {
      const { estado, json, llamadas } = await llamar(
        dominios,
        { project: 'web', hostname },
        creado,
      );
      expect(estado).toBe(200);
      expect(llamadas[0]).toEqual({
        metodo: 'POST',
        ruta: '/projects/P1/domains',
        cuerpo: { hostname: 'www.jardín.example' },
      });
      expect(json.domain).toMatchObject({ host: 'www.xn--jardn-0sa.example' });
    }
  });
});

describe('SQL', () => {
  test('explicar va a su propia ruta: un servicio antiguo contesta 404 y no ejecuta', async () => {
    const { estado, llamadas } = await llamar(
      explicar,
      { project: 'web', sql: 'delete from x' },
      { error: 'not_found' },
      404,
    );
    expect(estado).toBe(404);
    expect(llamadas.map((l) => l.ruta)).toEqual(['/projects/web/db/explain']);
  });

  test('un 403 en una consulta es un error, no unas filas de ejemplo', async () => {
    const { estado, json } = await llamar(
      consultar,
      { project: 'web', sql: 'select 1' },
      { error: 'forbidden' },
      403,
    );
    expect(estado).toBe(403);
    expect(json.rows).toBeUndefined();
  });
});

test('reintentar una preview dice su número; uno ilegible no acaba en producción', async () => {
  const commit = 'a'.repeat(40);
  const { llamadas } = await llamar(desplegar, { project: 'web', commit, pr: 12 });
  expect(llamadas[0]?.cuerpo).toEqual({ target: 'preview', pr_number: 12, commit_sha: commit });
  for (const pr of [0, '12', 1.5, null]) {
    const r = await llamar(desplegar, { project: 'web', commit, pr });
    expect(r.estado).toBe(400);
    expect(r.llamadas).toEqual([]);
  }
});

test('comparar variables: del otro proyecto salen los nombres y ningún valor', async () => {
  const { estado, json } = await llamar(variables, '?project=web', {
    env: [
      { key: 'API_URL', value: 'https://interna.example', secret: false, target: 'all' },
      { key: 'STRIPE', value: '••••1234', secret: true, target: 'all' },
    ],
  });
  expect(estado).toBe(200);
  expect(json).toEqual({ keys: ['API_URL', 'STRIPE'] });
  // Sin permiso no se compara contra las variables de ejemplo.
  expect((await llamar(variables, '?project=web', { error: 'forbidden' }, 403)).estado).toBe(403);
});

test('una carpeta del bucket: pide ese nivel y no acepta salirse', async () => {
  const { estado, json, llamadas } = await llamar(objetos, '?project=web&prefix=fotos/', {
    storage: { bucket: 'b', endpoint: 'https://s3', access_key: 'AK', region: 'fr-par' },
    objects: [{ key: 'fotos/a.png', size: 10, last_modified: '2026-12-01T00:00:00Z' }],
  });
  expect(estado).toBe(200);
  expect(llamadas[0]?.ruta).toContain('prefix=fotos%2F');
  // Solo lo que hay: ni la clave de acceso ni el extremo hacen falta para navegar.
  expect(Object.keys(json)).toEqual(['objects', 'truncated']);
  for (const p of ['../otro/', '/raiz/']) {
    expect((await llamar(objetos, `?project=web&prefix=${encodeURIComponent(p)}`)).estado).toBe(
      400,
    );
  }
});

test('un token que nacería caducado se rechaza antes de crearlo', async () => {
  const base = { name: 'ci', scope: 'deploy' };
  for (const expires_at of ['ayer', '2020-01-01T00:00:00Z', 5]) {
    const { estado, llamadas } = await llamar(tokens, { ...base, expires_at });
    expect(estado).toBe(400);
    expect(llamadas).toEqual([]);
  }
  const expires_at = new Date(Date.now() + 86_400_000).toISOString();
  const { llamadas } = await llamar(
    tokens,
    { ...base, expires_at, project_id: 'P1' },
    { token: { id: 't1', name: 'ci', scope: 'deploy' }, plaintext: 'x' },
    201,
  );
  expect(llamadas[0]?.cuerpo).toMatchObject({ expires_at, project_id: 'P1' });
});
