/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { ACOMODOS, ACOMODOS_SIN_IGUALAR, acomodar, envolvente } from './acomodar';

const hoja = { ancho: 200, alto: 100 };
const caja = (x: number, y: number, ancho: number, alto: number) => ({ x, y, ancho, alto });
const cajas = [caja(10, 10, 40, 10), caja(150, 60, 20, 30), caja(60, 20, 30, 20)];

/** Los mismos casos que `acomodar_test.go`. */
test.each([
  ['alinear-left', [caja(10, 10, 40, 10), caja(10, 60, 20, 30), caja(10, 20, 30, 20)]],
  ['alinear-hcenter', [caja(70, 10, 40, 10), caja(80, 60, 20, 30), caja(75, 20, 30, 20)]],
  ['alinear-right', [caja(130, 10, 40, 10), caja(150, 60, 20, 30), caja(140, 20, 30, 20)]],
  ['alinear-top', [caja(10, 10, 40, 10), caja(150, 10, 20, 30), caja(60, 10, 30, 20)]],
  ['alinear-vmiddle', [caja(10, 45, 40, 10), caja(150, 35, 20, 30), caja(60, 40, 30, 20)]],
  ['alinear-bottom', [caja(10, 80, 40, 10), caja(150, 60, 20, 30), caja(60, 70, 30, 20)]],
  ['igualar-ancho', [caja(10, 10, 40, 10), caja(150, 60, 40, 30), caja(60, 20, 40, 20)]],
  ['igualar-alto', [caja(10, 10, 40, 10), caja(150, 60, 20, 10), caja(60, 20, 30, 10)]],
  ['igualar-todo', [caja(10, 10, 40, 10), caja(150, 60, 40, 10), caja(60, 20, 40, 10)]],
  ['repartir-h', [caja(10, 10, 40, 10), caja(150, 60, 20, 30), caja(85, 20, 30, 20)]],
  ['repartir-v', [caja(10, 10, 40, 10), caja(150, 60, 20, 30), caja(60, 30, 30, 20)]],
  ['centrar-h', [caja(20, 10, 40, 10), caja(160, 60, 20, 30), caja(70, 20, 30, 20)]],
  ['centrar-v', [caja(10, 10, 40, 10), caja(150, 60, 20, 30), caja(60, 20, 30, 20)]],
] as const)('%s', (como, quedan) => {
  expect(acomodar(hoja, cajas, como)).toEqual([...quedan]);
});

test('al igualarla, una caja no se sale de la página', () => {
  const alBorde = [caja(0, 0, 60, 50), caja(180, 90, 20, 10)];
  expect(acomodar(hoja, alBorde, 'igualar-todo')[1]).toEqual(caja(140, 50, 60, 50));
});

test('en la página se centran juntas', () => {
  const arriba = [caja(0, 0, 60, 20), caja(70, 30, 20, 10)];
  expect(acomodar(hoja, arriba, 'centrar-v')).toEqual([caja(0, 30, 60, 20), caja(70, 60, 20, 10)]);
  expect(acomodar(hoja, [caja(0, 0, 60, 20)], 'centrar-h')).toEqual([caja(70, 0, 60, 20)]);
});

test('al repartir las que empiezan a la vez, la más estrecha va delante', () => {
  const juntas = [caja(10, 0, 40, 9), caja(10, 0, 20, 9), caja(100, 0, 20, 9)];
  expect(acomodar(hoja, juntas, 'repartir-h').map((c) => c.x)).toEqual([45, 10, 100]);
});

test('la que las abarca, y ninguna orden suelta', () => {
  expect(envolvente(cajas)).toEqual(caja(10, 10, 160, 80));
  expect(ACOMODOS.flatMap((g) => g.ops)).toHaveLength(13);
  expect(ACOMODOS_SIN_IGUALAR.flatMap((g) => g.ops)).toHaveLength(10);
});
