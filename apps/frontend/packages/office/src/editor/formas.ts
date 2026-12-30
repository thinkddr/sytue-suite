/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las formas que se pueden poner en un documento, una hoja, una diapositiva o un dibujo: las
 * once de siempre y las del catálogo de `@sytue/escena`, con su rótulo.
 */
import {
  FORMAS_BASE,
  FORMAS_CATALOGO,
  FORMAS_POR_GRUPO,
  esFormaAjustada,
  esFormaLibre,
  sinAjustes,
} from '@sytue/escena';
import type { FormaAjustada, FormaDeGaleria, FormaLibre } from '@sytue/escena';
import type { DocsKey } from '../i18n';

type Forma = FormaDeGaleria | FormaAjustada | FormaLibre;

interface FormaConRotulo {
  id: Forma;
  labelKey: DocsKey;
}

export const claveDeForma = (id: Forma): DocsKey =>
  esFormaLibre(id) ? 'slides.shape.freeform' : `slides.shape.${sinAjustes(id) as FormaDeGaleria}`;

const conRotulo = <Id extends FormaConRotulo['id']>(id: Id): { id: Id; labelKey: DocsKey } => ({
  id,
  labelKey: claveDeForma(id),
});

/** Las once de siempre (el id es también el nombre de su icono). */
export const FORMAS_SUELTAS: readonly (FormaConRotulo & {
  id: (typeof FORMAS_BASE)[number]['id'];
})[] = (
  [
    'rect',
    'ellipse',
    'line',
    'arrow',
    'triangle',
    'diamond',
    'pentagon',
    'hexagon',
    'star',
    'cylinder',
    'callout',
  ] as const
).map(conRotulo);

/** Todas, por los grupos de la galería. */
export const GALERIA_FORMAS = FORMAS_POR_GRUPO.map(({ grupo, formas }) => ({
  grupo,
  labelKey: `slides.shapeGroup.${grupo}` as const satisfies DocsKey,
  formas: formas.map(conRotulo),
}));

const TODAS = new Map<string, FormaConRotulo>(
  [...FORMAS_BASE, ...FORMAS_CATALOGO].map((f) => [f.id, conRotulo(f.id)]),
);

/** La forma con ese nombre, la retocada con sus tiradores o la libre que es su propio trazado;
 *  undefined si no es ninguna. */
export const formaDe = (id: unknown): FormaConRotulo | undefined =>
  typeof id === 'string'
    ? (TODAS.get(id) ?? (esFormaAjustada(id) || esFormaLibre(id) ? conRotulo(id) : undefined))
    : undefined;
