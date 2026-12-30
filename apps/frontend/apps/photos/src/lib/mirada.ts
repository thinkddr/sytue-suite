/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Desde dónde se mira la foto en la mesa del editor: cuánto se amplía, hacia dónde y girada cuánto. No
 * cambia la foto. Fyne lo calcula igual (`apps/fyne/apps/photos/mirada.go`), con los mismos casos en
 * `testdata/mirada.json`.
 *
 * Los puntos de la mesa van en píxeles de la pantalla desde el centro de la foto encajada, y los de la
 * foto, en partes de su marco.
 */
import type { Punto } from '../editor/pincelada.js';

export interface Mirada {
  /** 1 es la foto encajada en su hueco. */
  z: number;
  /** Lo corrido que está su centro, en partes de lo que mide encajada. */
  x: number;
  y: number;
  /** En grados, a favor del reloj. */
  giro: number;
}

export interface Hueco {
  /** Lo que mide la foto encajada, en píxeles de la pantalla. */
  ancho: number;
  alto: number;
  /** El sitio que hay para ella. */
  sitio: readonly [number, number];
  /** Los píxeles de la pantalla que ocupa entonces uno de la foto. */
  escala: number;
}

export const DE_ENTRADA: Mirada = { z: 1, x: 0, y: 0, giro: 0 };

/** Lo que gira cada vez, y lo más que se ve un píxel de la foto. */
export const GIRO_DE_CADA_VEZ = 15;
const PIXEL_MAX = 32;
/** Más grande no lo dibuja bien ningún navegador. */
const LADO_MAX = 131_072;
const MINIMO = 0.1;
/** Lo que ocupa de la mesa el trozo al que se acerca. */
const HOLGURA = 0.9;

const girado = ([x, y]: Punto, grados: number): Punto => {
  const a = (grados * Math.PI) / 180;
  const [c, s] = [Math.cos(a), Math.sin(a)];
  return [x * c - y * s, x * s + y * c];
};
const entre = (v: number, min: number, max: number) => Math.min(max, Math.max(min, v));
/** De -180 a 180. */
const mediaVuelta = (g: number): number => {
  const r = g - 360 * Math.round(g / 360);
  return r === -180 ? 180 : r + 0;
};

/** Lo que ocupa a lo ancho y a lo alto un rectángulo girado. */
const ocupa = (w: number, h: number, giro: number): Punto => {
  const a = (giro * Math.PI) / 180;
  const [c, s] = [Math.abs(Math.cos(a)), Math.abs(Math.sin(a))];
  return [w * c + h * s, w * s + h * c];
};

export const topes = (h: Hueco): readonly [number, number] => [
  MINIMO,
  Math.max(1, Math.min(PIXEL_MAX / h.escala, LADO_MAX / Math.max(h.ancho, h.alto))),
];

/**
 * Sin perder la foto de vista: la que cabe se queda en el centro, y la que no se corre hasta que una de
 * sus esquinas llega al centro de la mesa.
 */
function acotada({ z, x, y, giro }: Mirada, h: Hueco): Mirada {
  const [w, a] = ocupa(h.ancho * z, h.alto * z, giro);
  const tope = (mide: number, hay: number) => Math.max(0, Math.min(mide / 2, mide - hay));
  const [mx, my] = [tope(w, h.sitio[0]) / h.ancho, tope(a, h.sitio[1]) / h.alto];
  // El `+ 0` quita el cero negativo, que saldría en el estilo como «-0%».
  return { z, x: entre(x, -mx, mx) + 0, y: entre(y, -my, my) + 0, giro };
}

const con = (h: Hueco, z: number, giro: number, [x, y]: Punto): Mirada =>
  acotada({ z, giro, x: x / h.ancho, y: y / h.alto }, h);
const centro = (v: Mirada, h: Hueco): Punto => [v.x * h.ancho, v.y * h.alto];

/** De la foto a la mesa. */
export const aMesa = (v: Mirada, h: Hueco, [x, y]: Punto): Punto => {
  const c = centro(v, h);
  const p = girado([(x - 0.5) * h.ancho * v.z, (y - 0.5) * h.alto * v.z], v.giro);
  return [c[0] + p[0], c[1] + p[1]];
};
/** Y de la mesa a la foto. */
export const deMesa = (v: Mirada, h: Hueco, [x, y]: Punto): Punto => {
  const c = centro(v, h);
  const p = girado([x - c[0], y - c[1]], -v.giro);
  return [0.5 + p[0] / (h.ancho * v.z), 0.5 + p[1] / (h.alto * v.z)];
};

/** Corrida esos píxeles. */
export const corrida = (v: Mirada, h: Hueco, dx: number, dy: number): Mirada => {
  const [x, y] = centro(v, h);
  return con(h, v.z, v.giro, [x + dx, y + dy]);
};

/** A ese aumento, sin que se mueva lo que hay en ese punto de la mesa. */
export function ampliada(v: Mirada, h: Hueco, z: number, [px, py]: Punto = [0, 0]): Mirada {
  const nueva = entre(z, ...topes(h));
  const [r, [x, y]] = [nueva / v.z, centro(v, h)];
  return con(h, nueva, v.giro, [px - (px - x) * r, py - (py - y) * r]);
}

/** Girada hasta ahí, sin que se mueva lo que hay en ese punto de la mesa. */
export function girada(v: Mirada, h: Hueco, giro: number, [px, py]: Punto = [0, 0]): Mirada {
  const nuevo = mediaVuelta(giro);
  const [x, y] = centro(v, h);
  const c = girado([x - px, y - py], nuevo - v.giro);
  return con(h, v.z, nuevo, [px + c[0], py + c[1]]);
}

/** Con ese punto de la foto en el centro de la mesa. */
export function mirandoA(h: Hueco, [x, y]: Punto, z: number, giro: number): Mirada {
  const nueva = entre(z, ...topes(h));
  const c = girado([(0.5 - x) * h.ancho * nueva, (0.5 - y) * h.alto * nueva], giro);
  return con(h, nueva, giro, c);
}

/** La foto entera, con ese giro. */
export const entera = (h: Hueco, giro: number): Mirada => {
  const [w, a] = ocupa(h.ancho, h.alto, giro);
  return { z: Math.min(1, h.sitio[0] / w, h.sitio[1] / a), x: 0, y: 0, giro };
};

/** Lo más cerca que cabe un trozo de la foto, `[x0, y0, x1, y1]`. */
export function acercadaA(
  h: Hueco,
  [x0, y0, x1, y1]: readonly [number, number, number, number],
  giro: number,
): Mirada {
  const [w, a] = ocupa((x1 - x0) * h.ancho, (y1 - y0) * h.alto, giro);
  const z = HOLGURA * Math.min(h.sitio[0] / Math.max(w, 1e-6), h.sitio[1] / Math.max(a, 1e-6));
  return mirandoA(h, [(x0 + x1) / 2, (y0 + y1) / 2], z, giro);
}

/** Las cuatro esquinas de lo que se ve, en la foto. */
export const loQueSeVe = (v: Mirada, h: Hueco): readonly Punto[] => {
  const [x, y] = [h.sitio[0] / 2, h.sitio[1] / 2];
  return (
    [
      [-x, -y],
      [x, -y],
      [x, y],
      [-x, y],
    ] as const
  ).map((p) => deMesa(v, h, p));
};

/**
 * El tanto por ciento es de los píxeles de la foto: a 100, cada uno es uno de la pantalla, que tiene
 * `densidad` en cada uno de los suyos.
 */
export const porCiento = (z: number, h: Hueco, densidad: number): number =>
  100 * h.escala * z * densidad;
export const deCiento = (p: number, h: Hueco, densidad: number): number =>
  p / (100 * h.escala * densidad);
