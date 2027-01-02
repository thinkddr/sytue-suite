/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las cuentas de los diálogos de tamaño: unidades, dónde queda la foto en un lienzo nuevo y cuánto
 * girar para que una línea quede recta. Las mismas que `encuadrar/medidas.go`, con los casos de su
 * `testdata/medidas.json`.
 */
import { RANGOS, type Receta } from './receta.js';
import type { Trozo } from './transformacion.js';

/** En las que se escribe una medida. */
export const UNIDADES = ['px', '%', 'mm', 'cm', 'in'] as const;
export type Unidad = (typeof UNIDADES)[number];

/** La de un dibujo que dice lo que mide de verdad. */
export const REAL = 'real';
export type UnidadDeRegla = Unidad | typeof REAL;

/** Las de una hoja de papel: con ellas cuentan los puntos por pulgada. */
export const esDeImprimir = (u: Unidad): boolean => u !== 'px' && u !== '%';

/** Los puntos por pulgada de una foto que no dice los suyos: los de imprimir bien. */
export const PPP_DE_OFICIO = 300;

type Par = readonly [number, number];

/** Píxeles por cada una; `todo`, los de lo que es el cien por cien. */
const vale = (u: Unidad, todo: number, ppp: number): number =>
  ({ px: 1, '%': todo / 100, mm: ppp / 25.4, cm: ppp / 2.54, in: ppp })[u];

export const enPixeles = (v: number, u: Unidad, todo: number, ppp: number): number =>
  v * vale(u, todo, ppp);

/** En qué se dice lo que mide de verdad un dibujo, y cuántos metros es cada una; por su número en `medida`. */
export const MEDIDAS_REALES = [
  { id: 'mm', metros: 0.001 },
  { id: 'cm', metros: 0.01 },
  { id: 'm', metros: 1 },
  { id: 'km', metros: 1000 },
  { id: 'in', metros: 0.0254 },
  { id: 'ft', metros: 0.3048 },
  { id: 'yd', metros: 0.9144 },
  { id: 'mi', metros: 1609.344 },
] as const;
/** La de uno que no dice cuál: metros. */
export const MEDIDA_DE_OFICIO = 2;

/**
 * Los píxeles que hay en una unidad de la regla de ese eje; `q` son las ayudas de la foto. Sin que diga lo
 * que mide de verdad, van en píxeles.
 */
export function pixelesDeRegla(
  u: UnidadDeRegla,
  { metros, medida = MEDIDA_DE_OFICIO }: { metros?: number; medida?: number },
  marco: Par,
  eje: 0 | 1,
  ppp: number,
): number {
  if (u !== REAL) return enPixeles(1, u, marco[eje], ppp);
  return metros ? (Math.max(...marco) * MEDIDAS_REALES[medida]!.metros) / metros : 1;
}

/** Los metros que mide el lado largo de un dibujo en el que `largo` píxeles son `n` de esas unidades. */
export const metrosDelMarco = (largo: number, n: number, medida: number, marco: Par): number =>
  (n * MEDIDAS_REALES[medida]!.metros * Math.max(...marco)) / largo;

/** Con los decimales que se escriben de cada una. */
export function enUnidad(px: number, u: Unidad, todo: number, ppp: number): number {
  const decimales = u === 'px' ? 1 : u === 'in' ? 1000 : 100;
  return Math.round((px / vale(u, todo, ppp)) * decimales) / decimales;
}

/**
 * La ventana de un lienzo que pasa a medir `a`: lo que había se queda al principio (0), en medio (1)
 * o al final (2), a lo ancho y a lo alto.
 */
export function anclada([w, h]: Par, [ancho, alto]: Par, [ax, ay]: Par): Trozo {
  const en = (hay: number, habra: number, donde: number) =>
    Math.round(((hay - habra) * donde) / 2) + 0;
  return { x: en(w, ancho, ax), y: en(h, alto, ay), w: ancho, h: alto };
}

/** Los grados que hay que girar para que una línea quede a nivel o a plomo, lo más cercano. */
export function enLinea(dx: number, dy: number): number {
  if (dx === 0 && dy === 0) return 0;
  const g = (Math.atan2(dy, dx) * 180) / Math.PI;
  return 90 * Math.floor(g / 90 + 0.5) - g;
}

/**
 * Los grados a los que hay que poner el paso de enderezar de una receta para que quede a nivel, o a
 * plomo, una línea del marco que va (dx, dy) píxeles.
 */
export function enderezadaPor(r: Receta, dx: number, dy: number): number {
  const [min, max] = RANGOS.enderezar.grados!;
  const dentro = (g: number) => Math.min(max, Math.max(min, g));
  // Lo que se hizo después de enderezar también se lo hizo a la línea.
  let [x, y] = [dx, dy];
  for (const p of r.pasos.toReversed()) {
    const q = p.params ?? {};
    if (p.tipo === 'enderezar') return dentro(q.grados! + enLinea(x, y));
    if (p.tipo === 'espejo') [x, y] = p.eje === 'h' ? [-x, y] : [x, -y];
    else if (p.tipo === 'tamanyo') [x, y] = [x / q.ancho!, y / q.alto!];
    else if (p.tipo === 'giro' && q.grados! % 180 !== 0) [x, y] = [y, -x];
  }
  return dentro(enLinea(dx, dy));
}

/**
 * Lo que mide de verdad la foto de la que `copia` es una más pequeña. La que va tumbada en el fichero
 * se guarda con sus medidas sin girar, y su copia ya está de pie. Si no se parecen en nada, lo que
 * mida la copia.
 */
export function medidasReales([w, h]: Par, copia: Par): Par {
  const parecido = (a: number, b: number) => Math.abs(Math.log(((a / b) * copia[1]) / copia[0]));
  if (!(w >= 1 && h >= 1)) return copia;
  const foto: Par = parecido(h, w) < parecido(w, h) ? [h, w] : [w, h];
  return parecido(...foto) > 0.05 ? copia : foto;
}
