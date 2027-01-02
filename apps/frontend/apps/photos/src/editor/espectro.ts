/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Elegir una onda en la foto de las que hay (`photos.espectro`). La de cero está en el centro,
 * y cada una sale dos veces, a los dos lados de él.
 */
import type { Espectro } from './nucleo.js';
import { redondeado, type Punto } from './pincelada.js';

/** Lo que se busca alrededor de donde se toca: con el dedo no se acierta con un punto de uno. */
const CERCA = 6;

/** La onda más fuerte de alrededor de un sitio (de 0 a 1), en ciclos por lado largo. */
export function ondaEn({ plano, ondas }: Espectro, [x, y]: Punto): Punto {
  const { width: n, data } = plano;
  const entre = (v: number) => Math.min(n - 1, Math.max(0, v));
  const [cx, cy] = [entre(Math.floor(x * n)), entre(Math.floor(y * n))];
  let mejor = [cx, cy];
  let suya = -1;
  for (let j = entre(cy - CERCA); j <= entre(cy + CERCA); j += 1) {
    for (let i = entre(cx - CERCA); i <= entre(cx + CERCA); i += 1) {
      const lejos = Math.hypot(i - cx, j - cy);
      // A igual fuerza, la de más cerca.
      const v = data[4 * (j * n + i)]! - lejos;
      if (lejos <= CERCA && v > suya) [suya, mejor] = [v, [i, j]];
    }
  }
  return mejor.map((v) => redondeado(((v - n / 2) / n) * ondas)) as unknown as Punto;
}

/** Dónde se ve una onda, de 0 a 1. */
export const sitioDeOnda = (ondas: number, [u, v]: Punto): Punto => [
  u / ondas + 0.5,
  v / ondas + 0.5,
];
