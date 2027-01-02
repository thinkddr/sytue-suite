/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De qué punto de la foto de partida sale cada píxel del marco, que es la foto ya recortada y
 * girada. Con ella una máscara sigue tapando lo mismo aunque después se recorte, y lo que se
 * pinta en el lienzo se guarda en la foto. La misma cuenta que `render/transformacion.go`.
 */
import { MAX_LADO_DEL_MARCO, MAX_PIXELES_DEL_MARCO } from './lienzo.js';
import type { Paso, Receta } from './receta.js';

/** Una homografía 3×3, por filas. */
export type Matriz = readonly number[];

export const por = (a: Matriz, b: Matriz): Matriz =>
  Array.from({ length: 9 }, (_, i) => {
    const f = 3 * Math.floor(i / 3);
    const k = i % 3;
    return a[f]! * b[k]! + a[f + 1]! * b[3 + k]! + a[f + 2]! * b[6 + k]!;
  });

export function aplicarMatriz(m: Matriz, x: number, y: number): [number, number] {
  const w = m[6]! * x + m[7]! * y + m[8]!;
  return [(m[0]! * x + m[1]! * y + m[2]!) / w, (m[3]! * x + m[4]! * y + m[5]!) / w];
}

/** La inversa (sin normalizar: es una homografía, y la escala da igual). */
export function inversa(m: Matriz): Matriz {
  const [a, b, c, d, e, f, g, h, i] = m as [
    number,
    number,
    number,
    number,
    number,
    number,
    number,
    number,
    number,
  ];
  return [
    e * i - f * h,
    c * h - b * i,
    b * f - c * e,
    f * g - d * i,
    a * i - c * g,
    c * d - a * f,
    d * h - e * g,
    b * g - a * h,
    a * e - b * d,
  ];
}

/** El marco es la foto ya recortada y girada. */
export interface Transformacion {
  /** Del marco (píxeles) a la foto de partida (píxeles). */
  aOrigen: Matriz;
  w: number;
  h: number;
  /** El tamaño de la foto de partida, y su lado largo. */
  ow: number;
  oh: number;
  largo: number;
  /** Con cuántos píxeles de ancho se pinta el marco, y cuántos se pintan por cada uno de la foto. */
  ancho: number;
  escalaMarco: number;
}

/** Un trozo de un marco, en sus píxeles. */
export interface Trozo {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** Lo que mide un marco que tendría que medir eso: con la misma proporción, lo que quepa. */
function cabido(w: number, h: number): [number, number] {
  const k = Math.min(
    1,
    MAX_LADO_DEL_MARCO / w,
    MAX_LADO_DEL_MARCO / h,
    Math.sqrt(MAX_PIXELES_DEL_MARCO / (w * h)),
  );
  const como = (v: number) => Math.max(1, k < 1 ? Math.floor(v * k) : redondo(v));
  return [como(w), como(h)];
}

/** Dónde cae un recorte, o un lienzo, en un marco de w×h. */
export function trozoDe({ tipo, params: q = {} }: Paso, w: number, h: number): Trozo {
  const [ancho, alto] = [Math.max(1, redondo(q.ancho! * w)), Math.max(1, redondo(q.alto! * h))];
  const mide = tipo === 'lienzo' ? cabido(ancho, alto) : [ancho, alto];
  return { x: redondo(q.x! * w), y: redondo(q.y! * h), w: mide[0]!, h: mide[1]! };
}

/** Lo que mide un marco de w×h después de un paso `tamanyo`. */
export const tamanyoDe = ({ params: q = {} }: Paso, w: number, h: number): [number, number] =>
  cabido(w * q.ancho!, h * q.alto!);

/** Como Go: los medios se van lejos del cero, y un lienzo empieza en un número negativo. */
export const redondo = (v: number): number => (v < 0 ? -Math.round(-v) : Math.round(v));

export function transformacionDe(ow: number, oh: number, r: Receta): Transformacion {
  let m: Matriz = [1, 0, 0, 0, 1, 0, 0, 0, 1];
  let w = ow;
  let h = oh;
  let escala = 1;
  for (const p of r.pasos) {
    const q = p.params ?? {};
    if (p.tipo === 'recorte' || p.tipo === 'lienzo') {
      const r = trozoDe(p, w, h);
      m = por(m, [1, 0, r.x, 0, 1, r.y, 0, 0, 1]);
      ({ w, h } = r);
    } else if (p.tipo === 'tamanyo') {
      const [nw, nh] = tamanyoDe(p, w, h);
      const [kx, ky] = [w / nw, h / nh];
      m = por(m, [kx, 0, 0, 0, ky, 0, 0, 0, 1]);
      escala /= Math.sqrt(kx * ky);
      [w, h] = [nw, nh];
    } else if (p.tipo === 'giro') {
      const g = ((Math.round(q.grados!) % 360) + 360) % 360;
      if (g === 90) m = por(m, [0, 1, 0, -1, 0, h, 0, 0, 1]);
      else if (g === 180) m = por(m, [-1, 0, w, 0, -1, h, 0, 0, 1]);
      else if (g === 270) m = por(m, [0, -1, w, 1, 0, 0, 0, 0, 1]);
      if (g === 90 || g === 270) [w, h] = [h, w];
    } else if (p.tipo === 'espejo') {
      m = por(m, p.eje === 'v' ? [1, 0, 0, 0, -1, h, 0, 0, 1] : [-1, 0, w, 0, 1, 0, 0, 0, 1]);
    } else if (p.tipo === 'enderezar') {
      const rad = (q.grados! * Math.PI) / 180;
      const [sen, cos] = [Math.sin(rad), Math.cos(rad)];
      const [nw, nh] = cajaEnderezada(w, h, q.grados!);
      const [cx, cy] = [nw / 2, nh / 2];
      m = por(m, [
        cos,
        sen,
        w / 2 - cos * cx - sen * cy,
        -sen,
        cos,
        h / 2 + sen * cx - cos * cy,
        0,
        0,
        1,
      ]);
      [w, h] = [nw, nh];
    } else if (p.tipo === 'perspectiva') {
      m = por(m, perspectivaDe(w, h, q.vertical!, q.horizontal!));
    }
  }
  return { aOrigen: m, w, h, ow, oh, largo: Math.max(ow, oh), ancho: w, escalaMarco: escala };
}

/** La misma, para un marco pintado con `w` píxeles de ancho (la previa). */
export function enTamanyo(t: Transformacion, w: number): Transformacion {
  const ancho = Math.max(1, w);
  const k = t.ancho / ancho;
  return {
    ...t,
    aOrigen: por(t.aOrigen, [k, 0, 0, 0, k, 0, 0, 0, 1]),
    ancho,
    escalaMarco: t.escalaMarco / k,
  };
}

const altoDe = (t: Transformacion): number => (t.ancho * t.h) / t.w;

/** Lo que ocupa en el marco un largo como el de la foto, en partes de su ancho y de su alto. */
export const largoEnElMarco = (t: Transformacion): [number, number] => {
  const largo = t.largo * t.escalaMarco;
  return [largo / t.ancho, largo / altoDe(t)];
};

/** Un punto del marco (0..1) en la foto de partida (0..1), y al revés. */
export function aFoto(t: Transformacion, x: number, y: number): [number, number] {
  const [u, v] = aplicarMatriz(t.aOrigen, x * t.ancho, y * altoDe(t));
  return [u / t.ow, v / t.oh];
}
export function aMarco(t: Transformacion, x: number, y: number): [number, number] {
  const [u, v] = aplicarMatriz(inversa(t.aOrigen), x * t.ow, y * t.oh);
  return [u / t.ancho, v / altoDe(t)];
}

/** Un trapecio de la foto que se estira hasta llenar el marco; cabe siempre en ella. */
export function perspectivaDe(w: number, h: number, vertical: number, horizontal: number): Matriz {
  const k = 0.25;
  const arriba = Math.max(0, vertical) * k;
  const abajo = Math.max(0, -vertical) * k;
  const izquierda = Math.max(0, horizontal) * k;
  const derecha = Math.max(0, -horizontal) * k;
  const [x0, y0, x1, y1] = [arriba, izquierda, 1 - arriba, derecha];
  const [x2, y2, x3, y3] = [1 - abajo, 1 - derecha, abajo, 1 - izquierda];
  const [dx1, dy1, dx2, dy2] = [x1 - x2, y1 - y2, x3 - x2, y3 - y2];
  const [sx, sy] = [x0 - x1 + x2 - x3, y0 - y1 + y2 - y3];
  const det = dx1 * dy2 - dx2 * dy1;
  const g = (sx * dy2 - dx2 * sy) / det;
  const i = (dx1 * sy - sx * dy1) / det;
  const m = [
    x1 - x0 + g * x1,
    x3 - x0 + i * x3,
    x0,
    y1 - y0 + g * y1,
    y3 - y0 + i * y3,
    y0,
    g,
    i,
    1,
  ];
  return por(por([w, 0, 0, 0, h, 0, 0, 0, 1], m), [1 / w, 0, 0, 0, 1 / h, 0, 0, 0, 1]);
}

/**
 * Lo que queda de una foto al girarla `grados`: el mayor rectángulo de su misma proporción
 * que cabe dentro sin enseñar las esquinas vacías. La misma cuenta que `CajaEnderezada`
 * (`apps/nucleo/photos/render/receta.go`), con los mismos casos en `enderezar.json`.
 */
export function cajaEnderezada(ancho: number, alto: number, grados: number): [number, number] {
  if (grados === 0 || ancho <= 0 || alto <= 0) return [ancho, alto];
  const rad = (Math.abs(grados) * Math.PI) / 180;
  const k = Math.cos(rad) + Math.sin(rad) * Math.max(ancho / alto, alto / ancho);
  // Hacia abajo: redondear hacia arriba dejaría una esquina vacía.
  return [Math.max(1, Math.floor(ancho / k + 1e-6)), Math.max(1, Math.floor(alto / k + 1e-6))];
}
