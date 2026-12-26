/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import {
  alturaDe,
  arcoPor,
  bastan,
  circuloPor,
  escalaDe,
  mide,
  pulsar,
  vaPorLinea,
  vaPorPuntos,
  type Punto,
} from './porPuntos';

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

test('un ángulo y un radio por tres puntos acaban con el tercero', () => {
  expect(pulsar('angulo', L.slice(0, 2), [50, 50], 4)).toEqual({ puntos: L, fin: true });
  expect(pulsar('arco', L.slice(0, 2), [50, 50], 4)).toEqual({ puntos: L, fin: true });
  expect(pulsar('arco', L.slice(0, 1), [50, 0], 4).fin).toBe(false);
  expect(bastan('angulo', L.slice(0, 2))).toBe(false);
  expect(bastan('volumen', L.slice(0, 2))).toBe(false);
  // Un ángulo llano se mide; por tres puntos en línea no pasa ningún arco, y se espera otro.
  expect(pulsar('angulo', L.slice(0, 2), [90, 0], 4).fin).toBe(true);
  expect(pulsar('arco', L.slice(0, 2), [90, 0], 4)).toEqual({ puntos: L.slice(0, 2), fin: false });
});

test('las que se arrastran de un punto a otro también miden', () => {
  for (const h of ['medida', 'diametro', 'radio', 'circulo'] as const) {
    expect(vaPorLinea(h)).toBe(true);
    expect(vaPorPuntos(h)).toBe(false);
    expect(mide(h)).toBe(true);
  }
  for (const h of ['angulo', 'arco', 'volumen'] as const) {
    expect(vaPorLinea(h)).toBe(false);
    expect(vaPorPuntos(h)).toBe(true);
    expect(mide(h)).toBe(true);
  }
  for (const h of ['linea', 'flecha', 'llamada'] as const) {
    expect(vaPorLinea(h)).toBe(true);
    expect(mide(h)).toBe(false);
  }
  expect(['2', '2,5', '', '0', '-1', 'x', '1e999'].map(alturaDe)).toEqual([2, 2.5, 0, 0, 0, 0, 0]);
  // Casi en línea tampoco hay arco: su radio sería de kilómetros.
  const casi = (y: number) =>
    circuloPor([
      [0, 0],
      [50, y],
      [100, 0],
    ]);
  expect([casi(0.005), casi(1) === null]).toEqual([null, false]);
});

test('el arco va del primero al último pasando por el segundo', () => {
  // De (0, 0) a (100, 0) por encima, que en el SVG es con la y negativa.
  expect(
    arcoPor([
      [0, 0],
      [50, -50],
      [100, 0],
    ]),
  ).toBe('M0 0A50 50 0 0 1 100 0');
  expect(
    arcoPor([
      [0, 0],
      [50, 50],
      [100, 0],
    ]),
  ).toBe('M0 0A50 50 0 0 0 100 0');
  expect(
    arcoPor([
      [100, 0],
      [50, -50],
      [0, 0],
    ]),
  ).toBe('M100 0A50 50 0 0 0 0 0');
  // Más de media vuelta: el centro queda del lado del segundo.
  expect(
    arcoPor([
      [50, 0],
      [0, 50],
      [50, 100],
    ]),
  ).toBe('M50 0A50 50 0 0 0 50 100');
  expect(
    arcoPor([
      [50, 0],
      [0, 50],
      [90, 80],
    ]),
  ).toBe('M50 0A50 50 0 1 0 90 80');
  expect(
    circuloPor([
      [50, 0],
      [0, 50],
      [90, 80],
    ]),
  ).toEqual({
    centro: [50, 50],
    radio: 50,
    derecha: false,
  });
  expect(
    arcoPor([
      [0, 0],
      [10, 10],
      [30, 30],
    ]),
  ).toBeNull();
  expect(arcoPor(L.slice(0, 2))).toBeNull();
});
