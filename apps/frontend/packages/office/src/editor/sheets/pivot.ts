/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * TABLA DINÁMICA: el cálculo entero, sin DOM ni hoja. Recibe el origen
 * (la rejilla de VALORES ya calculados, con su fila de encabezados) y la definición
 * —campos en filas, columnas, valores y filtros— y devuelve la rejilla que se escribe
 * en la hoja, celda a celda, con qué va en negrita y qué formato de número lleva.
 *
 * Es el MISMO cálculo que `apps/nucleo/formula/analisis/dinamica.go` en la app nativa,
 * atado por los vectores de `apps/nucleo/formula/analisis/testdata/dinamica.json`: el
 * mismo origen y la misma definición dan la misma tabla en las dos.
 *
 * Los valores van en columnas, y las filas, con uno de los tres diseños de Excel:
 *  - Filtros del informe arriba, uno por fila («Campo | (Todos)»), y una fila vacía.
 *  - Encabezado: con campos en columnas, una fila por campo de columna con sus
 *    elementos, y una última con los nombres de los campos de fila (y de los valores,
 *    si hay más de uno). Sin campos en columnas, una sola fila con todos los nombres.
 *  - TABULAR (el de siempre): una fila por combinación de elementos de fila; con varios
 *    campos de fila, un subtotal tras cada grupo de los exteriores; y el total general al
 *    final. Igual en columnas.
 *  - ESQUEMA (`outline`): además, cada grupo abre con una fila suya, que lleva su rótulo y,
 *    si los subtotales van arriba, también sus cifras.
 *  - COMPACTO (`compact`): como el esquema, con todos los campos de fila en una sola
 *    columna y cada nivel con su sangría.
 *
 * Los elementos se ordenan por su VALOR: primero los números (las fechas lo son),
 * luego el texto en orden español con números naturales, luego los lógicos y los
 * errores, y los vacíos al final. Cada casilla agrega los REGISTROS que le tocan —el
 * promedio de un subtotal es el de sus filas, no el promedio de promedios—.
 */
import { FormulaError, formatNumber, type CellValue } from '@sytue/formula/motor';
import type { NumFmt } from '../types';
import { esFecha, sanitizeDateFilter } from './escalaTiempo';
import { parseRangeRef, sanitizeNumFmt } from './format';
import { PERIODOS_FILTRO, tramoDePeriodo, type PeriodoFiltro } from './periodos';
import { calculoDe } from './pivot-calculo';
import { TABLE_STYLES } from './table';

/** Funciones de resumen de un campo de valor (las de Excel y Calc). `count` cuenta lo
 *  no vacío, como el «Cuenta» de las dos. */
export type PivotFn =
  | 'sum'
  | 'count'
  | 'avg'
  | 'max'
  | 'min'
  | 'product'
  | 'countNums'
  | 'stdev'
  | 'stdevp'
  | 'var'
  | 'varp';

/** «Mostrar valores como»: los de Excel. */
export type PivotShow =
  | 'normal'
  | 'pctGrand'
  | 'pctCol'
  | 'pctRow'
  | 'pctParent'
  | 'pctParentCol'
  | 'pctParentOf'
  | 'pctOf'
  | 'diff'
  | 'pctDiff'
  | 'running'
  | 'pctRunning'
  | 'rankAsc'
  | 'rankDesc'
  | 'index';

/** Agrupar fechas (números de serie) por año, trimestre, mes o día. */
export type PivotDate = 'years' | 'quarters' | 'months' | 'days';

/** Cómo filtra por valor: los N superiores o inferiores (en elementos, en porcentaje del
 *  total o hasta llegar a una suma), o lo que cumple una comparación. */
export type PivotWhereOp =
  | 'top'
  | 'bottom'
  | 'topPct'
  | 'bottomPct'
  | 'topSum'
  | 'bottomSum'
  | 'gt'
  | 'ge'
  | 'lt'
  | 'le'
  | 'eq'
  | 'ne'
  | 'between'
  | 'notBetween';

/** Un filtro por valor de un campo de filas o columnas: qué elementos se quedan según lo
 *  que da `values[by]` en cada uno, dentro de su grupo. `m` es el segundo límite de «entre». */
export interface PivotWhere {
  by: number;
  op: PivotWhereOp;
  n: number;
  m?: number;
}

/** Cómo filtra por el rótulo de los elementos, sin mirar las mayúsculas. */
export type PivotTextOp =
  'is' | 'isNot' | 'begins' | 'notBegins' | 'ends' | 'notEnds' | 'contains' | 'notContains';

/** Cómo filtra un campo de fechas: contra uno o dos días, o por un periodo contado desde hoy. */
export type PivotWhenOp =
  | 'on'
  | 'notOn'
  | 'before'
  | 'beforeOn'
  | 'after'
  | 'afterOn'
  | 'between'
  | 'notBetween'
  | PeriodoFiltro;

/** Un filtro de fechas de un campo: mira la fecha del origen, no su agrupación. */
export interface PivotWhen {
  op: PivotWhenOp;
  /** El día con el que se compara, en número de serie; en «entre», el primero. */
  a?: number;
  b?: number;
}

/** Un elemento calculado: su nombre y la fórmula sobre los otros elementos del campo. */
export interface PivotCalcItem {
  name: string;
  /** «=Norte+Sur». */
  formula: string;
}

/** Un grupo hecho a mano: su nombre y los elementos que junta, por su clave. */
export interface PivotGroup {
  name: string;
  items: string[];
}

/** Un campo en filas, columnas o filtros: la columna del origen (0-based) y, si se
 *  quiere, cómo se agrupa, el orden y los elementos ocultos (por su clave). */
export interface PivotFieldRef {
  field: number;
  /** Los grupos hechos a mano; el elemento que no está en ninguno se queda como es. No va
   *  con `date` ni con `bin`. */
  groups?: PivotGroup[];
  date?: PivotDate;
  bin?: { start: number; end: number; step: number };
  order?: 'desc';
  /** Ordena por lo que da `values[by]` en el total de cada elemento, no por el elemento. */
  by?: number;
  hidden?: string[];
  where?: PivotWhere;
  /** Solo en filas y columnas, como los dos de abajo. */
  text?: { op: PivotTextOp; v: string };
  when?: PivotWhen;
  /** Los elementos calculados; no van con un campo que se agrupa. */
  calc?: PivotCalcItem[];
}

/** Contra qué se calcula un «mostrar como»: un campo de filas o columnas (con su
 *  agrupación, que el mismo puede ir dos veces) y, si compara, uno de sus elementos por su
 *  clave o el de al lado (`to`; sin nada, el anterior). */
export interface PivotBase {
  field: number;
  date?: PivotDate;
  /** El campo es el de los grupos hechos a mano. */
  group?: true;
  item?: string;
  to?: 'next';
}

/** Un campo de valores: la columna, cómo se resume y cómo se muestra. Con `formula` es un
 *  campo calculado (ver pivot-calculo.ts) y ni `field` ni `fn` cuentan. */
export interface PivotValueRef {
  field: number;
  fn: PivotFn;
  /** «=Importe/Unidades». */
  formula?: string;
  show?: PivotShow;
  /** Solo con un `show` de PIVOT_SHOWS_BASE. */
  base?: PivotBase;
  /** Nombre propio; ausente = «Suma de Ventas». */
  name?: string;
  /** Formato de número de sus casillas (salvo los porcentajes, que llevan el suyo). */
  fmt?: NumFmt;
}

/** Un filtro por fechas: solo cuentan los registros cuyo campo cae en ese tramo de días. */
export interface PivotDateFilter {
  field: number;
  /** Números de serie de días enteros, los dos incluidos. */
  from: number;
  to: number;
}

export interface PivotDef {
  rows: PivotFieldRef[];
  cols: PivotFieldRef[];
  values: PivotValueRef[];
  filters?: PivotFieldRef[];
  /** Campos que filtran SIN estar en la tabla: los de una segmentación de un campo que
   *  no va en filtros, filas ni columnas (en Excel, el pivotField sin eje con elementos
   *  ocultos). Solo cuentan sus `hidden`; no se pintan, y el de un campo que está en la
   *  tabla no cuenta. */
  hiddenFilters?: PivotFieldRef[];
  /** Los tramos de fechas que filtran la tabla: los de una escala de tiempo (en Excel, un
   *  filtro `dateBetween`). Valen esté o no el campo en la tabla, y sobre la fecha del
   *  origen, no sobre su agrupación. */
  dateFilters?: PivotDateFilter[];
  /** false = sin fila de total general. */
  grandRows?: boolean;
  /** false = sin columna de total general. */
  grandCols?: boolean;
  /** false = sin subtotales de los campos exteriores. */
  subtotals?: boolean;
  /** Los subtotales de las filas van en la fila que abre el grupo. En el diseño tabular no hay
   *  tal fila y no cuenta. */
  subtotalsTop?: boolean;
  /** El diseño de las filas; ausente = tabular. */
  layout?: PivotLayout;
  /** Los rótulos de los campos exteriores se repiten en cada fila y columna. */
  repeat?: boolean;
  /** Una fila en blanco tras cada grupo. */
  blank?: boolean;
  /** Los colores de la tabla, uno de TABLE_STYLES; ausente = sin colores. */
  style?: string;
  bandRows?: boolean;
  bandCols?: boolean;
}

export type PivotLayout = 'compact' | 'outline';

/** Textos de la tabla, ya traducidos. */
export interface PivotLabels {
  blank: string;
  grand: string;
  totalOf: (item: string) => string;
  valueName: (fn: PivotFn, field: string) => string;
  all: string;
  multiple: string;
  quarter: (q: number) => string;
  month: (m: number) => string;
  day: (serial: number) => string;
  /** El encabezado de la columna de rótulos del diseño compacto («Etiquetas de fila»). */
  rowLabels: string;
  /** El día de hoy, en número de serie: desde él cuentan los filtros de fechas. */
  today: number;
  /** Texto de un valor de un campo del origen (con su formato, si lo tiene). */
  show: (v: CellValue, field: number) => string;
}

/** Una casilla de la tabla. `fmt.field`: lleva el formato de esa columna del origen;
 *  `fmt.value`: el del campo de valor de ese índice; `fmt.pct`: porcentaje. */
export interface PivotCell {
  v: string | number | boolean;
  bold?: true;
  /** La sangría del rótulo en el diseño compacto. */
  indent?: number;
  fmt?: { field: number } | { value: number } | { pct: true };
}

/** La tabla: filas de casillas (null = vacía). */
export type PivotGrid = (PivotCell | null)[][];

/* ---------- Elementos ---------- */

/** Un elemento de un campo: su clave (identidad y filtros), cómo se ordena y su rótulo. */
interface Item {
  key: string;
  rank: number;
  num: number;
  text: string;
  label: PivotCell['v'];
  /** El rótulo es un número del origen tal cual: lleva el formato de su columna. */
  raw: boolean;
}

const COLLATOR = new Intl.Collator('es', { numeric: true });
const EPOCH = Date.UTC(1899, 11, 30);

/** Año, mes (1-12) y día de un número de serie de fecha (sistema de 1900). */
function ymd(serial: number): { y: number; m: number; d: number } {
  const t = new Date(EPOCH + Math.floor(serial) * 86400000);
  return { y: t.getUTCFullYear(), m: t.getUTCMonth() + 1, d: t.getUTCDate() };
}

function itemOf(v: CellValue, ref: PivotFieldRef, labels: PivotLabels): Item {
  if (ref.groups) {
    const it = itemOf(v, { field: ref.field }, labels);
    const n = ref.groups.find((g) => g.items.includes(it.key))?.name;
    return n === undefined ? it : { key: `g:${n}`, rank: 1, num: 0, text: n, label: n, raw: false };
  }
  if (typeof v === 'number' && Number.isFinite(v)) {
    if (ref.date) {
      const { y, m } = ymd(v);
      switch (ref.date) {
        case 'years':
          return { key: `y${y}`, rank: 0, num: y, text: '', label: String(y), raw: false };
        case 'quarters': {
          const q = Math.ceil(m / 3);
          return { key: `q${q}`, rank: 0, num: q, text: '', label: labels.quarter(q), raw: false };
        }
        case 'months':
          return { key: `m${m}`, rank: 0, num: m, text: '', label: labels.month(m), raw: false };
        default: {
          const d = Math.floor(v);
          return { key: `d${d}`, rank: 0, num: d, text: '', label: labels.day(d), raw: false };
        }
      }
    }
    if (ref.bin && ref.bin.step > 0) {
      const { start, end, step } = ref.bin;
      // Como en Excel y Calc, el final ENTRA: lo que pasa de él va a «>final».
      if (v < start)
        return {
          key: '<',
          rank: 0,
          num: -Infinity,
          text: '',
          label: `<${formatNumber(start)}`,
          raw: false,
        };
      if (v > end)
        return {
          key: '>',
          rank: 0,
          num: Infinity,
          text: '',
          label: `>${formatNumber(end)}`,
          raw: false,
        };
      const i = Math.floor((v - start) / step);
      const lo = start + i * step;
      const hi = Math.min(
        end,
        lo + step - (Number.isInteger(start) && Number.isInteger(step) ? 1 : 0),
      );
      return {
        key: `b${i}`,
        rank: 0,
        num: lo,
        text: '',
        label: `${formatNumber(lo)}-${formatNumber(hi)}`,
        raw: false,
      };
    }
    return { key: formatNumber(v), rank: 0, num: v, text: '', label: v, raw: true };
  }
  if (v instanceof FormulaError)
    return { key: v.code, rank: 3, num: 0, text: v.code, label: v.code, raw: false };
  if (typeof v === 'boolean') {
    const t = v ? 'TRUE' : 'FALSE';
    return { key: t, rank: 2, num: v ? 1 : 0, text: '', label: v, raw: false };
  }
  const s = typeof v === 'string' ? v : '';
  if (s === '') return { key: '', rank: 4, num: 0, text: '', label: labels.blank, raw: false };
  return { key: s, rank: 1, num: 0, text: s, label: s, raw: false };
}

/** El rótulo de un elemento como se lee, con el formato de su columna si es del origen. */
const rotuloDe = (it: Item, field: number, labels: PivotLabels): string =>
  typeof it.label === 'string' ? it.label : labels.show(it.label, it.raw ? field : -1);

/** ¿Pasa ese rótulo el filtro? */
function pasaTexto(rotulo: string, { op, v }: NonNullable<PivotFieldRef['text']>): boolean {
  const [a, b] = [rotulo.toLowerCase(), v.toLowerCase()];
  switch (op) {
    case 'is':
      return a === b;
    case 'isNot':
      return a !== b;
    case 'begins':
      return a.startsWith(b);
    case 'notBegins':
      return !a.startsWith(b);
    case 'ends':
      return a.endsWith(b);
    case 'notEnds':
      return !a.endsWith(b);
    case 'contains':
      return a.includes(b);
    default:
      return !a.includes(b);
  }
}

/** ¿Pasa esa fecha el filtro? Lo que no es una fecha solo pasa los que niegan. */
function pasaFecha(v: CellValue, { op, a, b }: PivotWhen, hoy: number): boolean {
  const niega = op === 'notOn' || op === 'notBetween';
  if (typeof v !== 'number' || !Number.isFinite(v)) return niega;
  const dia = Math.floor(v);
  const [x, y] = [a ?? 0, b ?? 0];
  switch (op) {
    case 'on':
      return dia === x;
    case 'notOn':
      return dia !== x;
    case 'before':
      return dia < x;
    case 'beforeOn':
      return dia <= x;
    case 'after':
      return dia > x;
    case 'afterOn':
      return dia >= x;
    case 'between':
    case 'notBetween':
      return (dia >= Math.min(x, y) && dia <= Math.max(x, y)) !== niega;
    default: {
      const [desde, hasta] = tramoDePeriodo(op, hoy);
      return dia >= desde && dia <= hasta;
    }
  }
}

/** Un elemento calculado se ordena por su nombre, como un texto. */
const itemCalculado = (name: string): Item => ({
  key: `c:${name}`,
  rank: 1,
  num: 0,
  text: name,
  label: name,
  raw: false,
});

/** Orden de dos elementos; `desc` invierte todo salvo que los vacíos van al final. */
function compareItems(a: Item, b: Item, desc: boolean): number {
  if (a.rank === 4 || b.rank === 4) return a.rank === b.rank ? 0 : a.rank === 4 ? 1 : -1;
  const c =
    a.rank - b.rank ||
    (a.num < b.num ? -1 : a.num > b.num ? 1 : 0) ||
    COLLATOR.compare(a.text, b.text);
  return desc ? -c : c;
}

/* ---------- Árbol de elementos ---------- */

interface Node {
  item: Item | null; // null en la raíz
  path: string; // claves unidas por \u0001 desde la raíz
  depth: number;
  children: Map<string, Node>;
  sorted?: Node[];
  /** Su sitio entre sus hermanos, ya ordenados. */
  pos: number;
}

const SEP = '\u0001';

function newNode(item: Item | null, parent: Node | null): Node {
  const path =
    parent === null ? '' : parent.depth === 0 ? item!.key : `${parent.path}${SEP}${item!.key}`;
  return { item, path, depth: parent === null ? 0 : parent.depth + 1, children: new Map(), pos: 0 };
}

/** ¿Es la primera fila (o columna) de su grupo en el nivel d? Solo entonces lleva rótulo. */
function firstAt(prev: Slot | undefined, cur: Slot, d: number): boolean {
  return !prev || prev.line.length <= d || prev.line[d] !== cur.line[d];
}

function insertPath(root: Node, items: Item[]): void {
  let n = root;
  for (const it of items) {
    let c = n.children.get(it.key);
    if (!c) {
      c = newNode(it, n);
      n.children.set(it.key, c);
    }
    n = c;
  }
}

/** Ordena cada nivel por sus elementos o, si el campo lo pide, por lo que `total` da en
 *  cada uno: lo que no es un número va al final, y los empates, por el elemento. */
function sortTree(
  n: Node,
  refs: readonly PivotFieldRef[],
  total: (n: Node, by: number) => number | string | null,
): void {
  const ref = refs[n.depth];
  const desc = ref?.order === 'desc';
  const by = ref?.by;
  const hijos = [...n.children.values()];
  if (by === undefined) hijos.sort((a, b) => compareItems(a.item!, b.item!, desc));
  else {
    const vale = new Map(hijos.map((c) => [c, total(c, by)]));
    hijos.sort((a, b) => {
      const [x, y] = [vale.get(a), vale.get(b)];
      const [nx, ny] = [typeof x === 'number', typeof y === 'number'];
      if (nx !== ny) return nx ? -1 : 1;
      const c = nx && x !== y ? ((x as number) < (y as number) ? -1 : 1) : 0;
      return (desc ? -c : c) || compareItems(a.item!, b.item!, false);
    });
  }
  n.sorted = hijos;
  hijos.forEach((c, i) => {
    c.pos = i;
    sortTree(c, refs, total);
  });
}

/** Una fila o columna de la tabla: un elemento hoja, la que abre un grupo (`head`, sin cifras,
 *  o `top`, con su subtotal), la que lo cierra con él, la de en blanco o el total general. */
interface Slot {
  kind: 'leaf' | 'head' | 'top' | 'sub' | 'blank' | 'grand';
  node: Node;
  /** Los nodos de la raíz a este (sin la raíz). */
  line: Node[];
}

interface Diseno {
  subtotals: boolean;
  grand: boolean;
  /** Cada grupo abre con una fila suya. */
  abre?: boolean;
  arriba?: boolean;
  blank?: boolean;
}

function slotsOf(root: Node, levels: number, o: Diseno): Slot[] {
  const out: Slot[] = [];
  if (levels === 0) return [{ kind: 'grand', node: root, line: [] }];
  const arriba = o.abre && o.arriba && o.subtotals;
  const walk = (n: Node, line: Node[]): void => {
    for (const c of n.sorted ?? []) {
      const l = [...line, c];
      if (c.depth === levels) out.push({ kind: 'leaf', node: c, line: l });
      else {
        if (o.abre) out.push({ kind: arriba ? 'top' : 'head', node: c, line: l });
        walk(c, l);
        if (o.subtotals && !arriba) out.push({ kind: 'sub', node: c, line: l });
        if (o.blank && out.at(-1)?.kind !== 'blank')
          out.push({ kind: 'blank', node: root, line: [] });
      }
    }
  };
  walk(root, []);
  if (o.grand) out.push({ kind: 'grand', node: root, line: [] });
  else if (out.at(-1)?.kind === 'blank') out.pop();
  return out;
}

/* ---------- Resumen ---------- */

interface Acc {
  records: number;
  filled: number;
  nums: number[];
  /** El primer error del campo en estos registros: se propaga, como en una fórmula. */
  err?: string;
  /** Lo que ponen los elementos calculados: cada uno, ya resumido. */
  mas?: number[];
}

function summarize(a: Acc | undefined, fn: PivotFn): number | string | null {
  if (!a || (a.records === 0 && !a.mas)) return null;
  if (a.err !== undefined) return a.err;
  if (a.mas) return conCalculados(a, a.mas, fn);
  const n = a.nums;
  switch (fn) {
    case 'count':
      return a.filled;
    case 'countNums':
      return n.length;
    case 'avg': {
      if (n.length === 0) return '#DIV/0!';
      let s = 0;
      for (const x of n) s += x;
      return s / n.length;
    }
    case 'max':
      return n.length === 0 ? 0 : n.reduce((m, x) => (x > m ? x : m), n[0]!);
    case 'min':
      return n.length === 0 ? 0 : n.reduce((m, x) => (x < m ? x : m), n[0]!);
    case 'product': {
      if (n.length === 0) return 0;
      let p = 1;
      for (const x of n) p *= x;
      return p;
    }
    case 'stdev':
    case 'stdevp':
    case 'var':
    case 'varp': {
      const sample = fn === 'stdev' || fn === 'var';
      if (n.length < (sample ? 2 : 1)) return '#DIV/0!';
      let s = 0;
      for (const x of n) s += x;
      const mean = s / n.length;
      let q = 0;
      for (const x of n) q += (x - mean) * (x - mean);
      const v = q / (n.length - (sample ? 1 : 0));
      return fn === 'stdev' || fn === 'stdevp' ? Math.sqrt(v) : v;
    }
    default: {
      let s = 0;
      for (const x of n) s += x;
      return s;
    }
  }
}

/** El resumen con elementos calculados: se juntan sus resultados con los de los registros. Un
 *  promedio o una varianza no se pueden juntar así, y Excel tampoco los admite. */
function conCalculados(a: Acc, mas: readonly number[], fn: PivotFn): number | string {
  if (PIVOT_FNS_SIN_CALCULO.includes(fn)) return '#N/A';
  const cuenta = fn === 'count' ? [a.filled] : fn === 'countNums' ? [a.nums.length] : a.nums;
  const junta = fn === 'count' || fn === 'countNums' ? 'sum' : fn;
  return summarize({ records: 1, filled: 0, nums: [...cuenta, ...mas] }, junta)!;
}

function anotar(t: Acc, x: CellValue): void {
  t.records++;
  if (!(typeof x === 'string' && x === '')) t.filled++;
  if (typeof x === 'number' && Number.isFinite(x)) t.nums.push(x);
  else if (x instanceof FormulaError) t.err ??= x.code;
}

/** Los elementos de un grupo que pasan un filtro por valor. Lo que no es un número no pasa.
 *  En los N superiores entran los empatados con el último, como en Excel. */
function pasan(grupo: ReadonlyMap<string, number | string | null>, w: PivotWhere): string[] {
  const todos: { k: string; v: number }[] = [];
  for (const [k, v] of grupo) if (typeof v === 'number') todos.push({ k, v });
  const [lo, hi] = [Math.min(w.n, w.m ?? w.n), Math.max(w.n, w.m ?? w.n)];
  const cumple: Partial<Record<PivotWhereOp, (v: number) => boolean>> = {
    gt: (v) => v > w.n,
    ge: (v) => v >= w.n,
    lt: (v) => v < w.n,
    le: (v) => v <= w.n,
    eq: (v) => v === w.n,
    ne: (v) => v !== w.n,
    between: (v) => v >= lo && v <= hi,
    notBetween: (v) => v < lo || v > hi,
  };
  const f = cumple[w.op];
  if (f) return todos.filter((x) => f(x.v)).map((x) => x.k);
  const arriba = w.op.startsWith('top');
  todos.sort((a, b) => (a.v === b.v ? 0 : a.v < b.v === arriba ? 1 : -1));
  let hasta = Math.min(w.n, todos.length);
  if (w.op !== 'top' && w.op !== 'bottom') {
    let total = 0;
    for (const x of todos) total += x.v;
    const meta = w.op.endsWith('Pct') ? (total * w.n) / 100 : w.n;
    hasta = 0;
    for (let s = 0; hasta < todos.length && (hasta === 0 || s < meta); hasta++)
      s += todos[hasta]!.v;
  }
  while (hasta > 0 && hasta < todos.length && todos[hasta]!.v === todos[hasta - 1]!.v) hasta++;
  return todos.slice(0, hasta).map((x) => x.k);
}

/* ---------- La tabla ---------- */

/** Los valores que cuentan con un origen de `width` campos: los calculados y los que están. */
export const pivotValues = (def: PivotDef, width: number): PivotValueRef[] =>
  def.values.filter((v) => v.formula !== undefined || (v.field >= 0 && v.field < width));

/** El rótulo de un valor: su nombre, «Suma de Ventas» o, si es calculado y no lo tiene, su
 *  fórmula. `field` da el nombre de cada campo del origen. */
export const pivotValueName = (
  v: PivotValueRef,
  labels: PivotLabels,
  field: (f: number) => string,
): string => v.name ?? v.formula ?? labels.valueName(v.fn, field(v.field));

/**
 * Calcula la tabla dinámica. `grid[0]` son los encabezados del origen; el resto, los
 * registros (las filas vacías del todo se ignoran).
 */
export function computePivotTable(
  grid: readonly (readonly CellValue[])[],
  def: PivotDef,
  labels: PivotLabels,
): PivotGrid {
  return montar(grid, def, labels).out;
}

/** Los registros que resume la casilla de la fila `r` y la columna `c` de la tabla: sus filas
 *  en `grid`. null si ahí no hay un valor. */
export function pivotDetail(
  grid: readonly (readonly CellValue[])[],
  def: PivotDef,
  labels: PivotLabels,
  r: number,
  c: number,
): number[] | null {
  const { out, detalle } = montar(grid, def, labels);
  return out[r]?.[c] ? detalle(r, c) : null;
}

/** De qué elemento es el rótulo de cada fila `r` y columna `c` de la tabla: el eje, el sitio de
 *  su campo en él y su clave. null donde no hay un rótulo de un elemento. */
export const pivotElements = (
  grid: readonly (readonly CellValue[])[],
  def: PivotDef,
  labels: PivotLabels,
): ((r: number, c: number) => PivotElement | null) => montar(grid, def, labels).elemento;

export interface PivotElement {
  axis: 'rows' | 'cols';
  /** El sitio del campo en `def.rows` o `def.cols`. */
  i: number;
  key: string;
}

/**
 * La definición con esos elementos de un campo juntos en un grupo, como el «Agrupar» de Excel:
 * el campo de los grupos se pone delante del suyo, o se suma al que ya hubiera en ese eje. Si
 * lo elegido son grupos, se funden en uno. null si no se puede: un campo que ya se agrupa por
 * fechas o por intervalos, o menos de dos elementos.
 */
export function agrupar<T extends PivotDef>(
  d: T,
  { axis, i }: Omit<PivotElement, 'key'>,
  keys: readonly string[],
  name: string,
): T | null {
  const ref = d[axis][i];
  if (!ref || ref.date || ref.bin || new Set(keys).size < 2) return null;
  const suyos = (k: string): string[] => ref.groups?.find((g) => `g:${g.name}` === k)?.items ?? [k];
  const items = [...new Set(keys.flatMap(suyos))];
  const con = (r: PivotFieldRef): PivotFieldRef => ({
    ...r,
    groups: [
      ...(r.groups ?? [])
        .map((g) => ({ ...g, items: g.items.filter((x) => !items.includes(x)) }))
        .filter((g) => g.items.length > 0),
      { name, items },
    ],
  });
  const ya = d[axis].findIndex((r) => r.field === ref.field && r.groups);
  return {
    ...d,
    [axis]:
      ya >= 0
        ? d[axis].map((r, k) => (k === ya ? con(r) : r))
        : [...d[axis].slice(0, i), con({ field: ref.field }), ...d[axis].slice(i)],
  };
}

/**
 * La definición sin ese grupo. Al irse el último, o si el campo se agrupaba por fechas o por
 * intervalos, el campo vuelve a sus elementos y queda una vez en el eje. null si no agrupa.
 */
export function desagrupar<T extends PivotDef>(d: T, { axis, i, key }: PivotElement): T | null {
  const ref = d[axis][i];
  const grupo = ref?.groups?.some((g) => `g:${g.name}` === key);
  if (!ref || !(grupo || ref.date || ref.bin)) return null;
  const groups = ref.groups?.filter((g) => `g:${g.name}` !== key) ?? [];
  if (groups.length > 0)
    return { ...d, [axis]: d[axis].map((r, k) => (k === i ? { ...r, groups } : r)) };
  const suelto = (r: PivotFieldRef): boolean => !r.date && !r.bin && !r.groups;
  const suyos = d[axis].filter((r) => r.field === ref.field && (ref.groups ? r === ref : true));
  const queda = d[axis].some((r) => r.field === ref.field && suelto(r));
  return {
    ...d,
    [axis]: d[axis].flatMap((r) => {
      if (!suyos.includes(r) || suelto(r)) return [r];
      return !queda && r === suyos[0] ? [{ field: r.field }] : [];
    }),
  };
}

/** Lo que resume una casilla: un registro del origen (`r`) o lo que da un elemento calculado
 *  en una combinación de los demás campos (`mas`, un resultado por campo leído). */
interface Hoja {
  /** Sus elementos en los campos de filas y, detrás, en los de columnas. */
  items: Item[];
  r?: readonly CellValue[];
  mas?: (number | string)[];
}

function montar(
  grid: readonly (readonly CellValue[])[],
  def: PivotDef,
  labels: PivotLabels,
): {
  out: PivotGrid;
  detalle: (r: number, c: number) => number[] | null;
  elemento: (r: number, c: number) => PivotElement | null;
} {
  const header = grid[0] ?? [];
  const width = header.length;
  const valid = (r: PivotFieldRef): boolean =>
    Number.isInteger(r.field) && r.field >= 0 && r.field < width;
  const values = pivotValues(def, width);
  // `by` cuenta los valores de la definición; el de uno que no está en el origen no vale.
  const valor = (by: number): number => {
    const v = def.values[by];
    return v ? values.indexOf(v) : -1;
  };
  const enEje = (l: PivotFieldRef[]): PivotFieldRef[] =>
    l.filter(valid).map(({ by, ...ref }) => {
      const i = by === undefined ? -1 : valor(by);
      return i < 0 ? ref : { ...ref, by: i };
    });
  const rows = enEje(def.rows);
  const cols = enEje(def.cols);
  const filters = (def.filters ?? []).filter(valid);
  // El filtro oculto de un campo que ya está en la tabla duerme: manda el de la tabla.
  const placed = new Set([...filters, ...rows, ...cols].map((r) => r.field));
  const hiddenFilters = (def.hiddenFilters ?? []).filter((r) => valid(r) && !placed.has(r.field));
  const subtotals = def.subtotals !== false;
  const name = (f: number): string => labels.show(header[f] ?? '', -1);

  const lleno = (r: readonly CellValue[]): boolean =>
    r.some((v) => !(typeof v === 'string' && v === ''));
  const body = grid.slice(1).filter(lleno);
  const cell = (r: readonly CellValue[], f: number): CellValue => r[f] ?? '';

  // Registros que pasan los filtros del informe, los ocultos y los de fechas. Los elementos
  // ocultos de filas y columnas se quitan después: siguen contando para uno calculado.
  const ejes = [...rows, ...cols];
  const hiding = [...filters, ...hiddenFilters].filter((r) => (r.hidden?.length ?? 0) > 0);
  const fechas = (def.dateFilters ?? []).filter((f) => f.field >= 0 && f.field < width);
  const enFecha = (v: CellValue, f: PivotDateFilter): boolean =>
    typeof v === 'number' && v >= f.from && v < f.to + 1;
  const registros = body.filter(
    (r) =>
      hiding.every((ref) => !ref.hidden!.includes(itemOf(cell(r, ref.field), ref, labels).key)) &&
      fechas.every((f) => enFecha(cell(r, f.field), f)) &&
      ejes.every((ref) => !ref.when || pasaFecha(cell(r, ref.field), ref.when, labels.today)),
  );

  // Lo que lee cada valor: su campo o, si es calculado, los de su fórmula. Todos seguidos.
  const nombres = header.map((_, f) => name(f));
  const calculos = values.map((v) =>
    v.formula === undefined ? null : calculoDe(v.formula, nombres),
  );
  const leidos = values.map((v, i) => calculos[i]?.fields ?? [v.field]);
  const campos = leidos.flat();
  const desde = leidos.map((_, i) => leidos.slice(0, i).flat().length);
  const nuevos = (): Acc[] => campos.map(() => ({ records: 0, filled: 0, nums: [] }));
  const anotarEn = (l: Acc[], { r, mas }: Hoja): void =>
    campos.forEach((f, k) => {
      if (r) return anotar(l[k]!, cell(r, f));
      const x = mas![k]!;
      if (typeof x === 'string') l[k]!.err ??= x;
      (l[k]!.mas ??= []).push(typeof x === 'string' ? 0 : x);
    });
  /** Lo que da el valor `i` con esos registros. null si no hay ninguno. */
  const resumen = (l: readonly Acc[] | undefined, i: number): number | string | null => {
    const c = calculos[i];
    if (!l || !c) return summarize(l?.[desde[i]!], values[i]!.fn);
    const sumas = c.fields.map((_, k) => summarize(l[desde[i]! + k], 'sum')!);
    return sumas.find((s) => typeof s === 'string') ?? c.valor(sumas as number[]);
  };

  /** El primer elemento de cada eje en `Hoja.items`. */
  const inicio = { rows: 0, cols: rows.length };
  let kept: Hoja[] = registros.map((r) => ({
    items: ejes.map((ref) => itemOf(cell(r, ref.field), ref, labels)),
    r,
  }));
  // Los elementos calculados, por orden: cada uno puede usar los de antes. En cada combinación
  // de los demás campos, la fórmula con lo que da cada elemento ahí; el que no está vale cero.
  const fnDe = leidos.flatMap((l, i) => l.map(() => (calculos[i] ? 'sum' : values[i]!.fn)));
  ejes.forEach((ref, d) => {
    for (const { name: nombre, formula } of ref.calc ?? []) {
      const grupos = new Map<string, { h: Hoja; por: Map<string, Acc[]> }>();
      const suyos = new Set<string>();
      for (const h of kept) {
        const otros = h.items.map((it, k) => (k === d ? '' : it.key)).join(SEP);
        let g = grupos.get(otros);
        if (!g) grupos.set(otros, (g = { h, por: new Map() }));
        // Un elemento se cita por su nombre, también el que es calculado.
        const it = h.items[d]!;
        const k = it.rank === 1 ? it.text : it.key;
        let a = g.por.get(k);
        if (!a) g.por.set(k, (a = nuevos()));
        anotarEn(a, h);
        suyos.add(k);
      }
      const citables = [...suyos];
      for (const r of body) citables.push(itemOf(cell(r, ref.field), ref, labels).key);
      const calculo = calculoDe(formula, citables);
      for (const { h, por } of grupos.values()) {
        const citados = calculo.fields.map((f) => por.get(citables[f]!));
        if (citados.length > 0 && citados.every((a) => !a)) continue;
        const mas = campos.map((_, k) => {
          const vale = citados.map((a) => summarize(a?.[k], fnDe[k]!) ?? 0);
          return vale.find((x) => typeof x === 'string') ?? calculo.valor(vale as number[]);
        });
        const items = h.items.map((it, k) => (k === d ? itemCalculado(nombre) : it));
        kept.push({ items, mas });
      }
    }
  });
  kept = kept.filter((h) =>
    ejes.every((ref, d) => {
      const it = h.items[d]!;
      if (ref.hidden?.includes(it.key)) return false;
      return !ref.text || pasaTexto(rotuloDe(it, ref.field, labels), ref.text);
    }),
  );

  const claves = (h: Hoja, desde: number, n: number): string[] =>
    h.items.slice(desde, desde + n).map((it) => it.key);
  // Los filtros por valor, de fuera adentro: cada uno mira lo que dejó el anterior, y cada
  // grupo del campo de fuera decide sobre los suyos.
  for (const eje of ['rows', 'cols'] as const) {
    (eje === 'rows' ? rows : cols).forEach((ref, d) => {
      const i = ref.where ? valor(ref.where.by) : -1;
      if (!ref.where || i < 0) return;
      const grupos = new Map<string, Map<string, Acc[]>>();
      const sitio = (h: Hoja): [string, string] => {
        const k = claves(h, inicio[eje], d + 1);
        return [k.slice(0, d).join(SEP), k[d]!];
      };
      for (const r of kept) {
        const [g, k] = sitio(r);
        let m = grupos.get(g);
        if (!m) grupos.set(g, (m = new Map<string, Acc[]>()));
        let a = m.get(k);
        if (!a) m.set(k, (a = nuevos()));
        anotarEn(a, r);
      }
      const quedan = new Map(
        [...grupos].map(([g, m]) => {
          const vale = new Map([...m].map(([k, a]) => [k, resumen(a, i)]));
          return [g, new Set(pasan(vale, ref.where!))];
        }),
      );
      kept = kept.filter((r) => {
        const [g, k] = sitio(r);
        return quedan.get(g)!.has(k);
      });
    });
  }

  const rowRoot = newNode(null, null);
  const colRoot = newNode(null, null);
  const accs = new Map<string, Acc[]>();
  const acc = (k: string): Acc[] => {
    let a = accs.get(k);
    if (!a) {
      a = nuevos();
      accs.set(k, a);
    }
    return a;
  };
  for (const h of kept) {
    const ri = h.items.slice(0, rows.length);
    const ci = h.items.slice(rows.length);
    insertPath(rowRoot, ri);
    insertPath(colRoot, ci);
    for (let a = 0; a <= ri.length; a++) {
      const rk = ri
        .slice(0, a)
        .map((i) => i.key)
        .join(SEP);
      for (let b = 0; b <= ci.length; b++) {
        const ck = ci
          .slice(0, b)
          .map((i) => i.key)
          .join(SEP);
        anotarEn(acc(`${a}${SEP}${rk}${SEP}${SEP}${b}${SEP}${ck}`), h);
      }
    }
  }
  const keyOf = (n: Node): string => `${n.depth}${SEP}${n.path}`;
  const lee = (rk: string, ck: string, i: number): number | string | null =>
    resumen(accs.get(`${rk}${SEP}${SEP}${ck}`), i);
  const raw = (rs: Node, cs: Node, i: number): number | string | null =>
    lee(keyOf(rs), keyOf(cs), i);
  sortTree(rowRoot, rows, (n, by) => raw(n, colRoot, by));
  sortTree(colRoot, cols, (n, by) => raw(rowRoot, n, by));

  const rowSlots = slotsOf(rowRoot, rows.length, {
    subtotals,
    grand: def.grandRows !== false,
    abre: def.layout !== undefined,
    arriba: def.subtotalsTop === true,
    blank: def.blank === true,
  });
  const colSlots = slotsOf(colRoot, cols.length, { subtotals, grand: def.grandCols !== false });

  /** Lo que vale cada elemento del campo base en la línea de una casilla, con lo demás igual;
   *  su acumulado, y el puesto de cada valor (los empatados comparten el suyo). */
  interface Familia {
    vals: (number | string | null)[];
    run: (number | string | null)[];
    puestos: Map<number, number>;
  }
  const familias = new Map<string, Familia>();
  const familia = (
    clave: string,
    hermanos: Node[],
    de: (h: Node) => Familia['vals'][0],
  ): Familia => {
    let f = familias.get(clave);
    if (!f) {
      const vals = hermanos.map(de);
      let s: number | string | null = null;
      const run = vals.map((v) => {
        if (typeof s !== 'string' && v !== null) s = typeof v === 'string' ? v : (s ?? 0) + v;
        return s;
      });
      const nums = vals.filter((v) => typeof v === 'number');
      const puestos = new Map(
        [...new Set(nums)].sort((a, b) => a - b).map((v, i): [number, number] => [v, i + 1]),
      );
      familias.set(clave, (f = { vals, run, puestos }));
    }
    return f;
  };
  const parte = (v: number, base: number | string | null): number | string =>
    typeof base === 'string' ? base : base === null ? '#NULL!' : base === 0 ? '#DIV/0!' : v / base;

  /** La casilla contra su campo base (PIVOT_SHOWS_BASE). null = vacía. */
  const contraBase = (rs: Slot, cs: Slot, i: number): number | string | null => {
    const { base: b, show } = values[i]!;
    const es = (r: PivotFieldRef): boolean =>
      r.field === b?.field && r.date === b.date && !r.groups === !b.group;
    const enFila = rows.findIndex(es);
    const d = enFila >= 0 ? enFila : cols.findIndex(es);
    if (!b || d < 0) return raw(rs.node, cs.node, i) === null ? null : '#N/A';
    const { line } = enFila >= 0 ? rs : cs;
    if (line.length <= d) return null; // un total por encima del campo base
    const otro = keyOf((enFila >= 0 ? cs : rs).node);
    const own = line.map((n) => n.item!.key);
    const con = (k: string): string[] => own.map((x, j) => (j === d ? k : x));
    const en = (k: string[]): number | string | null => {
      const clave = `${k.length}${SEP}${k.join(SEP)}`;
      return enFila >= 0 ? lee(clave, otro, i) : lee(otro, clave, i);
    };
    const v = en(own);
    if (typeof v === 'string') return v;
    if (show === 'pctParentOf') return v === null ? null : parte(v, en(own.slice(0, d + 1)));
    const nodo = line[d]!;
    const hermanos = (d > 0 ? line[d - 1]! : enFila >= 0 ? rowRoot : colRoot).sorted!;
    const de = (h: Node): number | string | null => en(con(h.item!.key));
    if (show === 'pctOf' || show === 'diff' || show === 'pctDiff') {
      const ref =
        b.item === undefined
          ? hermanos[nodo.pos + (b.to === 'next' ? 1 : -1)]
          : hermanos.find((h) => h.item!.key === b.item);
      if (!ref && b.item !== undefined) return v === null ? null : '#N/A';
      if (!ref || ref === nodo) return show === 'pctOf' && v !== null ? 1 : null;
      const base = de(ref);
      if (v === null && base === null) return null;
      if (show === 'pctOf') return parte(v ?? 0, base);
      const resta = typeof base === 'string' ? base : (v ?? 0) - (base ?? 0);
      return show === 'diff' || typeof resta === 'string' ? resta : parte(resta, base);
    }
    const f = familia([i, d, con('').join(SEP), otro].join(SEP + SEP), hermanos, de);
    if (show === 'running') return f.run[nodo.pos]!;
    if (show === 'pctRunning') {
      const s = f.run[nodo.pos]!;
      return typeof s === 'number' ? parte(s, f.run.at(-1)!) : s;
    }
    if (v === null) return null;
    const p = f.puestos.get(v)!;
    return show === 'rankAsc' ? p : f.puestos.size + 1 - p;
  };

  const parentOf = (s: Slot, root: Node): Node => s.line.at(-2) ?? root;
  const shown = (rs: Slot, cs: Slot, i: number): PivotCell | null => {
    if (rs.kind === 'head' || rs.kind === 'blank') return null;
    const vr = values[i]!;
    const show = vr.show ?? 'normal';
    const conBase = PIVOT_SHOWS_BASE.includes(show);
    const v = conBase ? contraBase(rs, cs, i) : raw(rs.node, cs.node, i);
    if (v === null) return null;
    // Sin campos en columnas, la única columna de valores no es un total: no va en negrita.
    const bold = rs.kind !== 'leaf' || (cs.kind !== 'leaf' && cols.length > 0);
    const out = (x: string | number, fmt?: NonNullable<PivotCell['fmt']>): PivotCell => ({
      v: x,
      ...(bold && { bold }),
      ...(fmt && { fmt }),
    });
    if (show === 'rankAsc' || show === 'rankDesc') return out(v);
    if (conBase) return out(v, show.startsWith('pct') ? { pct: true } : { value: i });
    if (show === 'normal' || typeof v === 'string') return out(v, { value: i });
    const total = raw(rowRoot, colRoot, i);
    const fila = raw(rs.node, colRoot, i);
    const columna = raw(rowRoot, cs.node, i);
    if (show === 'index') {
      const abajo = Number(fila) * Number(columna);
      return out(typeof total !== 'number' || !abajo ? '#DIV/0!' : (v * total) / abajo, {
        value: i,
      });
    }
    const base =
      show === 'pctGrand'
        ? total
        : show === 'pctCol'
          ? columna
          : show === 'pctRow'
            ? fila
            : show === 'pctParentCol'
              ? raw(rs.node, parentOf(cs, colRoot), i)
              : raw(parentOf(rs, rowRoot), cs.node, i);
    if (typeof base !== 'number' || base === 0) return out('#DIV/0!', { pct: true });
    return out(v / base, { pct: true });
  };

  const out: PivotGrid = [];
  const compacto = def.layout === 'compact';
  // En el compacto no hay columnas que rellenar.
  const repite = def.repeat === true && !compacto;
  const L = compacto ? 1 : Math.max(rows.length, 1);
  const V = values.length;
  const valueCols = V === 0 ? 0 : colSlots.length * V;
  const W = Math.max(L + valueCols, filters.length > 0 ? 2 : 1);
  const blankRow = (): (PivotCell | null)[] => new Array<PivotCell | null>(W).fill(null);
  const text = (it: Item, field: number): string => rotuloDe(it, field, labels);
  const labelCell = (it: Item, field: number): PivotCell =>
    it.raw ? { v: it.label, fmt: { field } } : { v: it.label };
  const nombresDeFilas = (line: (PivotCell | null)[]): void => {
    if (compacto && rows.length > 0) line[0] = { v: labels.rowLabels, bold: true };
    else rows.forEach((ref, i) => (line[i] = { v: name(ref.field), bold: true }));
  };
  const valueName = (i: number): string => pivotValueName(values[i]!, labels, name);

  // Filtros del informe.
  if (filters.length > 0) {
    for (const ref of filters) {
      const line = blankRow();
      line[0] = { v: name(ref.field) };
      const keys = new Map<string, Item>();
      for (const r of body) {
        const it = itemOf(cell(r, ref.field), ref, labels);
        keys.set(it.key, it);
      }
      const visible = [...keys.values()].filter((it) => !(ref.hidden ?? []).includes(it.key));
      line[1] =
        (ref.hidden?.length ?? 0) === 0
          ? { v: labels.all }
          : visible.length === 1
            ? labelCell(visible[0]!, ref.field)
            : { v: labels.multiple };
      out.push(line);
    }
    out.push(blankRow());
  }

  // Encabezado.
  const cabeza = out.length;
  if (cols.length === 0) {
    const line = blankRow();
    nombresDeFilas(line);
    for (let i = 0; i < V; i++) line[L + i] = { v: valueName(i), bold: true };
    out.push(line);
  } else {
    for (let d = 0; d < cols.length; d++) {
      const line = blankRow();
      if (d === 0 && V === 1) line[0] = { v: valueName(0), bold: true };
      colSlots.forEach((cs, s) => {
        const x = L + s * V;
        if (V === 0) return;
        if (cs.kind === 'grand') {
          if (d === 0) line[x] = { v: labels.grand, bold: true };
          return;
        }
        if (cs.kind === 'sub' && cs.node.depth === d + 1) {
          line[x] = { v: labels.totalOf(text(cs.node.item!, cols[d]!.field)), bold: true };
          return;
        }
        if (d < cs.line.length && (repite || firstAt(colSlots[s - 1], cs, d)))
          line[x] = { ...labelCell(cs.line[d]!.item!, cols[d]!.field), bold: true };
      });
      out.push(line);
    }
    const line = blankRow();
    nombresDeFilas(line);
    if (V > 1) {
      colSlots.forEach((_, s) => {
        for (let i = 0; i < V; i++) line[L + s * V + i] = { v: valueName(i), bold: true };
      });
    }
    out.push(line);
  }

  // Cuerpo.
  const arriba = out.length;
  let antes: Slot | undefined;
  rowSlots.forEach((rs) => {
    const line = blankRow();
    const ultimo = rs.line.length - 1;
    if (rs.kind === 'grand') line[0] = { v: labels.grand, bold: true };
    rs.line.forEach((n, d) => {
      const { field } = rows[d]!;
      if (d === ultimo && rs.kind === 'sub')
        line[compacto ? 0 : d] = { v: labels.totalOf(text(n.item!, field)), bold: true };
      else if (d === ultimo || (!compacto && (repite || firstAt(antes, rs, d))))
        line[compacto ? 0 : d] = {
          ...labelCell(n.item!, field),
          ...(rs.kind !== 'leaf' && d === ultimo && { bold: true as const }),
        };
      if (compacto && d === ultimo && d > 0) line[0]!.indent = d;
    });
    if (rs.kind !== 'blank') antes = rs;
    colSlots.forEach((cs, s) => {
      for (let i = 0; i < V; i++) line[L + s * V + i] = shown(rs, cs, i);
    });
    out.push(line);
  });

  const detalle = (r: number, c: number): number[] | null => {
    const rs = rowSlots[r - arriba];
    const cs = V > 0 && c >= L ? colSlots[Math.floor((c - L) / V)] : undefined;
    if (!rs || !cs) return null;
    const dentro = (h: Hoja, eje: 'rows' | 'cols', s: Slot): boolean =>
      claves(h, inicio[eje], s.line.length).every((k, d) => k === s.line[d]!.item!.key);
    const suyos = new Set(
      kept.filter((h) => dentro(h, 'rows', rs) && dentro(h, 'cols', cs)).map((h) => h.r),
    );
    const filas = grid.flatMap((x, i) => (i > 0 && suyos.has(x) ? [i] : []));
    // Lo que solo sale de un elemento calculado no tiene registros que enseñar.
    return filas.length > 0 ? filas : null;
  };
  const elemento = (r: number, c: number): PivotElement | null => {
    const enFila = c < L;
    const s = enFila ? rowSlots[r - arriba] : V > 0 ? colSlots[Math.floor((c - L) / V)] : undefined;
    const d = enFila ? (compacto ? (s?.line.length ?? 0) - 1 : c) : r - cabeza;
    // En la fila de un grupo —la que lo abre o la de su subtotal— el rótulo es el suyo.
    if (!s || d < 0 || (s.kind !== 'leaf' && d !== s.line.length - 1)) return null;
    const axis = enFila ? 'rows' : 'cols';
    const key = s.line[d]?.item!.key;
    const suyo = def[axis].filter(valid)[d];
    // Un elemento calculado no se agrupa.
    if (key === undefined || !suyo || (suyo.calc && key.startsWith('c:'))) return null;
    return { axis, i: def[axis].indexOf(suyo), key };
  };
  return { out, detalle, elemento };
}

/* ---------- Lo que se guarda en la hoja ---------- */

/** Una tabla dinámica de la hoja: su definición, de dónde lee y dónde escribe. */
export interface SheetPivot extends PivotDef {
  /** Nombre, único en la hoja («TablaDinámica1»). */
  name: string;
  /** Rango del origen con su fila de encabezados («A1:F40»). */
  source: string;
  /** Hoja del origen; ausente = la misma. */
  sourceSheet?: string;
  /** Esquina de arriba a la izquierda de la tabla («H1»). */
  anchor: string;
  /** Lo que ocupó la última vez que se escribió: se vacía al actualizar. */
  range?: string;
}

export const PIVOT_FNS: readonly PivotFn[] = [
  'sum',
  'count',
  'avg',
  'max',
  'min',
  'product',
  'countNums',
  'stdev',
  'stdevp',
  'var',
  'varp',
];
/** Las que no se pueden calcular con un elemento calculado en la tabla. */
export const PIVOT_FNS_SIN_CALCULO: readonly PivotFn[] = ['avg', 'stdev', 'stdevp', 'var', 'varp'];
export const PIVOT_SHOWS: readonly PivotShow[] = [
  'normal',
  'pctGrand',
  'pctCol',
  'pctRow',
  'pctParent',
  'pctParentCol',
  'pctParentOf',
  'pctOf',
  'diff',
  'pctDiff',
  'running',
  'pctRunning',
  'rankAsc',
  'rankDesc',
  'index',
];
/** Los que se calculan sobre un campo base, y de ellos los que además comparan con uno de
 *  sus elementos. */
export const PIVOT_SHOWS_BASE: readonly PivotShow[] = [
  'pctParentOf',
  'pctOf',
  'diff',
  'pctDiff',
  'running',
  'pctRunning',
  'rankAsc',
  'rankDesc',
];
export const PIVOT_SHOWS_ITEM: readonly PivotShow[] = ['pctOf', 'diff', 'pctDiff'];
export const PIVOT_WHERE_OPS: readonly PivotWhereOp[] = [
  'top',
  'bottom',
  'topPct',
  'bottomPct',
  'topSum',
  'bottomSum',
  'gt',
  'ge',
  'lt',
  'le',
  'eq',
  'ne',
  'between',
  'notBetween',
];
export const PIVOT_TEXT_OPS: readonly PivotTextOp[] = [
  'is',
  'isNot',
  'begins',
  'notBegins',
  'ends',
  'notEnds',
  'contains',
  'notContains',
];
export const PIVOT_WHEN_OPS: readonly PivotWhenOp[] = [
  'on',
  'notOn',
  'before',
  'beforeOn',
  'after',
  'afterOn',
  'between',
  'notBetween',
  ...PERIODOS_FILTRO,
];
export const PIVOT_DATES: readonly PivotDate[] = ['years', 'quarters', 'months', 'days'];

/** Un índice de la definición: un entero no negativo, o null. */
const indice = (v: unknown): number | null =>
  typeof v === 'number' && Number.isInteger(v) && v >= 0 && v < 2 ** 31 ? v : null;

/** El filtro por valor, o null si no vale: «entre» pide sus dos límites, y los N superiores,
 *  un número positivo (entero si son elementos). */
function sanitizeWhere(raw: unknown): PivotWhere | null {
  if (!raw || typeof raw !== 'object') return null;
  const { by, op, n, m } = raw as Record<string, unknown>;
  const i = indice(by);
  if (i === null || !PIVOT_WHERE_OPS.includes(op as PivotWhereOp)) return null;
  if (typeof n !== 'number' || !Number.isFinite(n)) return null;
  const o = op as PivotWhereOp;
  if (/^(top|bottom)/.test(o) && !(n > 0)) return null;
  if ((o === 'top' || o === 'bottom') && !Number.isInteger(n)) return null;
  if (o !== 'between' && o !== 'notBetween') return { by: i, op: o, n };
  return typeof m === 'number' && Number.isFinite(m) ? { by: i, op: o, n, m } : null;
}

function sanitizeBase(raw: unknown): PivotBase | null {
  if (!raw || typeof raw !== 'object') return null;
  const r = raw as Record<string, unknown>;
  const field = indice(r['field']);
  if (field === null) return null;
  const out: PivotBase = { field };
  if (PIVOT_DATES.includes(r['date'] as PivotDate)) out.date = r['date'] as PivotDate;
  if (r['group'] === true) out.group = true;
  if (typeof r['item'] === 'string') out.item = r['item'];
  else if (r['to'] === 'next') out.to = 'next';
  return out;
}

/** Un nombre: sin espacios de sobra y con 120 caracteres como mucho; '' si no lo hay. */
const nombreDe = (v: unknown): string => (typeof v === 'string' ? v.trim().slice(0, 120) : '');

const textos = (v: unknown): string[] =>
  Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];

/** Los grupos a mano que valen: con nombre propio y algún elemento que no esté ya en otro. */
function sanitizeGroups(raw: unknown): PivotGroup[] {
  const out: PivotGroup[] = [];
  const puestos = new Set<string>();
  for (const g of Array.isArray(raw) ? (raw as unknown[]) : []) {
    const { name, items } = (g ?? {}) as Record<string, unknown>;
    const n = nombreDe(name);
    const suyos = [...new Set(textos(items))].filter((x) => !puestos.has(x));
    if (n === '' || suyos.length === 0 || out.some((x) => x.name === n)) continue;
    suyos.forEach((x) => puestos.add(x));
    out.push({ name: n, items: suyos });
  }
  return out;
}

function sanitizeText(raw: unknown): PivotFieldRef['text'] | null {
  if (!raw || typeof raw !== 'object') return null;
  const { op, v } = raw as Record<string, unknown>;
  if (!PIVOT_TEXT_OPS.includes(op as PivotTextOp) || typeof v !== 'string' || v === '') return null;
  return { op: op as PivotTextOp, v };
}

/** El filtro de fechas, o null si no vale: los que comparan piden sus días. */
function sanitizeWhen(raw: unknown): PivotWhen | null {
  if (!raw || typeof raw !== 'object') return null;
  const { op, a, b } = raw as Record<string, unknown>;
  if (!PIVOT_WHEN_OPS.includes(op as PivotWhenOp)) return null;
  const o = op as PivotWhenOp;
  if ((PERIODOS_FILTRO as readonly string[]).includes(o)) return { op: o };
  if (!esFecha(a)) return null;
  if (o !== 'between' && o !== 'notBetween') return { op: o, a: Math.floor(a) };
  return esFecha(b) ? { op: o, a: Math.floor(a), b: Math.floor(b) } : null;
}

/** Una fórmula de un campo o un elemento calculado, o '' si no lo es. */
function formulaDe(raw: unknown): string {
  const f = typeof raw === 'string' ? raw.trim() : '';
  return /^=\s*\S/.test(f) && f.length <= 8192 ? f : '';
}

/** Los elementos calculados que valen: con nombre propio y fórmula. */
function sanitizeCalc(raw: unknown): PivotCalcItem[] {
  const out: PivotCalcItem[] = [];
  for (const c of Array.isArray(raw) ? (raw as unknown[]) : []) {
    const r = (c ?? {}) as Record<string, unknown>;
    const [name, formula] = [nombreDe(r['name']), formulaDe(r['formula'])];
    if (name !== '' && formula !== '' && !out.some((x) => x.name === name))
      out.push({ name, formula });
  }
  return out;
}

function sanitizeFieldRef(raw: unknown): PivotFieldRef | null {
  if (!raw || typeof raw !== 'object') return null;
  const r = raw as Record<string, unknown>;
  const field = Math.trunc(Number(r['field']));
  if (!Number.isInteger(field) || field < 0) return null;
  const out: PivotFieldRef = { field };
  const groups = sanitizeGroups(r['groups']);
  if (groups.length > 0) out.groups = groups;
  else if (PIVOT_DATES.includes(r['date'] as PivotDate)) out.date = r['date'] as PivotDate;
  const bin = out.groups ? undefined : (r['bin'] as Record<string, unknown> | undefined);
  if (bin && typeof bin === 'object') {
    const [start, end, step] = [Number(bin['start']), Number(bin['end']), Number(bin['step'])];
    if ([start, end, step].every(Number.isFinite) && step > 0 && end >= start)
      out.bin = { start, end, step };
  }
  if (r['order'] === 'desc') out.order = 'desc';
  const by = indice(r['by']);
  if (by !== null) out.by = by;
  const hidden = textos(r['hidden']);
  if (hidden.length > 0) out.hidden = hidden;
  const where = sanitizeWhere(r['where']);
  if (where) out.where = where;
  const text = sanitizeText(r['text']);
  if (text) out.text = text;
  const when = sanitizeWhen(r['when']);
  if (when) out.when = when;
  const calc = out.groups || out.date || out.bin ? [] : sanitizeCalc(r['calc']);
  if (calc.length > 0) out.calc = calc;
  return out;
}

function sanitizeValueRef(raw: unknown): PivotValueRef | null {
  if (!raw || typeof raw !== 'object') return null;
  const r = raw as Record<string, unknown>;
  const formula = formulaDe(r['formula']);
  const calculado = formula !== '';
  const field = calculado ? 0 : Math.trunc(Number(r['field']));
  if (!Number.isInteger(field) || field < 0) return null;
  const fn = !calculado && PIVOT_FNS.includes(r['fn'] as PivotFn) ? (r['fn'] as PivotFn) : 'sum';
  const out: PivotValueRef = { field, fn };
  if (calculado) out.formula = formula;
  if (PIVOT_SHOWS.includes(r['show'] as PivotShow) && r['show'] !== 'normal')
    out.show = r['show'] as PivotShow;
  const base = out.show && PIVOT_SHOWS_BASE.includes(out.show) ? sanitizeBase(r['base']) : null;
  if (base) out.base = base;
  const name = nombreDe(r['name']);
  if (name !== '') out.name = name;
  const fmt = sanitizeNumFmt(r['fmt']);
  if (fmt) out.fmt = fmt;
  return out;
}

const list = <T>(raw: unknown, f: (x: unknown) => T | null): T[] =>
  Array.isArray(raw) ? raw.map(f).filter((x): x is T => x !== null) : [];

/** La tabla dinámica leída del documento, o null si no vale. Lo que no se entiende de
 *  un campo se descarta; sin nombre, origen o esquina, la tabla entera. */
export function sanitizePivot(raw: unknown): SheetPivot | null {
  if (!raw || typeof raw !== 'object') return null;
  const r = raw as Record<string, unknown>;
  const name = typeof r['name'] === 'string' ? r['name'].trim() : '';
  const source = typeof r['source'] === 'string' ? r['source'].trim().toUpperCase() : '';
  const anchor = typeof r['anchor'] === 'string' ? r['anchor'].trim().toUpperCase() : '';
  if (name === '' || !parseRangeRef(source) || !parseRangeRef(anchor)) return null;
  const out: SheetPivot = {
    name: name.slice(0, 120),
    source,
    anchor,
    rows: list(r['rows'], sanitizeFieldRef),
    cols: list(r['cols'], sanitizeFieldRef),
    values: list(r['values'], sanitizeValueRef),
  };
  const filters = list(r['filters'], sanitizeFieldRef);
  if (filters.length > 0) out.filters = filters;
  // Un filtro oculto sin nada oculto no filtra: no se guarda.
  const hiddenFilters = list(r['hiddenFilters'], sanitizeFieldRef).filter((f) => f.hidden);
  if (hiddenFilters.length > 0) out.hiddenFilters = hiddenFilters;
  const dateFilters = list(r['dateFilters'], sanitizeDateFilter);
  if (dateFilters.length > 0) out.dateFilters = dateFilters;
  if (typeof r['sourceSheet'] === 'string' && r['sourceSheet'] !== '')
    out.sourceSheet = r['sourceSheet'];
  if (r['grandRows'] === false) out.grandRows = false;
  if (r['grandCols'] === false) out.grandCols = false;
  if (r['subtotals'] === false) out.subtotals = false;
  if (r['layout'] === 'compact' || r['layout'] === 'outline') out.layout = r['layout'];
  for (const k of ['subtotalsTop', 'repeat', 'blank', 'bandRows', 'bandCols'] as const)
    if (r[k] === true) out[k] = true;
  if (TABLE_STYLES.some((x) => x.id === r['style'])) out.style = r['style'] as string;
  if (typeof r['range'] === 'string' && parseRangeRef(r['range']))
    out.range = r['range'].toUpperCase();
  return out;
}

/** La definición con los valores que dice `orden` (sus sitios de ahora): el orden y el filtro
 *  por valor de un campo siguen al suyo, y se van con él si se quita. */
export function conValores<T extends PivotDef>(d: T, orden: readonly number[]): T {
  const campos = (l: PivotFieldRef[]): PivotFieldRef[] =>
    l.map(({ by, where, ...resto }) => {
      const b = by === undefined ? -1 : orden.indexOf(by);
      const w = where ? orden.indexOf(where.by) : -1;
      return {
        ...resto,
        ...(b >= 0 && { by: b }),
        ...(where && w >= 0 && { where: { ...where, by: w } }),
      };
    });
  return {
    ...d,
    rows: campos(d.rows),
    cols: campos(d.cols),
    values: orden.flatMap((i) => d.values[i] ?? []),
  };
}

/** El siguiente nombre libre: «TablaDinámica1», «TablaDinámica2»… (el prefijo, traducido). */
export function nextPivotName(prefix: string, taken: readonly string[]): string {
  for (let i = 1; ; i++) if (!taken.includes(`${prefix}${i}`)) return `${prefix}${i}`;
}

/** Los elementos distintos de un campo del origen, en el orden de la tabla: su clave
 *  (lo que se guarda en `hidden`) y su rótulo. Para la lista de «elementos que se ven». */
export function pivotItems(
  grid: readonly (readonly CellValue[])[],
  ref: PivotFieldRef,
  labels: PivotLabels,
): { key: string; label: string }[] {
  const seen = new Map<string, Item>();
  for (const c of ref.calc ?? []) seen.set(`c:${c.name}`, itemCalculado(c.name));
  for (const r of grid.slice(1)) {
    if (!r.some((v) => !(typeof v === 'string' && v === ''))) continue;
    const it = itemOf(r[ref.field] ?? '', ref, labels);
    if (!seen.has(it.key)) seen.set(it.key, it);
  }
  return [...seen.values()]
    .sort((a, b) => compareItems(a, b, ref.order === 'desc'))
    .map((it) => ({ key: it.key, label: rotuloDe(it, ref.field, labels) }));
}
