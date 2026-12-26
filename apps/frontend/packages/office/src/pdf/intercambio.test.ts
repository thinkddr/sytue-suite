/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { comentariosTraidos, cuerpoDeIntercambio } from './intercambio';

test('un FDF viaja en base64 y un XFDF como texto', async () => {
  const enBase64 = () => Promise.resolve('data:;base64,JUZERi0xLjI=');
  expect(await cuerpoDeIntercambio(new Blob(['basura %FDF-1.2']), enBase64)).toEqual({
    fdf: 'data:;base64,JUZERi0xLjI=',
  });
  expect(await cuerpoDeIntercambio(new Blob(['<xfdf>ñ</xfdf>']), enBase64)).toEqual({
    xfdf: '<xfdf>ñ</xfdf>',
  });
});

test('el resumen llega en JSON o como objeto, y lo que no lo es se descarta', () => {
  const bien = { nuevos: 2, actualizados: 1, iguales: 0, omitidos: 3 };
  expect(comentariosTraidos(JSON.stringify(bien))).toEqual(bien);
  expect(comentariosTraidos({ ...bien, otra: 'x' })).toEqual(bien);
  for (const mal of [null, undefined, '', '{', '[]', '{"nuevos":1}', { ...bien, nuevos: -1 }]) {
    expect(comentariosTraidos(mal)).toBeUndefined();
  }
});
