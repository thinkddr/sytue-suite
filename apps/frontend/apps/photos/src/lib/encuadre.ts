/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El trozo que se ve al comparar dos fotos: cuánto se amplía y hacia dónde. Va en
 * FRACCIONES del hueco y no en píxeles, que es lo que lo hace el mismo en las dos aunque
 * midan distinto. Fyne lo calcula igual (`apps/fyne/apps/photos/encuadre.go`), con los
 * mismos casos en `testdata/galeria.json`.
 */
export interface Encuadre {
  /** 1 es la foto encajada en su hueco. */
  z: number;
  x: number;
  y: number;
}

export const ENCAJADA: Encuadre = { z: 1, x: 0, y: 0 };
export const ZOOM_MAX = 8;

/** Sin que el borde de la foto entre en el hueco: como mucho, lo que sobresale. */
function acotar({ z, x, y }: Encuadre): Encuadre {
  const m = (z - 1) / 2;
  // El `+ 0` quita el cero negativo, que saldría en el estilo como «-0%».
  const en = (v: number) => Math.min(m, Math.max(-m, v)) + 0;
  return { z, x: en(x), y: en(y) };
}

export const mover = (e: Encuadre, dx: number, dy: number): Encuadre =>
  acotar({ z: e.z, x: e.x + dx, y: e.y + dy });

/** Amplía por `k` dejando quieto el punto (px, py), contado desde el centro del hueco. */
export function ampliarEn(e: Encuadre, k: number, px = 0, py = 0): Encuadre {
  const z = Math.min(ZOOM_MAX, Math.max(1, e.z * k));
  const r = z / e.z;
  return acotar({ z, x: px - (px - e.x) * r, y: py - (py - e.y) * r });
}
