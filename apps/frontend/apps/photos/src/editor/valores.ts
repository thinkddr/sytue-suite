/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las maneras de decir un color con números: lo mismo que `apps/nucleo/photos/visores/valores.go`,
 * con los mismos casos. Sin perfil de color, las cuatro tintas son una cuenta: todo el negro que se
 * pueda.
 */
import { formatNumber, type Locale } from '@sytue/i18n';
import type { PhotosMessageKey, T } from '../i18n/index.js';
import { aTSL, luminancia, type RGB } from './color.js';

/** En el orden de `modelo`, el de una muestra: su nombre, o la clave de su nombre. */
export const MODELOS = [
  'RGB',
  'RGB %',
  'Hex',
  'HSL',
  'Lab',
  'CMYK',
  'editor.modelGray',
  'editor.modelInk',
] as const;

export const nombreDeModelo = (t: T, m: (typeof MODELOS)[number]): string =>
  m.startsWith('editor.') ? t(m as PhotosMessageKey) : m;

/** Una de las cifras con las que se dice: su letra, cuánto y en qué. */
export interface Valor {
  letra: string;
  cuanto: number;
  unidad?: string;
}

const tantos = (letras: string, v: readonly number[]): Valor[] =>
  v.map((x, i) => ({ letra: letras[i]!, cuanto: 100 * x, unidad: '%' }));

function enTintas([r, g, b]: Readonly<RGB>): number[] {
  const blanco = Math.max(r, g, b);
  return [...[r, g, b].map((v) => (blanco > 0 ? 1 - v / blanco : 0)), 1 - blanco];
}

/** Con el blanco de sRGB (D65). */
function enLab(c: Readonly<RGB>): [number, number, number] {
  const [r, g, b] = c.map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)) as RGB;
  const f = (v: number) => (v > (6 / 29) ** 3 ? Math.cbrt(v) : v / (3 * (6 / 29) ** 2) + 4 / 29);
  const x = f((0.4124564 * r + 0.3575761 * g + 0.1804375 * b) / 0.95047);
  const y = f(0.2126729 * r + 0.7151522 * g + 0.072175 * b);
  const z = f((0.0193339 * r + 0.119192 * g + 0.9503041 * b) / 1.08883);
  return [116 * y - 16, 500 * (x - y), 200 * (y - z)];
}

/** Un color, de 0 a 255 cada canal, dicho de esa manera. */
export function valoresDe(modelo: number, [r8, g8, b8]: Readonly<RGB>): Valor[] {
  const c: RGB = [r8 / 255, g8 / 255, b8 / 255];
  switch (MODELOS[modelo]) {
    case 'RGB %':
      return tantos('RGB', c);
    case 'Hex':
      return [
        {
          letra:
            `#${[r8, g8, b8].map((v) => v.toString(16).padStart(2, '0')).join('')}`.toUpperCase(),
          cuanto: 0,
        },
      ];
    case 'HSL': {
      const { h, s, l } = aTSL(...c);
      return [{ letra: 'H', cuanto: h, unidad: '°' }, ...tantos('SL', [s, l])];
    }
    case 'Lab':
      return enLab(c).map((cuanto, i) => ({ letra: 'Lab'[i]!, cuanto }));
    case 'CMYK':
      return tantos('CMYK', enTintas(c));
    case 'editor.modelGray':
      return tantos('L', [luminancia(c)]);
    case 'editor.modelInk':
      return [{ letra: 'CMYK', cuanto: 100 * enTintas(c).reduce((a, b) => a + b, 0), unidad: '%' }];
    default:
      return [r8, g8, b8].map((cuanto, i) => ({ letra: 'RGB'[i]!, cuanto }));
  }
}

/** «R 12 · G 200 · B 31», para leerlo. */
export const enPalabras = (locale: Locale, valores: readonly Valor[]): string =>
  valores
    .map(({ letra, cuanto, unidad = '' }) =>
      letra.startsWith('#')
        ? letra
        : `${letra} ${formatNumber(locale, Math.round(cuanto) + 0)}${unidad === '%' ? ' %' : unidad}`,
    )
    .join(' · ');
