/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Mover y redimensionar el marco del recorte: el mismo gesto con el puntero y con las
 * flechas. El marco va en FRACCIONES del lienzo, como en `proporcion.ts`.
 *
 * Fyne aplica la MISMA regla en `apps/fyne/apps/photos/marco.go`, con los mismos casos en
 * `testdata/marco-recorte.json`.
 */
import type { Lienzo, Marco } from './proporcion.js';

export const LADOS = ['n', 'e', 's', 'o'] as const;
export const ESQUINAS = ['no', 'ne', 'se', 'so'] as const;
/** De dónde se tira: el marco entero, un lado o una esquina (o = oeste, la izquierda). */
export type GestoDeMarco = 'mover' | (typeof LADOS)[number] | (typeof ESQUINAS)[number];

/** El lado más corto al que se puede dejar el marco: por debajo ya no se agarra. */
const MINIMO = 0.05;

const entre = (v: number, min: number, max: number) => Math.max(min, Math.min(max, v));

/**
 * El marco tras arrastrar `dx`, `dy` desde el sitio de `gesto`. El lado contrario no se
 * mueve y nada sale del lienzo. Con proporción solo valen las esquinas: un lado suelto no
 * puede moverse sin romperla.
 */
export function moverMarco(
  marco: Marco,
  gesto: GestoDeMarco,
  dx: number,
  dy: number,
  proporcion: number | null,
  lienzo: Lienzo,
): Marco {
  const { x, y, w, h } = marco;
  if (gesto === 'mover') {
    return { x: entre(x + dx, 0, 1 - w), y: entre(y + dy, 0, 1 - h), w, h };
  }
  const oeste = gesto.includes('o');
  const este = gesto.includes('e');
  const norte = gesto.startsWith('n');
  const sur = gesto.startsWith('s');
  // Cuánto cabe en cada sentido desde el lado que se queda quieto.
  const maxW = oeste ? x + w : 1 - x;
  const maxH = norte ? y + h : 1 - y;
  const dw = oeste ? -dx : este ? dx : 0;
  const dh = norte ? -dy : sur ? dy : 0;
  let nw = w;
  let nh = h;
  if (proporcion !== null) {
    if (gesto.length !== 2 || lienzo.ancho <= 0 || lienzo.alto <= 0) return marco;
    // Un marco de proporción p mide, en fracciones, w = r·h: el lienzo no es cuadrado.
    const r = (proporcion * lienzo.alto) / lienzo.ancho;
    const crece = Math.abs(dw) >= Math.abs(dh * r) ? dw : dh * r;
    nw = entre(w + crece, Math.max(MINIMO, MINIMO * r), Math.min(maxW, maxH * r));
    nh = nw / r;
  } else {
    if (dw !== 0) nw = entre(w + dw, MINIMO, maxW);
    if (dh !== 0) nh = entre(h + dh, MINIMO, maxH);
  }
  return { x: oeste ? x + w - nw : x, y: norte ? y + h - nh : y, w: nw, h: nh };
}
