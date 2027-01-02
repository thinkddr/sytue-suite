/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Motor de fórmulas: mantiene el grid de una o varias hojas, parsea las celdas
 * «=», resuelve referencias y rangos, evalúa en orden topológico (por recursión
 * memorizada) recalculando solo lo sucio, y detecta ciclos → #CIRC!.
 * Código original (clean-room), semántica OpenFormula / ECMA-376.
 */
import {
  parseFormula,
  parseCellWord,
  numToCol,
  type AstNode,
  type BinOp,
  type CellRef,
} from './parser.js';
import {
  ERR,
  isError,
  coerceBoolean,
  coerceNumber,
  coerceText,
  compareValues,
  formatNumber,
  FormulaError,
  type CellValue,
  sinVacia,
  sinVacias,
  type Valor,
  VACIA,
  Vacia,
  valorLiteral,
} from './values.js';
import { registroParaMotor } from './perezosas.js';
import { groupBy, pivotBy } from './functions/agrupar.js';
import { refDeIndex, refDeIndirect, refDeOffset } from './refs.js';
import type { Agregador } from './functions/agrupar.js';
import { matrizDe } from './registry.js';
import { Rangos, type Rango } from './rangos.js';
import type { Arg, FnCtx, FnImpl, RefRange, Registry, TableResolver } from './registry.js';

/** Opciones del motor. Reloj y RNG inyectables para NOW/TODAY/RAND deterministas. */
export interface EngineOptions {
  sheets?: string[];
  now?: () => Date;
  random?: () => number;
  /** Resolutor de referencias estructuradas `Tabla[Columna]` (mapa tabla→rango
   *  del editor). Sin él, toda referencia estructurada da #REF!. */
  resolveTable?: TableResolver;
}

interface Cell {
  sheet: string;
  col: number;
  row: number;
  raw: string;
  /** AST si es fórmula; null si es literal; 'ERR' si la fórmula no parsea. */
  ast: AstNode | null | 'ERR';
  /** Las celdas sueltas de las que depende, y los rangos, para invalidar. */
  deps: string[];
  rangos: Rango[];
  /** Fórmula de matriz CSE `{=…}` (Ctrl+Mayús+Entrar): evalúa elementwise. */
  array: boolean;
  /** ¿Lleva un SUBTOTAL o un AGGREGATE? Se calcula la primera vez que se pregunta. */
  sub?: boolean;
  /** ¿Es volátil (NOW, RAND, OFFSET…)? Se reevalúa en cada edición, no solo si cambia
   *  algo de lo que lee. Ver VOLATILES. */
  volatile?: boolean;
}

/**
 * Funciones VOLÁTILES: su valor puede cambiar sin que cambie ninguna celda que lean.
 * NOW/TODAY/RAND/RANDBETWEEN/RANDARRAY dependen del reloj o del azar; OFFSET e INDIRECT
 * construyen la referencia al evaluar, así que el motor no puede saber de antemano de
 * qué dependen. Como en Excel, una fórmula que llama a alguna de ellas, directa o por
 * un nombre definido, se recalcula en cada edición.
 */
export const VOLATILES: ReadonlySet<string> = new Set([
  'NOW',
  'TODAY',
  'RAND',
  'RANDBETWEEN',
  'RANDARRAY',
  'OFFSET',
  'INDIRECT',
]);

/** Las dos funciones que se saltan entre sí (y a sí mismas) al resumir un rango. */
const RESUMEN = new Set(['SUBTOTAL', 'AGGREGATE']);

/** ¿El árbol llama a SUBTOTAL o a AGGREGATE en algún punto? */
function llevaResumen(n: AstNode): boolean {
  switch (n.kind) {
    case 'call':
      return RESUMEN.has(n.name.toUpperCase()) || n.args.some(llevaResumen);
    case 'unary':
    case 'percent':
    case 'implicit':
    case 'spill':
      return llevaResumen(n.operand);
    case 'binary':
    case 'refop':
      return llevaResumen(n.left) || llevaResumen(n.right);
    default:
      return false;
  }
}

/**
 * Funciones de ORDEN SUPERIOR: reciben un LAMBDA y por eso no pueden vivir en el
 * Registry, que entrega valores ya evaluados. Se despachan en evalCall, como LET.
 */
const ORDEN_SUPERIOR = new Set(['MAP', 'REDUCE', 'SCAN', 'MAKEARRAY', 'BYROW', 'BYCOL']);
/** Las que devuelven una referencia: el motor las resuelve a rango cuando hace falta uno. */
const REFERENCIALES: Readonly<
  Record<string, (ctx: FnCtx, args: Arg[]) => RefRange | FormulaError | undefined>
> = { OFFSET: refDeOffset, INDIRECT: refDeIndirect, INDEX: refDeIndex };
/** GROUPBY y PIVOTBY: reciben una función (un LAMBDA o el nombre de una) como argumento. */
const AGRUPADORAS = new Set(['GROUPBY', 'PIVOTBY']);

interface Env {
  sheet: string;
  col: number;
  row: number;
  ctx: FnCtx;
  /** Variables locales de LET (nombre en mayúsculas → matriz). */
  locals?: Map<string, Valor[][]> | undefined;
  /**
   * Quien pide el valor quiere una matriz: una fórmula CSE o un argumento que se lee entero
   * (`SUMPRODUCT(LEN(A:A))`). Fuera de ahí, una columna entera es la celda de la fila de la
   * fórmula —`=A:A*2` en la fila 5 es A5*2—, que es lo que dicen los libros de toda la vida.
   */
  matricial?: boolean | undefined;
  /** Parámetros del LAMBDA en curso que no recibieron argumento (ISOMITTED). */
  omitidos?: Set<string> | undefined;
  /** Clausuras ligadas en LET o pasadas como parámetro a un LAMBDA. */
  lambdas?: Map<string, Clausura> | undefined;
}

/** Un LAMBDA con el entorno léxico que ve al definirse (invocación inmediata, currificación, LET). */
interface Clausura {
  lam: Extract<AstNode, { kind: 'call' }>;
  sheet: string;
  locals: Map<string, Valor[][]> | undefined;
  omitidos: Set<string> | undefined;
  lambdas: Map<string, Clausura> | undefined;
}

/** Un array derramado (spill): su rectángulo y la matriz que lo llena. */
interface SpillInfo {
  sheet: string;
  c1: number;
  r1: number;
  c2: number;
  r2: number;
  matrix: Valor[][];
}

/** Definición de un nombre: su AST y la hoja base para refs sin cualificar. */
interface NameDef {
  ast: AstNode;
  sheet: string;
}

/** Lo más que se lee de UN rango: `A1:XFD1048576` no puede pedir diecisiete mil millones
 *  de celdas. Es el `maxCeldasRango` del motor de Go. */
const MAX_CELDAS_RANGO = 4_000_000;

/** Fórmulas a medias, una dentro de otra, a partir de las que se deja de bajar por recursión
 *  y se calcula antes lo que falta (`adelantar`). */
const PROFUNDIDAD = 200;

const SEP = '\u0000';

/** Nombre válido de rango/variable: identificador que NO parezca una referencia. */
const NAME_RE = /^[\p{L}_][\p{L}\p{M}\p{Nd}_.]*$/u;
const CELLISH_RE = /^\$?[A-Za-z]{1,3}\$?[0-9]+$/;
/** Lo que el motor acepta como nombre definido; el editor valida con esto mismo. */
export function isValidName(name: string): boolean {
  if (!NAME_RE.test(name) || CELLISH_RE.test(name)) return false;
  const up = name.toUpperCase();
  return up !== 'TRUE' && up !== 'FALSE' && up !== 'R' && up !== 'C';
}

/**
 * Funciones cuyo resultado suele ser un array. Sirve para «cebar» el ancla de derrame antes
 * de su 1ª evaluación, y así poder resolver referencias a celdas derramadas sin haber
 * renderizado antes el ancla. Los falsos positivos se autolimpian al evaluar (si dan escalar
 * salen del conjunto), y a los falsos negativos los cubre `finishCell`, que al derramar
 * invalida lo que ya se hubiera leído.
 */
const ARRAY_FUNCS = new Set([
  'SEQUENCE',
  'RANDARRAY',
  'FILTER',
  'SORT',
  'SORTBY',
  'UNIQUE',
  'TRANSPOSE',
  'XLOOKUP',
  'INDEX',
  'OFFSET',
  'CHOOSE',
  'MMULT',
  'LET',
  'TEXTSPLIT',
  'INDIRECT',
  'MINVERSE',
  'MUNIT',
  'TREND',
  'GROWTH',
  'LINEST',
  'LOGEST',
  'FREQUENCY',
  'MODE.MULT',
  'HSTACK',
  'VSTACK',
  'TOROW',
  'TOCOL',
  'WRAPROWS',
  'WRAPCOLS',
  'TAKE',
  'DROP',
  'EXPAND',
  'CHOOSEROWS',
  'CHOOSECOLS',
  'TRIMRANGE',
  'MAP',
  'SCAN',
  'MAKEARRAY',
  'BYROW',
  'BYCOL',
  'GROUPBY',
  'PIVOTBY',
]);
/** Funciones de un solo valor: con una matriz en cualquier argumento dan otra matriz. */
const ELEMENTWISE = new Set([
  'IF',
  'IFS',
  'IFERROR',
  'IFNA',
  'NOT',
  'SWITCH',
  'ABS',
  'SIGN',
  'SQRT',
  'POWER',
  'MOD',
  'QUOTIENT',
  'INT',
  'TRUNC',
  'ROUND',
  'ROUNDUP',
  'ROUNDDOWN',
  'MROUND',
  'CEILING',
  'FLOOR',
  'EXP',
  'LN',
  'LOG',
  'LOG10',
  'FACT',
  'SIN',
  'COS',
  'TAN',
  'ASIN',
  'ACOS',
  'ATAN',
  'ATAN2',
  'SINH',
  'COSH',
  'TANH',
  'DEGREES',
  'RADIANS',
  'COMBIN',
  'PERMUT',
  'LEN',
  'LEFT',
  'RIGHT',
  'MID',
  'UPPER',
  'LOWER',
  'PROPER',
  'TRIM',
  'TEXT',
  'VALUE',
  'CHAR',
  'CODE',
  'UNICHAR',
  'UNICODE',
  'EXACT',
  'CLEAN',
  'REPT',
  'SUBSTITUTE',
  'REPLACE',
  'FIND',
  'SEARCH',
  'NUMBERVALUE',
  'T',
  'N',
  'ISEVEN',
  'ISODD',
  'YEAR',
  'MONTH',
  'DAY',
  'HOUR',
  'MINUTE',
  'SECOND',
  'WEEKDAY',
  'WEEKNUM',
  'DATE',
  'TIME',
  'EDATE',
  'EOMONTH',
  'DATEVALUE',
  'TIMEVALUE',
  'ISOWEEKNUM',
  'DATESTR',
  'ISNUMBER',
  'ISTEXT',
  'ISNONTEXT',
  'ISLOGICAL',
  'ISBLANK',
  'ISERROR',
  'ISERR',
  'ISNA',
  'GCD',
  'LCM',
  'DOLLAR',
  'FIXED',
  'BASE',
  'DECIMAL',
  'ROMAN',
  'ARABIC',
  'NETWORKDAYS',
  'WORKDAY',
  'DATEDIF',
  'YEARFRAC',
  'DAYS',
  'EVEN',
  'ODD',
  'SEC',
  'CSC',
  'COT',
  'COMBINA',
  'GAMMALN',
  'LENB',
  'TEXTBEFORE',
  'TEXTAFTER',
]);

/** Las que leen matrices pero piden un solo valor en estos argumentos: una matriz ahí da un
 *  resultado por elemento (`VLOOKUP(A1:A3,…)`, `SMALL(B:B,{1,2,3})`). */
const ESCALARES: Readonly<Record<string, readonly number[]>> = {
  VLOOKUP: [0, 2],
  HLOOKUP: [0, 2],
  LOOKUP: [0],
  MATCH: [0],
  XMATCH: [0],
  COUNTIF: [1],
  SUMIF: [1],
  AVERAGEIF: [1],
  COUNTIFS: [1, 3, 5, 7],
  SUMIFS: [2, 4, 6, 8],
  AVERAGEIFS: [2, 4, 6, 8],
  MAXIFS: [2, 4, 6, 8],
  MINIFS: [2, 4, 6, 8],
  LARGE: [1],
  SMALL: [1],
  PERCENTILE: [1],
  QUARTILE: [1],
  RANK: [0],
  'RANK.EQ': [0],
};

/** ¿Son varias columnas (o filas) enteras, `A:C`? */
function ejeAncho(n: Extract<AstNode, { kind: 'range' }>): boolean {
  return n.whole === 'col' ? n.a.col !== n.b.col : n.a.row !== n.b.row;
}

/** ¿Puede dar la fórmula varias celdas? Se decide sin evaluarla. */
function mightSpill(ast: AstNode): boolean {
  switch (ast.kind) {
    case 'range':
      return ast.whole === undefined || ejeAncho(ast);
    case 'name':
    case 'structured':
    case 'refop':
    case 'spill':
    case 'apply':
      return true;
    case 'ref':
      return ast.ref.sheet?.includes(':') === true; // un tramo de hojas
    case 'array':
      return ast.rows.length > 1 || ast.rows[0]!.length > 1;
    case 'binary':
      return mightSpill(ast.left) || mightSpill(ast.right);
    case 'unary':
    case 'percent':
      return mightSpill(ast.operand);
    case 'call': {
      const f = ast.name.toUpperCase();
      if (ARRAY_FUNCS.has(f)) return true;
      if (ELEMENTWISE.has(f)) return ast.args.some(mightSpill);
      return ESCALARES[f]?.some((i) => ast.args[i] && mightSpill(ast.args[i])) ?? false;
    }
    default:
      return false;
  }
}

/** Una matriz de valores como Arg: un elemento de una llamada elevada, o lo que un LAMBDA le
 *  pasa a una función de la librería por su nombre. */
function matrizArg(m: Valor[][]): Arg {
  const arg: Arg = {
    valor: () => {
      if (m.length > 1 || (m[0]?.length ?? 0) > 1) arg.elevado = true;
      return collapse(m);
    },
    value: () => sinVacia(arg.valor!()),
    matrix: () => sinVacias(m),
    crudo: () => m,
    ref: undefined,
  };
  return arg;
}

function scalarArg(v: Valor = ERR.NA): Arg {
  return matrizArg([[v]]);
}

/** Lo que da una fórmula que devuelve una celda vacía: 0, como en Excel. */
function ceroSiVacia(v: Valor): CellValue {
  return v instanceof Vacia ? 0 : v;
}

/** Un número infinito o indeterminado que devuelve una función es #NUM!. */
function finitoDe<T extends Valor | Valor[][]>(v: T): T | FormulaError {
  return typeof v === 'number' && !Number.isFinite(v) ? ERR.NUM : v;
}

/** ¿Es el nodo una llamada a LAMBDA? */
function esLambda(n: AstNode): n is Extract<AstNode, { kind: 'call' }> {
  return n.kind === 'call' && n.name.toUpperCase() === 'LAMBDA';
}

/** Las celdas y los rangos que lee una fórmula. */
type Dependencias = Pick<Cell, 'deps' | 'rangos'>;

/** ¿Tiene el rango tan pocas celdas que sale mejor apuntarlas una a una? */
function suelto(rr: RefRange): boolean {
  return (rr.c2 - rr.c1 + 1) * (rr.r2 - rr.r1 + 1) <= 64;
}

function keyOf(sheet: string, col: number, row: number): string {
  return sheet + SEP + col + SEP + row;
}

/** La celda de una clave: lo contrario de `keyOf`. */
function posDe(k: string): { sheet: string; col: number; row: number } {
  const j = k.lastIndexOf(SEP);
  const i = k.lastIndexOf(SEP, j - 1);
  return { sheet: k.slice(0, i), col: Number(k.slice(i + 1, j)), row: Number(k.slice(j + 1)) };
}

/** Parsea «A1» → {col,row} 0-based (ignora los «$»). */
function parseA1(a1: string): { col: number; row: number } {
  const r = parseCellWord(a1, undefined);
  return { col: r.col, row: r.row };
}

/** Lo que da una función, siempre como matriz. */
function enMatriz(r: Valor | Valor[][]): Valor[][] {
  return Array.isArray(r) ? (r as Valor[][]) : [[r]];
}

export class Engine {
  private readonly cells = new Map<string, Cell>();
  private readonly cache = new Map<string, CellValue>();
  /** Índice inverso: clave de celda → fórmulas que dependen de ella. */
  private readonly revDeps = new Map<string, Set<string>>();
  /** Los rangos que leen las fórmulas, con sus valores mientras nada los cambie. */
  private readonly rangos = new Rangos();
  /** Sube con cada invalidación, derrame o ciclo: lo que se leía entretanto no se guarda. */
  private cambios = 0;
  private readonly computing = new Set<string>();
  private readonly names: string[];
  /** Cada hoja por su nombre y por su nombre en minúsculas: `=ventas!B4` es «Ventas», como
   *  en Excel, salvo que haya otra que se llame exactamente así. */
  private readonly hojas = new Map<string, string>();
  private readonly clock: () => Date;
  private readonly rng: () => number;
  private readonly registry: Registry;
  /** Resolutor de tablas inyectado por el editor (o undefined → tablas = #REF!). */
  private readonly tableResolver: TableResolver | undefined;
  /** Nombres definidos (rangos/valores/fórmulas), clave en mayúsculas. */
  private readonly definedNames = new Map<string, NameDef>();
  /** Derrames activos: clave del ancla → rectángulo + matriz. */
  private readonly spills = new Map<string, SpillInfo>();
  /** Celda derramada (no ancla) → clave del ancla que la cubre. */
  private readonly coverage = new Map<string, string>();
  /** Candidatas a ancla de array (para resolver refs a celdas derramadas). */
  private readonly arrayAnchors = new Map<string, { sheet: string; col: number; row: number }>();
  /** Guarda contra ciclos al resolver un nombre que se referencia a sí mismo. */
  private readonly resolvingNames = new Set<string>();
  /**
   * Marca de agua del rango USADO por hoja (última col/fila con contenido). Acota
   * las referencias de columna/fila entera (A:A, 1:1) para NO recorrer 1.048.576
   * filas: SUM(A:A) itera solo hasta `maxRow`. Solo CRECE (no encoge al borrar):
   * deja el máximo histórico… salvo que se borre en el borde: entonces la hoja se marca
   * en `usadoSucio` y se recuenta, perezosamente, la próxima vez que alguien lo pregunte.
   * (Un motor que vive entre ediciones no puede quedarse con el máximo histórico: la
   * rejilla del editor se estiraría para siempre tras borrar.)
   */
  private readonly used = new Map<string, { maxCol: number; maxRow: number }>();
  private readonly usadoSucio = new Set<string>();
  /** Filas ocultas por hoja: 1 a mano (esquema), 2 por el filtro. Ver setHiddenRows. */
  private readonly hiddenRows = new Map<string, Map<number, 1 | 2>>();
  /** Claves de las celdas volátiles (ver VOLATILES), para invalidarlas en cada edición
   *  sin recorrer todas las celdas. */
  private readonly volatiles = new Set<string>();
  /** Profundidad a la que ya se está calculando por adelantado (`adelantar`). */
  private adelantado = 0;
  /** Hubo una edición desde la última lectura: las volátiles hay que reevaluarlas. */
  private volatilesSucias = false;
  /** Hubo una edición con matrices en el libro: puede que ahora derramen en otro sitio. */
  private matricesSucias = false;
  /** Fórmulas evaluadas de verdad desde que se creó el motor (no las servidas de la
   *  caché). Es la medida de «una edición solo reevalúa a sus dependientes». */
  private evaluadas = 0;

  /**
   * El motor se construyó antes de que llegaran las funciones (`cargarFunciones`): las
   * fórmulas que llaman a una dan `#BUSY!`. Quien lo usa construye otro cuando lleguen.
   */
  readonly esperaFunciones: boolean;

  constructor(opts: EngineOptions = {}) {
    this.names = opts.sheets && opts.sheets.length > 0 ? [...opts.sheets] : ['Hoja1'];
    for (const n of this.names) this.anotarHoja(n);
    this.clock = opts.now ?? (() => new Date());
    this.rng = opts.random ?? Math.random;
    const { registro, pendiente } = registroParaMotor();
    this.registry = registro;
    this.esperaFunciones = pendiente;
    this.tableResolver = opts.resolveTable;
  }

  private anotarHoja(n: string): void {
    const min = n.toLowerCase();
    if (!this.hojas.has(min)) this.hojas.set(min, n);
    this.hojas.set(n, n);
  }

  /** Nombres de las hojas, en orden. */
  sheetNames(): string[] {
    return [...this.names];
  }

  /** Escribe el texto crudo de una celda (fórmula o literal). '' la vacía. */
  setCell(sheet: string, a1: string, raw: string): void {
    if (this.hojas.get(sheet) !== sheet) {
      this.names.push(sheet);
      this.anotarHoja(sheet);
    }
    const { col, row } = parseA1(a1);
    const k = keyOf(sheet, col, row);

    const old = this.cells.get(k);
    if (old) {
      for (const d of old.deps) this.revDeps.get(d)?.delete(k);
      for (const r of old.rangos) this.rangos.soltar(r, k);
    }
    this.volatiles.delete(k);

    const hadArrays = this.arrayAnchors.size > 0;
    this.arrayAnchors.delete(k);
    if (raw === '') {
      this.cells.delete(k);
      // Borrar en el borde del rango usado puede encogerlo: se recuenta al preguntarlo.
      const u = this.used.get(sheet);
      if (u && (col >= u.maxCol || row >= u.maxRow)) this.usadoSucio.add(sheet);
    } else {
      this.growUsed(sheet, col, row); // amplía el rango usado (acota los A:A / 1:1)
      let ast: AstNode | null | 'ERR' = null;
      let leidas: Dependencias = { deps: [], rangos: [] };
      // Fórmula normal «=…» o de matriz clásica CSE «{=…}» (se le quitan las llaves).
      const arrayForm = raw.startsWith('{=') && raw.endsWith('}');
      if (raw.startsWith('=') || arrayForm) {
        try {
          ast = parseFormula(arrayForm ? raw.slice(1, -1) : raw);
          leidas = this.collectDeps(ast, { sheet, col, row });
          if (arrayForm || mightSpill(ast)) this.arrayAnchors.set(k, { sheet, col, row });
        } catch {
          ast = 'ERR';
        }
      }
      const volatile = ast !== null && ast !== 'ERR' && this.esVolatil(ast, new Set());
      if (volatile) this.volatiles.add(k);
      const cell: Cell = { sheet, col, row, raw, ast, ...leidas, array: arrayForm, volatile };
      this.cells.set(k, cell);
      this.anotarDeps(k, cell);
    }
    this.invalidate(k);
    // Las volátiles se reevalúan en cada edición, aunque no lean nada de lo editado. Se
    // invalidan al LEER, no aquí: cargar 100.000 celdas con 10.000 RAND() serían mil
    // millones de invalidaciones.
    if (this.volatiles.size > 0) this.volatilesSucias = true;
    if (this.arrayAnchors.size > 0) this.matricesSucias = true;
    if (!hadArrays && this.arrayAnchors.size > 0) {
      // Aparece el 1er array de la hoja: purga la caché por si algún '' vacío
      // quedó cacheado (antes no había arrays) y ahora un derrame lo cubrirá.
      this.vaciarCache();
    } else if (this.arrayAnchors.size) {
      // Con arrays ya presentes, cualquier edición puede crear/romper una colisión
      // de derrame: revalida las anclas para que recomputen su área/#SPILL!.
      // ponytail: revalida TODAS las anclas por edición; índice de solapamiento si
      // algún día hay muchísimos arrays en una misma hoja.
      // La copia del iterador es DELIBERADA: `invalidate` desmonta derrames y puede
      // acabar tocando el propio mapa de anclas; recorrer el iterador vivo mientras
      // se modifica se salta claves en silencio.
      // oxlint-disable-next-line unicorn/no-useless-spread
      for (const ak of [...this.arrayAnchors.keys()]) if (this.cache.has(ak)) this.invalidate(ak);
    }
  }

  /**
   * Dice qué filas de la hoja no se ven: `filtered`, las que esconde el autofiltro, y
   * `manual`, las del detalle de un grupo contraído. Solo lo leen SUBTOTAL y
   * AGGREGATE; el resto de funciones cuenta todas las filas, como en cualquier hoja.
   * Una fila en las dos listas cuenta como filtrada.
   *
   * ponytail: vacía la caché ENTERA en vez de solo las celdas con SUBTOTAL. La rejilla
   * es de 26×100 y esto se llama al contraer un grupo o filtrar, no al teclear; si
   * algún día pesara, el camino es un índice de las celdas con resumen.
   */
  setHiddenRows(sheet: string, filtered: Iterable<number>, manual: Iterable<number>): void {
    const m = new Map<number, 1 | 2>();
    for (const r of manual) m.set(r, 1);
    for (const r of filtered) m.set(r, 2);
    if (m.size === 0) this.hiddenRows.delete(sheet);
    else this.hiddenRows.set(sheet, m);
    this.vaciarCache();
  }

  /* ---------- Nombres definidos (rangos con nombre) ---------- */

  /**
   * Registra (o redefine) un nombre. `definition` es una expresión de fórmula:
   * un rango («Hoja1!A1:B10»), un valor («0,21» → usar «0.21»), o una fórmula
   * («SUM(A1:A10)»). `scopeSheet` = hoja base para las refs sin cualificar (por
   * defecto, la 1ª hoja). Devuelve false si `name` no es un identificador válido
   * (o parece una referencia) o si `definition` no parsea.
   */
  defineName(name: string, definition: string, scopeSheet?: string, local = false): boolean {
    if (!isValidName(name)) return false;
    let ast: AstNode;
    try {
      ast = parseFormula(definition);
    } catch {
      return false;
    }
    const sheet = scopeSheet && this.names.includes(scopeSheet) ? scopeSheet : this.names[0]!;
    // `local`: el nombre solo existe en las fórmulas de `scopeSheet` y allí tapa al del
    // libro que se llame igual (el «ámbito: hoja» de Excel). Clave «hoja\0NOMBRE».
    this.definedNames.set(local ? sheet + SEP + name.toUpperCase() : name.toUpperCase(), {
      ast,
      sheet,
    });
    this.rebuildAllDeps();
    return true;
  }

  /** Borra un nombre definido (el de la hoja `localSheet`, si se da). True si existía. */
  deleteName(name: string, localSheet?: string): boolean {
    const up = name.toUpperCase();
    const had = this.definedNames.delete(localSheet ? localSheet + SEP + up : up);
    if (had) this.rebuildAllDeps();
    return had;
  }

  /** Nombres definidos actualmente (en mayúsculas, sin repetir los de hoja), ordenados. */
  definedNameList(): string[] {
    return [
      ...new Set([...this.definedNames.keys()].map((k) => k.slice(k.indexOf(SEP) + 1))),
    ].sort();
  }

  /** El nombre `up` visto desde una fórmula de `sheet`: el de esa hoja gana al del libro. */
  private lookupName(up: string, sheet: string): { key: string; def: NameDef } | undefined {
    const localKey = sheet + SEP + up;
    const local = this.definedNames.get(localKey);
    if (local) return { key: localKey, def: local };
    const def = this.definedNames.get(up);
    return def ? { key: up, def } : undefined;
  }

  /** Texto crudo tal cual se escribió (fuente de verdad). '' si vacía. */
  getRaw(sheet: string, a1: string): string {
    const { col, row } = parseA1(a1);
    return this.cells.get(keyOf(sheet, col, row))?.raw ?? '';
  }

  /** Valor calculado (número, texto, booleano o error). '' si la celda vacía. */
  getValue(sheet: string, a1: string): CellValue {
    const { col, row } = parseA1(a1);
    this.ponerAlDia();
    return this.evalCell(sheet, col, row);
  }

  /** Texto a mostrar en el grid (errores como su código, números formateados). */
  getDisplay(sheet: string, a1: string): string {
    const v = this.getValue(sheet, a1);
    if (v instanceof FormulaError) return v.code;
    if (typeof v === 'boolean') return v ? 'TRUE' : 'FALSE';
    if (typeof v === 'number') return formatNumber(v);
    return v;
  }

  /** Última columna y fila con contenido de la hoja (0-based; -1 si está vacía). Es la
   *  marca de agua de `used`, que encoge al borrar en el borde. */
  usedRange(sheet: string): { maxCol: number; maxRow: number } {
    const u = this.usado(sheet);
    return u ? { maxCol: u.maxCol, maxRow: u.maxRow } : { maxCol: -1, maxRow: -1 };
  }

  /**
   * Evalúa una fórmula SIN escribirla en ninguna celda, como si estuviera en
   * (`col`, `row`) de `sheet`: no deja caché, dependencias ni derrame, y no amplía el
   * rango usado. Es para lo que pregunta el editor —una regla de formato condicional,
   * una validación—, que antes ocupaba una celda de apoyo y de paso estiraba los A:A
   * hasta ella. Un resultado matricial da su primer valor; si no parsea, #NAME?.
   */
  evaluate(sheet: string, formula: string, col = 0, row = 0): CellValue {
    return ceroSiVacia(this.evaluateMatrix(sheet, formula, col, row)[0]?.[0] ?? '');
  }

  /** `evaluate` con todos los valores: el origen de una lista de validación (`=INDIRECT($A2)`). */
  evaluateMatrix(sheet: string, formula: string, col = 0, row = 0): CellValue[][] {
    this.ponerAlDia();
    let ast: AstNode;
    try {
      ast = parseFormula(formula);
    } catch {
      return [[ERR.NAME]];
    }
    const env: Env = { sheet, col, row, ctx: this.makeCtx(sheet, col, row) };
    return sinVacias(this.evalNodeMatrix(ast, env));
  }

  /** Fórmulas que el motor ha evaluado de verdad desde que existe (las que sirve la caché
   *  no cuentan). Sirve para comprobar, y medir, que una edición solo reevalúa lo que
   *  depende de ella. */
  get evaluaciones(): number {
    return this.evaluadas;
  }

  /** Si hubo una edición desde la última lectura, descarta la caché de las volátiles y de
   *  lo que depende de ellas. Dentro de una misma lectura son consistentes: se calculan
   *  una vez y se cachean, como en un recálculo de Excel. */
  private ponerAlDia(): void {
    if (this.volatilesSucias) {
      this.volatilesSucias = false;
      for (const v of this.volatiles) this.invalidate(v);
    }
    // Las matrices, antes que nada: al derramar cambian celdas que otra fórmula ya leyó vacías.
    if (this.matricesSucias) {
      this.matricesSucias = false;
      this.calcularAnclas();
    }
  }

  /** ¿El árbol llama a una función volátil, directamente o a través de un nombre
   *  definido? `vistos` corta los nombres que se referencian a sí mismos. */
  private esVolatil(n: AstNode, vistos: Set<string>): boolean {
    switch (n.kind) {
      case 'call': {
        const nombre = n.name.toUpperCase();
        if (VOLATILES.has(nombre) || n.args.some((a) => this.esVolatil(a, vistos))) return true;
        // Un nombre definido que se llama como función (LAMBDA con nombre) es volátil si lo es su cuerpo.
        const def = this.definedNames.get(nombre);
        if (!def || vistos.has(nombre) || this.registry.has(nombre)) return false;
        vistos.add(nombre);
        return this.esVolatil(def.ast, vistos);
      }
      case 'apply':
        return this.esVolatil(n.fn, vistos) || n.args.some((a) => this.esVolatil(a, vistos));
      case 'name': {
        const nombre = n.name.toUpperCase();
        const def = this.definedNames.get(nombre);
        if (!def || vistos.has(nombre)) return false;
        vistos.add(nombre);
        return this.esVolatil(def.ast, vistos);
      }
      case 'unary':
      case 'percent':
      case 'implicit':
      case 'spill':
        return this.esVolatil(n.operand, vistos);
      case 'refop':
        // Un rango con un extremo calculado lee celdas que nadie puede saber de antemano.
        if (n.op === ':' && this.rectanguloFijo(n) === undefined) return true;
        return this.esVolatil(n.left, vistos) || this.esVolatil(n.right, vistos);
      case 'binary':
        return this.esVolatil(n.left, vistos) || this.esVolatil(n.right, vistos);
      default:
        return false;
    }
  }

  /** Fuerza el cálculo de todas las celdas de fórmula (deja el display listo). */
  recalc(): void {
    this.ponerAlDia();
    for (const cell of this.cells.values()) {
      if (cell.ast !== null) this.evalCell(cell.sheet, cell.col, cell.row);
    }
  }

  /* ---------- Interno ---------- */

  /** Se olvida todo lo calculado. */
  private vaciarCache(): void {
    this.cache.clear();
    this.spills.clear();
    this.coverage.clear();
    this.rangos.olvidarTodos();
  }

  private anotarDeps(k: string, { deps, rangos }: Dependencias): void {
    for (const d of deps) {
      const s = this.revDeps.get(d);
      if (s) s.add(k);
      else this.revDeps.set(d, new Set([k]));
    }
    for (const r of rangos) r.lectoras.add(k);
  }

  private invalidate(k: string): void {
    // Borra la caché de k y, recursivamente, la de todo lo que dependa de él.
    if (this.cache.size === 0 && this.spills.size === 0 && !this.rangos.conValores) return;
    this.cambios += 1;
    const stack = [k];
    const seen = new Set<string>();
    while (stack.length) {
      const cur = stack.pop()!;
      if (seen.has(cur)) continue;
      seen.add(cur);
      const cell = this.cells.get(cur);
      // Si una fórmula está sin calcular, nada de lo que cuelga de ella está calculado: ya se
      // avisó. Sin esto, insertar una fila en un saldo de 5.000 lo recorría 5.000 veces.
      if (!this.cache.delete(cur) && cur !== k && cell?.ast && !this.computing.has(cur)) continue;
      // Si `cur` era el ancla de un derrame, desmóntalo: libera sus celdas
      // cubiertas (que vuelven a '' o a otro derrame) y propágales la invalidación.
      const sp = this.spills.get(cur);
      if (sp) {
        this.spills.delete(cur);
        for (let r = sp.r1; r <= sp.r2; r++)
          for (let c = sp.c1; c <= sp.c2; c++) {
            if (r === sp.r1 && c === sp.c1) continue;
            const ck = keyOf(sp.sheet, c, r);
            if (this.coverage.get(ck) === cur) {
              this.coverage.delete(ck);
              stack.push(ck);
            }
          }
      }
      const deps = this.revDeps.get(cur);
      if (deps) for (const d of deps) stack.push(d);
      const { sheet, col, row } = cell ?? posDe(cur);
      this.rangos.cada(sheet, col, row, (r) => {
        if (!r.avisado) for (const d of r.lectoras) stack.push(d);
        r.avisado = true;
        this.rangos.olvidar(r);
      });
    }
  }

  /** Recomputa deps + revDeps de todas las celdas (tras cambiar un nombre) y
   *  purga caché/derrames: los valores se recalculan perezosamente. */
  private rebuildAllDeps(): void {
    this.revDeps.clear();
    for (const [k, cell] of this.cells) for (const r of cell.rangos) this.rangos.soltar(r, k);
    this.volatiles.clear();
    for (const cell of this.cells.values()) {
      if (cell.ast && cell.ast !== 'ERR') {
        // Un nombre redefinido puede hacer volátil (o dejar de serlo) a quien lo usa.
        cell.volatile = this.esVolatil(cell.ast, new Set());
        if (cell.volatile) this.volatiles.add(keyOf(cell.sheet, cell.col, cell.row));
        Object.assign(cell, this.collectDeps(cell.ast, cell));
        this.anotarDeps(keyOf(cell.sheet, cell.col, cell.row), cell);
      }
    }
    this.vaciarCache();
  }

  private evalCell(sheet: string, col: number, row: number): CellValue {
    const k = keyOf(sheet, col, row);
    const hit = this.cache.get(k);
    if (hit !== undefined) return hit;
    if (this.computing.has(k)) {
      this.cambios += 1; // ciclo: no se cachea aquí, ni en el rango que se esté leyendo
      return ERR.CIRC;
    }

    const cell = this.cells.get(k);
    if (!cell) {
      const v = this.coveredValue(sheet, col, row, k);
      // Un '' vacío NO se cachea si hay arrays vivos: un derrame posterior podría
      // cubrir esta celda y un '' cacheado quedaría obsoleto. Sin arrays, se
      // cachea (camino común y rápido). Los valores derramados sí se cachean (se
      // purgan al invalidar el ancla).
      if (v !== '' || this.arrayAnchors.size === 0) this.cache.set(k, v);
      return v;
    }
    if (cell.ast === null) {
      const v = valorLiteral(cell.raw);
      this.cache.set(k, v);
      return v;
    }
    if (cell.ast === 'ERR') {
      this.cache.set(k, ERR.NAME);
      return ERR.NAME;
    }

    const hondo = this.computing.size;
    if (hondo > this.adelantado && hondo % PROFUNDIDAD === 0) {
      const antes = this.adelantado;
      this.adelantado = hondo;
      try {
        this.adelantar(k);
      } finally {
        this.adelantado = antes;
      }
      const ya = this.cache.get(k);
      if (ya !== undefined) return ya;
    }
    this.computing.add(k);
    this.evaluadas += 1;
    let v: CellValue;
    try {
      const env: Env = {
        sheet,
        col,
        row,
        ctx: this.makeCtx(sheet, col, row),
        matricial: cell.array,
      };
      const m = this.evalNodeMatrix(cell.ast, env);
      v = this.finishCell(sheet, col, row, k, m);
    } finally {
      this.computing.delete(k);
    }
    this.cache.set(k, v);
    for (const r of cell.rangos) r.avisado = false;
    return v;
  }

  /**
   * Calcula antes lo que `k` necesita, de abajo arriba y sin recursión: en un saldo que se
   * arrastra 50.000 filas (`=C1+B2`), pedir la última celda agotaba la pila. Se fía de las
   * dependencias escritas; lo que se decide al evaluar (OFFSET) se calculará a su hora.
   */
  private adelantar(k: string): void {
    const pila = [k];
    const vistas = new Set<string>();
    const vistos = new Set<Rango>();
    const pendiente = (d: string): Cell | undefined => {
      const cell = this.cells.get(d);
      if (!cell?.ast || cell.ast === 'ERR') return undefined;
      return this.cache.has(d) || this.computing.has(d) ? undefined : cell;
    };
    while (pila.length > 0) {
      const cur = pila[pila.length - 1]!;
      const cell = pendiente(cur);
      if (!cell || vistas.has(cur)) {
        pila.pop();
        if (cell) this.evalCell(cell.sheet, cell.col, cell.row);
        continue;
      }
      vistas.add(cur);
      const apilar = (d: string): void => {
        if (!vistas.has(d) && pendiente(d)) pila.push(d);
      };
      for (const d of cell.deps) apilar(d);
      for (const r of cell.rangos) {
        if (vistos.has(r)) continue; // lo suyo ya está calculado, o encima en la pila
        vistos.add(r);
        const u = this.usado(r.sheet);
        const [c2, r2] = [Math.min(r.c2, u?.maxCol ?? -1), Math.min(r.r2, u?.maxRow ?? -1)];
        for (let f = r.r1; f <= r2; f++)
          for (let c = r.c1; c <= c2; c++) apilar(keyOf(r.sheet, c, f));
      }
    }
  }

  /**
   * Resultado de nivel superior de una celda: un array 1×1 (o escalar envuelto)
   * colapsa a su único valor; un array multi-celda se DERRAMA (spill) hacia
   * abajo/derecha desde el ancla. Si el área destino choca con contenido de
   * usuario u otro derrame → #SPILL! (no derrama nada).
   */
  private finishCell(sheet: string, col: number, row: number, k: string, m: Valor[][]): CellValue {
    const R = m.length;
    const C = R === 0 ? 0 : m[0]!.length;
    if (R <= 1 && C <= 1) {
      this.arrayAnchors.delete(k);
      return R === 0 || C === 0 ? '' : ceroSiVacia(m[0]![0]!);
    }
    this.arrayAnchors.set(k, { sheet, col, row }); // es (o quiere ser) un array
    const c2 = col + C - 1;
    const r2 = row + R - 1;
    for (let r = row; r <= r2; r++)
      for (let c = col; c <= c2; c++) {
        if (r === row && c === col) continue; // el ancla no cuenta como choque
        const tk = keyOf(sheet, c, r);
        const busy =
          this.cells.has(tk) ||
          (this.coverage.has(tk) && this.coverage.get(tk) !== k) ||
          this.spills.has(tk);
        if (busy) return ERR.SPILL;
      }
    // Alguien pudo leerlas vacías antes de saber que esta fórmula derrama.
    for (let r = row; r <= r2; r++)
      for (let c = col; c <= c2; c++) if (r > row || c > col) this.invalidate(keyOf(sheet, c, r));
    this.cambios += 1;
    this.spills.set(k, { sheet, c1: col, r1: row, c2, r2, matrix: m });
    this.growUsed(sheet, c2, r2); // el derrame ocupa celdas → cuenta como rango usado
    for (let r = row; r <= r2; r++)
      for (let c = col; c <= c2; c++) {
        if (r === row && c === col) continue;
        this.coverage.set(keyOf(sheet, c, r), k);
      }
    return ceroSiVacia(m[0]![0]!);
  }

  /** Calcula las matrices que podrían derramar hasta una celda —las de arriba a la izquierda
   *  en su hoja—, o todas (memorizado: barato tras la primera vez). */
  private calcularAnclas(hasta?: { sheet: string; col: number; row: number }): void {
    for (const a of this.arrayAnchors.values()) {
      if (hasta && (a.sheet !== hasta.sheet || a.col > hasta.col || a.row > hasta.row)) continue;
      const k = keyOf(a.sheet, a.col, a.row);
      if (!this.spills.has(k) && !this.computing.has(k)) this.evalCell(a.sheet, a.col, a.row);
    }
  }

  /** Valor de una celda SIN fórmula propia: el de un array que la cubra, o ''. */
  private coveredValue(sheet: string, col: number, row: number, k: string): CellValue {
    let anchor = this.coverage.get(k);
    if (anchor === undefined && this.arrayAnchors.size) {
      this.calcularAnclas({ sheet, col, row });
      anchor = this.coverage.get(k);
    }
    if (anchor !== undefined) {
      const sp = this.spills.get(anchor);
      if (sp) return ceroSiVacia(sp.matrix[row - sp.r1]?.[col - sp.c1] ?? '');
    }
    return '';
  }

  private makeCtx(sheet: string, col: number, row: number): FnCtx {
    const ctx: FnCtx = {
      now: this.clock,
      random: this.rng,
      here: { sheet, col, row },
      resolve: (rr) => this.leerRango(rr, true),
      parseRef: (text) => this.parseRefText(text, { sheet, col, row }, ctx),
      isFormula: (rr) => {
        const cell = this.cells.get(keyOf(rr.sheet, rr.c1, rr.r1));
        return !!cell && cell.ast !== null; // '=' que parsea o no (ast real o 'ERR')
      },
      resolveTable: (q) => this.tableResolver?.(q, { sheet, col, row }),
      formulaText: (rr) => {
        const cell = this.cells.get(keyOf(rr.sheet, rr.c1, rr.r1));
        return cell && cell.ast !== null ? cell.raw : undefined;
      },
      sheetNames: () => [...this.names],
      subtotalCell: (sh, c, r) => {
        const cell = this.cells.get(keyOf(sh, c, r));
        if (!cell || cell.ast === null || cell.ast === 'ERR') return false;
        cell.sub ??= llevaResumen(cell.ast);
        return cell.sub;
      },
      rowHidden: (sh, r) => this.hiddenRows.get(sh)?.get(r) ?? 0,
    };
    return ctx;
  }

  /**
   * Resuelve una referencia estructurada `Tabla[Columna]` a un RefRange usando
   * el resolutor inyectado (mapa tabla→rango del editor), anclado en la celda
   * `here`. Sin resolutor o si la tabla/columna no existe → #REF!; el resolutor
   * puede devolver otro error (p. ej. #VALUE! para `@` fuera de la tabla), que se
   * propaga tal cual.
   */
  private resolveTableRef(
    node: Extract<AstNode, { kind: 'structured' }>,
    here: { sheet: string; col: number; row: number },
  ): RefRange | FormulaError {
    const r = this.tableResolver?.(node, here);
    return r ?? ERR.REF;
  }

  /** El rango que nombra un texto: «A1:B2», «Hoja1!A:A», un nombre definido, `Tabla[Col]`. */
  private parseRefText(
    text: string,
    here: { sheet: string; col: number; row: number },
    ctx: FnCtx,
  ): RefRange | undefined {
    try {
      const node = parseFormula(text);
      if (node.kind === 'call') return undefined; // INDIRECT no ejecuta fórmulas
      const rr = this.evalRef(node, { ...here, ctx });
      return rr instanceof FormulaError ? undefined : rr;
    } catch {
      return undefined; // no es una referencia
    }
  }

  private toRefRange(ref: CellRef, defSheet: string): RefRange {
    const s = this.hojaDe(ref.sheet, defSheet);
    return { sheet: s, c1: ref.col, r1: ref.row, c2: ref.col, r2: ref.row };
  }

  /** El nombre de hoja tal como lo tiene el libro (sin distinguir mayúsculas). Si no existe,
   *  el escrito: al leerlo será `#REF!`. */
  private hojaDe(escrita: string | undefined, defSheet: string): string {
    if (escrita === undefined) return defSheet;
    return this.hojas.get(escrita) ?? this.hojas.get(escrita.toLowerCase()) ?? escrita;
  }

  /** Las hojas de un tramo «Ene:Dic», en el orden del libro; undefined si no es un tramo y
   *  vacío si falta alguna de las dos. */
  private tramoDeHojas(sheet: string): string[] | undefined {
    const i = sheet.indexOf(':');
    if (i < 0 || this.hojas.has(sheet)) return undefined;
    const a = this.names.indexOf(this.hojaDe(sheet.slice(0, i), ''));
    const b = this.names.indexOf(this.hojaDe(sheet.slice(i + 1), ''));
    return a < 0 || b < 0 ? [] : this.names.slice(Math.min(a, b), Math.max(a, b) + 1);
  }

  /** El rectángulo que abarca dos rangos de la misma hoja (el operador «:»). */
  private static union(a: RefRange, b: RefRange): RefRange | FormulaError {
    if (a.sheet !== b.sheet) return ERR.VALUE;
    return {
      sheet: a.sheet,
      c1: Math.min(a.c1, b.c1),
      r1: Math.min(a.r1, b.r1),
      c2: Math.max(a.c2, b.c2),
      r2: Math.max(a.r2, b.r2),
    };
  }

  /** El rango de `A1:A2:A5`, que se sabe sin evaluar nada; undefined si algún extremo es
   *  calculado. Solo sirve para decidirlo, y por eso la hoja da igual. */
  private rectanguloFijo(n: AstNode): RefRange | undefined {
    if (n.kind === 'ref') return this.toRefRange(n.ref, '');
    if (n.kind === 'range') return this.rangeToRefRange(n.a, n.b, '', n.whole);
    if (n.kind !== 'refop' || n.op !== ':') return undefined;
    const a = this.rectanguloFijo(n.left);
    const b = this.rectanguloFijo(n.right);
    if (!a || !b) return undefined;
    const u = Engine.union(a, b);
    return u instanceof FormulaError ? undefined : u;
  }

  /**
   * El rango al que APUNTA un nodo: una referencia escrita, un nombre que es una, o lo que
   * devuelven OFFSET, INDIRECT, INDEX, IF y CHOOSE cuando eligen una. Un error si la
   * referencia no existe, y undefined si el nodo es un valor.
   */
  private evalRef(node: AstNode, env: Env): RefRange | FormulaError | undefined {
    switch (node.kind) {
      case 'ref':
        return this.toRefRange(node.ref, env.sheet);
      case 'range':
        return this.rangeToRefRange(node.a, node.b, env.sheet, node.whole);
      case 'structured':
        return this.resolveTableRef(node, { sheet: env.sheet, col: env.col, row: env.row });
      case 'err':
        return node.value;
      case 'name':
        return this.conNombre(node, env, (ast, e) => this.evalRef(ast, e));
      case 'spill':
        return this.refDerrame(node.operand, env);
      case 'implicit': {
        const rr = this.evalRef(node.operand, env);
        return !rr || rr instanceof FormulaError ? rr : Engine.interseccionImplicita(rr, env);
      }
      case 'refop':
        return this.evalRefOp(node, env);
      case 'call':
        return this.refDeLlamada(node, env);
      default:
        return undefined;
    }
  }

  /** `A:B` e `A B` entre referencias. La unión no es un rectángulo: undefined, y sus
   *  valores los da `evalNodeMatrix`. */
  private evalRefOp(
    node: Extract<AstNode, { kind: 'refop' }>,
    env: Env,
  ): RefRange | FormulaError | undefined {
    if (node.op === ',') return undefined;
    const a = this.evalRef(node.left, env) ?? ERR.VALUE;
    if (a instanceof FormulaError) return a;
    const b = this.evalRef(node.right, env) ?? ERR.VALUE;
    if (b instanceof FormulaError) return b;
    if (node.op === ':') return Engine.union(a, b);
    const x = {
      sheet: a.sheet,
      c1: Math.max(a.c1, b.c1),
      r1: Math.max(a.r1, b.r1),
      c2: Math.min(a.c2, b.c2),
      r2: Math.min(a.r2, b.r2),
    };
    return a.sheet !== b.sheet || x.c1 > x.c2 || x.r1 > x.r2 ? ERR.NULL : x;
  }

  private refDeLlamada(
    node: Extract<AstNode, { kind: 'call' }>,
    env: Env,
  ): RefRange | FormulaError | undefined {
    const nombre = node.name.toUpperCase();
    const fn = REFERENCIALES[nombre];
    if (fn) {
      const args = node.args.map((a) => this.makeArg(a, env));
      const rr = fn(env.ctx, args);
      // `INDEX(A1:A9,{1,3})` no es un rango: son los valores que da la llamada.
      return args.some((a) => a.elevado) ? undefined : rr;
    }
    if (nombre !== 'IF' && nombre !== 'CHOOSE') return undefined;
    // Solo si lo que se elige es una referencia: si no, elegir ya habría evaluado de más.
    if (node.args.length < 2 || !node.args.slice(1).every(esReferencia)) return undefined;
    const conds = this.evalNodeMatrix(node.args[0]!, env);
    if (conds.length > 1 || (conds[0]?.length ?? 0) > 1) return undefined;
    const cond = conds[0]?.[0] ?? VACIA;
    if (nombre === 'IF') {
      const b = coerceBoolean(cond);
      if (isError(b)) return b;
      const rama = node.args[b ? 1 : 2];
      return rama ? this.evalRef(rama, env) : undefined;
    }
    const i = coerceNumber(cond);
    if (isError(i)) return i;
    const elegido = i >= 1 ? node.args[Math.trunc(i)] : undefined;
    return elegido ? this.evalRef(elegido, env) : ERR.VALUE;
  }

  /** `A1#`: el rectángulo que derrama A1; `#REF!` si no derrama nada. */
  private refDerrame(operand: AstNode, env: Env): RefRange | FormulaError {
    const rr = this.evalRef(operand, env) ?? ERR.REF;
    if (rr instanceof FormulaError) return rr;
    if (rr.c1 !== rr.c2 || rr.r1 !== rr.r2) return ERR.REF;
    const v = this.evalCell(rr.sheet, rr.c1, rr.r1);
    const sp = this.spills.get(keyOf(rr.sheet, rr.c1, rr.r1));
    if (sp) return { sheet: sp.sheet, c1: sp.c1, r1: sp.r1, c2: sp.c2, r2: sp.r2 };
    return isError(v) ? v : ERR.REF;
  }

  /** `@A1:A9`: la celda del rango que está en la fila (o en la columna) de la fórmula. */
  private static interseccionImplicita(rr: RefRange, env: Env): RefRange | FormulaError {
    const una = (c: number, r: number): RefRange => ({
      sheet: rr.sheet,
      c1: c,
      r1: r,
      c2: c,
      r2: r,
    });
    if (rr.c1 === rr.c2 && rr.r1 === rr.r2) return rr;
    if (rr.c1 === rr.c2 && env.row >= rr.r1 && env.row <= rr.r2) return una(rr.c1, env.row);
    if (rr.r1 === rr.r2 && env.col >= rr.c1 && env.col <= rr.c2) return una(env.col, rr.r1);
    return ERR.VALUE;
  }

  /** El rango usado de la hoja, recontado si se borró algo en su borde desde la última
   *  vez. Cuenta las celdas con contenido y lo que cubren los derrames vivos. */
  private usado(sheet: string): { maxCol: number; maxRow: number } | undefined {
    if (this.usadoSucio.delete(sheet)) {
      let maxCol = -1;
      let maxRow = -1;
      for (const c of this.cells.values()) {
        if (c.sheet !== sheet) continue;
        if (c.col > maxCol) maxCol = c.col;
        if (c.row > maxRow) maxRow = c.row;
      }
      for (const sp of this.spills.values()) {
        if (sp.sheet !== sheet) continue;
        if (sp.c2 > maxCol) maxCol = sp.c2;
        if (sp.r2 > maxRow) maxRow = sp.r2;
      }
      if (maxCol < 0) this.used.delete(sheet);
      else this.used.set(sheet, { maxCol, maxRow });
    }
    return this.used.get(sheet);
  }

  /** Amplía la marca de agua del rango usado de una hoja (solo crece). */
  private growUsed(sheet: string, col: number, row: number): void {
    const u = this.used.get(sheet);
    if (!u) this.used.set(sheet, { maxCol: col, maxRow: row });
    else {
      if (col > u.maxCol) u.maxCol = col;
      if (row > u.maxRow) u.maxRow = row;
    }
  }

  /**
   * Traduce un nodo de rango a rectángulo resuelto. Para un rango de celdas
   * normal, min/max de ambos extremos. Para columna entera (`whole==='col'`),
   * las filas van de 0 al `maxRow` USADO de la hoja (JAMÁS 1.048.575: invariante
   * de escala); para fila entera, las columnas de 0 al `maxCol` usado. En una
   * hoja vacía el límite es -1 → rango vacío (SUM=0, como una columna en blanco).
   */
  private rangeToRefRange(
    a: CellRef,
    b: CellRef,
    defSheet: string,
    whole?: 'col' | 'row',
  ): RefRange {
    const s = this.hojaDe(a.sheet, defSheet);
    const tramo = whole ? this.tramoDeHojas(s) : undefined;
    const hasta = (eje: 'maxRow' | 'maxCol'): number =>
      (tramo ?? [s]).reduce((n, h) => Math.max(n, this.usado(h)?.[eje] ?? -1), -1);
    if (whole === 'col') {
      const maxRow = hasta('maxRow');
      return {
        sheet: s,
        c1: Math.min(a.col, b.col),
        r1: 0,
        c2: Math.max(a.col, b.col),
        r2: maxRow,
      };
    }
    if (whole === 'row') {
      const maxCol = hasta('maxCol');
      return {
        sheet: s,
        c1: 0,
        r1: Math.min(a.row, b.row),
        c2: maxCol,
        r2: Math.max(a.row, b.row),
      };
    }
    return {
      sheet: s,
      c1: Math.min(a.col, b.col),
      r1: Math.min(a.row, b.row),
      c2: Math.max(a.col, b.col),
      r2: Math.max(a.row, b.row),
    };
  }

  /** Lo que hay en una celda, distinguiendo la que no tiene nada de la que tiene un texto vacío. */
  private leer(sheet: string, col: number, row: number): Valor {
    const v = this.evalCell(sheet, col, row);
    if (v !== '') return v;
    const k = keyOf(sheet, col, row);
    return this.cells.has(k) || this.coverage.has(k) ? '' : VACIA;
  }

  /** Los valores de un rango. `crudo`: las celdas vacías son `VACIA`, y no un texto vacío. */
  private leerRango(rr: RefRange, crudo: boolean): Valor[][] {
    if (!this.hojas.has(rr.sheet)) {
      // Un tramo de hojas son sus valores uno debajo de otro: lo que suma `SUM(Ene:Dic!B5)`.
      const tramo = this.tramoDeHojas(rr.sheet) ?? [];
      if (tramo.length === 0) return [[ERR.REF]];
      return tramo.flatMap((sheet) => this.leerRango({ ...rr, sheet }, crudo));
    }
    let { c2, r2 } = rr;
    const caben = (): boolean => (c2 - rr.c1 + 1) * (r2 - rr.r1 + 1) <= MAX_CELDAS_RANGO;
    if (!caben()) {
      // `A1:XFD1048576`: más allá de lo usado todo está vacío.
      const u = this.usado(rr.sheet);
      c2 = Math.min(c2, Math.max(rr.c1, u?.maxCol ?? -1));
      r2 = Math.min(r2, Math.max(rr.r1, u?.maxRow ?? -1));
      if (!caben()) return [[ERR.REF]];
    }
    // Lo que leen muchas fórmulas (la tabla de un BUSCARV) se lee una vez.
    const rango = suelto({ ...rr, c2, r2 }) ? undefined : this.rangos.de({ ...rr, c2, r2 });
    if (rango) rango.lecturas += 1;
    const hecho = crudo ? rango?.crudo : rango?.limpio;
    if (hecho) return hecho;
    const { cambios } = this;
    const out: Valor[][] = [];
    for (let r = rr.r1; r <= r2; r++) {
      const row: Valor[] = [];
      for (let c = rr.c1; c <= c2; c++) {
        row.push(crudo ? this.leer(rr.sheet, c, r) : this.evalCell(rr.sheet, c, r));
      }
      out.push(row);
    }
    if (rango && cambios === this.cambios) this.rangos.guardar(rango, crudo, out);
    return out;
  }

  /** Las celdas y los rangos que lee el AST (para invalidar). Un
   *  nodo `name` se expande a las deps de su definición (anclada en su hoja),
   *  con guarda contra ciclos, para que cambiar una celda del rango con nombre
   *  invalide a quien lo usa. */
  private collectDeps(
    node: AstNode,
    here: { sheet: string; col: number; row: number },
  ): Dependencias {
    const keys: string[] = [];
    const rangos = new Set<Rango>();
    const nameGuard = new Set<string>();
    const celdas = (rr: RefRange): void => {
      if (!suelto(rr)) {
        rangos.add(this.rangos.de(rr));
        return;
      }
      for (let r = rr.r1; r <= rr.r2; r++)
        for (let c = rr.c1; c <= rr.c2; c++) keys.push(keyOf(rr.sheet, c, r));
    };
    const walk = (n: AstNode, sheet: string): void => {
      // Un tramo de hojas depende de lo mismo en cada una de ellas.
      if (n.kind === 'ref' || n.kind === 'range') {
        const suya = n.kind === 'ref' ? n.ref.sheet : n.a.sheet;
        const tramo = suya === undefined ? undefined : this.tramoDeHojas(suya);
        if (tramo) {
          for (const h of tramo) {
            if (n.kind === 'ref') walk({ kind: 'ref', ref: { ...n.ref, sheet: h } }, sheet);
            else walk({ ...n, a: { ...n.a, sheet: h }, b: { ...n.b, sheet: h } }, sheet);
          }
          return;
        }
      }
      switch (n.kind) {
        case 'ref': {
          const rr = this.toRefRange(n.ref, sheet);
          keys.push(keyOf(rr.sheet, rr.c1, rr.r1));
          break;
        }
        case 'refop': {
          const fijo = this.rectanguloFijo(n);
          if (fijo) celdas({ ...fijo, sheet: fijo.sheet === '' ? sheet : fijo.sheet });
          walk(n.left, sheet);
          walk(n.right, sheet);
          break;
        }
        case 'range': {
          const rr = this.rangeToRefRange(n.a, n.b, sheet, n.whole);
          // Un eje entero no acaba en lo usado hoy: el contenido puede crecer.
          if (n.whole === 'col') rr.r2 = Infinity;
          if (n.whole === 'row') rr.c2 = Infinity;
          celdas(rr);
          break;
        }
        case 'structured': {
          // Resuelve la tabla AHORA (con el resolutor del editor) y registra sus
          // celdas como deps, para que editarlas invalide a quien la referencia.
          // ponytail: si la tabla se REDIMENSIONA sin editar esta fórmula, el
          // editor (dueño del mapa) debe invalidar/recalcular; el motor resuelve
          // perezosamente en cada eval, así que el valor siempre queda al día.
          const rr = this.resolveTableRef(n, { sheet, col: here.col, row: here.row });
          if (!(rr instanceof FormulaError)) celdas(rr);
          break;
        }
        case 'name': {
          const hit = this.lookupName(n.name.toUpperCase(), this.hojaDe(n.sheet, sheet));
          if (hit && !nameGuard.has(hit.key)) {
            nameGuard.add(hit.key);
            walk(hit.def.ast, hit.def.sheet);
          }
          break;
        }
        case 'unary':
        case 'percent':
        case 'implicit':
        case 'spill':
          walk(n.operand, sheet);
          break;
        case 'binary':
          walk(n.left, sheet);
          walk(n.right, sheet);
          break;
        case 'call': {
          for (const a of n.args) walk(a, sheet);
          // Una LAMBDA con nombre llamada como función: lo que lee su cuerpo también cuenta.
          const up = n.name.toUpperCase();
          const def = this.definedNames.get(up);
          if (def && !nameGuard.has(up) && !this.registry.has(up)) {
            nameGuard.add(up);
            walk(def.ast, def.sheet);
          }
          break;
        }
        case 'apply':
          walk(n.fn, sheet);
          for (const a of n.args) walk(a, sheet);
          break;
        default:
          break;
      }
    };
    walk(node, here.sheet);
    return { deps: keys, rangos: [...rangos] };
  }

  /* ---------- Evaluación del AST ---------- */

  private evalNode(node: AstNode, env: Env): Valor {
    switch (node.kind) {
      case 'num':
        return node.value;
      case 'str':
        return node.value;
      case 'bool':
        return node.value;
      case 'array':
        return node.rows[0]![0]!;
      case 'name': {
        const m = this.evalNameNode(node, env);
        return m === undefined ? ERR.NAME : collapse(m);
      }
      case 'ref': {
        const s = this.hojaDe(node.ref.sheet, env.sheet);
        if (!this.hojas.has(s)) return collapse(this.evalNodeMatrix(node, env));
        return this.leer(s, node.ref.col, node.ref.row);
      }
      case 'err':
        return node.value;
      case 'range':
      case 'structured':
      case 'refop':
      case 'implicit':
      case 'spill':
        return collapse(this.evalNodeMatrix(node, env));
      case 'unary': {
        const v = coerceNumber(this.evalNode(node.operand, env));
        if (isError(v)) return v;
        return node.op === '-' ? -v : v;
      }
      case 'percent': {
        const v = coerceNumber(this.evalNode(node.operand, env));
        return isError(v) ? v : v / 100;
      }
      case 'binary':
        return this.evalBinary(node, env);
      case 'call': {
        const r = this.evalCall(node, env);
        return Array.isArray(r) ? collapse(r) : r;
      }
      case 'apply': {
        const r = this.evalApply(node, env);
        return Array.isArray(r) ? collapse(r) : r;
      }
      case 'empty':
        return VACIA; // argumento omitido
    }
  }

  private evalBinary(node: Extract<AstNode, { kind: 'binary' }>, env: Env): Valor {
    return applyBinary(node.op, this.evalNode(node.left, env), this.evalNode(node.right, env));
  }

  /**
   * Operador binario con difusión (broadcast) elementwise sobre arrays: un
   * escalar (1×1) se difunde; un vector fila/columna se estira contra una matriz;
   * dimensiones incompatibles → #N/A en esa celda. Permite «A1:A3*2» o
   * «A1:A3>2» (esencial para FILTER/SORT sobre condiciones).
   */
  private evalBinaryMatrix(node: Extract<AstNode, { kind: 'binary' }>, env: Env): Valor[][] {
    const L = this.evalNodeMatrix(node.left, env);
    const R = this.evalNodeMatrix(node.right, env);
    const Lr = L.length;
    const Lc = L[0]?.length ?? 0;
    const Rr = R.length;
    const Rc = R[0]?.length ?? 0;
    if (Lr <= 1 && Lc <= 1 && Rr <= 1 && Rc <= 1) {
      return [[applyBinary(node.op, L[0]?.[0] ?? VACIA, R[0]?.[0] ?? VACIA)]];
    }
    const rows = Math.max(Lr, Rr);
    const cols = Math.max(Lc, Rc);
    const out: Valor[][] = [];
    for (let r = 0; r < rows; r++) {
      const row: Valor[] = [];
      for (let c = 0; c < cols; c++) {
        const lv = L[Lr === 1 ? 0 : r]?.[Lc === 1 ? 0 : c] ?? ERR.NA;
        const rv = R[Rr === 1 ? 0 : r]?.[Rc === 1 ? 0 : c] ?? ERR.NA;
        row.push(applyBinary(node.op, lv, rv));
      }
      out.push(row);
    }
    return out;
  }

  private evalCall(node: Extract<AstNode, { kind: 'call' }>, env: Env): Valor | Valor[][] {
    const nombre = node.name.toUpperCase();
    if (nombre === 'LET') return this.evalLet(node, env);
    // Las de orden superior reciben el AST de su LAMBDA, no un valor: una funcion no
    // cabe en Valor (number|string|boolean|FormulaError) y no hace falta que quepa.
    if (ORDEN_SUPERIOR.has(nombre)) return this.evalOrdenSuperior(nombre, node, env);
    if (AGRUPADORAS.has(nombre)) return this.evalAgrupar(nombre, node, env);
    if (nombre === 'ISOMITTED') return this.evalIsOmitted(node, env);
    // LAMBDA suelta no es un valor: sin funcion que la aplique no hay nada que calcular.
    if (nombre === 'LAMBDA') return ERR.CALC;
    const fn = this.registry.get(node.name);
    if (!fn) {
      const localLam = env.lambdas?.get(nombre);
      if (localLam) return this.llamarClausura(localLam, node.args, env);
      // Un nombre definido que guarda un LAMBDA se llama como una función: =DOBLE(A1).
      const def = this.definedNames.get(nombre);
      if (def && esLambda(def.ast)) {
        return this.llamarClausura(
          {
            lam: def.ast,
            sheet: def.sheet,
            locals: undefined,
            omitidos: undefined,
            lambdas: undefined,
          },
          node.args,
          env,
        );
      }
      return ERR.NAME;
    }
    return Engine.llamar(
      fn,
      env.ctx,
      node.args.map((a) => this.makeArg(a, env)),
    );
  }

  /**
   * Llama a una función de la librería. Si pidió un solo valor de un argumento que tiene
   * varios (`LEN(A1:A3)`, `COUNTIF(A1:A9,C1:C3)`), se repite una vez por elemento y el
   * resultado es una matriz: un vector fila o columna se estira y lo que falta es #N/A.
   * Al ir por elementos puede pedir otro argumento más, y entonces se vuelve a empezar.
   */
  private static llamar(fn: FnImpl, ctx: FnCtx, args: Arg[]): Valor | Valor[][] {
    const solo = fn(ctx, args);
    let elevados = args.filter((a) => a.elevado);
    if (elevados.length === 0) return finitoDe(solo);
    for (;;) {
      const mats = args.map((a) => (elevados.includes(a) ? matrizDe(a) : undefined));
      const R = Math.max(...mats.map((m) => m?.length ?? 1));
      const C = Math.max(...mats.map((m) => m?.[0]?.length ?? 1));
      const out: Valor[][] = [];
      const antes = elevados.length;
      for (let r = 0; r < R && elevados.length === antes; r++) {
        const row: Valor[] = [];
        for (let c = 0; c < C; c++) {
          const x = fn(
            ctx,
            args.map((a, i) => {
              const m = mats[i];
              return m ? scalarArg(m[m.length === 1 ? 0 : r]?.[m[0]!.length === 1 ? 0 : c]) : a;
            }),
          );
          row.push(finitoDe(enMatriz(x)[0]?.[0] ?? ERR.VALUE));
        }
        out.push(row);
        elevados = args.filter((a) => a.elevado);
      }
      if (elevados.length === antes) return out;
    }
  }

  /**
   * LET(nombre1, valor1, [nombre2, valor2, …], cálculo): liga nombres locales a
   * valores (cada uno ve los definidos antes) y evalúa el cálculo con ellos. Los
   * valores se guardan como matriz (o clausura si es un LAMBDA).
   */
  private evalLet(node: Extract<AstNode, { kind: 'call' }>, env: Env): Valor | Valor[][] {
    const res = this.ligarLet(node, env);
    if (res instanceof FormulaError) return res;
    return this.evalNodeMatrix(res.cuerpo, res.env);
  }

  private ligarLet(
    node: Extract<AstNode, { kind: 'call' }>,
    env: Env,
  ): { cuerpo: AstNode; env: Env } | FormulaError {
    const a = node.args;
    if (a.length < 3 || a.length % 2 === 0) return ERR.VALUE; // pares nombre/valor + cálculo
    const locals = new Map(env.locals ?? []);
    const lambdas = new Map(env.lambdas ?? []);
    const childEnv: Env = { ...env, locals, lambdas };
    for (let i = 0; i + 1 < a.length - 1; i += 2) {
      const nameNode = a[i]!;
      if (nameNode.kind !== 'name') return ERR.VALUE; // el nombre debe ser un identificador
      const clave = nameNode.name.toUpperCase();
      const { m, cl } = this.evalValorOLambda(a[i + 1]!, { ...childEnv, matricial: true });
      locals.set(clave, m);
      if (cl) lambdas.set(clave, cl);
      else lambdas.delete(clave);
    }
    return { cuerpo: a[a.length - 1]!, env: childEnv };
  }

  /** Tope de llamadas anidadas a LAMBDA (una con nombre puede llamarse a sí misma). */
  private profundidadLambda = 0;

  private static nuevaClausura(lam: Extract<AstNode, { kind: 'call' }>, env: Env): Clausura {
    return {
      lam,
      sheet: env.sheet,
      locals: env.locals ? new Map(env.locals) : undefined,
      omitidos: env.omitidos ? new Set(env.omitidos) : undefined,
      lambdas: env.lambdas ? new Map(env.lambdas) : undefined,
    };
  }

  /** Invocación inmediata `expr(args…)`: `LAMBDA(x,x*2)(5)`, `LAMBDA(x,LAMBDA(y,x+y))(2)(3)`… */
  private evalApply(node: Extract<AstNode, { kind: 'apply' }>, env: Env): Valor | Valor[][] {
    const { m, cl } = this.evalValorOLambda(node.fn, env);
    if (!cl) {
      const v = collapse(m);
      return v instanceof FormulaError ? v : ERR.VALUE;
    }
    return this.llamarClausura(cl, node.args, env);
  }

  /** ¿Puede `n` producir una clausura sin evaluarlo? Evita desviar IF/CHOOSE matriciales. */
  private puedeSerLambda(n: AstNode, env: Env): boolean {
    if (n.kind === 'apply') return true;
    if (n.kind === 'name') {
      const up = n.name.toUpperCase();
      if (env.lambdas?.has(up)) return true;
      const def = this.definedNames.get(up);
      return !!def && esLambda(def.ast);
    }
    if (n.kind === 'call') {
      const up = n.name.toUpperCase();
      if (up === 'LAMBDA') return true;
      if (up === 'LET') {
        return n.args.length >= 3 && this.puedeSerLambda(n.args[n.args.length - 1]!, env);
      }
      if (up === 'IF' || up === 'CHOOSE') {
        return n.args.slice(1).some((a) => this.puedeSerLambda(a, env));
      }
      if (!this.registry.has(n.name)) {
        if (env.lambdas?.has(up)) return true;
        const def = this.definedNames.get(up);
        return !!def && esLambda(def.ast);
      }
    }
    return false;
  }

  /** Evalúa un nodo que puede devolver un valor normal O una clausura sin evaluar dos veces. */
  private evalValorOLambda(node: AstNode, env: Env): { m: Valor[][]; cl: Clausura | undefined } {
    if (node.kind === 'call') {
      if (node.name.toUpperCase() === 'LAMBDA') {
        return { m: [[ERR.CALC]], cl: Engine.nuevaClausura(node, env) };
      }
      return this.evalCallOLambda(node, env);
    }
    if (node.kind === 'name') {
      const up = node.name.toUpperCase();
      const localLam = env.lambdas?.get(up);
      if (localLam) return { m: [[ERR.CALC]], cl: localLam };
      const def = this.definedNames.get(up);
      if (def && esLambda(def.ast)) {
        return {
          m: [[ERR.CALC]],
          cl: {
            lam: def.ast,
            sheet: def.sheet,
            locals: undefined,
            omitidos: undefined,
            lambdas: undefined,
          },
        };
      }
    }
    if (node.kind === 'apply') {
      const { m, cl } = this.evalValorOLambda(node.fn, env);
      if (!cl) {
        const v = collapse(m);
        return { m: [[v instanceof FormulaError ? v : ERR.VALUE]], cl: undefined };
      }
      return this.aplicarClausuraOLambda(cl, node.args, env);
    }
    return { m: this.evalNodeMatrix(node, env), cl: undefined };
  }

  private evalCallOLambda(
    node: Extract<AstNode, { kind: 'call' }>,
    env: Env,
  ): { m: Valor[][]; cl: Clausura | undefined } {
    const up = node.name.toUpperCase();
    if (up === 'LET') {
      const res = this.ligarLet(node, env);
      if (res instanceof FormulaError) return { m: [[res]], cl: undefined };
      return this.evalValorOLambda(res.cuerpo, res.env);
    }
    if (
      up === 'IF' &&
      node.args.length >= 2 &&
      node.args.length <= 3 &&
      node.args.slice(1).some((a) => this.puedeSerLambda(a, env))
    ) {
      const b = coerceBoolean(this.evalNode(node.args[0]!, env));
      if (isError(b)) return { m: [[b]], cl: undefined };
      if (b) return this.evalValorOLambda(node.args[1]!, env);
      return node.args.length === 3
        ? this.evalValorOLambda(node.args[2]!, env)
        : { m: [[false]], cl: undefined };
    }
    if (
      up === 'CHOOSE' &&
      node.args.length >= 2 &&
      node.args.slice(1).some((a) => this.puedeSerLambda(a, env))
    ) {
      const idx = coerceNumber(this.evalNode(node.args[0]!, env));
      if (isError(idx)) return { m: [[idx]], cl: undefined };
      const k = Math.trunc(idx);
      if (k < 1 || k >= node.args.length) return { m: [[ERR.VALUE]], cl: undefined };
      return this.evalValorOLambda(node.args[k]!, env);
    }
    if (!this.registry.has(node.name)) {
      const localLam = env.lambdas?.get(up);
      if (localLam) return this.aplicarClausuraOLambda(localLam, node.args, env);
      const def = this.definedNames.get(up);
      if (def && esLambda(def.ast)) {
        return this.aplicarClausuraOLambda(
          {
            lam: def.ast,
            sheet: def.sheet,
            locals: undefined,
            omitidos: undefined,
            lambdas: undefined,
          },
          node.args,
          env,
        );
      }
    }
    return { m: this.evalNodeMatrix(node, env), cl: undefined };
  }

  private evaluarArgsLambda(
    args: readonly AstNode[],
    env: Env,
  ): { valores: Valor[][][]; omitidos: boolean[]; lams: Map<number, Clausura> | undefined } {
    const valores: Valor[][][] = [];
    const omitidos: boolean[] = [];
    let lams: Map<number, Clausura> | undefined;
    const mEnv: Env = { ...env, matricial: true };
    for (let i = 0; i < args.length; i += 1) {
      const a = args[i]!;
      if (a.kind === 'empty') {
        omitidos.push(true);
        valores.push([[VACIA]]);
        continue;
      }
      omitidos.push(false);
      const { m, cl } = this.evalValorOLambda(a, mEnv);
      valores.push(m);
      if (cl) {
        lams ??= new Map();
        lams.set(i, cl);
      }
    }
    return { valores, omitidos, lams };
  }

  private llamarClausura(
    cl: Clausura,
    args: readonly AstNode[],
    env: Env,
  ): Valor[][] | FormulaError {
    const { valores, omitidos, lams } = this.evaluarArgsLambda(args, env);
    const ligado = this.ligarClausura(cl, valores, omitidos, lams, env);
    if (ligado instanceof FormulaError) return ligado;
    this.profundidadLambda += 1;
    try {
      return this.evalNodeMatrix(ligado.cuerpo, ligado.env);
    } finally {
      this.profundidadLambda -= 1;
    }
  }

  private aplicarClausuraOLambda(
    cl: Clausura,
    args: readonly AstNode[],
    env: Env,
  ): { m: Valor[][]; cl: Clausura | undefined } {
    const { valores, omitidos, lams } = this.evaluarArgsLambda(args, env);
    const ligado = this.ligarClausura(cl, valores, omitidos, lams, env);
    if (ligado instanceof FormulaError) return { m: [[ligado]], cl: undefined };
    this.profundidadLambda += 1;
    try {
      return this.evalValorOLambda(ligado.cuerpo, ligado.env);
    } finally {
      this.profundidadLambda -= 1;
    }
  }

  /**
   * Aplica una función a unos argumentos ya evaluados: un LAMBDA literal (cierra sobre las
   * variables de su sitio), el nombre de un LAMBDA definido o de LET, o el de una función de
   * la librería (`BYROW(A1:C3, SUM)`). #VALUE! si el nodo no es nada de eso o la aridad no
   * cuadra; #NAME? si el nombre no existe.
   */
  private aplicarLambda(lam: AstNode, valores: Valor[][][], env: Env): Valor[][] | FormulaError {
    if (lam.kind === 'name') return this.aplicarPorNombre(lam.name, valores, env);
    if (esLambda(lam)) {
      return this.ejecutarClausura(Engine.nuevaClausura(lam, env), valores, [], undefined, env);
    }
    if (this.puedeSerLambda(lam, env)) {
      const { cl } = this.evalValorOLambda(lam, env);
      if (cl) return this.ejecutarClausura(cl, valores, [], undefined, env);
    }
    return ERR.VALUE;
  }

  private aplicarPorNombre(
    nombre: string,
    valores: Valor[][][],
    env: Env,
  ): Valor[][] | FormulaError {
    const up = nombre.toUpperCase();
    const localLam = env.lambdas?.get(up);
    if (localLam) return this.ejecutarClausura(localLam, valores, [], undefined, env);
    const def = this.definedNames.get(up);
    if (def && esLambda(def.ast)) {
      return this.ejecutarClausura(
        {
          lam: def.ast,
          sheet: def.sheet,
          locals: undefined,
          omitidos: undefined,
          lambdas: undefined,
        },
        valores,
        [],
        undefined,
        env,
      );
    }
    const fn = this.registry.get(nombre);
    if (!fn) return ERR.NAME;
    const r = Engine.llamar(fn, env.ctx, valores.map(matrizArg));
    if (r instanceof FormulaError) return r;
    return enMatriz(r);
  }

  /**
   * Liga los parámetros del LAMBDA de `cl` a los argumentos recibidos. Un parámetro entre
   * corchetes, `[x]`, es opcional: si falta el argumento (o llega omitido, `F(1,,3)`) vale en
   * blanco y ISOMITTED(x) da VERDADERO. Los opcionales van al final; faltar uno obligatorio o
   * sobrar argumentos es #VALUE!.
   */
  private ligarClausura(
    cl: Clausura,
    valores: Valor[][][],
    omitidosPorPosicion: readonly boolean[],
    lams: Map<number, Clausura> | undefined,
    env: Env,
  ): { cuerpo: AstNode; env: Env } | FormulaError {
    const partes = cl.lam.args;
    if (partes.length < 1) return ERR.VALUE;
    const params = partes.slice(0, -1);
    const cuerpo = partes[partes.length - 1]!;
    if (valores.length > params.length) return ERR.VALUE; // sobran argumentos
    const nombres: { nombre: string; opcional: boolean }[] = [];
    for (const pn of params) {
      if (pn.kind === 'name') nombres.push({ nombre: pn.name.toUpperCase(), opcional: false });
      else if (pn.kind === 'structured' && pn.table === '' && pn.column !== undefined)
        nombres.push({ nombre: pn.column.toUpperCase(), opcional: true });
      else return ERR.VALUE; // el parametro debe ser un identificador
    }
    // Un opcional no puede ir antes de uno obligatorio.
    const primerOpcional = nombres.findIndex((n) => n.opcional);
    if (primerOpcional >= 0 && nombres.slice(primerOpcional).some((n) => !n.opcional)) {
      return ERR.VALUE;
    }
    if (this.profundidadLambda >= 256) return ERR.NUM;
    const ligadas = new Map(cl.locals ?? []);
    const omitidos = new Set(cl.omitidos ?? []);
    const lambdas = new Map(cl.lambdas ?? []);
    for (let i = 0; i < nombres.length; i += 1) {
      const { nombre, opcional } = nombres[i]!;
      const faltaOOmitido = i >= valores.length || omitidosPorPosicion[i] === true;
      if (faltaOOmitido && !opcional) return ERR.VALUE;
      if (faltaOOmitido) {
        ligadas.set(nombre, [[VACIA]]);
        omitidos.add(nombre);
        lambdas.delete(nombre);
      } else {
        ligadas.set(nombre, valores[i]!);
        omitidos.delete(nombre);
        const argCl = lams?.get(i);
        if (argCl) lambdas.set(nombre, argCl);
        else lambdas.delete(nombre);
      }
    }
    return {
      cuerpo,
      env: { ...env, sheet: cl.sheet, locals: ligadas, omitidos, lambdas },
    };
  }

  private ejecutarClausura(
    cl: Clausura,
    valores: Valor[][][],
    omitidosPorPosicion: readonly boolean[],
    lams: Map<number, Clausura> | undefined,
    env: Env,
  ): Valor[][] | FormulaError {
    const ligado = this.ligarClausura(cl, valores, omitidosPorPosicion, lams, env);
    if (ligado instanceof FormulaError) return ligado;
    this.profundidadLambda += 1;
    try {
      return this.evalNodeMatrix(ligado.cuerpo, ligado.env);
    } finally {
      this.profundidadLambda -= 1;
    }
  }

  /** ISOMITTED(parámetro): ¿el LAMBDA en curso recibió ese parámetro? Solo vale con un
   *  nombre que sea parámetro del LAMBDA (o variable de LET): otra cosa es #NAME?. */
  private evalIsOmitted(node: Extract<AstNode, { kind: 'call' }>, env: Env): Valor {
    const n = node.args[0];
    if (node.args.length !== 1 || !n) return ERR.VALUE;
    if (n.kind !== 'name') return ERR.VALUE;
    const up = n.name.toUpperCase();
    if (!env.locals?.has(up)) return ERR.NAME;
    return env.omitidos?.has(up) ?? false;
  }

  /** Primer escalar de una matriz (los lambda de MAP/BYROW/… devuelven un valor). */
  private static escalarDe(m: Valor[][] | FormulaError): Valor {
    if (m instanceof FormulaError) return m;
    return m[0]?.[0] ?? ERR.VALUE;
  }

  /**
   * MAP, REDUCE, SCAN, MAKEARRAY, BYROW y BYCOL: las que toman una funcion.
   *
   * Todas comparten la misma idea —recorrer algo aplicando un LAMBDA— y se diferencian
   * en QUE recorren y que hacen con el resultado. El limite de celdas es el mismo que
   * usa SEQUENCE: una lambda que genere un millon de celdas cuelga la hoja, y el tope
   * convierte eso en un #NUM! que se entiende.
   */
  private evalOrdenSuperior(
    nombre: string,
    node: Extract<AstNode, { kind: 'call' }>,
    fuera: Env,
  ): Valor | Valor[][] {
    const env = { ...fuera, matricial: true };
    const a = node.args;
    const TOPE = 1_000_000;

    if (nombre === 'MAP') {
      if (a.length !== 2) return ERR.VALUE;
      const m = this.evalNodeMatrix(a[0]!, env);
      const out: Valor[][] = [];
      for (const fila of m) {
        const nueva: Valor[] = [];
        for (const v of fila) nueva.push(Engine.escalarDe(this.aplicarLambda(a[1]!, [[[v]]], env)));
        out.push(nueva);
      }
      return out;
    }

    if (nombre === 'REDUCE' || nombre === 'SCAN') {
      if (a.length !== 3) return ERR.VALUE;
      let acc = this.evalNodeMatrix(a[0]!, env);
      const m = this.evalNodeMatrix(a[1]!, env);
      const parciales: Valor[][] = [];
      for (const fila of m) {
        const linea: Valor[] = [];
        for (const v of fila) {
          const r = this.aplicarLambda(a[2]!, [acc, [[v]]], env);
          if (r instanceof FormulaError) return r;
          acc = r;
          linea.push(Engine.escalarDe(r));
        }
        parciales.push(linea);
      }
      // REDUCE devuelve SOLO el acumulado final; SCAN, el rastro entero. Esa es toda la
      // diferencia entre las dos, y confundirlas da una forma de resultado distinta.
      return nombre === 'SCAN' ? parciales : Engine.escalarDe(acc);
    }

    if (nombre === 'MAKEARRAY') {
      if (a.length !== 3) return ERR.VALUE;
      const filas = coerceNumber(this.evalNode(a[0]!, env));
      if (isError(filas)) return filas;
      const cols = coerceNumber(this.evalNode(a[1]!, env));
      if (isError(cols)) return cols;
      const R = Math.trunc(filas);
      const C = Math.trunc(cols);
      if (R < 1 || C < 1) return ERR.VALUE;
      if (R * C > TOPE) return ERR.NUM;
      const out: Valor[][] = [];
      for (let r = 1; r <= R; r += 1) {
        const fila: Valor[] = [];
        // Los indices que ve la lambda son 1-based, como los de una hoja.
        for (let c = 1; c <= C; c += 1) {
          fila.push(Engine.escalarDe(this.aplicarLambda(a[2]!, [[[r]], [[c]]], env)));
        }
        out.push(fila);
      }
      return out;
    }

    if (nombre === 'BYROW' || nombre === 'BYCOL') {
      if (a.length !== 2) return ERR.VALUE;
      const m = this.evalNodeMatrix(a[0]!, env);
      if (nombre === 'BYROW') {
        // Cada fila entra ENTERA en la lambda y sale un valor: el resultado es una
        // COLUMNA, no una fila. Devolverlo tumbado es el error tipico y solo se ve al
        // derramar junto a los datos.
        return m.map((fila) => [Engine.escalarDe(this.aplicarLambda(a[1]!, [[fila]], env))]);
      }
      const anchura = m[0]?.length ?? 0;
      const salida: Valor[] = [];
      for (let c = 0; c < anchura; c += 1) {
        const columna = m.map((fila) => fila[c] ?? ERR.NA);
        salida.push(Engine.escalarDe(this.aplicarLambda(a[1]!, [[columna]], env)));
      }
      return [salida]; // BYCOL devuelve una FILA
    }

    return ERR.NAME;
  }

  /**
   * GROUPBY y PIVOTBY (núcleo en functions/agrupar.ts). Lo de aquí es leer los argumentos:
   * las matrices, el agregador —un LAMBDA o el nombre de una función, que también puede
   * ser PERCENTOF, la única que necesita el total— y las opciones, que se pueden omitir
   * (`GROUPBY(A:A,B:B,SUM,,0)`).
   */
  private evalAgrupar(
    nombre: string,
    node: Extract<AstNode, { kind: 'call' }>,
    fuera: Env,
  ): Valor | Valor[][] {
    const env = { ...fuera, matricial: true };
    const a = node.args;
    const esPivot = nombre === 'PIVOTBY';
    // GROUPBY(filas, valores, función, [cabeceras], [total], [orden], [filtro], [relación])
    // PIVOTBY(filas, columnas, valores, función, [cabeceras], [totalF], [ordenF],
    //         [totalC], [ordenC], [filtro], [relativo_a])
    const nObl = esPivot ? 4 : 3;
    const nMax = esPivot ? 11 : 8;
    if (a.length < nObl || a.length > nMax) return ERR.VALUE;
    const dado = (i: number): AstNode | undefined => {
      const x = a[i];
      return x && x.kind !== 'empty' ? x : undefined;
    };
    const matriz = (i: number): CellValue[][] | undefined => {
      const n = dado(i);
      return n ? sinVacias(this.evalNodeMatrix(n, env)) : undefined;
    };
    const entero = (i: number): number | FormulaError | undefined => {
      const n = dado(i);
      if (!n) return undefined;
      const v = coerceNumber(this.evalNode(n, env));
      return isError(v) ? v : Math.trunc(v);
    };
    const lista = (i: number): number[] | FormulaError | undefined => {
      const m = matriz(i);
      if (!m) return undefined;
      const out: number[] = [];
      for (const fila of m) {
        for (const v of fila) {
          const x = coerceNumber(v);
          if (isError(x)) return x;
          out.push(Math.trunc(x));
        }
      }
      return out;
    };
    const fnNodo = dado(nObl - 1);
    if (!fnNodo) return ERR.VALUE;
    const pideTodos = fnNodo.kind === 'name' && fnNodo.name.toUpperCase() === 'PERCENTOF';
    const agregar: Agregador = (grupo, todos) => {
      const r = this.aplicarLambda(fnNodo, pideTodos ? [grupo, todos] : [grupo], env);
      return sinVacia(Engine.escalarDe(r));
    };
    const errores = (...xs: unknown[]): FormulaError | undefined =>
      xs.find((x): x is FormulaError => x instanceof FormulaError);

    const filasM = matriz(0);
    if (!filasM) return ERR.VALUE;
    if (esPivot) {
      const colsM = matriz(1);
      const valM = matriz(2);
      if (!colsM || !valM) return ERR.VALUE;
      const cab = entero(4);
      const totF = entero(5);
      const ordF = lista(6);
      const totC = entero(7);
      const ordC = lista(8);
      const err = errores(cab, totF, ordF, totC, ordC);
      if (err) return err;
      const r = pivotBy({
        filas: filasM,
        columnas: colsM,
        valores: valM,
        agregar,
        cabeceras: cab as number | undefined,
        totalFilas: totF as number | undefined,
        ordenFilas: ordF as number[] | undefined,
        totalColumnas: totC as number | undefined,
        ordenColumnas: ordC as number[] | undefined,
        filtro: matriz(9),
      });
      return r;
    }
    const valM = matriz(1);
    if (!valM) return ERR.VALUE;
    const cab = entero(3);
    const tot = entero(4);
    const ord = lista(5);
    const err = errores(cab, tot, ord);
    if (err) return err;
    return groupBy({
      filas: filasM,
      valores: valM,
      agregar,
      cabeceras: cab as number | undefined,
      totales: tot as number | undefined,
      orden: ord as number[] | undefined,
      filtro: matriz(6),
    });
  }

  /**
   * Resuelve un nodo `name` a una matriz: 1º variable local de LET, 2º nombre
   * definido (evaluado anclado en su hoja base). undefined si el nombre no existe.
   */
  private evalNameNode(node: Extract<AstNode, { kind: 'name' }>, env: Env): Valor[][] | undefined {
    const local = node.sheet === undefined && env.locals?.get(node.name.toUpperCase());
    if (local) return local;
    const m = this.conNombre(node, env, (ast, e) => this.evalNodeMatrix(ast, e));
    return m instanceof FormulaError ? [[m]] : m;
  }

  /** Hace algo con la definición de un nombre, anclada en su hoja: undefined si no existe (o
   *  si es una variable de LET) y `#CIRC!` si se nombra a sí mismo. */
  private conNombre<T>(
    node: Extract<AstNode, { kind: 'name' }>,
    env: Env,
    hacer: (ast: AstNode, env: Env) => T,
  ): T | FormulaError | undefined {
    const up = node.name.toUpperCase();
    if (node.sheet === undefined && env.locals?.has(up)) return undefined;
    // `Hoja2!Total` es el nombre visto desde Hoja2: el suyo, si lo tiene.
    const hit = this.lookupName(up, this.hojaDe(node.sheet, env.sheet));
    if (!hit) return undefined;
    const { key, def } = hit;
    if (this.resolvingNames.has(key)) return ERR.CIRC; // nombre recursivo
    this.resolvingNames.add(key);
    try {
      const { col, row, ctx, matricial } = env;
      return hacer(def.ast, { sheet: def.sheet, col, row, ctx, matricial });
    } finally {
      this.resolvingNames.delete(key);
    }
  }

  private evalNodeMatrix(node: AstNode, env: Env): Valor[][] {
    if (node.kind === 'array') return node.rows.map((r) => [...r]);
    if (node.kind === 'range') {
      const fila = env.matricial ? undefined : Engine.ejeEnLaFila(node, env);
      if (fila) return this.evalNodeMatrix(fila, env);
      return this.leerRango(this.rangeToRefRange(node.a, node.b, env.sheet, node.whole), true);
    }
    if (node.kind === 'structured') {
      const rr = this.resolveTableRef(node, { sheet: env.sheet, col: env.col, row: env.row });
      return rr instanceof FormulaError ? [[rr]] : this.leerRango(rr, true);
    }
    if (node.kind === 'ref') {
      const s = this.hojaDe(node.ref.sheet, env.sheet);
      if (!this.hojas.has(s)) return this.leerRango(this.toRefRange(node.ref, s), true);
      return [[this.leer(s, node.ref.col, node.ref.row)]];
    }
    if (node.kind === 'refop' && node.op === ',') {
      // La unión son los valores de cada parte, uno debajo de otro.
      return [node.left, node.right].flatMap((x) =>
        this.evalNodeMatrix(x, { ...env, matricial: true }).flatMap((fila) => fila.map((v) => [v])),
      );
    }
    if (node.kind === 'refop' || node.kind === 'spill' || node.kind === 'implicit') {
      const rr = this.evalRef(node, env);
      if (rr) return rr instanceof FormulaError ? [[rr]] : this.leerRango(rr, true);
      // `@` sobre un valor: el primero de los que haya.
      const m = node.kind === 'implicit' ? this.evalNodeMatrix(node.operand, env) : [];
      return [[m[0]?.[0] ?? ERR.VALUE]];
    }
    if (node.kind === 'call') {
      const r = this.evalCall(node, env);
      return enMatriz(r);
    }
    if (node.kind === 'apply') {
      const r = this.evalApply(node, env);
      return enMatriz(r);
    }
    if (node.kind === 'name') {
      return this.evalNameNode(node, env) ?? [[ERR.NAME]];
    }
    if (node.kind === 'binary') {
      return this.evalBinaryMatrix(node, env);
    }
    if (node.kind === 'unary' || node.kind === 'percent') {
      const m = this.evalNodeMatrix(node.operand, env);
      if (m.length <= 1 && (m[0]?.length ?? 0) <= 1) return [[this.evalNode(node, env)]];
      return m.map((row) =>
        row.map((v) => {
          const n = coerceNumber(v);
          if (isError(n)) return n;
          if (node.kind === 'percent') return n / 100;
          return node.op === '-' ? -n : n;
        }),
      );
    }
    return [[this.evalNode(node, env)]];
  }

  private makeArg(node: AstNode, env: Env): Arg {
    let mv: Valor[][] | undefined; // entera: lo que pide quien lee una matriz
    let uv: Valor[][] | undefined; // para quien pide un solo valor
    let limpia: CellValue[][] | undefined;
    let refCache: RefRange | undefined;
    let refComputed = false;
    // Arrow functions para capturar `this` (el motor) léxicamente, sin alias.
    const computeRef = (): RefRange | undefined => {
      if (!refComputed) {
        refComputed = true;
        const r = this.evalRef(node, env);
        if (r instanceof FormulaError) mv = uv = [[r]];
        else refCache = r;
      }
      return refCache;
    };
    // Una llamada que devuelve una referencia se evalúa una vez: con RANDBETWEEN dentro de
    // OFFSET, el rango que se mide y el que se lee tienen que ser el mismo.
    const rango = (): RefRange | undefined =>
      node.kind === 'call' && REFERENCIALES[node.name.toUpperCase()] ? computeRef() : refCache;
    const cruda = (): Valor[][] => {
      if (mv === undefined) {
        const rr = rango();
        mv ??= rr
          ? this.leerRango(rr, true)
          : this.evalNodeMatrix(node, env.matricial ? env : { ...env, matricial: true });
        if (!uv && (env.matricial || !llevaEje(node))) uv = mv;
      }
      return mv;
    };
    const arg: Arg = {
      valor: (): Valor => {
        uv ??= env.matricial || !llevaEje(node) ? cruda() : this.evalNodeMatrix(node, env);
        if (uv.length > 1 || (uv[0]?.length ?? 0) > 1) arg.elevado = true;
        return collapse(uv);
      },
      value: () => sinVacia(arg.valor!()),
      crudo: cruda,
      matrix: () => {
        if (!limpia) {
          // Un rango se lee ya limpio, sin pasar por la copia con las vacías marcadas.
          const rr = mv ? undefined : esReferencia(node) ? computeRef() : rango();
          limpia = rr ? this.leerRango(rr, false).map((f) => f as CellValue[]) : sinVacias(cruda());
        }
        return limpia;
      },
      get ref(): RefRange | undefined {
        return computeRef();
      },
      omitido: node.kind === 'empty',
      areas: areasDe(node),
      literal:
        node.kind === 'str' ||
        node.kind === 'binary' ||
        node.kind === 'unary' ||
        node.kind === 'percent',
    };
    return arg;
  }

  /** `A:A` o `3:3` leídas donde se quiere un valor: la celda de la fila (o la columna) de la
   *  fórmula. undefined si el rango no es un eje, o si es de varias columnas o filas. */
  private static ejeEnLaFila(
    node: Extract<AstNode, { kind: 'range' }>,
    env: Env,
  ): AstNode | undefined {
    if (node.whole === undefined || ejeAncho(node)) return undefined;
    const donde = node.whole === 'col' ? { row: env.row } : { col: env.col };
    return { kind: 'ref', ref: { ...node.a, ...donde } };
  }
}

/** ¿Hay en el nodo una columna o una fila entera (que se lee distinto según quién pregunta)? */
function llevaEje(n: AstNode): boolean {
  switch (n.kind) {
    case 'range':
      return n.whole !== undefined;
    case 'name':
      return true; // puede serlo
    case 'unary':
    case 'percent':
    case 'implicit':
    case 'spill':
      return llevaEje(n.operand);
    case 'binary':
    case 'refop':
      return llevaEje(n.left) || llevaEje(n.right);
    case 'call':
      return n.args.some(llevaEje);
    default:
      return false;
  }
}

/** ¿El nodo es, sin evaluarlo, una referencia? (Un nombre puede serlo o no.) */
function esReferencia(n: AstNode): boolean {
  if (n.kind === 'call') return REFERENCIALES[n.name.toUpperCase()] !== undefined;
  return ['ref', 'range', 'structured', 'refop', 'spill', 'name'].includes(n.kind);
}

/** Cuántas áreas tiene una referencia: dos en `(A1:A3,C1)` (AREAS). */
function areasDe(n: AstNode): number {
  return n.kind === 'refop' && n.op === ',' ? areasDe(n.left) + areasDe(n.right) : 1;
}

/** Operador binario sobre dos valores ya evaluados (semántica ECMA-376). */
function applyBinary(op: BinOp, lv: Valor, rv: Valor): Valor {
  if (op === '&') {
    const l = coerceText(lv);
    if (isError(l)) return l;
    const r = coerceText(rv);
    return isError(r) ? r : l + r;
  }
  if (op === '=' || op === '<>' || op === '<' || op === '>' || op === '<=' || op === '>=') {
    // Dos números que coinciden en 15 cifras significativas son iguales (0,1+0,2 = 0,3), como en Excel.
    const cmp =
      typeof lv === 'number' && typeof rv === 'number' && mismoA15(lv, rv)
        ? 0
        : compareValues(lv, rv);
    if (isError(cmp)) return cmp;
    switch (op) {
      case '=':
        return cmp === 0;
      case '<>':
        return cmp !== 0;
      case '<':
        return cmp < 0;
      case '>':
        return cmp > 0;
      case '<=':
        return cmp <= 0;
      case '>=':
        return cmp >= 0;
    }
  }
  // El texto vacío no es un número; una celda vacía sí, un 0.
  const l = lv === '' ? ERR.VALUE : coerceNumber(lv);
  if (isError(l)) return l;
  const r = rv === '' ? ERR.VALUE : coerceNumber(rv);
  if (isError(r)) return r;
  switch (op) {
    case '+':
      return casiIguales(l, -r) ? 0 : finito(l + r);
    case '-':
      return casiIguales(l, r) ? 0 : finito(l - r);
    case '*':
      return finito(l * r);
    case '/':
      return r === 0 ? ERR.DIV0 : finito(l / r);
    case '^':
      return finito(Math.pow(l, r));
  }
  return ERR.VALUE; // inalcanzable (todos los operadores cubiertos)
}

/** Un desbordamiento (±∞) o un NaN es #NUM!, como en Excel. */
function finito(p: number): Valor {
  return Number.isFinite(p) ? p : ERR.NUM;
}

/** ¿La resta de los dos es solo el error de redondeo de haberlos calculado (0,3−0,2−0,1)? Los
 *  enteros son exactos: su resta siempre cuenta. */
function casiIguales(a: number, b: number): boolean {
  if (a === b) return true;
  const d = Math.abs(a - b);
  const tope = 2 ** -48;
  if (!(d < Math.abs(a) * tope && d < Math.abs(b) * tope)) return false;
  return !(Number.isInteger(a) && Number.isInteger(b));
}

/** ¿Iguales a 15 cifras significativas? El atajo descarta casi todo sin formatear. */
function mismoA15(a: number, b: number): boolean {
  if (a === b) return true;
  if (Math.abs(a - b) > 1e-10 * Math.max(Math.abs(a), Math.abs(b))) return false;
  return Number(a.toPrecision(15)) === Number(b.toPrecision(15));
}

/** Colapsa una matriz a escalar: 1×1 → su valor; multi-celda → #VALUE!. */
function collapse(m: Valor[][]): Valor {
  if (m.length === 1 && m[0]!.length === 1) return m[0]![0]!;
  if (m.length === 0 || m[0]!.length === 0) return ERR.VALUE;
  return ERR.VALUE;
}

// Reexport de conveniencia: convertir índice de columna a letra (para agentes).
export { numToCol };
