/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (roadmap, «Mail, 5 + 5 mejoras»): «los lotes del núcleo privado
 * (`changeMessage` acepta un solo mensaje, así que `batchSetFlag`, `batchMove` y
 * `SetFlagMany` fallan con más de uno)». Con el correo en la bóveda, archivar una
 * conversación de varios mensajes, marcar una selección o etiquetarla fallaba entero.
 *
 * Vigila: que mover, marcar y etiquetar vayan al núcleo de uno en uno y en orden; que un
 * fallo pare, deje hecho lo anterior y llegue a quien llama; y que nada salga a la red.
 * Ejecutar: `bun test`.
 *
 * VISTO EN ROJO (2026-12-06): mandando los ids tal cual, «mover tres» rechaza con
 * `private_mail_operation_unavailable`.
 */
import { describe, expect, test } from 'bun:test';

process.env.BASE_URL ??= '/mail/';

let peticiones = 0;
globalThis.fetch = (async () => {
  peticiones++;
  return new Response('{}', { status: 200, headers: { 'content-type': 'application/json' } });
}) as unknown as typeof fetch;

const { createPrivateMailApi } = await import('../client/privateMailApi.js');
type Cliente = Parameters<typeof createPrivateMailApi>[0];

/** El núcleo privado con su regla de los lotes: un cambio, un id. Puede fallar en uno. */
function nucleo(falla = '') {
  const hechos: string[] = [];
  const cliente = {
    call: (accion: string, params: Record<string, unknown>) => {
      const ids = params.ids as string[];
      if (ids.length !== 1) return Promise.reject(new Error('private_mail_operation_unavailable'));
      if (ids[0] === falla) return Promise.reject(new Error('se cortó la conexión'));
      if (accion === 'messages.move') hechos.push(`mover a ${String(params.mailbox)} ${ids[0]}`);
      else if (accion === 'messages.flag')
        hechos.push(`marca ${String(params.flag)} ${String(params.add)} ${ids[0]}`);
      else if (accion === 'label.apply')
        hechos.push(`etiqueta ${String(params.id)} ${String(params.add)} ${ids[0]}`);
      else return Promise.reject(new Error(`acción inesperada: ${accion}`));
      return Promise.resolve({});
    },
  } as unknown as Cliente;
  return { cliente, hechos };
}

describe('Los lotes con el correo en la bóveda', () => {
  test('mover, marcar y etiquetar van de uno en uno y sin salir a la red', async () => {
    const n = nucleo();
    const api = createPrivateMailApi(n.cliente);
    peticiones = 0;
    expect(await api.batchMove(['m1', 'm2', 'm3'], 'archive')).toEqual({ moved: 3 });
    expect(await api.batchSetFlag(['m1', 'm2'], '$seen', true)).toEqual({ updated: 2 });
    await api.applyLabel('viaje', ['m2', 'm3'], true);
    expect(n.hechos).toEqual([
      'mover a archive m1',
      'mover a archive m2',
      'mover a archive m3',
      'marca \\Seen true m1',
      'marca \\Seen true m2',
      'etiqueta viaje true m2',
      'etiqueta viaje true m3',
    ]);
    expect(peticiones).toBe(0);
  });

  test('un fallo para, deja hecho lo anterior y llega a quien llama', async () => {
    const n = nucleo('m2');
    const api = createPrivateMailApi(n.cliente);
    let error: unknown;
    try {
      await api.batchMove(['m1', 'm2', 'm3'], 'trash');
    } catch (e) {
      error = e;
    }
    expect(error).toBeInstanceOf(Error);
    expect(n.hechos).toEqual(['mover a trash m1']);
  });
});

/** El núcleo con la acción que elimina varios de una vez, y una carpeta en dos páginas. */
function nucleoQueElimina(resultado: (ids: string[]) => { deleted: number; failed: number }) {
  const pedidas: string[][] = [];
  const cliente = {
    call: (accion: string, params: Record<string, unknown>) => {
      if (accion === 'messages') {
        expect(params.id).toBe('trash');
        const ids = params.cursor === '' ? ['m1', 'm2'] : ['m2', 'm3'];
        return Promise.resolve({
          messages: ids.map((id) => ({ id })),
          cursor: params.cursor === '' ? 'c2' : '',
        });
      }
      if (accion !== 'messages.delete')
        return Promise.reject(new Error(`acción inesperada: ${accion}`));
      const ids = params.ids as string[];
      pedidas.push(ids);
      return Promise.resolve(resultado(ids));
    },
  } as unknown as Cliente;
  return { api: createPrivateMailApi(cliente), pedidas };
}

describe('Eliminar definitivamente con el correo en la bóveda', () => {
  test('una selección va en una sola operación, con lo que no se pudo', async () => {
    const n = nucleoQueElimina(() => ({ deleted: 2, failed: 1 }));
    peticiones = 0;
    expect(await n.api.purgeEmails(['m1', 'm2', 'm3'])).toEqual({ deleted: 2, failed: 1 });
    expect(n.pedidas).toEqual([['m1', 'm2', 'm3']]);
    expect(peticiones).toBe(0);
  });

  test('vaciar una carpeta junta todas sus páginas y las elimina de una vez', async () => {
    const n = nucleoQueElimina((ids) => ({ deleted: ids.length, failed: 0 }));
    expect(await n.api.emptyMailbox('trash')).toEqual({ deleted: 3, failed: 0 });
    expect(n.pedidas).toEqual([['m1', 'm2', 'm3']]);
  });

  test('lo que no cabe en una petición al núcleo se parte, y se suma', async () => {
    const n = nucleoQueElimina((ids) => ({ deleted: ids.length - 1, failed: 1 }));
    const ids = Array.from({ length: 20_001 }, (_, i) => `m${i}`);
    expect(await n.api.purgeEmails(ids)).toEqual({ deleted: 19_999, failed: 2 });
    expect(n.pedidas.map((x) => x.length)).toEqual([20_000, 1]);
  });
});
