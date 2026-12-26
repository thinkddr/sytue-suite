/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { anadirMarcas, marcasDe, type ZonaEncontrada } from './censurarBusqueda';

const encontradas: ZonaEncontrada[] = [
  { pagina: 0, texto: 'Ana Ruiz', zonas: [[1, 2, 3, 4]] },
  // A caballo entre dos renglones: dos rectángulos, una aparición.
  {
    pagina: 2,
    texto: 'Ana Ruiz',
    zonas: [
      [5, 6, 7, 8],
      [1, 1, 2, 2],
    ],
  },
  { pagina: 2, texto: 'ana', zonas: [[9, 9, 10, 10]] },
];

test('se marca todo lo encontrado menos lo descartado', () => {
  expect(marcasDe(encontradas, new Set())).toHaveLength(4);
  expect(marcasDe(encontradas, new Set([1]))).toEqual([
    { pagina: 0, rect: [1, 2, 3, 4] },
    { pagina: 2, rect: [9, 9, 10, 10] },
  ]);
});

test('buscar otra vez no repite marcas, y las dibujadas a mano se quedan', () => {
  const aMano = [{ pagina: 1, rect: [0, 0, 5, 5] as [number, number, number, number] }];
  const una = anadirMarcas(aMano, marcasDe(encontradas, new Set()));
  expect(una).toHaveLength(5);
  expect(una[0]).toEqual(aMano[0]!);
  expect(anadirMarcas(una, marcasDe(encontradas, new Set([0])))).toEqual(una);
});
