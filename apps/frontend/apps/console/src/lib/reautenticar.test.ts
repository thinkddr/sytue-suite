/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuándo un 401 manda a entrar otra vez (`reautenticar.ts`): el de identificación
 * reciente (`insufficient_user_authentication`, con `reauth`) y el de la sesión caída
 * (D25, sin `reauth`). El código se lee con `codigoDeError`, en las dos formas en que
 * llega: aplanado en la raíz por `proxyError` y en el sobre de httpx tal como lo manda
 * Sytue ID. Se sustituye `window` por uno que apunta a dónde se navega. Ejecutar:
 * `bun test`.
 */
import { afterEach, expect, test } from 'bun:test';
import { respuestaSinSesion } from '@sytue/auth/server';
import { pedirReautenticacion, volverAEntrarSinSesion } from './reautenticar.js';

const original = (globalThis as { window?: unknown }).window;
afterEach(() => {
  (globalThis as { window?: unknown }).window = original;
});

/** Monta un `window` en `/admin/users?q=ana` y devuelve a dónde se ha navegado. */
function ventana(): string[] {
  const destinos: string[] = [];
  (globalThis as { window?: unknown }).window = {
    location: {
      pathname: '/admin/users',
      search: '?q=ana',
      assign: (url: string) => destinos.push(url),
    },
  };
  return destinos;
}

const respuesta = (status: number, cuerpo: unknown) =>
  new Response(JSON.stringify(cuerpo), {
    status,
    headers: { 'content-type': 'application/json' },
  });

// VISTO EN ROJO (2026-12-14): con la comparación invertida en `pedirReautenticacion`, el
// 401 de identificación reciente que aplana `proxyError` no mandaba a confirmar la
// identidad (lo que necesitan las restauraciones, la liberación de fuentes retenidas y la
// supresión RGPD).
test('identificación reciente con el código en la raíz (proxyError): a entrar con reauth', async () => {
  const destinos = ventana();
  const res = respuesta(401, { error: 'upstream', code: 'insufficient_user_authentication' });
  expect(await pedirReautenticacion(res)).toBe(true);
  expect(destinos).toHaveLength(1);
  const url = new URL(destinos[0]!, 'https://admin.sytue.eu');
  expect(url.pathname).toBe('/auth/login');
  expect(url.searchParams.get('reauth')).toBe('1');
  expect(url.searchParams.get('returnTo')).toBe('/admin/users?q=ana');
});

// VISTO EN ROJO (2026-12-14): con el `reautenticar.ts` anterior, que leía solo el `code`
// de la raíz, el sobre de httpx tal como lo manda Sytue ID se quedaba sin leer.
test('identificación reciente con el código en el sobre de httpx: también', async () => {
  const destinos = ventana();
  const res = respuesta(401, {
    error: { code: 'insufficient_user_authentication', message: 'confirm your identity' },
  });
  expect(await pedirReautenticacion(res)).toBe(true);
  expect(destinos).toHaveLength(1);
});

// VISTO EN ROJO (2026-12-14): sin `volverAEntrarSinSesion` en la consola, nada mandaba a
// entrar con la sesión caída; con `reauth` puesto, Sytue ID pedía la contraseña aunque
// su sesión siguiera viva.
test('sesión caída: a entrar sin reauth, y de vuelta a la misma página', async () => {
  const destinos = ventana();
  expect(await volverAEntrarSinSesion(respuestaSinSesion())).toBe(true);
  expect(destinos).toHaveLength(1);
  const url = new URL(destinos[0]!, 'https://admin.sytue.eu');
  expect(url.pathname).toBe('/auth/login');
  expect(url.searchParams.get('reauth')).toBeNull();
  expect(url.searchParams.get('returnTo')).toBe('/admin/users?q=ana');
});

// VISTO EN ROJO (2026-12-14): mandando a entrar con cualquier 401, el de identificación
// reciente acababa en un login sin `reauth`, que vuelve al instante con la misma
// identificación vieja.
test('ni el 401 de identificación reciente ni un 403 son una sesión caída', async () => {
  const destinos = ventana();
  const reciente = respuesta(401, { error: 'upstream', code: 'insufficient_user_authentication' });
  expect(await volverAEntrarSinSesion(reciente)).toBe(false);
  expect(await volverAEntrarSinSesion(respuesta(403, { error: 'forbidden' }))).toBe(false);
  expect(destinos).toHaveLength(0);
});
