/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { enTandas } from './enTandas.js';

// Lo que falla trae su porqué, en el orden de `fallidos`: Drive dice una fusión en curso
// de otra forma que un fallo, y sin el error solo sabía cuántos no salieron.
//
// VISTO EN ROJO (2026-12-14), sobre el `enTandas` anterior: «TypeError: undefined is
// not an object (evaluating 'r.errores.map')».
test('enTandas separa lo hecho de lo fallido y guarda el porqué de cada fallido', async () => {
  const r = await enTandas(
    ['a', 'b', 'c', 'd'],
    async (x) => {
      if (x === 'b' || x === 'd') throw new Error(x);
    },
    1,
  );
  expect(r.hechos).toEqual(['a', 'c']);
  expect(r.fallidos).toEqual(['b', 'd']);
  expect(r.errores.map((e) => (e as Error).message)).toEqual(['b', 'd']);
});
