/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { aCsv } from './csv.js';

test('aCsv: el texto no puede ser una fórmula y un importe negativo se puede sumar', () => {
  expect(
    aCsv([
      ['concepto', 'importe'],
      ['=HYPERLINK("https://malo")', -5],
      ['-5', 2.5],
      ['dos\nlíneas, y coma', 0],
    ]),
  ).toBe(
    'concepto,importe\r\n' +
      `"'=HYPERLINK(""https://malo"")",-5\r\n` +
      "'-5,2.5\r\n" +
      '"dos\nlíneas, y coma",0\r\n',
  );
});
