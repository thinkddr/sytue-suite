/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De un toque en la foto de las ondas a la onda, y de vuelta. Los mismos casos, en
 * `apps/fyne/apps/photos/herramientas_puras_test.go`.
 * VISTO EN ROJO (2026-12-28) quedándose con lo tocado, sin mirar lo cerca que está y buscando
 * por todo el espectro.
 */
import { expect, test } from 'bun:test';
import { ondaEn, sitioDeOnda } from './espectro.js';

const LADO = 64;
/** Un espectro de 64 de lado y 128 ondas con esos puntos: `[x, y, fuerza]`. */
const espectro = (...puntos: [number, number, number][]) => {
  const data = new Uint8ClampedArray(4 * LADO * LADO).fill(10);
  for (const [x, y, v] of puntos) data.fill(v, 4 * (y * LADO + x), 4 * (y * LADO + x) + 3);
  return { plano: { width: LADO, height: LADO, data }, ondas: 128 };
};
const en = (x: number, y: number) => [(x + 0.5) / LADO, (y + 0.5) / LADO] as const;

test('se queda con la más fuerte de las de cerca', () => {
  // Cada píxel son dos ondas, y la de cero está en el 32.
  expect(ondaEn(espectro([44, 30, 200]), en(42, 29))).toEqual([24, -4]);
  expect(ondaEn(espectro([44, 30, 200], [41, 29, 120]), en(42, 29))).toEqual([24, -4]);
  // La de más lejos es otra, y el centro, de la foto entera.
  expect(ondaEn(espectro([44, 30, 200], [32, 32, 255]), en(42, 29))).toEqual([24, -4]);
});

test('entre iguales, la de más cerca, y si no hay ninguna, donde se toca', () => {
  expect(ondaEn(espectro([44, 30, 200], [41, 29, 200]), en(42, 29))).toEqual([18, -6]);
  expect(ondaEn(espectro(), en(42, 29))).toEqual([20, -6]);
  // La esquina de lo que se mira ya está lejos.
  expect(ondaEn(espectro([48, 35, 255]), en(42, 29))).toEqual([20, -6]);
});

test('en el borde no se sale', () => {
  expect(ondaEn(espectro(), [1, 1])).toEqual([62, 62]);
  expect(ondaEn(espectro(), [0, 0])).toEqual([-64, -64]);
});

test('una onda se ve donde se tocó', () => {
  expect(sitioDeOnda(128, [24, -4])).toEqual([44 / LADO, 30 / LADO]);
});
