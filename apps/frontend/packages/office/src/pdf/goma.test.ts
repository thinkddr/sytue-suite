/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import type { Pagina } from './api';
import { MAX_PUNTOS, pasada, pocosPuntos } from './goma';

const recta = (n: number, paso: number): [number, number][] =>
  Array.from({ length: n }, (_, i) => [i * paso, 0]);

test('de un trazo van los puntos que hacen falta, y siempre el último', () => {
  expect(pocosPuntos(recta(6, 1), 2)).toEqual([
    [0, 0],
    [2, 0],
    [4, 0],
    [5, 0],
  ]);
  expect(pocosPuntos([[3, 4]], 2)).toEqual([[3, 4]]);
  const muchos = pocosPuntos(recta(9000, 1), 1);
  expect(muchos.length).toBeLessThanOrEqual(MAX_PUNTOS);
  expect(muchos.at(-1)).toEqual([8999, 0]);
});

test('la pasada va en puntos del PDF, con el radio de su grosor', () => {
  const pagina = {
    numero: 3,
    ancho: 600,
    alto: 800,
    rotacion: 0,
    caja: [0, 0, 600, 800],
  } as Pagina;
  expect(pasada(pagina, [[100, 200]], 4)).toEqual({ pagina: 2, puntos: [[100, 600]], radio: 10 });
});
