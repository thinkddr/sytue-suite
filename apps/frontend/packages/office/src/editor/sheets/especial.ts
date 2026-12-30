/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * IR A ESPECIAL: las celdas vacías, con fórmula, con error, con un dato escrito a mano, con
 * comentarios, formato condicional o validación, las que no la cumplen, las que se apartan de las
 * de su fila o su columna, las fórmulas distintas de sus vecinas y la última celda. La selección de la rejilla es un único rectángulo, así que no se eligen todas a la vez: se
 * recorren una a una, como en «Buscar». Puro. La app nativa hace lo mismo
 * (`apps/fyne/calcus/especial.go`), con los mismos vectores
 * (`test/vectores/calcus-funciones.json`).
 */
import type { SheetData } from '../types';
import { A1, isFormula, parseRangeRef, rawText, shiftRefs, type RangeRect } from './format';

export const CLASES_ESPECIAL = [
  'blank',
  'formula',
  'error',
  'constant',
  'note',
  'cond',
  'validation',
  'invalid',
  'rowdiff',
  'coldiff',
  'inconsistent',
  'last',
] as const;
export type ClaseEspecial = (typeof CLASES_ESPECIAL)[number];

export const esClaseEspecial = (v: unknown): v is ClaseEspecial =>
  (CLASES_ESPECIAL as readonly unknown[]).includes(v);

/** Cuántas se recorren como mucho: a partir de ahí ya no se van mirando una a una. */
export const LIMITE_ESPECIAL = 1000;

export interface Celda {
  c: number;
  r: number;
}

/**
 * «Última celda»: la última fila y la última columna que se ven con algo escrito, un formato o una
 * combinada, aunque en su cruce no haya nada. En una hoja en blanco, A1. No es de las que se
 * recorren, y no mira lo elegido.
 */
export function ultimaCelda(
  s: Pick<SheetData, 'cells' | 'formats' | 'styles' | 'merges'>,
  oculta: { col: (c: number) => boolean; fila: (r: number) => boolean },
): Celda {
  let [c, r] = [0, 0];
  for (const refs of [
    Object.keys(s.cells),
    Object.keys(s.formats ?? {}),
    Object.keys(s.styles ?? {}),
    s.merges ?? [],
  ])
    for (const ref of refs) {
      const x = parseRangeRef(ref);
      if (x) [c, r] = [Math.max(c, x.c2), Math.max(r, x.r2)];
    }
  while (c > 0 && oculta.col(c)) c--;
  while (r > 0 && oculta.fila(r)) r--;
  return { c, r };
}

/** Lo que hay que preguntarle a la hoja. */
export interface MiradaEspecial {
  esError: (c: number, r: number) => boolean;
  /** Las que no se ven, y las de fórmula oculta: que ahí hay una fórmula es justo lo que la
   *  protección esconde. */
  saltar: (c: number, r: number) => boolean;
  /** Las celdas con comentario y los rangos del formato condicional o de la validación. */
  zonas: readonly RangeRect[];
  /** Un dato que no cumple su validación. */
  noValida: (c: number, r: number) => boolean;
  /** La celda con la que se comparan las demás de su fila o de su columna. */
  activa: Celda;
}

/** Las celdas de esa clase dentro del rango, por filas. */
export function celdasEspeciales(
  cells: SheetData['cells'],
  rango: RangeRect,
  clase: ClaseEspecial,
  mira: MiradaEspecial,
): Celda[] {
  const { esError, saltar, noValida } = mira;
  if (clase === 'note' || clase === 'cond' || clase === 'validation')
    return deZonas(rango, mira.zonas, saltar);
  if (clase === 'rowdiff' || clase === 'coldiff')
    return diferencias(cells, rango, clase === 'rowdiff', mira);
  const dentro = new Map<number, Set<number>>();
  const out: Celda[] = [];
  for (const [ref, html] of Object.entries(cells)) {
    const rc = parseRangeRef(ref);
    if (!rc) continue;
    const p: Celda = { c: rc.c1, r: rc.r1 };
    if (p.c < rango.c1 || p.c > rango.c2 || p.r < rango.r1 || p.r > rango.r2) continue;
    const texto = rawText(html);
    if (texto === '') continue;
    if (clase === 'blank') {
      const fila = dentro.get(p.r) ?? new Set<number>();
      dentro.set(p.r, fila.add(p.c));
      continue;
    }
    if (saltar(p.c, p.r)) continue;
    const formula = isFormula(html);
    const vale =
      clase === 'formula'
        ? formula
        : clase === 'constant'
          ? !formula
          : clase === 'invalid'
            ? noValida(p.c, p.r)
            : clase === 'inconsistent'
              ? formula && incoherente(cells, p.c, p.r)
              : esError(p.c, p.r);
    if (vale) out.push(p);
  }
  if (clase !== 'blank') {
    return out.sort((a, b) => a.r - b.r || a.c - b.c).slice(0, LIMITE_ESPECIAL);
  }
  for (let r = rango.r1; r <= rango.r2; r++) {
    for (let c = rango.c1; c <= rango.c2; c++) {
      if (dentro.get(r)?.has(c) || saltar(c, r)) continue;
      out.push({ c, r });
      if (out.length >= LIMITE_ESPECIAL) return out;
    }
  }
  return out;
}

/** Las celdas del rango que están en alguna de las zonas. */
function deZonas(
  rango: RangeRect,
  zonas: readonly RangeRect[],
  saltar: MiradaEspecial['saltar'],
): Celda[] {
  const out: Celda[] = [];
  const dentro = zonas.flatMap((z) => {
    const x = {
      c1: Math.max(z.c1, rango.c1),
      r1: Math.max(z.r1, rango.r1),
      c2: Math.min(z.c2, rango.c2),
      r2: Math.min(z.r2, rango.r2),
    };
    return x.c1 <= x.c2 && x.r1 <= x.r2 ? [x] : [];
  });
  const filas = [Math.min(...dentro.map((z) => z.r1)), Math.max(...dentro.map((z) => z.r2))];
  for (let r = filas[0]!; r <= filas[1]!; r++) {
    const cols = new Set<number>();
    for (const z of dentro)
      if (z.r1 <= r && r <= z.r2) for (let c = z.c1; c <= z.c2; c++) cols.add(c);
    for (const c of [...cols].sort((a, b) => a - b)) {
      if (saltar(c, r)) continue;
      out.push({ c, r });
      if (out.length >= LIMITE_ESPECIAL) return out;
    }
  }
  return out;
}

/** ¿Dice lo mismo la celda `b` que la `a`? Dos fórmulas, si una es la otra copiada allí. */
function igualQue(cells: SheetData['cells'], a: Celda, b: Celda): boolean {
  const [x, y] = [a, b].map((p) => rawText(cells[A1(p.c, p.r)] ?? '')) as [string, string];
  return (x.startsWith('=') ? shiftRefs(x, b.c - a.c, b.r - a.r) : x) === y;
}

/** Las que no dicen lo mismo que la de su fila (o de su columna) en la columna (o la fila) de
 *  la celda activa. */
function diferencias(
  cells: SheetData['cells'],
  rango: RangeRect,
  porFilas: boolean,
  { activa, saltar }: MiradaEspecial,
): Celda[] {
  const { c1, r1, c2, r2 } = rango;
  const c0 = activa.c >= c1 && activa.c <= c2 ? activa.c : c1;
  const r0 = activa.r >= r1 && activa.r <= r2 ? activa.r : r1;
  const out: Celda[] = [];
  for (let r = r1; r <= r2; r++)
    for (let c = c1; c <= c2; c++) {
      if (igualQue(cells, porFilas ? { c: c0, r } : { c, r: r0 }, { c, r }) || saltar(c, r))
        continue;
      out.push({ c, r });
      if (out.length >= LIMITE_ESPECIAL) return out;
    }
  return out;
}

/** Una fórmula entre dos iguales entre sí (a los lados, o encima y debajo) que no es como ellas
 *  ni como ninguna otra de al lado. */
function incoherente(cells: SheetData['cells'], c: number, r: number): boolean {
  const como = (a: Celda, b: Celda): boolean =>
    isFormula(cells[A1(a.c, a.r)] ?? '') && igualQue(cells, a, b);
  const yo = { c, r };
  const pares: [Celda, Celda][] = [
    [
      { c: c - 1, r },
      { c: c + 1, r },
    ],
    [
      { c, r: r - 1 },
      { c, r: r + 1 },
    ],
  ];
  const dentro = pares.filter(([a]) => a.c >= 0 && a.r >= 0);
  return dentro.some(([a, b]) => como(a, b)) && !dentro.flat().some((x) => como(x, yo));
}

/** La siguiente (o la anterior) a la celda activa, dando la vuelta; -1 si no hay ninguna. */
export function vecinaEspecial(celdas: readonly Celda[], desde: Celda, dir: 1 | -1): number {
  if (celdas.length === 0) return -1;
  const orden = (x: Celda): number => x.r - desde.r || x.c - desde.c;
  if (dir === 1) {
    const i = celdas.findIndex((x) => orden(x) > 0);
    return i < 0 ? 0 : i;
  }
  const i = celdas.findLastIndex((x) => orden(x) < 0);
  return i < 0 ? celdas.length - 1 : i;
}
