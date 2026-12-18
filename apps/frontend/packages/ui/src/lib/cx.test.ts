import { expect, test } from 'bun:test';
import { cx } from './cx.js';

test('cx combina cadenas, números, listas anidadas, mapas condicionales y señales', () => {
  const signal = {
    value: 'desde-senal',
    peek: () => 'desde-senal',
    subscribe: () => () => undefined,
  };
  expect(
    cx(
      'base',
      false,
      null,
      undefined,
      0,
      42,
      ['uno', ['dos', false]],
      { activo: true, oculto: false },
      signal,
    ),
  ).toBe('base 42 uno dos activo desde-senal');
});
