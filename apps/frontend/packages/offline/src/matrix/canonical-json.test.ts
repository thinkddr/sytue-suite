/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { canonicalJsonStringify } from './canonical-json.js';

test('canonicalJsonStringify ordena claves recursivamente y escapa caracteres de control', () => {
  expect(canonicalJsonStringify({ b: 2, a: { d: true, c: [1, null, 'x"y\\z'] } })).toBe(
    '{"a":{"c":[1,null,"x\\"y\\\\z"],"d":true},"b":2}',
  );
  expect(canonicalJsonStringify(Number.NaN)).toBe('null');
  expect(canonicalJsonStringify('a\nb\tc\u0001')).toBe('"a\\nb\\tc\\U0001"');
  expect(() => canonicalJsonStringify(undefined)).toThrow('Cannot stringify: undefined');
});
