/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recortar una grabación: los bytes de `apps/fyne/apps/cast/testdata/webm.json`, los
 * mismos que escribe la app nativa (`grabar_test.go`).
 */
import { expect, test } from 'bun:test';
import { leerWebm, principioDe, recortar } from './webm.js';

const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/cast/testdata/webm.json', import.meta.url),
).json()) as {
  entrada: string;
  duracion: number;
  casos: { desde: number; hasta: number; principio: number; salida: string }[];
};

test('recorta por fotogramas completos y con los mismos bytes que la app nativa', () => {
  const c = leerWebm(new Uint8Array(Buffer.from(casos.entrada, 'hex')))!;
  expect(c.duracionMs).toBe(casos.duracion);
  for (const x of casos.casos) {
    expect(principioDe(c, x.desde)).toBe(x.principio);
    expect(Buffer.concat(recortar(c, x.desde, x.hasta)).toString('hex')).toBe(x.salida);
  }
});

test('lo recortado se puede volver a leer, empieza en 0 y en un fotograma completo', () => {
  const c = leerWebm(new Uint8Array(Buffer.from(casos.entrada, 'hex')))!;
  const otra = leerWebm(Buffer.concat(recortar(c, 2500, 5500)))!;
  expect(otra.duracionMs).toBe(3005);
  const primero = otra.fotogramas.find((f) => f.pista === otra.video)!;
  expect([primero.ms, primero.completo]).toEqual([0, true]);
  expect(Math.min(...otra.fotogramas.map((f) => f.ms))).toBe(0);
});

test('lo que no es un WebM no se recorta, y no rompe', () => {
  expect(leerWebm(new Uint8Array())).toBeNull();
  expect(leerWebm(new TextEncoder().encode('....ftypisom esto es un MP4'))).toBeNull();
  expect(leerWebm(new Uint8Array(64).fill(0xff))).toBeNull();
});
