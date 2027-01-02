/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los pasos que cambian lo que mide la foto: `tamanyo`, con todo lo que lleva encima, y `lienzo`,
 * que le pone sitio alrededor o se lo quita. Lo que admite cada uno, idéntico a `model/lienzo.go`.
 */
import { limites, type Limites } from './compuestas.js';

/** Los métodos de cambiar de tamaño, en el orden de su parámetro `modo`. */
export const REMUESTREOS = [
  'vecino',
  'bilineal',
  'bicubico',
  'lanczos',
  'lanczosredondo',
  'xbr',
  'epx',
] as const;
/** El de siempre: el que mejor queda en una foto. */
export const LANCZOS = 3;
/** Desde este son los de agrandar un dibujo hecho a píxeles: justo al doble, al triple o a cuatro. */
export const DE_DIBUJO = 5;

/** Lo que puede medir el marco: el lado, y todos los píxeles. */
export const MAX_LADO_DEL_MARCO = 16_384;
export const MAX_PIXELES_DEL_MARCO = 40_000_000;

/** ¿Puede medir eso una foto? */
export const cabeEnUnMarco = (w: number, h: number): boolean =>
  Math.max(w, h) <= MAX_LADO_DEL_MARCO && w * h <= MAX_PIXELES_DEL_MARCO;

export const RANGOS_DE_LIENZO = limites({
  tamanyo: { ancho: [0.00005, 20_000], alto: [0.00005, 20_000], modo: [0, REMUESTREOS.length - 1] },
  lienzo: { x: [-40, 40], y: [-40, 40], ancho: [0, 80], alto: [0, 80] },
});

/** Los puntos por pulgada a los que se imprime, y el color de lo que se añade: sin él, nada. */
export const DE_LIENZO_MAS: Partial<Record<string, Limites>> = {
  tamanyo: { ppp: [1, 9600] },
  lienzo: { r: [0, 1], g: [0, 1], b: [0, 1] },
};

export function validaLienzo(tipo: string, q: Readonly<Record<string, number>>): string | null {
  if (tipo === 'tamanyo') {
    if (q.modo! >= DE_DIBUJO && (q.ancho !== q.alto || ![2, 3, 4].includes(q.ancho!))) {
      return 'un dibujo se agranda al doble, al triple o a cuatro veces';
    }
  } else if (tipo === 'lienzo') {
    if (q.ancho! <= 0 || q.alto! <= 0) return 'el lienzo no puede tener lado cero';
    const colores = ['r', 'g', 'b'].filter((c) => q[c] !== undefined).length;
    if (colores !== 0 && colores !== 3) return 'el color de un lienzo son sus tres partes';
  }
  return null;
}
