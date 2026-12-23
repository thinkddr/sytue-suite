/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tanda va de una en una, se para en cuanto algo no es normal y no da por hecho lo que
 * no sabe.
 */
import { describe, expect, test } from 'bun:test';
import { enSerie, esperaDe } from './enSerie.js';

const res = (estado: number, cabeceras: Record<string, string> = {}, cuerpo = '{}'): Response =>
  new Response(estado === 204 ? null : cuerpo, { status: estado, headers: cabeceras });

/** Contesta por id y apunta el orden; falla si hay dos a la vez. */
function servidor(por: Record<string, () => Response>) {
  const pedidas: string[] = [];
  let enVuelo = 0;
  return {
    pedidas,
    borrar: async (id: string): Promise<Response> => {
      expect(++enVuelo).toBe(1);
      pedidas.push(id);
      await Promise.resolve();
      enVuelo--;
      return (por[id] ?? (() => res(204)))();
    },
  };
}

describe('enSerie', () => {
  test('las pide todas, de una en una y en orden', async () => {
    const s = servidor({});
    const avances: number[] = [];
    expect(await enSerie(['a', 'b', 'c'], s.borrar, (n) => avances.push(n))).toEqual({
      fin: 'todo',
      esperaMs: 0,
    });
    expect(s.pedidas).toEqual(['a', 'b', 'c']);
    expect(avances).toEqual([1, 2, 3]);
  });

  test('un 429 la para y dice cuánto esperar; no se pide nada más', async () => {
    const s = servidor({ b: () => res(429, { 'retry-after': '20' }) });
    expect(await enSerie(['a', 'b', 'c'], s.borrar)).toEqual({ fin: 'limite', esperaMs: 20_000 });
    expect(s.pedidas).toEqual(['a', 'b']);
  });

  test('sin red o con un 5xx se para y queda en duda', async () => {
    const sinRed = servidor({
      a: () => {
        throw new TypeError('red');
      },
    });
    expect((await enSerie(['a', 'b'], sinRed.borrar)).fin).toBe('duda');
    expect(sinRed.pedidas).toEqual(['a']);
    const caido = servidor({ a: () => res(503) });
    expect((await enSerie(['a', 'b'], caido.borrar)).fin).toBe('duda');
    expect(caido.pedidas).toEqual(['a']);
  });

  test('una sesión caída la para; un 404 —ya no estaba— no', async () => {
    const s = servidor({
      a: () => res(404),
      b: () => res(401, {}, '{"error":{"code":"unauthorized"}}'),
    });
    expect((await enSerie(['a', 'b', 'c'], s.borrar)).fin).toBe('sesion');
    expect(s.pedidas).toEqual(['a', 'b']);
  });

  test('Retry-After: segundos, fecha, o un minuto si no se entiende', () => {
    const ahora = Date.parse('2026-12-22T10:00:00Z');
    expect(esperaDe('7', ahora)).toBe(7000);
    expect(esperaDe('Tue, 22 Dec 2026 10:00:30 GMT', ahora)).toBe(30_000);
    for (const raro of [null, '', 'luego', '0', '-3']) expect(esperaDe(raro, ahora)).toBe(60_000);
  });
});
