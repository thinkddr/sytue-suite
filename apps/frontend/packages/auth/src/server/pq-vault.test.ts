/* SPDX-License-Identifier: Apache-2.0 */
import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { encodeStorageScopeHeader, storageScopeHeader } from '@sytue/config/matrix';
import type { Bff } from './bff.js';
import { rutaBovedaPq } from './pq-vault.js';

function fakeBff(session: {
  tokens: { accessToken: string };
  user: { id: string; tenant: string };
}): Bff {
  return {
    getSession: async () => session as never,
  } as unknown as Bff;
}

describe('rutaBovedaPq', () => {
  const session = {
    tokens: { accessToken: 'tok-1' },
    user: { id: 'sub-alice', tenant: 'acme' },
  };
  const env = {
    SYTUE_DRIVE_INTERNAL_URL: 'http://drive.internal',
    SYTUE_OIDC_ISSUER: 'https://id.sytue.eu',
  };

  test('bootstrap devuelve metadatos de sesión sin llamar al backend', async () => {
    let called = 0;
    const handler = rutaBovedaPq({
      bff: fakeBff(session),
      env,
      product: 'drive',
      fetchImpl: (async () => {
        called++;
        return new Response('unexpected', { status: 500 });
      }) as unknown as typeof fetch,
    });
    const req = new Request('https://drive.sytue.eu/api/pq-vault/bootstrap', { method: 'GET' });
    const res = await handler({
      request: req,
      url: new URL(req.url),
      params: { ruta: 'bootstrap' },
      cookies: {} as never,
    } as never);
    expect(called).toBe(0);
    expect(res.status).toBe(200);
    expect(res.headers.get('cache-control')).toBe('no-store');
    expect(await res.json()).toEqual({
      actor: 'sub-alice',
      tenant: 'acme',
      product: 'drive',
      id_origin: 'https://id.sytue.eu',
      encryption: 'age-MLKEM768-X25519-v1',
    });
  });

  // La mitad de la sesión con la que cada equipo recuerda la bóveda abierta (ADR 0098).
  test('bootstrap da un sello propio de la sesión, la persona y el producto', async () => {
    const pedir = async (
      cambios: { generation?: string; id?: string; tenant?: string },
      product: 'drive' | 'mail' = 'drive',
      mas: Record<string, string> = { SYTUE_SESSION_SECRET: 's'.repeat(32) },
    ): Promise<string | undefined> => {
      const handler = rutaBovedaPq({
        bff: fakeBff({
          ...session,
          user: { id: cambios.id ?? 'sub-alice', tenant: cambios.tenant ?? 'acme' },
          ...(cambios.generation === undefined ? {} : { generation: cambios.generation }),
        } as never),
        env: { ...env, ...mas },
        product,
      });
      const req = new Request('https://drive.sytue.eu/api/pq-vault/bootstrap');
      const res = await handler({
        request: req,
        url: new URL(req.url),
        params: { ruta: 'bootstrap' },
        cookies: {} as never,
      } as never);
      return ((await res.json()) as { session_seal?: string }).session_seal;
    };
    const generation = 'a'.repeat(64);
    const sello = await pedir({ generation });
    expect(sello).toMatch(/^[A-Za-z0-9+/]{43}=$/u);
    // La misma sesión da siempre el mismo: refrescar los tokens no hace olvidar nada.
    expect(await pedir({ generation })).toBe(sello!);
    const otros = [
      await pedir({ generation: 'b'.repeat(64) }),
      await pedir({ generation, id: 'sub-bob' }),
      await pedir({ generation, tenant: 'otra' }),
      await pedir({ generation }, 'mail'),
      await pedir({ generation }, 'drive', { SYTUE_SESSION_SECRET: 't'.repeat(32) }),
    ];
    expect(new Set([sello, ...otros]).size).toBe(6);
    // Una sesión de antes, sin generación, o un BFF sin secreto: no hay sello.
    expect(await pedir({})).toBeUndefined();
    expect(await pedir({ generation }, 'drive', {})).toBeUndefined();
  });

  test('bootstrap respeta SYTUE_CIFRADO_E2E=desactivado', async () => {
    const handler = rutaBovedaPq({
      bff: fakeBff(session),
      env: { ...env, SYTUE_CIFRADO_E2E: 'desactivado' },
      product: 'notes',
    });
    const req = new Request('https://notes.sytue.eu/api/pq-vault/bootstrap', { method: 'GET' });
    const res = await handler({
      request: req,
      url: new URL(req.url),
      params: { ruta: 'bootstrap' },
      cookies: {} as never,
    } as never);
    expect(res.status).toBe(200);
    expect(await res.json()).toEqual({ cifrado: 'desactivado' });
  });

  test('proxya keys y records a services/drive verificando el scope header', async () => {
    const seen: { url: string; method: string; scope: string | null }[] = [];
    const handler = rutaBovedaPq({
      bff: fakeBff(session),
      env,
      product: 'drive',
      fetchImpl: (async (input: RequestInfo | URL, init?: RequestInit) => {
        seen.push({
          url: String(input),
          method: init?.method ?? 'GET',
          scope: new Headers(init?.headers).get(storageScopeHeader),
        });
        return Response.json({ vault_id: '!pqv_AAAAAAAAAAAAAAAAAAAAAAAAAA', keys: [] });
      }) as unknown as typeof fetch,
    });
    const scopeHeader = encodeStorageScopeHeader({
      tenant: 'acme',
      subject: 'sub-alice',
      product: 'drive',
    });
    const req = new Request('https://drive.sytue.eu/api/pq-vault/keys', {
      method: 'GET',
      headers: { [storageScopeHeader]: scopeHeader },
    });
    const res = await handler({
      request: req,
      url: new URL(req.url),
      params: { ruta: 'keys' },
      cookies: {} as never,
    } as never);
    expect(res.status).toBe(200);
    expect(seen).toEqual([
      {
        url: 'http://drive.internal/api/v1/pq-vault/drive/keys',
        method: 'GET',
        scope: scopeHeader,
      },
    ]);
  });

  // D17: vaciar el Drive soltando la fuente va en `PUT keys` con `release`, y sigue
  // atado a la sesión comprobada como el POST de soltar al que sustituye. Sin la
  // cabecera de sesión, ni llega al servicio; con ella, el cuerpo pasa tal cual.
  //
  // VISTO EN ROJO (2026-12-13) sin mirar el cuerpo: «Expected: 409 Received: 200»; y
  // mirando solo `release` en minúsculas, lo mismo con `RELEASE`.
  test('PUT keys con `release` exige la sesión comprobada; sin `release`, como siempre', async () => {
    const llegaron: string[] = [];
    const guardias: string[] = [];
    const handler = rutaBovedaPq({
      bff: {
        getSession: async () => session as never,
        sessionGuard: async () => {
          guardias.push('guard');
          return null;
        },
      } as unknown as Bff,
      env,
      product: 'drive',
      fetchImpl: (async (_input: RequestInfo | URL, init?: RequestInit) => {
        llegaron.push(new TextDecoder().decode(init?.body as Uint8Array));
        return Response.json({ vault_id: '!pqv_AAAAAAAAAAAAAAAAAAAAAAAAAA', keys: [] });
      }) as unknown as typeof fetch,
    });
    const scopeHeader = encodeStorageScopeHeader({
      tenant: 'acme',
      subject: 'sub-alice',
      product: 'drive',
    });
    const put = async (cuerpo: string, generation?: string) => {
      const req = new Request('https://drive.sytue.eu/api/pq-vault/keys', {
        method: 'PUT',
        headers: {
          [storageScopeHeader]: scopeHeader,
          'content-type': 'application/json',
          'content-length': String(new TextEncoder().encode(cuerpo).byteLength),
          ...(generation ? { 'X-Sytue-Session-Generation': generation } : {}),
        },
        body: cuerpo,
      });
      return handler({
        request: req,
        url: new URL(req.url),
        params: { ruta: 'keys' },
        cookies: {} as never,
      } as never);
    };
    const release = JSON.stringify({
      reset: true,
      expect: { vault_id: '!pqv_A', version: 3 },
      release: { epoch: '0d3f5a1e-6b2c-4c1d-9e8f-7a6b5c4d3e2f', discard_private_writes: true },
    });
    for (const cuerpo of [release, release.replace('"release"', '"RELEASE"')]) {
      const res = await put(cuerpo);
      expect(res.status).toBe(409);
      expect(await res.json()).toEqual({ error: 'private_storage_session_required' });
    }
    expect(llegaron).toEqual([]);

    const generation = 'a'.repeat(64);
    expect((await put(release, generation)).status).toBe(200);
    expect(llegaron).toEqual([release]);
    // La sesión se comprueba al entrar, tras leer el cuerpo y tras el servicio; la
    // cabecera se queda en el BFF.
    expect(guardias).toEqual(['guard', 'guard', 'guard']);

    const plain = JSON.stringify({ reset: true, expect: { vault_id: '!pqv_A', version: 3 } });
    expect((await put(plain)).status).toBe(200);
    expect(llegaron).toEqual([release, plain]);
  });

  // Astro descodifica la ruta con `decodeURI`, que no toca `%24`: un cliente que pide
  // `records/%24pqe_…` llega con el `%24` en `params.ruta`. Antes eso era un 404 y Drive
  // se quedaba en `prepare/record.invalid` al releer lo que acababa de publicar.
  test('lee un registro por su id venga el `$` tal cual o como `%24`', async () => {
    const id = 'pqe_' + 'A'.repeat(26);
    const vault = '!pqv_' + 'B'.repeat(26);
    const scopeHeader = encodeStorageScopeHeader({
      tenant: 'acme',
      subject: 'sub-alice',
      product: 'drive',
    });
    for (const ruta of ['records/$' + id, 'records/%24' + id]) {
      const seen: string[] = [];
      const handler = rutaBovedaPq({
        bff: fakeBff(session),
        env,
        product: 'drive',
        fetchImpl: (async (input: RequestInfo | URL) => {
          seen.push(String(input));
          return Response.json({ event_id: '$' + id });
        }) as unknown as typeof fetch,
      });
      const req = new Request(`https://drive.sytue.eu/api/pq-vault/${ruta}?vault_id=${vault}`, {
        method: 'GET',
        headers: { [storageScopeHeader]: scopeHeader },
      });
      const res = await handler({
        request: req,
        url: new URL(req.url),
        params: { ruta },
        cookies: {} as never,
      } as never);
      expect(res.status).toBe(200);
      expect(seen).toEqual([
        'http://drive.internal/api/v1/pq-vault/drive/records/$' + id + '?vault_id=' + vault,
      ]);
    }
  });

  test('`%24` solo vale como el `$` de un id de registro', async () => {
    const handler = rutaBovedaPq({
      bff: fakeBff(session),
      env,
      product: 'drive',
      fetchImpl: (async () => Response.json({})) as unknown as typeof fetch,
    });
    const otro = 'A'.repeat(26);
    for (const ruta of ['records/%24otra_' + otro, '%24pqe_' + otro, 'records/%2524pqe_' + otro]) {
      const req = new Request(`https://drive.sytue.eu/api/pq-vault/${ruta}`, { method: 'GET' });
      const res = await handler({
        request: req,
        url: new URL(req.url),
        params: { ruta },
        cookies: {} as never,
      } as never);
      expect(res.status).toBe(404);
    }
  });

  test('signing-key va a Sytue ID con el token de la persona, solo GET y PUT', async () => {
    const seen: { url: string; method: string; auth: string | null }[] = [];
    const handler = rutaBovedaPq({
      bff: fakeBff(session),
      env: { ...env, SYTUE_OIDC_INTERNAL_BASE_URL: 'http://sytue-one-id' },
      product: 'mail',
      fetchImpl: (async (input: RequestInfo | URL, init?: RequestInit) => {
        seen.push({
          url: String(input),
          method: init?.method ?? 'GET',
          auth: new Headers(init?.headers).get('authorization'),
        });
        return Response.json({ keys: [] });
      }) as unknown as typeof fetch,
    });
    const call = (method: string, init: RequestInit = {}) => {
      const req = new Request('https://mail.sytue.eu/api/pq-vault/signing-key', {
        method,
        ...init,
      });
      return handler({
        request: req,
        url: new URL(req.url),
        params: { ruta: 'signing-key' },
        cookies: {} as never,
      } as never) as Promise<Response>;
    };
    expect((await call('GET')).status).toBe(200);
    expect(seen).toEqual([
      { url: 'http://sytue-one-id/api/v1/me/vault-keys/mail', method: 'GET', auth: 'Bearer tok-1' },
    ]);
    expect((await call('DELETE')).status).toBe(405);
    // Desde otro sitio, nada.
    const ajena = await call('GET', { headers: { origin: 'https://evil.example' } });
    expect(ajena.status).toBe(403);
    expect(seen.length).toBe(1);
  });

  test('copy: solo DELETE con ?id= de la marca, hacia services/drive', async () => {
    const seen: { url: string; method: string }[] = [];
    const handler = rutaBovedaPq({
      bff: fakeBff(session),
      env,
      product: 'drive',
      fetchImpl: (async (input: RequestInfo | URL, init?: RequestInit) => {
        seen.push({ url: String(input), method: init?.method ?? 'GET' });
        return Response.json({ vault_id: '!pqv_AAAAAAAAAAAAAAAAAAAAAAAAAA', keys: [] });
      }) as unknown as typeof fetch,
    });
    const scopeHeader = encodeStorageScopeHeader({
      tenant: 'acme',
      subject: 'sub-alice',
      product: 'drive',
    });
    const call = (method: string, search: string) => {
      const req = new Request(`https://drive.sytue.eu/api/pq-vault/copy${search}`, {
        method,
        headers: { [storageScopeHeader]: scopeHeader },
      });
      return handler({
        request: req,
        url: new URL(req.url),
        params: { ruta: 'copy' },
        cookies: {} as never,
      } as never);
    };
    const id = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';
    expect((await call('DELETE', `?id=${id}`)).status).toBe(200);
    expect(seen).toEqual([
      { url: `http://drive.internal/api/v1/pq-vault/drive/copy?id=${id}`, method: 'DELETE' },
    ]);
    expect((await call('PUT', `?id=${id}`)).status).toBe(405);
    expect((await call('DELETE', '')).status).toBe(400);
    expect((await call('DELETE', `?id=${id}&otra=1`)).status).toBe(400);
    expect((await call('DELETE', '?id=corto')).status).toBe(400);
    expect(seen).toHaveLength(1);
  });

  test('erase: solo POST y solo en la app donde se elimina definitivamente', async () => {
    const seen: { url: string; method: string; body: string }[] = [];
    const montar = (borrar?: boolean) =>
      rutaBovedaPq({
        bff: fakeBff(session),
        env,
        product: 'drive',
        ...(borrar === undefined ? {} : { borrar }),
        fetchImpl: (async (input: RequestInfo | URL, init?: RequestInit) => {
          seen.push({
            url: String(input),
            method: init?.method ?? 'GET',
            body: await new Response(init?.body).text(),
          });
          return Response.json({ version: 8, commits: [], records: 1, blobs: 0 });
        }) as unknown as typeof fetch,
      });
    const scopeHeader = encodeStorageScopeHeader({
      tenant: 'acme',
      subject: 'sub-alice',
      product: 'drive',
    });
    const llamar = (
      handler: ReturnType<typeof montar>,
      { method = 'POST', search = '', largo = 0, body = '{"version":7}' } = {},
    ) => {
      const req = new Request(`https://drive.sytue.eu/api/pq-vault/erase${search}`, {
        method,
        headers: {
          [storageScopeHeader]: scopeHeader,
          'content-type': 'application/json',
          'content-length': String(largo || body.length),
        },
        ...(method === 'POST' ? { body } : {}),
      });
      return handler({
        request: req,
        url: new URL(req.url),
        params: { ruta: 'erase' },
        cookies: {} as never,
      } as never);
    };
    // Photos, Mail o Rooms abren el mismo Drive cifrado sin poder eliminar nada de él.
    expect((await llamar(montar())).status).toBe(404);
    expect(seen).toEqual([]);

    const drive = montar(true);
    expect((await llamar(drive)).status).toBe(200);
    expect(seen).toEqual([
      {
        url: 'http://drive.internal/api/v1/pq-vault/drive/erase',
        method: 'POST',
        body: '{"version":7}',
      },
    ]);
    // Una tanda entera pasa del tope de un registro suelto.
    expect((await llamar(drive, { largo: 8 << 20 })).status).toBe(200);
    expect((await llamar(drive, { largo: (8 << 20) + 1 })).status).toBe(400);
    expect((await llamar(drive, { method: 'DELETE' })).status).toBe(405);
    expect((await llamar(drive, { search: '?x=1' })).status).toBe(400);
    expect(seen).toHaveLength(2);
  });

  test('rechaza scope de otro producto con 409', async () => {
    const handler = rutaBovedaPq({
      bff: fakeBff(session),
      env,
      product: 'drive',
    });
    const wrongScope = encodeStorageScopeHeader({
      tenant: 'acme',
      subject: 'sub-alice',
      product: 'notes',
    });
    const req = new Request('https://drive.sytue.eu/api/pq-vault/keys', {
      method: 'GET',
      headers: { [storageScopeHeader]: wrongScope },
    });
    const res = await handler({
      request: req,
      url: new URL(req.url),
      params: { ruta: 'keys' },
      cookies: {} as never,
    } as never);
    expect(res.status).toBe(409);
  });
});

// Sin `borrar`, el servicio contesta 404 por el BFF y eliminar se queda en la marca sin
// que nadie lo note. Y con él donde no toca, una app que solo lee el Drive cifrado de otra
// podría destruirlo. Por igualdad: falla tanto si falta una como si sobra.
test('solo la bóveda de Drive y la de Mail dejan pasar el borrado', () => {
  const raiz = join(import.meta.dir, '../../../..'),
    ficheros = [
      ...new Bun.Glob('{apps,packages}/*/src/pages/**/pq-vault/*.ts').scanSync({ cwd: raiz }),
    ];
  expect(ficheros.length).toBeGreaterThan(2);
  expect(
    ficheros
      .filter((f) => /\bborrar: true\b/u.test(readFileSync(join(raiz, f), 'utf8')))
      .toSorted((a, b) => a.localeCompare(b)),
  ).toEqual([
    'apps/drive/src/pages/api/pq-vault/[...ruta].ts',
    'apps/mail/src/pages/api/pq-vault/[...ruta].ts',
  ]);
});
