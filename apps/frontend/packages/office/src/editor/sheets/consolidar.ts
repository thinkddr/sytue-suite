/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CONSOLIDAR: resumir en una tabla las de varios rangos (los meses, las tiendas…), por su
 * posición o juntando las filas y columnas que se llaman igual. Puro: da las celdas que hay
 * que escribir, con sus fórmulas; quien llama las deja enlazadas o las cambia por su valor.
 * La app nativa hace lo mismo (`apps/nucleo/formula/analisis/consolidar.go`), con los mismos
 * vectores (`analisis/testdata/consolidar.json`).
 */
import { formatNumber, isError, textoForzado, type CellValue } from '@sytue/formula/ligero';
import type { DocsKey } from '../../i18n';
import { extractRefs } from './formula-edit';
import { A1, sheetPrefix } from './format';

/** Las funciones, con su rótulo, en el orden del cuadro. */
export const FUNCIONES_CONSOLIDAR = {
  SUM: 'query.agg.sum',
  COUNTA: 'query.agg.count',
  AVERAGE: 'query.agg.avg',
  MAX: 'query.agg.max',
  MIN: 'query.agg.min',
  PRODUCT: 'pivot.agg.product',
  COUNT: 'pivot.agg.countNums',
  STDEV: 'pivot.agg.stdev',
  STDEVP: 'pivot.agg.stdevp',
  VAR: 'pivot.agg.var',
  VARP: 'pivot.agg.varp',
} as const satisfies Record<string, DocsKey>;
export type FuncionConsolidar = keyof typeof FUNCIONES_CONSOLIDAR;

export interface OrdenConsolidar {
  fn: FuncionConsolidar;
  /** «Enero!A1:C10»; sin hoja, la activa. */
  ranges: string[];
  /** Juntar por los rótulos de la primera fila, y por los de la primera columna. */
  top?: boolean;
  left?: boolean;
  /** Dejar las fórmulas, que siguen a los datos. */
  link?: boolean;
}

export const MAX_RANGOS_CONSOLIDAR = 100;
const MAX_CELDAS = 100_000;

export function saneaConsolidar(v: unknown): OrdenConsolidar | null {
  if (typeof v !== 'object' || v === null) return null;
  const o = v as Partial<OrdenConsolidar>;
  if (typeof o.fn !== 'string' || !Object.hasOwn(FUNCIONES_CONSOLIDAR, o.fn)) return null;
  if (!Array.isArray(o.ranges) || o.ranges.length === 0) return null;
  if (o.ranges.length > MAX_RANGOS_CONSOLIDAR || !o.ranges.every((x) => typeof x === 'string'))
    return null;
  return {
    fn: o.fn,
    ranges: o.ranges,
    ...(o.top === true ? { top: true } : {}),
    ...(o.left === true ? { left: true } : {}),
    ...(o.link === true ? { link: true } : {}),
  };
}

export interface RangoDeHoja {
  hoja: string;
  c1: number;
  r1: number;
  c2: number;
  r2: number;
}

/** El rango que dice `texto`, de una hoja del libro; null si no es uno. */
export function rangoDeHoja(
  texto: string,
  activa: string,
  hojas: readonly string[],
): RangoDeHoja | null {
  const t = texto.trim();
  const [ref, ...mas] = extractRefs(`=${t}`);
  if (!ref || mas.length > 0 || ref.start !== 1 || ref.end !== t.length + 1) return null;
  const nombre = (ref.sheet ?? activa).toLowerCase();
  const hoja = hojas.find((h) => h.toLowerCase() === nombre);
  return hoja === undefined ? null : { hoja, ...ref.rect };
}

/** Una celda del resultado: lo que se escribe ('' = nada) y de dónde toma el formato. */
export interface CeldaConsolidada {
  texto: string;
  de?: { hoja: string; c: number; r: number };
}

/** Una fila o una columna del resultado: su rótulo y, por rango, cuáles son las suyas. */
interface Eje {
  rotulo: CeldaConsolidada;
  en: number[][];
}

const textoDe = (v: CellValue): string =>
  isError(v)
    ? v.code
    : typeof v === 'number'
      ? formatNumber(v)
      : typeof v === 'boolean'
        ? v
          ? 'TRUE'
          : 'FALSE'
        : v;

/**
 * La tabla consolidada; null si es demasiado grande. `leer` da el valor de una celda. Los
 * rótulos salen en el orden en que aparecen, y se comparan sin distinguir mayúsculas; una fila
 * o una columna sin rótulo no se consolida.
 */
export function consolidar(
  o: OrdenConsolidar,
  rangos: readonly RangoDeHoja[],
  activa: string,
  leer: (hoja: string, c: number, r: number) => CellValue,
): CeldaConsolidada[][] | null {
  const top = o.top ? 1 : 0;
  const left = o.left ? 1 : 0;
  const eje = (
    conRotulos: boolean,
    cuantos: (x: RangoDeHoja) => number,
    salto: number,
    celda: (x: RangoDeHoja, i: number) => [number, number],
  ): Eje[] => {
    const out: Eje[] = [];
    const vistos = new Map<string, Eje>();
    for (const [k, x] of rangos.entries()) {
      for (let i = salto; i < cuantos(x); i++) {
        let e: Eje | undefined;
        if (conRotulos) {
          const [c, r] = celda(x, i);
          const v = leer(x.hoja, c, r);
          const t = textoDe(v);
          if (t.trim() === '') continue;
          const clave = t.trim().toLowerCase();
          e = vistos.get(clave);
          if (!e) {
            const texto = typeof v === 'string' ? textoForzado(v) : t;
            e = { rotulo: { texto, de: { hoja: x.hoja, c, r } }, en: rangos.map(() => []) };
            vistos.set(clave, e);
            out.push(e);
          }
        } else {
          e = out[i - salto] ??= { rotulo: { texto: '' }, en: rangos.map(() => []) };
        }
        e.en[k]!.push(i);
      }
    }
    return out;
  };
  const filas = eje(
    left === 1,
    (x) => x.r2 - x.r1 + 1,
    top,
    (x, i) => [x.c1, x.r1 + i],
  );
  const cols = eje(
    top === 1,
    (x) => x.c2 - x.c1 + 1,
    left,
    (x, i) => [x.c1 + i, x.r1],
  );
  if (filas.length * cols.length > MAX_CELDAS) return null;
  const cuerpo = filas.map((f) =>
    cols.map((c): CeldaConsolidada => {
      const refs: string[] = [];
      let de: CeldaConsolidada['de'];
      for (const [k, x] of rangos.entries())
        for (const i of f.en[k]!)
          for (const j of c.en[k]!) {
            const [col, row] = [x.c1 + j, x.r1 + i];
            if (leer(x.hoja, col, row) === '') continue;
            de ??= { hoja: x.hoja, c: col, r: row };
            refs.push((x.hoja === activa ? '' : sheetPrefix(x.hoja)) + A1(col, row));
          }
      return de ? { texto: `=${o.fn}(${refs.join(',')})`, de } : { texto: '' };
    }),
  );
  return [
    ...(top ? [[...(left ? [{ texto: '' }] : []), ...cols.map((c) => c.rotulo)]] : []),
    ...cuerpo.map((f, i) => [...(left ? [filas[i]!.rotulo] : []), ...f]),
  ];
}
