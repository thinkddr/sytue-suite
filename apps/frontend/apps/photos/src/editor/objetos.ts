/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La forma de cada capa que pone algo encima de la foto, para medirla y para pegarse a ella. La misma
 * cuenta que `apps/nucleo/photos/ayudas/objetos.go`, con sus casos.
 */
import { limpio, type Rect } from './cuadriculas.js';
import { entrePuntos, ladosDe, masCercano } from './medir.js';
import { ASAS, cajaDeImagen, dondeAsa } from './marcoDeImagen.js';
import type { Punto } from './pincelada.js';
import type { Paso } from './receta.js';

export interface Objeto {
  caja: Rect;
  borde: readonly Punto[];
  /** Esquinas, mitades de lado y centro. */
  claves: readonly Punto[];
  abierto: boolean;
}

/** Lo que mide un texto, o la imagen de otra foto, en píxeles; nada, si no se sabe. */
export type Mide = (p: Paso) => Punto | undefined;

const juntas = (a: Rect, b: Rect): Rect => [
  Math.min(a[0], b[0]),
  Math.min(a[1], b[1]),
  Math.max(a[2], b[2]),
  Math.max(a[3], b[3]),
];

/** La caja de unos puntos. */
export const rodea = (puntos: readonly Punto[]): Rect =>
  puntos.reduce<Rect>(
    (c, [x, y]) => juntas(c, [x, y, x, y]),
    [Infinity, Infinity, -Infinity, -Infinity],
  );

const mitad = (a: Punto, b: Punto): Punto => [(a[0] + b[0]) / 2, (a[1] + b[1]) / 2];

const conCaja = (borde: readonly Punto[], claves: readonly Punto[], abierto = false): Objeto => ({
  caja: rodea(borde),
  borde,
  claves,
  abierto,
});

/** El de cuatro esquinas: `en` da un punto suyo, de -1 a 1 en cada lado. */
function deEsquinas(en: (u: number, v: number) => Punto): Objeto {
  const borde = [en(-1, -1), en(1, -1), en(1, 1), en(-1, 1)];
  return conCaja(borde, [...borde, en(0, -1), en(1, 0), en(0, 1), en(-1, 0), en(0, 0)]);
}

/** El de un rectángulo sin girar. */
export const deRect = ([x0, y0, x1, y1]: Rect): Objeto =>
  deEsquinas((u, v) => [x0 + ((u + 1) / 2) * (x1 - x0), y0 + ((v + 1) / 2) * (y1 - y0)]);

/** Los lados del contorno de una elipse: su área se queda a dos diezmilésimas de la suya. */
const LADOS_DE_ELIPSE = 180;

function elipse([x, y]: Punto, rx: number, ry: number): Objeto {
  const borde = Array.from({ length: LADOS_DE_ELIPSE }, (_, i): Punto => {
    const a = (i * 2 * Math.PI) / LADOS_DE_ELIPSE;
    return [x + rx * limpio(Math.cos(a)), y + ry * limpio(Math.sin(a))];
  });
  return conCaja(borde, [
    [x, y - ry],
    [x + rx, y],
    [x, y + ry],
    [x - rx, y],
    [x, y],
  ]);
}

/** ¿Cae un punto dentro? En uno abierto, a menos de `alcance` de su línea. */
export function contiene({ borde, abierto }: Objeto, p: Punto, alcance: number): boolean {
  const lados = ladosDe(borde, abierto);
  if (abierto) return lados.some((l) => entrePuntos(p, masCercano(p, l)).largo <= alcance);
  return (
    lados.filter(
      ([a, b]) =>
        a[1] > p[1] !== b[1] > p[1] &&
        p[0] < a[0] + ((p[1] - a[1]) * (b[0] - a[0])) / (b[1] - a[1]),
    ).length %
      2 ===
    1
  );
}

/** El de una capa, o nada si no ocupa un sitio suyo. */
export function objetoDe(p: Paso, hoja: Punto, mide: Mide): Objeto | undefined {
  const q = p.params ?? {};
  const [w, h] = hoja;
  if (p.tipo === 'forma') {
    const a: Punto = [q.x! * w, q.y! * h];
    const b: Punto = [a[0] + q.ancho! * w, a[1] + q.alto! * h];
    if (q.figura! >= 2) return conCaja([a, b], [a, b, mitad(a, b)], true);
    if (q.figura === 1)
      return elipse(mitad(a, b), Math.abs(b[0] - a[0]) / 2, Math.abs(b[1] - a[1]) / 2);
    return deRect(rodea([a, b]));
  }
  if (p.tipo === 'grupo') return deGrupo(p, hoja, mide);
  if (p.tipo !== 'texto' && p.tipo !== 'imagen' && p.tipo !== 'trazado') return undefined;
  const suyo: Punto | undefined = p.tipo === 'trazado' ? [1, 1] : mide(p);
  if (!suyo) return undefined;
  if (p.tipo !== 'texto') {
    const c = cajaDeImagen(q, hoja, suyo);
    const borde = ([0, 2, 4, 6] as const).map((i) => dondeAsa(c, ASAS[i]!));
    const mitades = ([1, 3, 5, 7] as const).map((i) => dondeAsa(c, ASAS[i]!));
    return conCaja(borde, [...borde, ...mitades, [c.cx, c.cy]]);
  }
  const g = (q.angulo! * Math.PI) / 180;
  const [sen, cos] = [Math.sin(g), Math.cos(g)];
  return deEsquinas((u, v) => {
    const [x, y] = [(u * suyo[0]) / 2, (v * suyo[1]) / 2];
    return [q.x! * w + x * cos - y * sen, q.y! * h + x * sen + y * cos];
  });
}

/** El de lo que lleva dentro y se ve. */
function deGrupo(p: Paso, hoja: Punto, mide: Mide): Objeto | undefined {
  const dentro = (p.pasos ?? [])
    .filter((h) => !h.oculto)
    .map((h) => objetoDe(h, hoja, mide)?.caja)
    .filter((c) => c !== undefined);
  return dentro.length > 0 ? deRect(dentro.reduce(juntas)) : undefined;
}
