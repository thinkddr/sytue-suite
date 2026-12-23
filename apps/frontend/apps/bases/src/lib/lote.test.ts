/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los trabajos de muchas filas: qué los para y qué no, y que la cuenta cuadre siempre
 * (hechas + fallidas + sin hacer = total).
 */
import { HttpError } from '@sytue/api-clients';
import type { BasesClient, BasesField, BasesTable } from '@sytue/api-clients/bases';
import { expect, test } from 'bun:test';
import { alReves, mismoValor, type CambioDeCelda } from './celdas.js';
import { CopiaAMedias, copiarEsquema } from './copiar.js';
import { todosLosRegistros } from './grafico.js';
import { ejecutarLote, reintentar } from './lote.js';

const http = (estado: number): HttpError => new HttpError(estado, 'x', '/x', undefined);

test('una fila rechazada no para las demás y se cuenta', async () => {
  const vistas: number[] = [];
  const r = await ejecutarLote([1, 2, 3], async (n) => {
    vistas.push(n);
    if (n === 2) throw http(409);
  });
  expect(vistas).toEqual([1, 2, 3]);
  expect(r).toMatchObject({ hechas: 2, fallidas: 1, total: 3 });
  expect((r.error as HttpError).status).toBe(409);
});

test('un fallo que daría lo mismo en todas para el lote, y lo que falta queda sin hacer', async () => {
  for (const e of [http(401), http(403), http(503), new TypeError('sin red')]) {
    const vistas: number[] = [];
    const r = await ejecutarLote([1, 2, 3], async (n) => {
      vistas.push(n);
      if (n === 2) throw e;
    });
    expect(vistas).toEqual([1, 2]);
    expect(r.total - r.hechas - r.fallidas).toBe(1);
  }
});

test('se puede parar, y dice por dónde va', async () => {
  let parado = false;
  const avances: number[] = [];
  const r = await ejecutarLote(
    [1, 2, 3, 4],
    async (n) => {
      if (n === 2) parado = true;
    },
    { parado: () => parado, alAvanzar: (a) => avances.push(a.hechas) },
  );
  expect(avances).toEqual([1, 2]);
  expect(r).toEqual({ hechas: 2, fallidas: 0, total: 4, error: null });
});

test('el freno de peticiones se espera y se repite; lo demás se lanza a la primera', async () => {
  let veces = 0;
  const v = await reintentar(async () => {
    if (++veces < 3) throw http(429);
    return 'ya';
  }, 0);
  expect([v, veces]).toEqual(['ya', 3]);
  veces = 0;
  const siempre = reintentar(async () => {
    veces++;
    throw http(429);
  }, 0);
  expect(await siempre.catch((e: HttpError) => e.status)).toBe(429);
  expect(veces).toBe(6);
  veces = 0;
  const otro = reintentar(async () => {
    veces++;
    throw http(500);
  }, 0);
  expect(await otro.catch((e: HttpError) => e.status)).toBe(500);
  expect(veces).toBe(1);
});

test('deshacer un paso es escribir lo de antes, del último cambio al primero', () => {
  const paso: CambioDeCelda[] = [
    { registro: 'r1', campo: 'a', enlace: false, antes: null, despues: 'x' },
    { registro: 'r1', campo: 'a', enlace: false, antes: 'x', despues: 'y' },
  ];
  expect(alReves(paso)).toEqual([
    { registro: 'r1', campo: 'a', enlace: false, antes: 'y', despues: 'x' },
    { registro: 'r1', campo: 'a', enlace: false, antes: 'x', despues: null },
  ]);
  expect(alReves(alReves(paso))).toEqual(paso);
  // Los enlaces vuelven en otro orden: siguen siendo los mismos.
  expect(mismoValor(['b', 'a'], ['a', 'b'], true)).toBe(true);
  expect(mismoValor(['b', 'a'], ['a', 'b'], false)).toBe(false);
});

test('una copia que falla a medias dice qué tabla ha quedado', async () => {
  const campos = [
    { id: 'f', table_id: 't', name: 'Doble', kind: 'formula', formula: '{n} * 2', position: 0 },
    { id: 'n', table_id: 't', name: 'N', kind: 'number', default: 3, position: 1 },
  ] as BasesField[];
  const llamadas: string[] = [];
  const cliente = (falla: boolean): BasesClient =>
    ({
      createTable: async (_: string, name: string) => ({ id: 'T', name }),
      createField: async (_: string, c: BasesField) => {
        llamadas.push(`${c.name} ${c.formula ?? ''}`.trim());
        if (falla && c.kind === 'formula') throw http(400);
        return { ...c, id: c.name.toUpperCase() };
      },
      setFieldDefault: async (id: string, v: unknown) => void llamadas.push(`defecto ${id} ${v}`),
      reorderFields: async (_: string, x: string[]) => void llamadas.push(`orden ${x.join()}`),
      createView: async (_: string, v: { name: string; config: unknown }) =>
        void llamadas.push(`vista ${v.name} ${JSON.stringify(v.config)}`),
    }) as unknown as BasesClient;
  const origen = { id: 't', fields: campos } as BasesTable;
  const vistas = [{ name: 'V', kind: 'grid' as const, config: { fields: ['f'] } }];

  const t = await copiarEsquema(cliente(false), 'b', 'Copia', origen, vistas, new Map());
  expect(t.id).toBe('T');
  expect(llamadas).toEqual([
    'N',
    'defecto N 3',
    'Doble {N} * 2',
    'orden DOBLE,N',
    'vista V {"fields":["DOBLE"]}',
  ]);

  const mal = await copiarEsquema(cliente(true), 'b', 'Copia', origen, vistas, new Map()).catch(
    (e: unknown) => e,
  );
  expect(mal).toBeInstanceOf(CopiaAMedias);
  expect((mal as CopiaAMedias).tabla.name).toBe('Copia');
});

test('para contar se trae la vista entera, y si pasa del tope se dice', async () => {
  const pedidas: (string | undefined)[] = [];
  const cli = {
    listRecords: async (_: string, l: { cursor?: string; limit?: number }) => {
      pedidas.push(l.cursor);
      const n = Number(l.cursor ?? 0);
      return { records: [{ id: `r${n}` }], ...(n < 2 ? { next_cursor: String(n + 1) } : {}) };
    },
  } as unknown as BasesClient;
  const todo = await todosLosRegistros(cli, 't', {});
  expect(todo.registros.map((r) => r.id)).toEqual(['r0', 'r1', 'r2']);
  expect(todo.parcial).toBe(false);
  expect(pedidas).toEqual([undefined, '1', '2']);
  expect(await todosLosRegistros(cli, 't', {}, 2)).toMatchObject({ parcial: true });
});
