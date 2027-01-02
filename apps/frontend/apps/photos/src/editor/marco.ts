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

/** Hasta dónde llega el marco, a lo ancho y a lo alto: la foto, o una más a cada lado. */
export type Limites = readonly [number, number];
export const DENTRO: Limites = [0, 1];
export const FUERA: Limites = [-1, 2];

const entre = (v: number, min: number, max: number) => Math.max(min, Math.min(max, v));

/**
 * El marco tras arrastrar `dx`, `dy` desde el sitio de `gesto`. El lado contrario no se
 * mueve y nada sale de los límites. Con proporción solo valen las esquinas: un lado suelto no
 * puede moverse sin romperla.
 */
export function moverMarco(
  marco: Marco,
  gesto: GestoDeMarco,
  dx: number,
  dy: number,
  proporcion: number | null,
  lienzo: Lienzo,
  [desde, hasta]: Limites = DENTRO,
): Marco {
  const { x, y, w, h } = marco;
  if (gesto === 'mover') {
    return { x: entre(x + dx, desde, hasta - w), y: entre(y + dy, desde, hasta - h), w, h };
  }
  const oeste = gesto.includes('o');
  const este = gesto.includes('e');
  const norte = gesto.startsWith('n');
  const sur = gesto.startsWith('s');
  // Cuánto cabe en cada sentido desde el lado que se queda quieto.
  const maxW = oeste ? x + w - desde : hasta - x;
  const maxH = norte ? y + h - desde : hasta - y;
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

/** El marco con un lado de `px` píxeles, sin moverse de su centro si cabe; con proporción, el otro la sigue. */
export function conLado(
  marco: Marco,
  lado: 'w' | 'h',
  px: number,
  proporcion: number | null,
  { ancho, alto }: Lienzo,
  [desde, hasta]: Limites = DENTRO,
): Marco {
  if (ancho <= 0 || alto <= 0) return marco;
  const cabe = hasta - desde;
  let w = lado === 'w' ? px / ancho : marco.w;
  let h = lado === 'h' ? px / alto : marco.h;
  if (proporcion !== null) {
    if (lado === 'w') h = px / proporcion / alto;
    else w = (px * proporcion) / ancho;
    const k = Math.min(1, cabe / w, cabe / h);
    [w, h] = [w * k, h * k];
  }
  [w, h] = [Math.min(cabe, w), Math.min(cabe, h)];
  return {
    x: entre(marco.x + (marco.w - w) / 2, desde, hasta - w),
    y: entre(marco.y + (marco.h - h) / 2, desde, hasta - h),
    w,
    h,
  };
}

/**
 * A cuánto se encoge la foto para que se vea alrededor un marco que se sale de ella: el sitio que
 * pide el lado por el que más asoma, y un cuarto más para poder tirar.
 */
export function encogida({ x, y, w, h }: Marco): number {
  const asoma = Math.max(0, -x, -y, x + w - 1, y + h - 1);
  return 1 / (1 + 2 * (asoma + 0.25));
}
