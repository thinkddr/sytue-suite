/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import type { TrashItem } from './contactsApi.js';
import { conToda } from './papeleraEntera.js';

const papelera = (n: number, pagina: number) => {
  const quedan = new Set(Array.from({ length: n }, (_, i) => `t${i}`));
  return {
    quedan,
    listar: async () => ({
      items: [...quedan].slice(0, pagina).map((id) => ({ id }) as unknown as TrashItem),
    }),
  };
};

test('vacía también lo que no cabía en la primera página', async () => {
  const p = papelera(5, 2);
  expect(await conToda(p.listar, async (id) => p.quedan.delete(id))).toEqual({
    hechos: 5,
    fallidos: 0,
  });
  expect(p.quedan.size).toBe(0);
});

test('lo que falla siempre no la deja dando vueltas, y se cuenta', async () => {
  const p = papelera(3, 10);
  const r = await conToda(p.listar, async (id) => {
    if (id === 't1') throw new Error('no');
    p.quedan.delete(id);
  });
  expect(r).toEqual({ hechos: 2, fallidos: 1 });
});
