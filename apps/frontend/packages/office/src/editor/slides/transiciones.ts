/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las transiciones de entrada de una diapositiva: su lista, y las que enseñan también la que
 * sale, con los efectos de página de CertiPDF. Fyne: `cortina.go` y `transiciones`.
 */
import type { DocsKey } from '../../i18n';
import type { Transicion } from '../../pdf/api';
import type { Slide, SlideTransition } from '../types';
import { transicionMsDe } from './estilo';

export const TRANSICIONES: readonly { id: SlideTransition; key: DocsKey }[] = [
  { id: 'none', key: 'slides.trans.none' },
  { id: 'fade', key: 'slides.trans.fade' },
  { id: 'slide', key: 'slides.trans.slide' },
  { id: 'wipe', key: 'pdf.trans.wipe' },
  { id: 'cover', key: 'pdf.trans.cover' },
  { id: 'uncover', key: 'pdf.trans.uncover' },
  { id: 'split', key: 'pdf.trans.split' },
  { id: 'box', key: 'pdf.trans.box' },
  { id: 'morph', key: 'slides.trans.morph' },
];

/** La transición que dice un valor de fuera; lo que no se conoce es «sin transición». */
export const transicionDe = (v: string): SlideTransition =>
  TRANSICIONES.find((t) => t.id === v)?.id ?? 'none';

/** Lo que duran si la diapositiva no dice otra cosa, en ms. */
const DURACION = 500;

const EFECTOS: Partial<Record<SlideTransition, Transicion>> = {
  wipe: { estilo: 'Wipe' },
  cover: { estilo: 'Cover' },
  uncover: { estilo: 'Uncover' },
  split: { estilo: 'Split', vertical: true, hacia_fuera: true },
  box: { estilo: 'Box', hacia_fuera: true },
};

/** El efecto de página de una diapositiva, si su transición es de las que enseñan la que sale:
 *  al avanzar viene de la derecha y al volver, de la izquierda. */
export function efectoDe(
  s: Pick<Slide, 'transition' | 'transitionMs'>,
  dir: 1 | -1,
): Transicion | undefined {
  const e = s.transition && EFECTOS[s.transition];
  return e && { ...e, grados: dir > 0 ? 180 : 0, segundos: (transicionMsDe(s) ?? DURACION) / 1000 };
}

/** Frena al llegar, como el `ease-out` de las demás. */
export const frenar = (t: number): number => 1 - (1 - t) ** 2;
