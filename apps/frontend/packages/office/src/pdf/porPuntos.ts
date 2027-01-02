/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas que se dibujan pulsando cada esquina, como en Foxit: polilínea,
 * polígono, nube, perímetro, área, ángulo, radio por tres puntos y volumen. Aquí, qué hace cada
 * pulsación; la pantalla es de `Hoja`.
 */
import type { Herramienta } from './Barra';

export type Punto = [number, number];

const CERRADAS: readonly Herramienta[] = ['poligono', 'nube', 'area', 'volumen'];
/** Las que tienen tres puntos justos, y acaban con el tercero. */
const DE_TRES: readonly Herramienta[] = ['angulo', 'arco'];
const ABIERTAS: readonly Herramienta[] = ['polilinea', 'perimetro', ...DE_TRES];
/** Las que se arrastran de un punto a otro, y de ellas, las que miden. */
const CON_ARRASTRE: readonly Herramienta[] = ['medida', 'diametro', 'radio', 'circulo'];
const LINEAS: readonly Herramienta[] = ['linea', 'flecha', 'llamada', 'calibrar', ...CON_ARRASTRE];

export const vaPorPuntos = (h: Herramienta): boolean =>
  CERRADAS.includes(h) || ABIERTAS.includes(h);

export const seCierra = (h: Herramienta): boolean => CERRADAS.includes(h);

export const vaPorLinea = (h: Herramienta): boolean => LINEAS.includes(h);

/** Las que miden, a la escala del plano. */
export const mide = (h: Herramienta): boolean =>
  CON_ARRASTRE.includes(h) ||
  DE_TRES.includes(h) ||
  h === 'perimetro' ||
  h === 'area' ||
  h === 'volumen';

/** Con cuántos puntos deja de ser un garabato. */
export const bastan = (h: Herramienta, puntos: readonly Punto[]): boolean =>
  puntos.length >= (seCierra(h) || DE_TRES.includes(h) ? 3 : 2);

/** La circunferencia que pasa por tres puntos. En línea no hay ninguna. */
export function circuloPor(
  p: readonly Punto[],
): { centro: Punto; radio: number; derecha: boolean } | null {
  const [a, b, c] = p;
  if (!a || !b || !c) return null;
  const [bx, by, cx, cy] = [b[0] - a[0], b[1] - a[1], c[0] - a[0], c[1] - a[1]];
  const cruz = bx * cy - by * cx;
  const [b2, c2] = [bx * bx + by * by, cx * cx + cy * cy];
  if (Math.abs(cruz) <= 1e-4 * Math.max(b2, c2)) return null;
  const [x, y] = [(cy * b2 - by * c2) / (2 * cruz), (bx * c2 - cx * b2) / (2 * cruz)];
  return { centro: [a[0] + x, a[1] + y], radio: Math.hypot(x, y), derecha: cruz > 0 };
}

/** El arco que pasa por los tres, como trazado de SVG. */
export function arcoPor(p: readonly Punto[]): string | null {
  const c = circuloPor(p);
  const [a, b, d] = p;
  if (!c || !a || !b || !d) return null;
  const lado = (q: Punto) => (d[0] - a[0]) * (q[1] - a[1]) - (d[1] - a[1]) * (q[0] - a[0]);
  const largo = lado(b) * lado(c.centro) > 0;
  return `M${a.join(' ')}A${c.radio} ${c.radio} 0 ${largo ? 1 : 0} ${c.derecha ? 1 : 0} ${d.join(' ')}`;
}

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
  const van = [...puntos, en];
  if (!DE_TRES.includes(h) || van.length < 3) return { puntos: van, fin: false };
  // Tres puntos en línea no son de ningún arco: el tercero, en otro sitio.
  return h === 'arco' && !circuloPor(van)
    ? { puntos: [...puntos], fin: false }
    : { puntos: van, fin: true };
}

/** La altura escrita, en metros: un número mayor que cero, o ninguna. */
export const alturaDe = (texto: string): number => {
  const n = Number(texto.replace(',', '.'));
  return Number.isFinite(n) && n > 0 ? n : 0;
};

/** La escala escrita: un número mayor que cero, o la del papel. */
export const escalaDe = (texto: string): number => alturaDe(texto) || 1;
