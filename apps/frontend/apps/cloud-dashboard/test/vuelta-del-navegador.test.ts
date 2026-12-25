/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vuelta de github.com y de Sytue Git: el navegador llega con lo que le dieron allí, el
 * panel lo lleva al control-plane con la sesión de la persona y la deja en su sitio.
 */
import { afterEach, describe, expect, mock, test } from 'bun:test';
import type { APIContext, APIRoute } from 'astro';

let conSesion = true;
const bff = {
  basePath: '/cloud',
  getSession: () =>
    Promise.resolve(
      conSesion ? { tokens: { accessToken: 'tok' }, user: { id: 'u1', tenant: 'acme' } } : null,
    ),
};
await mock.module('../src/lib/auth.js', () => ({
  bff,
  toBffContext: (c: unknown) => c,
  cloudBaseUrl: () => 'https://cloud.sytue.test',
}));
await mock.module('../src/server/bff.js', () => ({
  getBff: () => bff,
  toBffContext: (c: unknown) => c,
}));

const { GET: github } = await import('../src/pages/api/github/callback.js');
const { GET: forja } = await import('../src/pages/api/forge/callback.js');
const { POST: conexion } = await import('../src/pages/api/github/index.js');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
  conSesion = true;
});

interface Llamada {
  metodo: string;
  ruta: string;
  cuerpo: unknown;
  bearer: string | null;
}

/** Abre la vuelta con el navegador; el control-plane contesta `estado` y `datos`. */
async function volver(ruta: APIRoute, query: string, datos: unknown = {}, estado = 200) {
  const llamadas: Llamada[] = [];
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    llamadas.push({
      metodo: req.method,
      ruta: new URL(req.url).pathname + new URL(req.url).search,
      cuerpo: JSON.parse((await req.text()) || 'null'),
      bearer: req.headers.get('authorization'),
    });
    return Response.json(datos, { status: estado });
  }) as unknown as typeof fetch;
  const url = new URL(`https://cloud.sytue.test/cloud/api/x/callback${query}`);
  const res = (await ruta({
    url,
    request: new Request(url),
    locals: { locale: 'en' },
  } as unknown as APIContext)) as Response;
  return { res, a: res.headers.get('location'), llamadas };
}

describe('GitHub', () => {
  test('lo que trae el navegador viaja en el cuerpo y con la sesión, y vuelve a sus ajustes', async () => {
    const { res, a, llamadas } = await volver(github, '?code=c1&state=s1', {
      status: 'connected',
      project: 'web',
    });
    expect(llamadas).toEqual([
      {
        metodo: 'POST',
        ruta: '/api/v1/github/callback',
        cuerpo: { state: 's1', code: 'c1', setup_action: '' },
        bearer: 'Bearer tok',
      },
    ]);
    expect(res.status).toBe(302);
    expect(a).toBe('/cloud/projects/web/settings?github=connected#github');
    // Ni se guarda ni se le cuenta a nadie de dónde se viene: la dirección lleva el código.
    expect(res.headers.get('cache-control')).toBe('no-store');
    expect(res.headers.get('referrer-policy')).toBe('no-referrer');
  });

  test('si falta instalar la aplicación, sigue a GitHub', async () => {
    const donde = 'https://github.com/apps/sytue-devx/installations/new?state=s2';
    const { a } = await volver(github, '?code=c1&state=s1', {
      status: 'install',
      project: 'web',
      install_url: donde,
    });
    expect(a).toBe(donde);
  });

  test('y a ningún otro sitio', async () => {
    for (const donde of [
      'https://github.com.malo.test/apps/x',
      'http://github.com/apps/x',
      '//malo.test/',
    ]) {
      const { a } = await volver(github, '?code=c1&state=s1', {
        status: 'install',
        project: 'web',
        install_url: donde,
      });
      expect(a).toBe('/cloud/projects/web/settings?github=failed#github');
    }
  });

  test('la instalación que diga la dirección no se manda', async () => {
    const { llamadas } = await volver(
      github,
      '?code=c1&installation_id=999&setup_action=install&state=s1',
      { status: 'connected', project: 'web' },
    );
    expect(llamadas[0]?.cuerpo).toEqual({ state: 's1', code: 'c1', setup_action: 'install' });
  });

  test('un «no» en GitHub vuelve al proyecto con su aviso', async () => {
    const { a, llamadas } = await volver(github, '?error=access_denied&state=s1', {
      status: 'denied',
      project: 'web',
    });
    expect(llamadas[0]?.cuerpo).toEqual({ state: 's1', code: '', setup_action: '' });
    expect(a).toBe('/cloud/projects/web/settings?github=denied#github');
  });

  test('una autorización que no vale vuelve a los proyectos, sin contar el motivo', async () => {
    const { a } = await volver(
      github,
      '?code=c1&state=de-otra-persona',
      { error: { code: 'forbidden', message: 'la empezó otra persona' } },
      403,
    );
    expect(a).toBe('/cloud/?github=failed');
  });

  test('sin state no hay nada que canjear: se han cambiado los permisos en GitHub', async () => {
    const { a, llamadas } = await volver(github, '?code=c1&setup_action=update');
    expect(llamadas).toEqual([]);
    expect(a).toBe('/cloud/?github=again');
  });
});

describe('Sytue Git', () => {
  test('deja en el proyecto creado', async () => {
    const { a, llamadas } = await volver(forja, '?code=c1&state=s1', { project: 'web' });
    expect(llamadas).toEqual([
      {
        metodo: 'POST',
        ruta: '/api/v1/forge/callback',
        cuerpo: { state: 's1', code: 'c1' },
        bearer: 'Bearer tok',
      },
    ]);
    expect(a).toBe('/cloud/projects/web');
  });

  test('un «no» no llega al control-plane', async () => {
    const { a, llamadas } = await volver(forja, '?error=access_denied&state=s1');
    expect(llamadas).toEqual([]);
    expect(a).toBe('/cloud/templates?forge=denied');
  });

  test('un fallo vuelve a las plantillas, sin contar el motivo', async () => {
    const { a } = await volver(forja, '?code=c1&state=s1', { error: { code: 'conflict' } }, 409);
    expect(a).toBe('/cloud/templates?forge=failed');
  });
});

test('sin sesión se entra antes, y se vuelve aquí', async () => {
  conSesion = false;
  for (const ruta of [github, forja]) {
    const { a, llamadas } = await volver(ruta, '?code=c1&state=s1');
    expect(llamadas).toEqual([]);
    expect(a).toBe(
      `/cloud/auth/login?returnTo=${encodeURIComponent('/cloud/api/x/callback?code=c1&state=s1')}`,
    );
  }
});

describe('conectar y desconectar desde el panel', () => {
  async function pedir(cuerpo: Record<string, unknown>, datos: unknown = {}, estado = 200) {
    const llamadas: string[] = [];
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      const req = new Request(input, init);
      const ruta = new URL(req.url).pathname.replace('/api/v1', '');
      if (req.method === 'GET') {
        return Response.json({ projects: [{ id: 'P1', slug: 'web', name: 'Web' }] });
      }
      llamadas.push(`${req.method} ${ruta}`);
      return estado === 204
        ? new Response(null, { status: 204 })
        : Response.json(datos, { status: estado });
    }) as unknown as typeof fetch;
    const res = (await conexion({
      request: new Request('https://cloud.sytue.test/cloud/api/github', {
        method: 'POST',
        body: JSON.stringify(cuerpo),
      }),
      locals: { locale: 'en' },
    } as unknown as APIContext)) as Response;
    return { estado: res.status, json: await res.json(), llamadas };
  }

  test('dice a dónde ir', async () => {
    const url = 'https://github.com/login/oauth/authorize?state=s1';
    expect(await pedir({ project: 'web' }, { authorize_url: url })).toEqual({
      estado: 200,
      json: { ok: true, live: true, authorize_url: url },
      llamadas: ['POST /projects/P1/github:install'],
    });
  });

  test('desconecta', async () => {
    expect(await pedir({ project: 'web', disconnect: true }, null, 204)).toEqual({
      estado: 200,
      json: { ok: true, live: true },
      llamadas: ['DELETE /projects/P1/github'],
    });
  });

  test('el «no» del control-plane llega entero, y sin sesión no se pregunta', async () => {
    const no = await pedir({ project: 'web' }, { error: { code: 'forbidden' } }, 403);
    expect(no.estado).toBe(403);
    expect(no.json).toEqual({ error: 'forbidden' });
    conSesion = false;
    expect(await pedir({ project: 'web' })).toMatchObject({ estado: 401, llamadas: [] });
  });
});
