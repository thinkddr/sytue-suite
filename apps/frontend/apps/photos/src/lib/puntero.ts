/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De la pantalla a la foto que hay en la mesa del editor, que puede estar girada (`data-giro`, en
 * grados).
 */
import type { Punto } from '../editor/pincelada.js';

export interface CajaDeFoto {
  /** Su centro, en la pantalla. */
  centro: Punto;
  /** Lo que mide sin girar. */
  ancho: number;
  alto: number;
  giro: number;
}

export function cajaEnMesa(el: Element): CajaDeFoto {
  const r = el.getBoundingClientRect();
  const giro = Number(el.closest<HTMLElement>('[data-giro]')?.dataset.giro ?? 0);
  // Girada, ese rectángulo es el que la rodea: tiene su mismo centro, pero mide más.
  const [ancho, alto] = giro === 0 ? [r.width, r.height] : sinGirar(el);
  return { centro: [r.left + r.width / 2, r.top + r.height / 2], ancho, alto, giro };
}
const sinGirar = (el: Element): Punto => {
  const { width, height } = getComputedStyle(el);
  return [Number.parseFloat(width), Number.parseFloat(height)];
};

/** Lo que se ha andado por la pantalla, en partes de la foto. */
export function andadoEn({ ancho, alto, giro }: CajaDeFoto, dx: number, dy: number): Punto {
  const a = (-giro * Math.PI) / 180;
  const [c, s] = [Math.cos(a), Math.sin(a)];
  return [(dx * c - dy * s) / ancho, (dx * s + dy * c) / alto];
}

/** Dónde se señala, en partes de la foto. */
export function enLaFoto(el: Element, e: { clientX: number; clientY: number }): Punto {
  const caja = cajaEnMesa(el);
  const { centro, ancho, alto, giro } = caja;
  const [dx, dy] = [e.clientX - centro[0], e.clientY - centro[1]];
  // Derecha, sin pasar por el seno: una esquina cae donde está, y no a una billonésima.
  if (giro === 0) return [(dx + ancho / 2) / ancho, (dy + alto / 2) / alto];
  const [x, y] = andadoEn(caja, dx, dy);
  return [0.5 + x, 0.5 + y];
}
