/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { bastan, escalaDe, mide, pulsar, vaPorPuntos, type Punto } from './porPuntos';

const L: Punto[] = [
  [0, 0],
  [50, 0],
  [50, 50],
];

test('cada pulsación añade un punto, y repetir el último termina', () => {
  expect(pulsar('polilinea', [], [1, 2], 4)).toEqual({ puntos: [[1, 2]], fin: false });
  expect(pulsar('polilinea', L.slice(0, 2), [51, 1], 4)).toEqual({
    puntos: L.slice(0, 2),
    fin: true,
  });
  // El doble clic en el primer punto no termina nada: aún no hay qué dibujar.
  expect(pulsar('polilinea', [[1, 2]], [1, 2], 4)).toEqual({ puntos: [[1, 2]], fin: false });
  expect(pulsar('area', L.slice(0, 2), [50, 0], 4).fin).toBe(false);
});

test('una figura cerrada también termina al volver al primero', () => {
  expect(pulsar('poligono', L, [5, 5], 4)).toEqual({ puntos: L, fin: true });
  expect(pulsar('poligono', L.slice(0, 2), [5, 5], 4).puntos).toHaveLength(3);
  expect(pulsar('perimetro', L, [5, 5], 4).puntos).toHaveLength(4);
});

test('qué herramientas van por puntos y cuáles miden', () => {
  expect(['linea', 'nube', 'area', 'medida'].map((h) => vaPorPuntos(h as 'nube'))).toEqual([
    false,
    true,
    true,
    false,
  ]);
  expect(['medida', 'perimetro', 'area', 'nube'].map((h) => mide(h as 'nube'))).toEqual([
    true,
    true,
    true,
    false,
  ]);
  expect(bastan('nube', L.slice(0, 2))).toBe(false);
  expect(['100', '0,5', '', '-3', 'x'].map(escalaDe)).toEqual([100, 0.5, 1, 1, 1]);
});
