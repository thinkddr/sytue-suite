/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la pantalla de conexiones con terceros cuenta cuando la superficie de
 * operador de Sytue Integrations no contesta con datos. Ejecutar: `bun test`.
 */
import { afterEach, expect, test } from 'bun:test';
import { loadConnections } from './connections.js';

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

function operador(status: number): void {
  globalThis.fetch = (async () =>
    new Response(JSON.stringify({ error: { code: 'unauthorized', message: 'm' } }), {
      status,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch;
}

// VISTO EN ROJO (2026-12-14): el 401 llegaba a la pantalla como `problema: 401`, que
// pinta «Solo para la administración de la plataforma» a quien ya lo es.
test('el token de operador rechazado es una avería del despliegue, como el que falta', async () => {
  operador(401);
  const datos = await loadConnections({ SYTUE_INTEGRATIONS_OPERATOR_TOKEN: 'mal-desplegado' });
  expect(datos.problema).toBe(503);
  expect(await loadConnections({ SYTUE_INTEGRATIONS_OPERATOR_TOKEN: '' })).toMatchObject({
    problema: 503,
  });
});

// VISTO EN ROJO (2026-12-14), pasando a 503 todo lo que no es `ok` en vez de solo el 401:
// «Expected: 500 Received: 503».
test('los demás fallos del servicio llegan con su estado', async () => {
  operador(500);
  expect((await loadConnections({ SYTUE_INTEGRATIONS_OPERATOR_TOKEN: 't' })).problema).toBe(500);
});
