/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se reparte un párrafo entre dos páginas: lo que Word llama «Líneas y saltos de página». Lo dicen
 * las propiedades de CSS de siempre, que el paginador (paginacion.ts) lee y el panel de ajustes escribe.
 * En Go es apps/nucleo/office/model/reparto_paginas.go, y en la nativa, rico/reparto.go.
 */

export interface Reparto {
  /** No se separa del que le sigue. */
  siguiente: boolean;
  /** No se parte. */
  juntas: boolean;
  /** Empieza página. */
  antes: boolean;
  /** Puede dejar un renglón suelto al pie o en cabeza. */
  sueltas: boolean;
  /** Sus palabras no se dividen, aunque las del documento sí. */
  enteras: boolean;
}

/** El de un bloque. Un título, si no dice otra cosa, va con lo que le sigue y no se parte. */
export function repartoDe(el: HTMLElement, cs = getComputedStyle(el)): Reparto {
  const titulo = /^H[1-6]$/.test(el.tagName);
  return {
    siguiente: cs.breakAfter === 'avoid' || (titulo && el.style.breakAfter !== 'auto'),
    juntas: cs.breakInside === 'avoid' || (titulo && el.style.breakInside !== 'auto'),
    antes: cs.breakBefore === 'page',
    sueltas: cs.orphans === '1' && cs.widows === '1',
    // El suyo, no el que hereda: sin dividir el documento, todos lo llevan.
    enteras: el.style.hyphens === 'manual',
  };
}

const ESCRIBE = {
  siguiente: { props: ['break-after'], si: 'avoid', no: 'auto' },
  juntas: { props: ['break-inside'], si: 'avoid', no: 'auto' },
  antes: { props: ['break-before'], si: 'page', no: 'auto' },
  sueltas: { props: ['orphans', 'widows'], si: '1', no: '2' },
  enteras: { props: ['hyphens'], si: 'manual', no: 'auto' },
} as const;

/** Deja una de ellas como se pide. Lo que el bloque ya hace solo no se escribe. */
export function ponerReparto(el: HTMLElement, cual: keyof Reparto, quiere: boolean): void {
  const { props, si, no } = ESCRIBE[cual];
  for (const valor of ['', quiere ? si : no]) {
    for (const p of props) el.style.setProperty(p, valor);
    if (repartoDe(el)[cual] === quiere) return;
  }
}
