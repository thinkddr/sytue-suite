/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Contar los tonos de una foto y decir un color con números: lo mismo que en Go
 * (`apps/nucleo/photos/visores`), con sus casos.
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/visores/testdata/casos.json';
import { contar, enBarras, hastaElTono, medir } from './histograma.js';
import { enPalabras, MODELOS, valoresDe } from './valores.js';

const cerca = (x: unknown): unknown =>
  JSON.parse(
    JSON.stringify(x, (_, v: unknown) =>
      typeof v === 'number' ? Math.round(v * 1e6) / 1e6 + 0 : v,
    ),
  );

// VISTO EN ROJO (2026-12-30): sin mirar la selección, y contando lo que no se ve.
test('los tonos se cuentan y se miden como en Go', () => {
  expect(casos.cuentas).toHaveLength(5);
  for (const c of casos.cuentas) {
    const cuenta = contar(
      {
        width: c.ancho,
        height: c.pixeles.length / 4 / c.ancho,
        data: Uint8ClampedArray.from(c.pixeles),
      },
      c.coge && {
        width: c.coge.ancho,
        height: c.coge.tapa.length / c.coge.ancho,
        data: Uint8Array.from(c.coge.tapa),
      },
    );
    expect(cuenta.pixeles).toBe(c.cuantos);
    expect(cerca([0, 1, 2, 3].map((n) => medir(cuenta, n)))).toEqual(c.medidas);
    expect(cerca([0, 1, 2, 3].map((n) => hastaElTono(cuenta, n, 100)))).toEqual(c.hasta);
    expect(enBarras(cuenta.canales[1]).reduce((a, b) => a + b, 0)).toBe(c.cuantos);
  }
});

// VISTO EN ROJO (2026-12-30): con el negro sin sacar de las otras tintas.
test('un color se dice como en Go', () => {
  expect(casos.colores.length).toBeGreaterThan(5);
  for (const { color, dichos } of casos.colores) {
    expect(dichos).toHaveLength(MODELOS.length);
    const suyos = MODELOS.map((_, m) => valoresDe(m, color as [number, number, number]));
    expect(cerca(suyos)).toEqual(dichos);
  }
});

test('y se lee entero, en el idioma de quien mira', () => {
  const dicho = (m: number) => enPalabras('es', valoresDe(m, [0, 128, 255]));
  expect(MODELOS.map((_, m) => dicho(m))).toEqual([
    'R 0 · G 128 · B 255',
    'R 0 % · G 50 % · B 100 %',
    '#0080FF',
    'H 210° · S 100 % · L 50 %',
    'L 55 · a 19 · b -71',
    'C 100 % · M 50 % · Y 0 % · K 0 %',
    'L 43 %',
    'CMYK 150 %',
  ]);
});
