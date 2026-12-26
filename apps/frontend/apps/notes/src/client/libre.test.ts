/*
 * SPDX-License-Identifier: Apache-2.0
 * Tests del tablero libre: las notas sin colocar no se amontonan. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { PASO_CASCADA, posicionesLibres } from './libre.js';

test('las notas en el mismo punto se reparten en cascada', () => {
  const p = posicionesLibres([
    { id: 'a', x: 0, y: 0 },
    { id: 'b', x: 0, y: 0 },
    { id: 'c', x: 0, y: 0 },
  ]);
  expect([...p.values()]).toEqual([
    { x: 0, y: 0 },
    { x: PASO_CASCADA, y: PASO_CASCADA },
    { x: 2 * PASO_CASCADA, y: 2 * PASO_CASCADA },
  ]);
});

test('una nota colocada no se mueve y la cascada salta los sitios ocupados', () => {
  const p = posicionesLibres([
    { id: 'puesta', x: PASO_CASCADA, y: PASO_CASCADA },
    { id: 'a', x: 0, y: 0 },
    { id: 'b', x: 0, y: 0 },
    { id: 'lejos', x: 300, y: 120 },
  ]);
  expect(p.get('puesta')).toEqual({ x: PASO_CASCADA, y: PASO_CASCADA });
  expect(p.get('a')).toEqual({ x: 0, y: 0 });
  expect(p.get('b')).toEqual({ x: 2 * PASO_CASCADA, y: 2 * PASO_CASCADA });
  expect(p.get('lejos')).toEqual({ x: 300, y: 120 });
});

test('una posición negativa se acota a cero, como al pintar', () => {
  expect(posicionesLibres([{ id: 'a', x: -40, y: -8 }]).get('a')).toEqual({ x: 0, y: 0 });
});
