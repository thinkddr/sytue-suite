/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La raya de un subrayado o de un tachado: su clase (doble, gruesa, de puntos…) y su color. En el
 * documento es el CSS de su propio `<u>` o `<s>`, que es el único elemento en el que manda. Su espejo
 * es `apps/nucleo/office/efectos/rayas.go`; los vectores comparan los dos.
 */
import { COLOR, hex } from './efectos';

/** Las del subrayado, en el orden de la galería. De un tachado, Office solo tiene la simple y la doble. */
export const RAYAS = ['single', 'double', 'thick', 'dotted', 'dashed', 'wavy'] as const;
export type ClaseDeRaya = (typeof RAYAS)[number];

export interface Raya {
  clase: ClaseDeRaya;
  /** RRGGBB; vacío, el de la letra. */
  color: string;
}

export const RAYA_SIMPLE: Raya = { clase: 'single', color: '' };

const RE_PROP = /^text-decoration(?:-style|-color|-thickness)?$/;
const RE_CLASE = /(?:^| )(double|dotted|dashed|wavy)(?: |$)/;
/** De dos píxeles, o de una décima de la letra, en adelante es gruesa. */
const RE_GRUESA = /(?:^| )(?:(?:[2-9]|\d\d+)(?:\.\d+)?(?:px|pt)|0?\.[1-9]\d*em)(?: |$)/;
const RE_COLOR = new RegExp(`(?:^| )${COLOR}(?: |$)`);

/** La raya que dice el `style` de un `<u>` o de un `<s>`. */
export function leerRaya(css: string): Raya {
  const raya = { ...RAYA_SIMPLE };
  for (const d of css.split(';')) {
    const corte = d.indexOf(':');
    if (corte < 0 || !RE_PROP.test(d.slice(0, corte).trim().toLowerCase())) continue;
    const v = d
      .slice(corte + 1)
      .trim()
      .replace(/\s+/g, ' ')
      .toLowerCase();
    const clase = RE_CLASE.exec(v)?.[1];
    if (clase) raya.clase = clase as ClaseDeRaya;
    else if (raya.clase === 'single' && RE_GRUESA.test(v)) raya.clase = 'thick';
    const color = RE_COLOR.exec(v)?.[1];
    if (color) raya.color = hex(color);
  }
  return raya;
}

/** El `style` de su elemento; vacío, el de una raya corriente. */
export function cssDeRaya(r: Raya): string {
  const partes: string[] = [];
  if (r.clase === 'thick') partes.push('text-decoration-thickness: 0.15em;');
  else if (r.clase !== 'single') partes.push(`text-decoration-style: ${r.clase};`);
  if (r.color) partes.push(`text-decoration-color: #${r.color};`);
  return partes.join(' ');
}

/**
 * La raya con la orden `underlineStyle`: una clase, o `color:#2563EB` (sin color, el de la letra).
 * null, no es una orden.
 */
export function conOrdenDeRaya(r: Raya, orden: string): Raya | null {
  if ((RAYAS as readonly string[]).includes(orden)) return { ...r, clase: orden as ClaseDeRaya };
  const m = /^color:(?:#([0-9a-f]{6}))?$/i.exec(orden);
  return m && { ...r, color: (m[1] ?? '').toUpperCase() };
}
