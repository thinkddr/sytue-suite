/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { afterEach, expect, test } from 'bun:test';
import { pideCrear } from './accion.js';

const antes = Object.getOwnPropertyDescriptor(globalThis, 'window');
afterEach(() => {
  if (antes) Object.defineProperty(globalThis, 'window', antes);
  else Reflect.deleteProperty(globalThis, 'window');
});

function abrir(url: string): { url: () => string } {
  let actual = url;
  Object.defineProperty(globalThis, 'window', {
    configurable: true,
    writable: true,
    value: {
      get location() {
        return new URL(actual);
      },
      history: {
        state: null,
        replaceState: (_s: unknown, _t: string, a: string) => {
          actual = new URL(a, actual).href;
        },
      },
    },
  });
  return { url: () => actual };
}

test('la orden se atiende UNA vez y solo se lleva su parámetro', () => {
  const v = abrir('https://x.test/contacts/acme/?action=create&book=mia#a');
  expect(pideCrear()).toBe(true);
  expect(v.url()).toBe('https://x.test/contacts/acme/?book=mia#a');
  expect(pideCrear()).toBe(false);
});

test('cualquier otra acción se deja como estaba, para quien la atienda', () => {
  const v = abrir('https://x.test/mail/?action=compose');
  expect(pideCrear()).toBe(false);
  expect(v.url()).toBe('https://x.test/mail/?action=compose');
});
