// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
import { expect, test } from 'bun:test';
import { interpretarEntrada, regionDe } from './entrada';
import { numeroDeTexto, valorLiteral } from './values';

// Lo pegado puede traer miles de espacios o de cifras: leerlo no puede costar su cuadrado.
test('un texto muy largo que no es un número se descarta enseguida', () => {
  const blancos = '\t'.repeat(50_000);
  const ceros = '0'.repeat(50_000);
  const es = regionDe('es');
  const antes = performance.now();
  for (const s of [`1${blancos}x`, `(${blancos}x`, `$${blancos}\nx`, `${ceros}x`]) {
    expect(numeroDeTexto(s)).toBeUndefined();
    expect(valorLiteral(s)).toBe(s);
    interpretarEntrada(s, es, 2026);
  }
  expect(performance.now() - antes).toBeLessThan(1000);
});

test('una fecha con su hora admite varios espacios en medio, y no antes de la T', () => {
  expect(numeroDeTexto('2026-03-15   10:30')).toBe(numeroDeTexto('2026-03-15T10:30')!);
  expect(numeroDeTexto('2026-03-15 T10:30')).toBeUndefined();
});
