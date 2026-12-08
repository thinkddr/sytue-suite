/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { base64ABytes } from './base64';

test('base64ABytes lee base64 suelto y una dataURL entera, y lanza con lo que no lo es', () => {
  const bytes = Uint8Array.from([0, 1, 2, 0xfe, 0xff]);
  const b64 = btoa(String.fromCharCode(...bytes));
  expect(base64ABytes(b64)).toEqual(bytes);
  expect(base64ABytes(`data:application/x-pkcs12;base64,${b64}`)).toEqual(bytes);
  expect(base64ABytes('')).toEqual(new Uint8Array());
  expect(() => base64ABytes('no es base64 *')).toThrow();
});
