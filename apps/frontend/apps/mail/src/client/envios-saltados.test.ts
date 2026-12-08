/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «No saldrán» por el API del correo. Con la bóveda, la lista y quitar uno son del
 * núcleo (`outbound.skipped`, `outbound.skipped.discard`). Sin ella, el API es el
 * módulo `mailApi` entero (`usePrivateMailApi` lo devuelve tal cual): si no tuviera
 * estas funciones, llamarlas sería llamar a `undefined`. Ejecutar: `bun test`.
 */
import { describe, expect, test } from 'bun:test';

process.env.BASE_URL ??= '/mail/';

let peticiones = 0;
globalThis.fetch = (async () => {
  peticiones++;
  return new Response('{}', { status: 200, headers: { 'content-type': 'application/json' } });
}) as unknown as typeof fetch;

const { createPrivateMailApi } = await import('./privateMailApi.js');
const mailApi = await import('./mailApi.js');
type Cliente = Parameters<typeof createPrivateMailApi>[0];

function cliente(respuesta: unknown): { cliente: Cliente; llamadas: [string, unknown][] } {
  const llamadas: [string, unknown][] = [];
  return {
    llamadas,
    cliente: {
      call: (accion: string, params: unknown) => {
        llamadas.push([accion, params]);
        return Promise.resolve(accion === 'outbound.skipped' ? respuesta : {});
      },
    } as unknown as Cliente,
  };
}

describe('«No saldrán»', () => {
  // VISTO EN ROJO (2026-12-07), con todos los motivos como el genérico:
  // «expect(received).toEqual(expected)» en la lista de motivos (`"traspaso"` contra `""`).
  test('con la bóveda se le pide al núcleo, y cada fila trae su motivo', async () => {
    const fila = {
      id: 'op-1',
      from: 'yo@ejemplo.eu',
      recipients: null,
      subject: 'Programado en Matrix',
      release_at: '2026-12-08T09:00:00Z',
      created_at: '2026-12-07T09:00:00Z',
    };
    const { cliente: c, llamadas } = cliente([
      { ...fila, descartable: true, motivo: 'traspaso' },
      { ...fila, id: 'op-2', descartable: false },
      { ...fila, id: 'op-3', descartable: true, motivo: 'de-una-version-nueva' },
    ]);
    const api = createPrivateMailApi(c);
    const saltados = await api.listSkippedSends();
    expect(saltados.map((s) => s.motivo)).toEqual(['traspaso', '', '']);
    expect(saltados.map((s) => s.descartable)).toEqual([true, false, true]);
    expect(saltados[0]).toMatchObject({
      id: 'op-1',
      recipients: [],
      subject: 'Programado en Matrix',
      releaseAt: '2026-12-08T09:00:00Z',
    });
    await api.discardSkippedSend('op-1');
    expect(llamadas).toEqual([
      ['outbound.skipped', {}],
      ['outbound.skipped.discard', { id: 'op-1' }],
    ]);
  });

  // VISTO EN ROJO (2026-12-07), sin `listSkippedSends` en `mailApi`: «TypeError:
  // mailApi.listSkippedSends is not a function».
  test('sin la bóveda la lista está vacía, y quitar no pide nada', async () => {
    peticiones = 0;
    expect(await mailApi.listSkippedSends()).toEqual([]);
    await mailApi.discardSkippedSend('op-1');
    expect(peticiones).toBe(0);
  });
});
