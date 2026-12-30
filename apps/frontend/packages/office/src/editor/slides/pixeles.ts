/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los píxeles de una imagen de la presentación, reducida: de qué color es lo que hay detrás de un
 * texto (fondos.ts). El navegador la lee con su tiempo: la primera vez no está, y cuando está se
 * avisa a quien se haya suscrito.
 */
import type { Pixeles } from './fondos';

/** Lado mayor de la reducida: de sobra para la rejilla con la que se mira. */
const LADO = 64;
const CABEN = 64;

const leidas = new Map<string, Pixeles | null>(); // null: leyéndose, o no se ha podido
const oyentes = new Set<() => void>();

export function suscribirPixeles(f: () => void): () => void {
  oyentes.add(f);
  return () => void oyentes.delete(f);
}

async function reducir(src: string): Promise<Pixeles | null> {
  const img = new Image();
  img.src = src;
  await img.decode();
  const { naturalWidth: nw, naturalHeight: nh } = img;
  if (nw <= 0 || nh <= 0) return null;
  const s = Math.min(1, LADO / Math.max(nw, nh));
  const lienzo = document.createElement('canvas');
  lienzo.width = Math.max(1, Math.round(nw * s));
  lienzo.height = Math.max(1, Math.round(nh * s));
  const ctx = lienzo.getContext('2d', { willReadFrequently: true });
  if (!ctx) return null;
  ctx.drawImage(img, 0, 0, lienzo.width, lienzo.height);
  const { width: w, height: h } = lienzo;
  return { nw, nh, w, h, rgba: ctx.getImageData(0, 0, w, h).data };
}

/** Los de esa imagen, o `null` si aún no se han leído o no se puede. Solo mira las que van dentro
 *  de la presentación: no pide nada a la red. */
export function pixelesDe(src: string): Pixeles | null {
  const p = leidas.get(src);
  if (p !== undefined) return p;
  if (!src.startsWith('data:image/')) return null;
  if (leidas.size >= CABEN) leidas.clear();
  leidas.set(src, null);
  void reducir(src)
    .then((r) => {
      if (!r) return;
      leidas.set(src, r);
      for (const f of oyentes) f();
    })
    .catch(() => undefined); // una imagen estropeada: no se sabe qué color tiene
  return null;
}
