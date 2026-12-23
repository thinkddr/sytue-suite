/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas que se dibujan pulsando cada esquina, como en Foxit: polilínea,
 * polígono, nube, perímetro y área. Aquí, qué hace cada pulsación; la pantalla es de `Hoja`.
 */
import type { Herramienta } from './Barra';

export type Punto = [number, number];

const CERRADAS: readonly Herramienta[] = ['poligono', 'nube', 'area'];
const ABIERTAS: readonly Herramienta[] = ['polilinea', 'perimetro'];

export const vaPorPuntos = (h: Herramienta): boolean =>
  CERRADAS.includes(h) || ABIERTAS.includes(h);

export const seCierra = (h: Herramienta): boolean => CERRADAS.includes(h);

/** Las que miden, a la escala del plano. */
export const mide = (h: Herramienta): boolean =>
  h === 'medida' || h === 'perimetro' || h === 'area';

/** Con cuántos puntos deja de ser un garabato. */
export const bastan = (h: Herramienta, puntos: readonly Punto[]): boolean =>
  puntos.length >= (seCierra(h) ? 3 : 2);

const cerca = (a: Punto, b: Punto, tolerancia: number): boolean =>
  Math.hypot(a[0] - b[0], a[1] - b[1]) <= tolerancia;

/**
 * Una pulsación más: añade el punto o, si repite el último —el doble clic— o vuelve al
 * primero de una figura cerrada, la termina.
 */
export function pulsar(
  h: Herramienta,
  puntos: readonly Punto[],
  en: Punto,
  tolerancia: number,
): { puntos: Punto[]; fin: boolean } {
  const ultimo = puntos.at(-1);
  if (ultimo && cerca(ultimo, en, tolerancia))
    return { puntos: [...puntos], fin: bastan(h, puntos) };
  if (seCierra(h) && puntos.length >= 3 && cerca(puntos[0]!, en, 2 * tolerancia))
    return { puntos: [...puntos], fin: true };
  return { puntos: [...puntos, en], fin: false };
}

/** La escala escrita: un número mayor que cero, o la del papel. */
export const escalaDe = (texto: string): number => {
  const n = Number(texto.replace(',', '.'));
  return Number.isFinite(n) && n > 0 ? n : 1;
};
