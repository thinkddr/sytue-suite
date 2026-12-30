/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que mide algo en una foto. La misma cuenta que `apps/nucleo/photos/ayudas/medir.go`, con sus casos.
 */
import { limpio, type Rect, type Tramo } from './cuadriculas.js';
import type { Punto } from './pincelada.js';

/** `hasta`, llevado a la dirección más cercana de esas, en grados, desde `de`. */
export function recta(de: Punto, hasta: Punto, rumbos: readonly number[]): Punto {
  const [dx, dy] = [hasta[0] - de[0], hasta[1] - de[1]];
  let sale = hasta;
  let cerca = Infinity;
  for (const g of rumbos) {
    const a = (g * Math.PI) / 180;
    const [cos, sen] = [limpio(Math.cos(a)), limpio(Math.sin(a))];
    const d = Math.abs(dy * cos - dx * sen);
    if (d >= cerca - 1e-9) continue;
    const k = dx * cos + dy * sen;
    sale = [de[0] + k * cos, de[1] + k * sen];
    cerca = d;
  }
  return sale;
}

/** Lo que hay de un punto a otro; los grados, como en un transportador, con lo de arriba en positivo. */
export function entrePuntos(a: Punto, b: Punto): { largo: number; grados: number } {
  const [dx, dy] = [b[0] - a[0], b[1] - a[1]];
  return { largo: Math.hypot(dx, dy), grados: (Math.atan2(-dy, dx) * 180) / Math.PI + 0 };
}

/** El punto de un tramo que está más cerca de otro. */
export function masCercano(p: Punto, [a, b]: Tramo): Punto {
  const [dx, dy] = [b[0] - a[0], b[1] - a[1]];
  const l = dx * dx + dy * dy;
  if (l === 0) return a;
  const k = Math.min(1, Math.max(0, ((p[0] - a[0]) * dx + (p[1] - a[1]) * dy) / l));
  return [a[0] + k * dx, a[1] + k * dy];
}

/** El área de un contorno cerrado. */
export function areaDe(borde: readonly Punto[]): number {
  const doble = borde.reduce((suma, a, i) => {
    const b = borde[(i + 1) % borde.length]!;
    return suma + a[0] * b[1] - b[0] * a[1];
  }, 0);
  return Math.abs(doble) / 2;
}

/** Los lados de un contorno; el de uno abierto no vuelve al principio. */
export const ladosDe = (borde: readonly Punto[], abierto: boolean): Tramo[] =>
  borde
    .slice(0, abierto ? -1 : undefined)
    .map((a, i): Tramo => [a, borde[(i + 1) % borde.length]!]);

export const perimetroDe = (borde: readonly Punto[], abierto: boolean): number =>
  ladosDe(borde, abierto).reduce((suma, [a, b]) => suma + entrePuntos(a, b).largo, 0);

/**
 * Las líneas que hay entre dos cajas, a lo ancho y a lo alto; con una dentro de la otra, hasta los
 * cuatro lados.
 */
export function separacion(a: Rect, b: Rect): readonly Tramo[] {
  const tramos: Tramo[] = [];
  for (const eje of [0, 1] as const) {
    const otro = (1 - eje) as 0 | 1;
    // Por la mitad de lo que comparten o, si no comparten nada, de la primera.
    const [desde, hasta] = [Math.max(a[otro], b[otro]), Math.min(a[otro + 2]!, b[otro + 2]!)];
    const medio = desde < hasta ? (desde + hasta) / 2 : (a[otro] + a[otro + 2]!) / 2;
    const entre = (p: number, q: number) =>
      tramos.push(
        eje === 0
          ? [
              [p, medio],
              [q, medio],
            ]
          : [
              [medio, p],
              [medio, q],
            ],
      );
    const [a0, a1, b0, b1] = [a[eje], a[eje + 2]!, b[eje], b[eje + 2]!];
    if (a1 <= b0) entre(a1, b0);
    else if (b1 <= a0) entre(b1, a0);
    else {
      if (a0 !== b0) entre(Math.min(a0, b0), Math.max(a0, b0));
      if (a1 !== b1) entre(Math.min(a1, b1), Math.max(a1, b1));
    }
  }
  return tramos;
}
