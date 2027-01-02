/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las guías que ayudan a componer dentro del marco del recorte. Las mismas que
 * `encuadrar/guias.go`, con los casos de su `testdata/guias.json`.
 */
import type { Punto } from './pincelada.js';

/** En el orden en que pasan con la tecla O. */
export const GUIAS = [
  'tercios',
  'aurea',
  'espiral',
  'diagonales',
  'cuadricula',
  'ninguna',
] as const;
export type Guia = (typeof GUIAS)[number];

const AUREO = 1.618033988749895;
const ARCOS = 8;
const TRAMOS = 24;
/** Las de la cuadrícula en el lado largo. */
const CASILLAS = 8;

const cruzadas = (x: readonly number[], y: readonly number[] = x): Punto[][] => [
  ...x.map((v): Punto[] => [
    [v, 0],
    [v, 1],
  ]),
  ...y.map((v): Punto[] => [
    [0, v],
    [1, v],
  ]),
];

/** Las líneas de una en un marco de w×h, cada una con sus puntos en partes de él. */
export function lineasDeGuia(guia: Guia, w: number, h: number): Punto[][] {
  switch (guia) {
    case 'tercios':
      return cruzadas([1 / 3, 2 / 3]);
    case 'aurea':
      return cruzadas([2 - AUREO, AUREO - 1]);
    case 'cuadricula': {
      const casilla = Math.max(w, h) / CASILLAS;
      const desdeElCentro = (lado: number) =>
        Array.from(
          { length: 2 * CASILLAS + 1 },
          (_, i) => 0.5 + ((i - CASILLAS) * casilla) / lado,
        ).filter((v) => v > 1e-6 && v < 1 - 1e-6);
      return cruzadas(desdeElCentro(w), desdeElCentro(h));
    }
    case 'diagonales': {
      // De esquina a esquina, y las que parten cada una por la mitad.
      const [x, y] = [Math.min(w, h) / w, Math.min(w, h) / h];
      const lineas: [Punto, Punto][] = [
        [
          [0, 0],
          [1, 1],
        ],
        [
          [1, 0],
          [0, 1],
        ],
        [
          [0, 0],
          [x, y],
        ],
        [
          [1, 0],
          [1 - x, y],
        ],
        [
          [0, 1],
          [x, 1 - y],
        ],
        [
          [1, 1],
          [1 - x, 1 - y],
        ],
      ];
      return lineas;
    }
    case 'espiral':
      return [espiral()];
    case 'ninguna':
      return [];
  }
}

/**
 * La de un rectángulo áureo, estirada al marco: un cuarto de vuelta en el cuadrado que cabe a la
 * izquierda, otro en el que cabe arriba de lo que queda, y así, a la derecha y abajo.
 */
function espiral(): Punto[] {
  let [x0, y0, x1, y1] = [0, 0, AUREO, 1];
  const camino: Punto[] = [[0, 1]];
  for (let arco = 0; arco < ARCOS; arco += 1) {
    const lado = arco % 4;
    const r = lado % 2 === 0 ? y1 - y0 : x1 - x0;
    const cx = lado === 0 ? x0 + r : lado === 1 ? x0 : lado === 2 ? x1 - r : x1;
    const cy = lado === 0 ? y1 : lado === 1 ? y0 + r : lado === 2 ? y0 : y1 - r;
    if (lado === 0) x0 += r;
    else if (lado === 1) y0 += r;
    else if (lado === 2) x1 -= r;
    else y1 -= r;
    for (let i = 1; i <= TRAMOS; i += 1) {
      const a = ((lado + 2 + i / TRAMOS) * Math.PI) / 2;
      camino.push([(cx + r * Math.cos(a)) / AUREO, cy + r * Math.sin(a)]);
    }
  }
  return camino;
}
