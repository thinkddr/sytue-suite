/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El borrador que se está escribiendo aquí se elimina del todo en otro dispositivo.
 * `draft.commit` contesta `no_encontrado` y el núcleo suelta esa revisión; confirmar otra
 * vez lo mismo fallaría siempre. Lo escrito sigue en pantalla y tiene que guardarse.
 *
 * Vigila: que se prepare de nuevo una sola vez, con el mismo correo; que cualquier otro
 * fallo conserve lo preparado, y que nada quede sin soltar. Ejecutar: `bun test`.
 *
 * VISTO EN ROJO (2026-12-22): sin preparar de nuevo, el primer caso rechaza con
 * `crypto_rejected`.
 */
import { expect, test } from 'bun:test';

process.env.BASE_URL ??= '/mail/';

const { createPrivateMailApi } = await import('./privateMailApi.js');
type Cliente = Parameters<typeof createPrivateMailApi>[0];

/** Un rechazo del núcleo como lo da el puerto: `crypto_rejected` y su motivo aparte. */
function rechazo(motivo: string): Error {
  const e = new Error('crypto_rejected');
  Object.defineProperty(e, 'coreReason', { value: motivo });
  return e;
}

/** Un núcleo que falla al confirmar con lo que toque en cada vuelta, y luego guarda. */
function nucleo(fallos: Error[]) {
  const pedidas: string[] = [];
  const cuerpos: number[][] = [];
  const vivos = new Set<Uint8Array>();
  let intento = 0;
  const cliente = {
    compose: async () => {
      const body = new Uint8Array([1, 2, 3]);
      vivos.add(body);
      return { from: 'ana@ejemplo.eu', recipients: [], body };
    },
    releaseBody: (body: Uint8Array) => {
      vivos.delete(body);
      body.fill(0);
    },
    call: async (accion: string, params: Record<string, unknown>, payload?: Uint8Array) => {
      if (accion === 'draft.prepare') {
        expect(params).toEqual({
          editor: 'e1',
          revision: 'r1',
          id: 'b1',
          from: 'ana@ejemplo.eu',
        });
        cuerpos.push([...(payload ?? [])]);
        pedidas.push(`preparar ${++intento}`);
        return { n: intento };
      }
      if (accion !== 'draft.commit') throw new Error(`acción inesperada: ${accion}`);
      pedidas.push(`confirmar ${(params.attempt as { n: number }).n}`);
      const fallo = fallos.shift();
      if (fallo) throw fallo;
      return { id: 'b1' };
    },
  } as unknown as Cliente;
  return { api: createPrivateMailApi(cliente), pedidas, cuerpos, vivos };
}

const borrador = { id: 'b1', to: [], subject: 'Presupuesto', textBody: 'Lo escrito' };
const intento = { editor: 'e1', revision: 'r1' };
const error = (p: Promise<unknown>): Promise<unknown> =>
  p.then(
    () => undefined,
    (e: unknown) => e,
  );

test('eliminado en otro dispositivo: lo escrito se prepara de nuevo y se guarda', async () => {
  const n = nucleo([rechazo('mail.no_encontrado')]);
  expect(await n.api.saveDraft(borrador, intento)).toEqual({ id: 'b1' });
  expect(n.pedidas).toEqual(['preparar 1', 'confirmar 1', 'preparar 2', 'confirmar 2']);
  // El mismo correo las dos veces, no uno ya puesto a cero.
  expect(n.cuerpos).toEqual([
    [1, 2, 3],
    [1, 2, 3],
  ]);
  expect(n.vivos.size).toBe(0);
});

test('si vuelve a faltar, falla sin insistir, y guardar otra vez empieza de nuevo', async () => {
  const n = nucleo([rechazo('mail.no_encontrado'), rechazo('mail.no_encontrado')]);
  expect(await error(n.api.saveDraft(borrador, intento))).toHaveProperty(
    'coreReason',
    'mail.no_encontrado',
  );
  expect(n.pedidas).toEqual(['preparar 1', 'confirmar 1', 'preparar 2', 'confirmar 2']);
  expect(await n.api.saveDraft(borrador, intento)).toEqual({ id: 'b1' });
  expect(n.pedidas.slice(4)).toEqual(['preparar 3', 'confirmar 3']);
  expect(n.vivos.size).toBe(0);
});

test('cualquier otro fallo conserva lo preparado: confirmarlo otra vez no lo duplica', async () => {
  const n = nucleo([rechazo('records.http_503.admission_closed')]);
  expect(await error(n.api.saveDraft(borrador, intento))).toHaveProperty(
    'coreReason',
    'records.http_503.admission_closed',
  );
  expect(n.pedidas).toEqual(['preparar 1', 'confirmar 1']);
  expect(await n.api.saveDraft(borrador, intento)).toEqual({ id: 'b1' });
  expect(n.pedidas.slice(2)).toEqual(['confirmar 1']);
  expect(n.vivos.size).toBe(0);
});
