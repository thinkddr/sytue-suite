/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * RASTREAR PRECEDENTES Y DEPENDIENTES: de qué celdas sale una fórmula y qué fórmulas usan
 * una celda, un solo nivel. Puro: el lienzo pinta los marcos y las flechas. Lo que cae en
 * otra hoja solo se cuenta. La app nativa hace lo mismo (`apps/fyne/calcus/rastreo.go`), con
 * los mismos vectores (`test/vectores/calcus-funciones.json`).
 */
import { MAX_COLS, MAX_ROWS } from './rejilla';
import { isFormula, parseRangeRef, rawText, type RangeRect } from './format';
import { esDeOtroLibro, extractRefs, tokenizeFx, type StructuredResolver } from './formula-edit';
import { irA, type LibroIrA } from './irA';

/** Lo rastreado de una celda: lo de esta hoja y cuánto hay en otras. */
export interface Rastro {
  tipo: 'prec' | 'dep';
  de: { c: number; r: number };
  aqui: RangeRect[];
  fuera: number;
}

/** Cuántas flechas caben antes de que tapen la hoja. */
export const LIMITE_RASTRO = 200;

/** Los rangos que lee una fórmula de la hoja `libro.activa`, con la hoja de cada uno
 *  (-1 = otro libro). Incluye los nombres definidos, que `extractRefs` no resuelve. */
export function rangosDeFormula(
  formula: string,
  libro: LibroIrA,
  tablas?: StructuredResolver,
): { hoja: number; rect: RangeRect }[] {
  const out: { hoja: number; rect: RangeRect }[] = [];
  const poner = (hoja: number, x: RangeRect): void => {
    const rect = {
      c1: x.c1,
      r1: x.r1,
      c2: Math.min(x.c2, MAX_COLS - 1),
      r2: Math.min(x.r2, MAX_ROWS - 1),
    };
    const ya = out.some(
      (o) =>
        o.hoja === hoja &&
        o.rect.c1 === rect.c1 &&
        o.rect.r1 === rect.r1 &&
        o.rect.c2 === rect.c2 &&
        o.rect.r2 === rect.r2,
    );
    if (!ya) out.push({ hoja, rect });
  };
  const hojaDe = (n: string): number =>
    libro.hojas.findIndex((h) => h.toUpperCase() === n.toUpperCase());
  const refs = extractRefs(formula, tablas);
  for (const f of refs) {
    if (f.sheet === undefined) poner(libro.activa, f.rect);
    else if (esDeOtroLibro(f.sheet)) poner(-1, f.rect);
    else {
      const h = hojaDe(f.sheet);
      if (h >= 0) poner(h, f.rect);
    }
  }
  if (libro.nombres?.length) {
    const toks = tokenizeFx(formula);
    toks.forEach((tk, i) => {
      if (tk.t !== 'word' || toks[i + 1]?.t === 'lparen' || toks[i + 1]?.t === 'bang') return;
      if (refs.some((f) => tk.start >= f.start && tk.end <= f.end)) return;
      const previo = toks[i - 1]?.t === 'bang' ? toks[i - 2] : undefined;
      const d = irA(formula.slice(previo?.start ?? tk.start, tk.end), libro);
      if (!('error' in d)) poner(d.hoja, d);
    });
  }
  return out;
}

/** De qué celdas sale la fórmula de `de`. */
export function precedentes(
  formula: string,
  de: { c: number; r: number },
  libro: LibroIrA,
  tablas?: StructuredResolver,
): Rastro {
  const todos = rangosDeFormula(formula, libro, tablas);
  const aqui = todos.filter((x) => x.hoja === libro.activa).map((x) => x.rect);
  return { tipo: 'prec', de, aqui, fuera: todos.length - aqui.length };
}

/**
 * Qué fórmulas del libro usan la celda `de` de la hoja activa. `oculta` dice las que la
 * protección esconde: enseñar que dependen de esta sería enseñar parte de ellas.
 */
export function dependientes(
  hojas: readonly { cells: Readonly<Record<string, string>> }[],
  de: { c: number; r: number },
  libro: LibroIrA,
  oculta: (hoja: number, ref: string) => boolean,
  tablas?: (hoja: number, c: number, r: number) => StructuredResolver,
): Rastro {
  const aqui: RangeRect[] = [];
  let fuera = 0;
  hojas.forEach((h, i) => {
    for (const [ref, html] of Object.entries(h.cells)) {
      // El «=» se busca antes de analizar nada: casi todas las celdas son datos.
      if (!html.includes('=') || !isFormula(html)) continue;
      const p = parseRangeRef(ref);
      if (!p || oculta(i, ref)) continue;
      const lee = rangosDeFormula(
        rawText(html),
        { ...libro, activa: i },
        tablas?.(i, p.c1, p.r1),
      ).some(
        (x) =>
          x.hoja === libro.activa &&
          de.c >= x.rect.c1 &&
          de.c <= x.rect.c2 &&
          de.r >= x.rect.r1 &&
          de.r <= x.rect.r2,
      );
      if (!lee) continue;
      if (i === libro.activa) aqui.push(p);
      else fuera++;
    }
  });
  aqui.sort((a, b) => a.r1 - b.r1 || a.c1 - b.c1);
  return { tipo: 'dep', de, aqui: aqui.slice(0, LIMITE_RASTRO), fuera };
}
