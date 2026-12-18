/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { cx } from './cx.js';

test('cx combina cadenas, números, listas anidadas y mapas condicionales', () => {
  expect(cx('a', false, null, undefined, '', 'b')).toBe('a b');
  expect(cx(['px-2', ['py-1', false && 'hidden']], { 'bg-primary': true, 'text-red': 0 })).toBe(
    'px-2 py-1 bg-primary',
  );
  expect(cx(0, 1, 'ok')).toBe('1 ok');
  expect(cx()).toBe('');
});
