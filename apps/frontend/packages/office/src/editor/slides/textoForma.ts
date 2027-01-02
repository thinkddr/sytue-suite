/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El texto de una forma: va dentro de ella, a media altura, que es donde lo ponen el .pptx y el
 * .odp. Es el mismo HTML de una caja de texto y se escribe igual, con doble clic o Intro.
 *
 * Se empieza centrado, y su tinta es la de la diapositiva salvo que sobre el relleno no se lea:
 * entonces, blanca o negra. La misma regla está en `model.TintaDeForma` (Go), con la que se pinta en
 * la app nativa y se exporta. Pruebas: test/slides-texto-forma.test.ts.
 */
import { colorMedio } from '@sytue/escena';
import { contrastRatio, LOW_CONTRAST } from './temas';
import type { SlideBox } from '../types';

/** Relleno de una forma que no dice el suyo (`SHAPE_FILL`). */
const RELLENO = '#475569';
const CLARA = '#FFFFFF';
const OSCURA = '#0A0A0A';

/** Lo que hay en una forma vacía al empezar a escribir en ella. */
export const HTML_FORMA_VACIA = '<p style="text-align:center"><br></p>';

export const esLinea = (b: Pick<SlideBox, 'kind' | 'shape'>): boolean =>
  b.kind === 'shape' && (b.shape === 'line' || b.shape === 'arrow');

/** Una caja en la que se escribe: la de texto y cualquier forma que no sea una línea. */
export const seEscribe = (b: Pick<SlideBox, 'kind' | 'shape'>): boolean =>
  !b.kind || b.kind === 'text' || (b.kind === 'shape' && !esLinea(b));

/** El texto de un HTML de caja, en una línea. */
export const textoLlano = (html: string): string =>
  html
    .replace(/<[^>]*>/g, ' ')
    .replace(/&nbsp;/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

/** La tinta del texto que no dice la suya sobre ese relleno. */
export function tintaDeForma(fill: string | undefined, tinta: string): string {
  const relleno = fill === undefined || fill.trim() === '' ? RELLENO : colorMedio(fill);
  const con = contrastRatio(tinta, relleno);
  // `contrastRatio` da 1 si algo no es un color: sin relleno no hay con qué medir.
  if (con >= LOW_CONTRAST || contrastRatio(CLARA, relleno) === contrastRatio(OSCURA, relleno))
    return tinta;
  return contrastRatio(CLARA, relleno) >= contrastRatio(OSCURA, relleno) ? CLARA : OSCURA;
}
