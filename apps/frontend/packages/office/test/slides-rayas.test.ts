/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La brocha de Diapos y las rayas: una que no es la corriente va en su propio elemento. Los mismos
 * casos los mira `apps/fyne/editor/docus/rico/pincel_test.go`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';

if (typeof document === 'undefined') GlobalRegistrator.register();
const { conEstiloDeTexto, estiloDelTexto } = await import('../src/editor/slides/formato');

test('la raya de una caja pasa a otra, y se quita con una lisa', () => {
  const est = estiloDelTexto(
    '<p><b><s><u style="text-decoration-style: wavy;">uno</u></s></b></p>',
  )!;
  expect(est.letra).toEqual({
    'font-weight': 'bold',
    'text-decoration-line': 'underline line-through',
    u: 'text-decoration-style: wavy;',
  });
  const con = conEstiloDeTexto(
    '<p>dos <u style="text-decoration-style: dotted;">tres</u></p>',
    est,
  );
  expect(con.match(/<u style="text-decoration-style: wavy;">(dos |tres)<\/u>/g)).toHaveLength(2);
  expect(con).not.toContain('underline');
  expect(con).toContain('text-decoration-line: line-through');
  expect(conEstiloDeTexto(con, estiloDelTexto('<p>liso</p>')!)).toBe('<p>dos tres</p>');
});
