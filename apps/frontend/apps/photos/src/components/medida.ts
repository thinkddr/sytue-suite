/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que mide algo de una foto, escrito en la unidad de las reglas.
 */
import { formatNumber, type Locale } from '@sytue/i18n';
import { MEDIDA_DE_OFICIO, MEDIDAS_REALES, REAL } from '../editor/medidas.js';
import type { AyudasVivas } from './useAyudas.js';

type Reglas = Pick<AyudasVivas, 'prefs' | 'q' | 'unidadEn'>;

/** Cómo se llama la unidad de las reglas; sin decir lo que mide de verdad, la real son píxeles. */
export function rotuloDeUnidad({ prefs: { unidad }, q }: Pick<Reglas, 'prefs' | 'q'>): string {
  if (unidad !== REAL) return unidad;
  return q.metros ? MEDIDAS_REALES[q.medida ?? MEDIDA_DE_OFICIO]!.id : 'px';
}

const DECIMALES: Record<string, number> = { px: 1, in: 3, mi: 3 };

/** Un largo; uno que va en diagonal no tiene por ciento, y se dice en píxeles. */
export function decirLargo(locale: Locale, a: Reglas, px: number, eje?: 0 | 1): string {
  const sinEje = eje === undefined && a.prefs.unidad === '%';
  const u = sinEje ? 'px' : rotuloDeUnidad(a);
  return `${formatNumber(locale, sinEje ? px : px / a.unidadEn(eje ?? 0), {
    maximumFractionDigits: DECIMALES[u] ?? 2,
  })} ${u}`;
}

export function decirArea(locale: Locale, a: Reglas, px: number): string {
  const enPor = a.prefs.unidad === '%';
  const u = enPor ? 'px' : rotuloDeUnidad(a);
  return `${formatNumber(locale, enPor ? px : px / a.unidadEn(0) ** 2, {
    maximumFractionDigits: DECIMALES[u] ?? 2,
  })} ${u}²`;
}

export const decirGrados = (locale: Locale, g: number): string =>
  `${formatNumber(locale, g, { maximumFractionDigits: 1 })}°`;
