/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ORDENAR POR VARIAS CLAVES: qué filas quedan en qué orden. Puro: el lienzo mueve las
 * celdas en una sola operación. Cada clave va por el valor (el comparador de siempre,
 * `sortCellCompare`), por el sitio que ocupa en una lista propia («Alta, Media, Baja») o por
 * un color o un icono del formato condicional. La ordenación es estable: lo que empata en todas las claves se queda como estaba.
 * De izquierda a derecha es lo mismo cambiando filas por columnas. La app nativa hace lo mismo
 * (`apps/fyne/calcus/ordenar.go`), con los mismos vectores (`test/vectores/calcus-funciones.json`).
 */
import type { CellValue } from '@sytue/formula/motor';
import { esIcono, type EstiloVisto } from './filtro';
import { formatCellValue, isHexColor, sortCellCompare, type RangeRect } from './format';

/** Claves como mucho: más no las entiende nadie, y son las de un panel. */
export const MAX_CLAVES = 8;
/** Elementos de una lista propia. */
export const MAX_LISTA = 200;

/** Qué se mira de la celda además de su valor: el relleno, la letra o el icono. */
export type ColorOrden = 'fill' | 'color' | 'icon';

export interface ClaveOrden {
  /** Columna de la hoja (0 = A); de izquierda a derecha, la fila. */
  col: number;
  desc?: boolean;
  /** Las celdas de este `color` (o de este `icon`) van al principio; con `desc`, al final. */
  by?: ColorOrden;
  color?: string;
  icon?: string;
  /** Los valores en su orden: lo que no está va detrás, de menor a mayor. */
  list?: string[];
}

export interface OrdenFilas {
  /** La primera fila son encabezados: no se mueve. */
  header: boolean;
  /** De izquierda a derecha: se mueven las columnas, y las claves son filas. */
  across?: true;
  keys: ClaveOrden[];
}

const plano = (s: string): string => s.trim().toLowerCase();

/** Los elementos de una lista propia, sin blancos ni repetidos. */
export function saneaLista(v: unknown): string[] {
  const vistos = new Set<string>();
  const out: string[] = [];
  for (const x of Array.isArray(v) ? v : []) {
    if (typeof x !== 'string' || x.trim() === '' || vistos.has(plano(x))) continue;
    vistos.add(plano(x));
    out.push(x.trim());
    if (out.length === MAX_LISTA) break;
  }
  return out;
}

/** Una columna solo ordena una vez por sus valores, y una por cada color o icono. */
const mismaClave = (a: ClaveOrden, b: ClaveOrden): boolean =>
  a.col === b.col && a.by === b.by && a.color === b.color && a.icon === b.icon;

/** La orden saneada contra el rango: claves de dentro y sin repetir; null si no queda ninguna. */
export function saneaOrden(v: unknown, rango: RangeRect): OrdenFilas | null {
  if (typeof v !== 'object' || v === null) return null;
  const o = v as { header?: unknown; across?: unknown; keys?: unknown };
  if (!Array.isArray(o.keys)) return null;
  const across = o.across === true;
  const [desde, hasta] = across ? [rango.r1, rango.r2] : [rango.c1, rango.c2];
  const keys: ClaveOrden[] = [];
  for (const k of o.keys as Partial<Record<keyof ClaveOrden, unknown>>[]) {
    const col = k?.col;
    if (typeof col !== 'number' || !Number.isInteger(col) || col < desde || col > hasta) continue;
    const clave: ClaveOrden = k.desc === true ? { col, desc: true } : { col };
    if (k.by === 'fill' || k.by === 'color') {
      if (typeof k.color !== 'string' || !isHexColor(k.color)) continue;
      clave.by = k.by;
      clave.color = k.color.toLowerCase();
    } else if (k.by === 'icon') {
      if (!esIcono(k.icon)) continue;
      clave.by = k.by;
      clave.icon = k.icon;
    } else {
      const list = saneaLista(k.list);
      if (list.length > 0) clave.list = list;
    }
    if (keys.length < MAX_CLAVES && !keys.some((x) => mismaClave(x, clave))) keys.push(clave);
  }
  if (keys.length === 0) return null;
  return { header: o.header === true, ...(across ? { across } : {}), keys };
}

interface CeldaOrden {
  v: CellValue;
  style: EstiloVisto | undefined;
}

/** Cómo quedan dos celdas según una clave. */
function comparador(k: ClaveOrden): (a: CeldaOrden, b: CeldaOrden) => number {
  const dir = k.desc ? -1 : 1;
  if (k.by !== undefined) {
    const [campo, quiere] = [k.by, k.color ?? k.icon];
    const es = (x: CeldaOrden): number => (x.style?.[campo]?.toLowerCase() === quiere ? 0 : 1);
    return (a, b) => dir * (es(a) - es(b));
  }
  if (!k.list) return (a, b) => sortCellCompare(a.v, b.v, dir);
  const sitio = new Map(k.list.map((x, i) => [plano(x), i]));
  const de = (x: CeldaOrden): number | undefined => sitio.get(plano(formatCellValue(x.v)));
  return (a, b) => {
    const [x, y] = [de(a), de(b)];
    if (x === undefined && y === undefined) return sortCellCompare(a.v, b.v, 1);
    if (x === undefined || y === undefined) return x === undefined ? 1 : -1;
    return dir * (x - y);
  };
}

/** Las filas dadas, en el orden que piden las claves; de izquierda a derecha, las columnas:
 *  `valor` y `estilo` reciben la clave y la fila, en ese orden. */
export function filasOrdenadas(
  filas: readonly number[],
  claves: readonly ClaveOrden[],
  valor: (c: number, r: number) => CellValue,
  estilo: (c: number, r: number) => EstiloVisto | undefined = () => undefined,
): number[] {
  const comparan = claves.map(comparador);
  const conCeldas = filas.map((r) => ({
    r,
    x: claves.map((k) => ({ v: valor(k.col, r), style: k.by && estilo(k.col, r) })),
  }));
  conCeldas.sort((a, b) => {
    for (let i = 0; i < claves.length; i++) {
      const d = comparan[i]!(a.x[i]!, b.x[i]!);
      if (d !== 0) return d;
    }
    return 0;
  });
  return conCeldas.map((x) => x.r);
}

/** Lo que hay en una columna (o en una fila) por lo que se puede ordenar: sus valores, en el
 *  orden en que aparecen, sus colores y sus iconos. */
export interface LoQueHay {
  valores: string[];
  fill: string[];
  color: string[];
  icon: string[];
}

export function loQueHay(
  celdas: Iterable<{ v: CellValue; style: EstiloVisto | undefined }>,
): LoQueHay {
  const valores = new Map<string, string>();
  const [fill, color, icon] = [new Set<string>(), new Set<string>(), new Set<string>()];
  for (const { v, style } of celdas) {
    const texto = formatCellValue(v).trim();
    if (texto !== '' && valores.size < MAX_LISTA && !valores.has(plano(texto)))
      valores.set(plano(texto), texto);
    if (style?.fill) fill.add(style.fill.toLowerCase());
    if (style?.color) color.add(style.color.toLowerCase());
    if (style?.icon) icon.add(style.icon);
  }
  return { valores: [...valores.values()], fill: [...fill], color: [...color], icon: [...icon] };
}

/** La lista de las conocidas (días y meses) que lleva alguno de esos valores; si ninguna,
 *  esos valores, para ponerlos en orden. */
export function listaSugerida(
  valores: readonly string[],
  conocidas: readonly (readonly string[])[],
): string[] {
  const hay = new Set(valores.map(plano));
  return [...(conocidas.find((l) => l.some((x) => hay.has(plano(x)))) ?? valores)];
}

/**
 * ¿La primera fila del rango son encabezados? Sí cuando es todo texto y, en alguna columna,
 * lo de debajo no lo es. Una tabla que es toda texto no se puede saber: la persona lo marca.
 */
export function pareceCabecera(
  rango: RangeRect,
  valor: (c: number, r: number) => CellValue,
): boolean {
  if (rango.r2 <= rango.r1) return false;
  let distinta = false;
  for (let c = rango.c1; c <= rango.c2; c++) {
    const a = valor(c, rango.r1);
    if (typeof a !== 'string' || a === '') return false;
    const b = valor(c, rango.r1 + 1);
    if (b !== '' && typeof b !== 'string') distinta = true;
  }
  return distinta;
}
