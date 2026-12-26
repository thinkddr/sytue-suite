/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Alinear, igualar y repartir lo que se ha elegido en una página. Fyne: `acomodar.go`.
 */
import {
  alignBoxes,
  boundingBox,
  distributeBoxes,
  type AlignEdge,
  type DistAxis,
} from '@sytue/escena';
import type { DocsKey } from '../i18n';
import type { Pagina } from './api';
import type { Caja } from './comentarios';

export type Acomodo =
  | `alinear-${AlignEdge}`
  | 'igualar-ancho'
  | 'igualar-alto'
  | 'igualar-todo'
  | `repartir-${DistAxis}`
  | 'centrar-h'
  | 'centrar-v';

/** Lo que se puede hacer con cuántas cajas. */
export const ACOMODOS: { minimo: number; ops: [Acomodo, DocsKey][] }[] = [
  {
    minimo: 2,
    ops: [
      ['alinear-left', 'align.left'],
      ['alinear-hcenter', 'align.hcenter'],
      ['alinear-right', 'align.right'],
      ['alinear-top', 'align.top'],
      ['alinear-vmiddle', 'align.vmiddle'],
      ['alinear-bottom', 'align.bottom'],
    ],
  },
  {
    minimo: 2,
    ops: [
      ['igualar-ancho', 'slides.same.width'],
      ['igualar-alto', 'slides.same.height'],
      ['igualar-todo', 'slides.same.size'],
    ],
  },
  {
    minimo: 3,
    ops: [
      ['repartir-h', 'slides.distribute.h'],
      ['repartir-v', 'slides.distribute.v'],
    ],
  },
  {
    minimo: 1,
    ops: [
      ['centrar-h', 'pdf.align.pageH'],
      ['centrar-v', 'pdf.align.pageV'],
    ],
  },
];

/** Todo menos igualar: a una imagen o a un sello, el tamaño de otro lo deforma. */
export const ACOMODOS_SIN_IGUALAR = ACOMODOS.filter(({ ops }) => ops[0]![0] !== 'igualar-ancho');

const enEscena = (cajas: readonly Caja[]) =>
  cajas.map((c, i) => ({ id: String(i), x: c.x, y: c.y, w: c.ancho, h: c.alto }));

/** La caja que las abarca a todas. */
export function envolvente(cajas: readonly Caja[]): Caja {
  const { x, y, w, h } = boundingBox(enEscena(cajas));
  return { x, y, ancho: w, alto: h };
}

/**
 * Cómo quedan. Se iguala a la primera, y ninguna se sale de la página por ello; en la página
 * se centran todas juntas, sin moverse unas respecto de otras.
 */
export function acomodar(
  p: Pick<Pagina, 'ancho' | 'alto'>,
  cajas: readonly Caja[],
  como: Acomodo,
): Caja[] {
  const [que, cual] = como.split('-') as [string, string];
  if (que === 'igualar')
    return cajas.map((c) => {
      const ancho = cual === 'alto' ? c.ancho : cajas[0]!.ancho;
      const alto = cual === 'ancho' ? c.alto : cajas[0]!.alto;
      return {
        x: Math.max(0, Math.min(c.x, p.ancho - ancho)),
        y: Math.max(0, Math.min(c.y, p.alto - alto)),
        ancho,
        alto,
      };
    });
  if (que === 'centrar') {
    const todas = envolvente(cajas);
    const x = cual === 'h' ? (p.ancho - todas.ancho) / 2 - todas.x : 0;
    const y = cual === 'v' ? (p.alto - todas.alto) / 2 - todas.y : 0;
    return cajas.map((c) => ({ ...c, x: c.x + x, y: c.y + y }));
  }
  const todas = enEscena(cajas);
  const ids = todas.map((c) => c.id);
  const hoja = { x: 0, y: 0, w: p.ancho, h: p.alto };
  const queda =
    que === 'alinear'
      ? alignBoxes(todas, ids, cual as AlignEdge, 'selection', hoja)
      : distributeBoxes(todas, ids, cual as DistAxis);
  return queda.map((c) => ({ x: c.x, y: c.y, ancho: c.w, alto: c.h }));
}
