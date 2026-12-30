/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mismos casos que pasa `apps/nucleo/photos/retoque`.
 * VISTO EN ROJO (2026-12-29) cada una, rompiendo a mano lo que mira, aquí y en Go.
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/retoque/testdata/retoque.json';
import {
  DE_PARTIDA,
  deDondeSale,
  dentroDe,
  desdeDonde,
  enElParche,
  mismoRetoque,
  paramsDeCopiar,
  parcheLlevado,
} from './catalogo-retoque.js';
import { centroDe, redondeado, type Punto } from './pincelada.js';
import type { Paso, TipoPaso, Trazo } from './receta.js';
import { transformacionDe } from './transformacion.js';

const con = (mandos: object) => ({ ...DE_PARTIDA, ...mandos });
const punto = (p: number[]) => p as unknown as Punto;

test('de dónde copia un trazo, y cómo llega lo copiado', () => {
  for (const { origen, p, desfase, pivote } of casos.desde) {
    expect(desdeDonde(punto(origen), punto(p))).toEqual({
      desfase: punto(desfase),
      pivote: punto(pivote),
    });
  }
  for (const { tipo, mandos, pivote, params } of casos.params) {
    const sale = paramsDeCopiar(con(mandos), tipo as TipoPaso, pivote && punto(pivote));
    expect(sale).toEqual(params as unknown as Record<string, number>);
  }
  expect(centroDe([])).toEqual([0.5, 0.5]);
  const de = { desfase: [0.2, 0.1], pivote: [0.25, 0.5] } as const;
  for (const { mandos, p, queda } of casos.sitios) {
    expect(deDondeSale(con(mandos), punto(p), de, [400, 300]).map(redondeado)).toEqual(queda);
  }
});

test('un parche se coge por él o por donde copia, y se lleva a otro sitio', () => {
  for (const { paso, d, copiando, queda } of casos.parches) {
    const sale = parcheLlevado(paso as unknown as Paso, punto(d), copiando ? 'copiar' : 'tapar');
    expect(sale).toEqual(queda as unknown as Paso);
  }
  const [trazo] = casos.parches[0]!.paso.mascara.trazos!;
  for (const { en, radio = 0, tipo = 'corregir', si } of casos.cogidos) {
    const p: Paso = {
      tipo: tipo as TipoPaso,
      params: { dx: 0.4, dy: 0 },
      mascara: { tipo: 'pincel', trazos: [{ ...trazo!, radio }] },
    };
    expect(enElParche(p, punto(en))).toBe(si);
  }
});

test('se sigue en el mismo retoque si nada de lo que hace ha cambiado', () => {
  for (const { a, b, si } of casos.mismos) {
    expect(mismoRetoque(a as unknown as Paso, b as unknown as Paso)).toBe(si);
  }
});

test('lo que pinta un trazo está todo seleccionado, o no', () => {
  const [width, height] = [100, 50];
  for (const { radio, puntos, recorte, medias, motas, todo, si } of casos.dentro) {
    // Cogida, la mitad derecha; a medias, con un agujero en medio o toda la foto.
    const data = new Uint8Array(width * height).map((_, i) => {
      const y = Math.floor(i / width);
      if ((!todo && i % width < 50) || (motas && y >= 25 && y < 27)) return 0;
      return medias ? 127 : 255;
    });
    const [x, y, ancho, alto] = recorte ?? [];
    const pasos: Paso[] = recorte
      ? [{ tipo: 'recorte', params: { x: x!, y: y!, ancho: ancho!, alto: alto! } }]
      : [];
    const tx = transformacionDe(400, 200, { version: 1, pasos });
    const trazo: Trazo = { radio, dureza: 0, puntos };
    expect(dentroDe({ width, height, data }, tx, trazo)).toBe(si);
  }
});
