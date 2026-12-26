/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { bytesABase64 } from '../lib/base64';
import { cargaDeTinta, componerTintas, leerTintas, tintasEn, type PaginaEnTintas } from './tintas';

const inflado = async (b: Uint8Array<ArrayBuffer>) =>
  bytesABase64(
    new Uint8Array(
      await new Response(
        new Blob([b]).stream().pipeThrough(new CompressionStream('deflate')),
      ).arrayBuffer(),
    ),
  );

// La misma hoja, y los mismos colores, que TestComponerTintasComoLaWeb (pdftintas_test.go).
const LADO = 9;
const papel = Uint8Array.from({ length: 3 * LADO ** 4 }, (_, i) => (i * 7919) % 256);
const pasos = Uint8Array.from({ length: 3 * 17 }, (_, i) => 255 - 5 * i);
const PLANCHAS = [
  [0, 255, 0, 100, 13, 13],
  [0, 255, 0, 20, 200, 200],
  [0, 255, 0, 77, 31, 31],
  [0, 255, 255, 5, 128, 128],
  [0, 0, 0, 0, 90, 255],
];
const COLORES = '0,239,222 32,15,254 104,87,70 169,152,135 77,64,52 7,4,2';

async function hoja(): Promise<PaginaEnTintas> {
  return leerTintas({
    ancho: 3,
    alto: 2,
    lado: LADO,
    papel: bytesABase64(papel),
    tope: 330,
    tintas: await Promise.all(
      PLANCHAS.map(async (puntos, k) => ({
        nombre: `t${k}`,
        directa: k > 3,
        pasos: bytesABase64(pasos),
        plano: await inflado(Uint8Array.from(puntos)),
      })),
    ),
  });
}

const colores = (px: Uint8ClampedArray) =>
  Array.from({ length: px.length / 4 }, (_, q) => [...px.subarray(4 * q, 4 * q + 3)].join());

test('las planchas se juntan como en el motor', async () => {
  const p = await hoja();
  const px = componerTintas(p, { quitadas: new Set() });
  expect(colores(px).join(' ')).toBe(COLORES);
  expect(px[3]).toBe(255);
  // Sin la directa, el punto que solo se distingue por ella es igual que el de al lado.
  const sin = colores(componerTintas(p, { quitadas: new Set([4]) }));
  expect(sin[4]).toBe(sin[5]!);
  expect(sin[4]).not.toBe(colores(px)[4]!);
});

test('lo que se pasa de tinta se marca, contando solo las que se ven', async () => {
  const p = await hoja();
  const marcados = (quitadas: number[], tope: number) =>
    colores(componerTintas(p, { quitadas: new Set(quitadas), tope, marca: [1, 2, 3] })).flatMap(
      (c, q) => (c === '1,2,3' ? [q] : []),
    );
  // 400, 100, 79, 181 y 246.
  expect(marcados([], 330)).toEqual([1]);
  expect(marcados([], 400)).toEqual([]);
  expect(marcados([], 100)).toEqual([1, 4, 5]);
  expect(marcados([4], 180)).toEqual([1]);
  expect(marcados([0, 1], 199)).toEqual([1]);
  expect(marcados([0, 1], 200)).toEqual([]);
});

test('cuánta tinta hay en un punto', async () => {
  const p = await hoja();
  expect(tintasEn(p, 1.9, 0)).toEqual([100, 100, 100, 100, 0].map((v, k) => (k < 4 && v) || 0));
  expect(tintasEn(p, 0, 1.5)!.map(Math.round)).toEqual([39, 8, 30, 2, 0]);
  for (const [x, y] of [
    [-0.1, 0],
    [3, 0],
    [0, 2],
    [NaN, 0],
  ] as const)
    expect(tintasEn(p, x, y)).toBeUndefined();
});

test('una plancha que no llega no se da por buena', async () => {
  const plano = await inflado(Uint8Array.from([1, 2, 3]));
  const t = { ancho: 2, alto: 2, lado: LADO, papel: '', tope: 330 };
  const tintas = [{ nombre: 'Cyan', directa: false, pasos: '', plano }];
  await expect(leerTintas({ ...t, tintas })).rejects.toThrow();
});

test('lo más cargado de una página, y cuánta se pasa', async () => {
  const p = await hoja();
  const de = (quitadas: number[], tope: number) => {
    const { maxima, pasa } = cargaDeTinta(p, new Set(quitadas), tope);
    return [Math.round(maxima), Math.round(pasa)];
  };
  // 0, 400, 100, 79, 181 y 246, como arriba.
  expect(de([], 330)).toEqual([400, 17]);
  expect(de([], 400)).toEqual([400, 0]);
  expect(de([], 100)).toEqual([400, 50]);
  expect(de([0, 1, 2, 3], 50)).toEqual([100, 17]);
  expect(de([0, 1, 2, 3, 4], 1)).toEqual([0, 0]);
});
