/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una lectura del correo que se queda sin sesión vuelve al login con `login()` de
 * `@sytue/auth/client`, la única pieza que escribe la ruta del login (D25). `getJson`
 * la escribía a mano con `withBase`; daba la misma URL, pero era una copia más de
 * qué significa volver a entrar, como las que ya se habían separado (`reauth=1` en
 * la consola, el prefijo del build). Ejecutar: `bun test`.
 */
import { afterAll, expect, mock, test } from 'bun:test';

// Copia de las exportaciones reales ANTES de sustituir el módulo: el `login` de
// verdad sigue siendo el que navega, y aquí solo se cuenta quién lo llama.
const real = { ...(await import('@sytue/auth/client')) };
const llamadas: unknown[][] = [];
void mock.module('@sytue/auth/client', () => ({
  ...real,
  login: (...args: Parameters<typeof real.login>) => {
    llamadas.push(args);
    real.login(...args);
  },
}));

// Un navegador mínimo: la app servida bajo `/mail` en el dominio de organización,
// con el prefijo que publica `basePathScript`.
const g = globalThis as { window?: unknown; location?: unknown; fetch: typeof fetch };
const antes = { window: g.window, location: g.location, fetch: g.fetch };
const navegado: string[] = [];
const location = {
  pathname: '/mail/inbox',
  search: '?q=factura',
  assign: (url: string) => void navegado.push(url),
};
g.window = { __sytueBase: '/mail', location };
g.location = location;
g.fetch = (async () => new Response(null, { status: 401 })) as unknown as typeof fetch;
afterAll(() => {
  g.window = antes.window;
  g.location = antes.location;
  g.fetch = antes.fetch;
});

const { listMailboxes } = await import('./mailApi.js');

// VISTO EN ROJO (2026-12-14) con la ruta escrita a mano: la URL salía igual, pero
// «Expected length: 1 Received length: 0» en las llamadas a `login`.
test('sin sesión, una lectura vuelve al login con login() y la misma URL de siempre', async () => {
  await expect(listMailboxes()).rejects.toThrow('No autenticado');
  expect(llamadas).toHaveLength(1);
  expect(navegado).toEqual(['/mail/auth/login?returnTo=%2Fmail%2Finbox%3Fq%3Dfactura']);
});
