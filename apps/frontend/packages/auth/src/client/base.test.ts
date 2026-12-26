/**
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Que `logout()` navegue al prefijo de SU app y no a la raíz del host.
 *
 * Medido contra producción el 2026-09-07: en `corporate.sytue.eu`
 * —host de organización, donde las diez superficies viven con prefijo—
 * `/auth/logout` devuelve 404 y `/one/auth/logout` devuelve 302. Cerrar sesión
 * no cerraba nada y no lo decía.
 */
import { describe, expect, it, afterEach } from 'bun:test';

type VentanaFalsa = {
  __sytueBase?: string;
  location: { assign: (url: string) => void };
};

const original = (globalThis as { window?: unknown }).window;
afterEach(() => {
  (globalThis as { window?: unknown }).window = original;
});

/** Monta un `window` con el base publicado y captura a dónde se navega. */
async function destinoDelLogout(base: string | undefined): Promise<string> {
  let destino = '';
  const w: VentanaFalsa = { location: { assign: (u) => (destino = u) } };
  if (base !== undefined) w.__sytueBase = base;
  (globalThis as { window?: unknown }).window = w;
  const { logout } = await import('./index.js');
  logout();
  return destino;
}

describe('logout bajo el host de organización', () => {
  it('lleva el prefijo de la app cuando el servidor lo publica', async () => {
    expect(await destinoDelLogout('/one')).toBe('/one/auth/logout');
  });

  it('no lo lleva cuando la app se sirve en la raíz', async () => {
    // Publicado y VACÍO es un valor, no una ausencia: es el caso de una app en
    // su propio subdominio, donde `/one/...` sería el 404.
    expect(await destinoDelLogout('')).toBe('/auth/logout');
  });

  it('sin base publicado se comporta como en la raíz', async () => {
    expect(await destinoDelLogout(undefined)).toBe('/auth/logout');
  });

  it('no duplica el prefijo si ya viniera puesto', async () => {
    // Defensa de la idempotencia: `/one/one/auth/logout` sería otro 404.
    expect(await destinoDelLogout('/one')).not.toContain('/one/one');
  });
});

it('waits for secret cleanup before logout even when a second cleanup rejects', async () => {
  const events: string[] = [];
  (globalThis as { window?: unknown }).window = {
    __sytueBase: '/rooms',
    location: { assign: (url: string) => events.push(url) },
  };
  const { logout, registerLogoutCleanup } = await import('./index.js');
  let finish: () => void = () => undefined;
  const unregister = registerLogoutCleanup(
    () =>
      new Promise<void>((resolve) => {
        finish = () => {
          events.push('keys removed');
          resolve();
        };
      }),
  );
  const unregisterFailed = registerLogoutCleanup(async () => {
    throw new Error('already closed');
  });
  try {
    logout();
    expect(events).toEqual([]);
    finish();
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(events).toEqual(['keys removed', '/rooms/auth/logout']);
  } finally {
    unregister();
    unregisterFailed();
  }
});

// La salida de una acción que pide haberse identificado hace poco (añadir o quitar
// una passkey en Mi cuenta: `passkey_reauth`). El BFF convierte `reauth=1` en
// `max_age=0`, y Sytue ID pide entrar otra vez aunque la sesión SSO siga viva; sin
// eso, el login silencioso devolvía un token con el mismo `auth_time` viejo y la
// persona daba vueltas sin salir.
// VISTO EN ROJO (2026-12-06): sin la opción, el destino era /account/auth/login?returnTo=%2Faccount%2F, sin reauth=1.
it('login con reauth pide a Sytue ID que vuelva a identificar, con el prefijo de la app', async () => {
  let destino = '';
  (globalThis as { window?: unknown }).window = {
    __sytueBase: '/account',
    location: { assign: (u: string) => (destino = u) },
  };
  const { login } = await import('./index.js');
  login('/account/', { reauth: true });
  const url = new URL(destino, 'https://account.sytue.test');
  expect(url.pathname).toBe('/account/auth/login');
  expect(url.searchParams.get('reauth')).toBe('1');
  expect(url.searchParams.get('returnTo')).toBe('/account/');
  // Sin la opción, el login de siempre: nada de forzar a identificarse otra vez.
  login('/account/');
  expect(new URL(destino, 'https://account.sytue.test').searchParams.has('reauth')).toBe(false);
});

// «Entrar para desbloquear» de la custodia de Matrix (Rooms) lleva además los
// envoltorios viejos (`legacy`), que Sytue ID vuelve a cerrar. Lo escribe
// `rutaDeLogin`, como el resto de la URL: antes la custodia la armaba a mano. Sin
// `desbloquear` no va: el BFF solo lo lee con `unlock=1`.
// VISTO EN ROJO (2026-12-14): sin la opción, la ruta salía sin `legacy`
// («Expected: "p.SALT~1", Received: null»).
it('entrar para desbloquear lleva los envoltorios viejos solo al desbloquear', async () => {
  const { rutaDeLogin } = await import('./index.js');
  const clavePuente = 'k'.repeat(87);
  const ruta = rutaDeLogin('/rooms/?id=1', { desbloquear: true, legado: 'p.SALT~1', clavePuente });
  const url = new URL(ruta, 'https://rooms.sytue.test');
  expect(url.pathname).toBe('/auth/login');
  expect(url.searchParams.get('unlock')).toBe('1');
  expect(url.searchParams.get('returnTo')).toBe('/rooms/?id=1');
  expect(url.searchParams.get('legacy')).toBe('p.SALT~1');
  expect(url.searchParams.get('key')).toBe(clavePuente);
  const sinDesbloquear = new URL(
    rutaDeLogin('/rooms/', { legado: 'p.SALT~1' }),
    'https://rooms.sytue.test',
  );
  expect(sinDesbloquear.searchParams.has('legacy')).toBe(false);
  // Sin envoltorios viejos, ni el parámetro.
  expect(rutaDeLogin('/rooms/', { desbloquear: true })).toBe(
    '/auth/login?unlock=1&returnTo=%2Frooms%2F',
  );
});

describe('cambiar de organización', () => {
  const fetchOriginal = globalThis.fetch;
  afterEach(() => {
    globalThis.fetch = fetchOriginal;
  });

  async function cambiar(contesta: () => Response): Promise<{ ok: boolean; destino: string }> {
    let destino = '';
    (globalThis as { window?: unknown }).window = {
      __sytueBase: '/account',
      location: { pathname: '/account/', assign: (u: string) => (destino = u) },
    };
    globalThis.fetch = (async (ruta: string, init: RequestInit) => {
      expect([ruta, init.method, init.body]).toEqual([
        '/auth/organizations',
        'PUT',
        '{"org_id":"o1"}',
      ]);
      return contesta();
    }) as unknown as typeof fetch;
    const { cambiarDeOrganizacion } = await import('./index.js');
    return { ok: await cambiarDeOrganizacion('o1'), destino };
  }

  it('rehace el login de la app y vuelve a la misma página', async () => {
    const { ok, destino } = await cambiar(() => new Response(null, { status: 204 }));
    expect(ok).toBe(true);
    expect(destino).toStartWith('/account/auth/login');
    expect(destino).toContain(encodeURIComponent('/account/'));
  });

  it('si el servicio no lo deja, o no contesta, no navega', async () => {
    expect(await cambiar(() => new Response(null, { status: 403 }))).toEqual({
      ok: false,
      destino: '',
    });
    const caido = await cambiar(() => {
      throw new TypeError('sin red');
    });
    expect(caido).toEqual({ ok: false, destino: '' });
  });
});
