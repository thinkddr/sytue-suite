/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Tokenizador + parser de descenso recursivo de expresiones de fórmula (lo que
 * va tras el «=»). Semántica de precedencia ECMA-376 (la negación unaria liga
 * más fuerte que «^», por eso -2^2 = 4). Código original (clean-room).
 */
import { ERR, type CellValue, type FormulaError } from './values.js';

/** Referencia a una celda. `col`/`row` son 0-based. `sheet` = undefined si no cualifica hoja;
 *  «Ene:Dic» es un tramo de hojas (`SUM(Ene:Dic!B5)`): un nombre de hoja no lleva «:». */
export interface CellRef {
  sheet: string | undefined;
  col: number;
  row: number;
  colAbs: boolean;
  rowAbs: boolean;
}

export type BinOp = '+' | '-' | '*' | '/' | '^' | '&' | '=' | '<>' | '<' | '>' | '<=' | '>=';

/** Los operadores que combinan referencias, no valores. */
export type RefOp = ':' | ' ' | ',';

/**
 * Área de una referencia estructurada de tabla (`Tabla[#…]`): el cuerpo de datos
 * (por defecto), todo (cabeceras+datos+totales), solo cabeceras o la fila de
 * totales. Es sintáctica: el resolutor de tablas del editor la traduce a filas.
 */
export type TableArea = 'data' | 'all' | 'headers' | 'totals' | 'headersData' | 'dataTotals';

/** Nodo del AST tipado. */
export type AstNode =
  | { kind: 'num'; value: number }
  | { kind: 'str'; value: string }
  | { kind: 'bool'; value: boolean }
  // Constante matricial {1,2;3,4}: filas separadas por «;» y columnas por «,». Solo literales.
  | { kind: 'array'; rows: CellValue[][] }
  | { kind: 'ref'; ref: CellRef }
  // Rango de celdas (A1:B2) o de EJE ENTERO (A:A, A:C, 1:1, 3:5). `whole`:
  //  - undefined → rango de celdas normal; `a`/`b` son celdas completas.
  //  - 'col'      → columna(s) entera(s); solo `a.col..b.col` cuentan (las filas
  //                 se acotan al rango usado de la hoja al evaluar; `row` = 0).
  //  - 'row'      → fila(s) entera(s); solo `a.row..b.row` cuentan (`col` = 0).
  // Los extremos de eje entero se normalizan al parsear (C:A → A:C, 5:3 → 3:5).
  | { kind: 'range'; a: CellRef; b: CellRef; whole?: 'col' | 'row' }
  | { kind: 'name'; name: string; sheet: string | undefined } // nombre no soportado → #NAME? al evaluar
  // Referencia estructurada `Tabla[Columna]` (paridad Excel/Sheets). `table` = ''
  // si la tabla es implícita (la que contiene la celda). `column` = undefined si
  // solo se pide un área (p. ej. `Tabla[#Todo]`). El motor la resuelve a un
  // RefRange vía el resolutor inyectado; #REF!/#NAME? si no existe.
  | {
      kind: 'structured';
      table: string;
      column: string | undefined;
      /** La última columna de un tramo: `Tabla[[Ene]:[Mar]]`. */
      columnTo?: string;
      area: TableArea;
      thisRow: boolean;
    }
  | { kind: 'unary'; op: '-' | '+'; operand: AstNode }
  | { kind: 'percent'; operand: AstNode }
  | { kind: 'binary'; op: BinOp; left: AstNode; right: AstNode }
  // Un error escrito en la fórmula: `=IF(A1="",#N/A,A1)`, o el `#REF!` que deja un borrado.
  | { kind: 'err'; value: FormulaError }
  // Operadores de REFERENCIA: «:» con un extremo calculado (`A1:INDEX(B:B,3)`), « » (la
  // intersección, `B:B 3:3`) y «,» (la unión, solo entre paréntesis: `SUM((A1:A3,C1))`).
  | { kind: 'refop'; op: RefOp; left: AstNode; right: AstNode }
  // `@A1:A9` (intersección implícita: el valor de su fila) y `A1#` (todo lo que derrama A1).
  | { kind: 'implicit'; operand: AstNode }
  | { kind: 'spill'; operand: AstNode }
  | { kind: 'call'; name: string; args: AstNode[] }
  // Invocación inmediata de una expresión que devuelve un LAMBDA:
  // `LAMBDA(x, x*2)(5)`, `LAMBDA(x, LAMBDA(y, x+y))(2)(3)` o `IF(c, LAMBDA(…), LAMBDA(…))(5)`.
  | { kind: 'apply'; fn: AstNode; args: AstNode[] }
  // Argumento OMITIDO entre separadores: IF(A1,,2), GROUPBY(A:A,B:B,SUM,,0). Para quien lo
  // recibe es un valor en blanco; GROUPBY/PIVOTBY y los LAMBDA con parámetros opcionales
  // lo distinguen de un argumento vacío de verdad (ISOMITTED).
  | { kind: 'empty' };

export class ParseError extends Error {}

/* ---------- Utilidades de coordenadas A1 ---------- */

/** «A»→0, «Z»→25, «AA»→26… (columna a índice 0-based). */
export function colToNum(letters: string): number {
  let n = 0;
  const up = letters.toUpperCase();
  for (let i = 0; i < up.length; i++) n = n * 26 + (up.charCodeAt(i) - 64);
  return n - 1;
}

/** 0→«A», 25→«Z», 26→«AA»… (índice 0-based a columna). */
export function numToCol(col: number): string {
  let n = col + 1;
  let out = '';
  while (n > 0) {
    const r = (n - 1) % 26;
    out = String.fromCharCode(65 + r) + out;
    n = Math.floor((n - 1) / 26);
  }
  return out;
}

const CELL_RE = /^(\$?)([A-Za-z]{1,3})(\$?)([0-9]+)$/;
const COL_RE = /^(\$?)([A-Za-z]{1,3})$/; // columna sola: A, $A, AB…
const ROW_RE = /^(\$?)([0-9]{1,7})$/; // fila sola: 1, $1, 1048576…

/** Parsea «A1», «$A$1», «B$3»… a CellRef (sin hoja). Lanza si no encaja. */
export function parseCellWord(w: string, sheet: string | undefined): CellRef {
  const m = CELL_RE.exec(w);
  if (!m) throw new ParseError(`referencia inválida: ${w}`);
  return {
    sheet,
    col: colToNum(m[2]!),
    row: Number(m[4]) - 1,
    colAbs: m[1] === '$',
    rowAbs: m[3] === '$',
  };
}

/** Tipo de extremo de referencia: celda completa (A1), columna sola (A/$A) o
 *  fila sola (1/$1). */
export type RefEndKind = 'cell' | 'col' | 'row';

/** Un extremo de referencia ya clasificado. Para 'col' `row`=0 (irrelevante);
 *  para 'row' `col`=0. El `whole` del nodo de rango dice qué eje manda. */
export interface RefEnd {
  kind: RefEndKind;
  col: number;
  row: number;
  colAbs: boolean;
  rowAbs: boolean;
}

/**
 * Clasifica una palabra/token como extremo de referencia: celda (A1/$A$1),
 * columna entera (A/$A) o fila entera (1/$1); null si no es ninguna. Es la ÚNICA
 * fuente de verdad del reconocimiento de referencias (la reutilizan el parser y
 * el editor, para no repetir regex de refs a mano). Una fila desnuda llega como
 * el texto del token numérico (p. ej. «3»).
 */
export function parseRefEnd(w: string): RefEnd | null {
  const cell = CELL_RE.exec(w);
  if (cell) {
    return {
      kind: 'cell',
      col: colToNum(cell[2]!),
      row: Number(cell[4]) - 1,
      colAbs: cell[1] === '$',
      rowAbs: cell[3] === '$',
    };
  }
  const col = COL_RE.exec(w);
  if (col)
    return { kind: 'col', col: colToNum(col[2]!), row: 0, colAbs: col[1] === '$', rowAbs: false };
  const row = ROW_RE.exec(w);
  if (row)
    return { kind: 'row', col: 0, row: Number(row[2]) - 1, colAbs: false, rowAbs: row[1] === '$' };
  return null;
}

/** Construye un CellRef a partir de un extremo clasificado y una hoja. */
function endRef(e: RefEnd, sheet: string | undefined): CellRef {
  return { sheet, col: e.col, row: e.row, colAbs: e.colAbs, rowAbs: e.rowAbs };
}

/* ---------- Tokenizador ---------- */

interface Tok {
  t:
    | 'num'
    | 'str'
    | 'word'
    | 'qsheet'
    | 'op'
    | 'lparen'
    | 'rparen'
    | 'sep'
    | 'colon'
    | 'bang'
    | 'percent'
    | 'bracket'
    | 'array'
    | 'err'
    | 'hash'
    | 'at';
  v: string; // en 'bracket': el texto interior crudo (sin los corchetes exteriores)
  /** Hay un espacio delante: entre dos referencias, es el operador de intersección. */
  esp?: boolean;
}

/**
 * Una palabra: función, celda, nombre u hoja. Letras de cualquier alfabeto, como en Excel:
 * con solo las inglesas, `=España!A1` y `=año*2` no se entendían.
 */
export const PALABRA_RE = /[\p{L}_$][\p{L}\p{M}\p{Nd}_$.]*/uy;
/**
 * Un error escrito en la fórmula. Se admiten también los que escribe el Excel español y el
 * «#¡REF!» que dejaban las versiones anteriores al borrar una fila.
 */
export const ERROR_RE =
  /#(?:DIV\/0!|¡DIV\/0!|VALUE!|¡VALOR!|NAME\?|¿NOMBRE\?|REF!|¡REF!|N\/A|N\/D|NUM!|¡NUM!|NULL!|¡NULO!|SPILL!|¡DESBORDAMIENTO!|CALC!|¡CALC!|CIRC!)/iy;
const DIGIT = /[0-9]/;

/** Dónde empieza y dónde acaba algo en el texto de la fórmula. */
export type Tramo = readonly [ini: number, fin: number];

/** Con `tramos`, apunta dónde está cada pieza. */
function lex(s: string, tramos?: Tramo[]): Tok[] {
  const toks: Tok[] = [];
  const n = s.length;
  let i = 0;
  let vistos = 0; // tokens que había en la vuelta anterior: el nuevo lleva `esp`
  let esp = false;
  let desde = 0;
  while (i < n) {
    if (toks.length > vistos) {
      tramos?.push([desde, i]);
      if (esp) toks[toks.length - 1]!.esp = true;
      vistos = toks.length;
      esp = false;
    }
    const c = s[i]!;
    // El espacio duro entra pegado desde una página: es un espacio más.
    if (c === ' ' || c === '\t' || c === '\n' || c === '\r' || c === '\u00a0') {
      esp = true;
      i++;
      continue;
    }
    desde = i;
    if (DIGIT.test(c) || (c === '.' && DIGIT.test(s[i + 1] ?? ''))) {
      let j = i + 1;
      while (j < n && /[0-9.]/.test(s[j]!)) j++;
      if (s[j] === 'e' || s[j] === 'E') {
        j++;
        if (s[j] === '+' || s[j] === '-') j++;
        while (j < n && DIGIT.test(s[j]!)) j++;
      }
      toks.push({ t: 'num', v: s.slice(i, j) });
      i = j;
      continue;
    }
    if (c === '"') {
      let j = i + 1;
      let out = '';
      while (j < n) {
        if (s[j] === '"') {
          if (s[j + 1] === '"') {
            out += '"';
            j += 2;
            continue;
          }
          j++;
          break;
        }
        out += s[j];
        j++;
      }
      toks.push({ t: 'str', v: out });
      i = j;
      continue;
    }
    if (c === "'") {
      let j = i + 1;
      let out = '';
      while (j < n) {
        if (s[j] === "'") {
          if (s[j + 1] === "'") {
            out += "'";
            j += 2;
            continue;
          }
          j++;
          break;
        }
        out += s[j];
        j++;
      }
      toks.push({ t: 'qsheet', v: out });
      i = j;
      continue;
    }
    const two = s.slice(i, i + 2);
    if (two === '<=' || two === '>=' || two === '<>') {
      toks.push({ t: 'op', v: two });
      i += 2;
      continue;
    }
    if ('+-*/^&=<>'.includes(c)) {
      toks.push({ t: 'op', v: c });
      i++;
      continue;
    }
    if (c === '[') {
      // Región de corchetes de una referencia estructurada `Tabla[…]`. Captura
      // la zona balanceada (admite un nivel anidado `[[#Datos],[Col]]`) como un
      // solo token con el texto interior crudo; el parser lo interpreta luego.
      // El apóstrofo escapa el siguiente carácter (así `'[`/`']` no descuadran).
      let depth = 1;
      let j = i + 1;
      let out = '';
      while (j < n && depth > 0) {
        const ch = s[j]!;
        if (ch === "'") {
          out += ch + (s[j + 1] ?? '');
          j += 2;
          continue;
        }
        if (ch === '[') depth++;
        else if (ch === ']') {
          depth--;
          if (depth === 0) {
            j++;
            break;
          }
        }
        out += ch;
        j++;
      }
      if (depth !== 0) throw new ParseError('falta «]» en la referencia de tabla');
      toks.push({ t: 'bracket', v: out });
      i = j;
      continue;
    }
    if (c === '{') {
      // Constante matricial: se captura entera (respetando los textos entre comillas) como un
      // solo token con su interior crudo; el parser lo lee con `parseArrayLiteral`.
      let j = i + 1;
      let enTexto = false;
      while (j < n && (enTexto || s[j] !== '}')) {
        if (s[j] === '"') enTexto = !enTexto;
        j++;
      }
      if (j >= n) throw new ParseError('falta «}» en la constante matricial');
      toks.push({ t: 'array', v: s.slice(i + 1, j) });
      i = j + 1;
      continue;
    }
    if (c === '(') {
      toks.push({ t: 'lparen', v: c });
      i++;
      continue;
    }
    if (c === ')') {
      toks.push({ t: 'rparen', v: c });
      i++;
      continue;
    }
    if (c === ',' || c === ';') {
      toks.push({ t: 'sep', v: c });
      i++;
      continue;
    }
    if (c === ':') {
      toks.push({ t: 'colon', v: c });
      i++;
      continue;
    }
    if (c === '!') {
      toks.push({ t: 'bang', v: c });
      i++;
      continue;
    }
    if (c === '%') {
      toks.push({ t: 'percent', v: c });
      i++;
      continue;
    }
    if (c === '#') {
      ERROR_RE.lastIndex = i;
      const m = ERROR_RE.exec(s);
      toks.push(m ? { t: 'err', v: m[0] } : { t: 'hash', v: c });
      i += m ? m[0].length : 1;
      continue;
    }
    if (c === '@') {
      toks.push({ t: 'at', v: c });
      i++;
      continue;
    }
    PALABRA_RE.lastIndex = i;
    const w = PALABRA_RE.exec(s);
    if (w) {
      toks.push({ t: 'word', v: w[0] });
      i += w[0].length;
      continue;
    }
    throw new ParseError(`carácter inesperado: «${c}»`);
  }
  if (esp && toks.length > vistos) toks[toks.length - 1]!.esp = true;
  if (toks.length > vistos) tramos?.push([desde, i]);
  return toks;
}

/** Los errores que se pueden escribir como elemento de una constante matricial. */
const ERRORES_LITERALES: Record<string, FormulaError> = {
  '#DIV/0!': ERR.DIV0,
  '#VALUE!': ERR.VALUE,
  '#NAME?': ERR.NAME,
  '#REF!': ERR.REF,
  '#N/A': ERR.NA,
  '#NUM!': ERR.NUM,
  '#NULL!': ERR.NULL,
  '#SPILL!': ERR.SPILL,
  '#CALC!': ERR.CALC,
  '#CIRC!': ERR.CIRC,
  '#¡DIV/0!': ERR.DIV0,
  '#¡VALOR!': ERR.VALUE,
  '#¿NOMBRE?': ERR.NAME,
  '#¡REF!': ERR.REF,
  '#N/D': ERR.NA,
  '#¡NUM!': ERR.NUM,
  '#¡NULO!': ERR.NULL,
  '#¡DESBORDAMIENTO!': ERR.SPILL,
  '#¡CALC!': ERR.CALC,
};

/**
 * El interior de una constante matricial («1,2;3,4» o «"a","b"») como filas de valores.
 * Elementos: números (con signo), textos entre comillas, VERDADERO/FALSO, errores y huecos
 * (un hueco es un blanco). Todas las filas con las mismas columnas, como en Excel.
 */
export function parseArrayLiteral(inner: string): CellValue[][] {
  const rows: CellValue[][] = [[]];
  let cur = '';
  let enTexto = false;
  let eraTexto = false; // el elemento llevaba comillas: «""» es un texto vacío, no un hueco
  const cierra = (): void => {
    const t = cur.trim();
    let v: CellValue;
    if (eraTexto) {
      if (!/^"(?:[^"]|"")*"$/.test(t))
        throw new ParseError('elemento de constante matricial no válido');
      v = t.slice(1, -1).replace(/""/g, '"');
    } else if (t === '') v = '';
    else if (/^(TRUE|VERDADERO)$/i.test(t)) v = true;
    else if (/^(FALSE|FALSO)$/i.test(t)) v = false;
    else if (ERRORES_LITERALES[t.toUpperCase()]) v = ERRORES_LITERALES[t.toUpperCase()]!;
    else if (/^[-+]?(\d+\.?\d*|\.\d+)([eE][-+]?\d+)?$/.test(t)) v = Number(t);
    else throw new ParseError(`elemento de constante matricial no válido: «${t}»`);
    rows[rows.length - 1]!.push(v);
    cur = '';
    eraTexto = false;
  };
  for (const c of inner) {
    if (c === '"') {
      enTexto = !enTexto;
      eraTexto = true;
      cur += c;
    } else if (!enTexto && c === ',') cierra();
    else if (!enTexto && c === ';') {
      cierra();
      rows.push([]);
    } else cur += c;
  }
  cierra();
  const ancho = rows[0]!.length;
  if (rows.some((r) => r.length !== ancho))
    throw new ParseError('las filas de una constante matricial deben tener las mismas columnas');
  return rows;
}

/* ---------- Parser (descenso recursivo por precedencia) ---------- */

/** ¿Puede el nodo devolver un LAMBDA y recibir una lista de argumentos «(…)» detrás? */
function esInvocable(n: AstNode): boolean {
  return n.kind === 'call' || n.kind === 'apply' || n.kind === 'name';
}

function esLambdaNodo(n: AstNode): boolean {
  return n.kind === 'call' && n.name.toUpperCase() === 'LAMBDA';
}

/** ¿Puede el nodo ser una referencia, y no un valor? Es lo que admiten «:», « », «#» y «@». */
function esReferible(n: AstNode): boolean {
  switch (n.kind) {
    case 'ref':
    case 'range':
    case 'name':
    case 'structured':
    case 'refop':
    case 'spill':
    case 'call':
    case 'err':
      return true;
    default:
      return false;
  }
}

class Parser {
  private p = 0;
  constructor(
    private readonly toks: Tok[],
    private readonly tramos?: readonly Tramo[],
    private readonly donde?: Map<AstNode, Tramo>,
  ) {}

  /** Apunta que `n` va desde la pieza `desde` hasta la última leída, si alguien lo pide. */
  private marca(n: AstNode, desde: number): AstNode {
    if (this.tramos) this.donde?.set(n, [this.tramos[desde]![0], this.tramos[this.p - 1]![1]]);
    return n;
  }

  private peek(): Tok | undefined {
    return this.toks[this.p];
  }
  private next(): Tok {
    const t = this.toks[this.p];
    if (!t) throw new ParseError('fin de expresión inesperado');
    this.p++;
    return t;
  }
  private isOp(...ops: string[]): boolean {
    const t = this.peek();
    return !!t && t.t === 'op' && ops.includes(t.v);
  }

  parse(): AstNode {
    const node = this.compare();
    if (this.peek()) throw new ParseError(`sobra «${this.peek()!.v}» tras la expresión`);
    return node;
  }

  private compare(): AstNode {
    const desde = this.p;
    let left = this.concat();
    while (this.isOp('=', '<>', '<', '>', '<=', '>=')) {
      const op = this.next().v as BinOp;
      const right = this.concat();
      left = this.marca({ kind: 'binary', op, left, right }, desde);
    }
    return left;
  }
  private concat(): AstNode {
    const desde = this.p;
    let left = this.addSub();
    while (this.isOp('&')) {
      this.next();
      const right = this.addSub();
      left = this.marca({ kind: 'binary', op: '&', left, right }, desde);
    }
    return left;
  }
  private addSub(): AstNode {
    const desde = this.p;
    let left = this.mulDiv();
    while (this.isOp('+', '-')) {
      const op = this.next().v as BinOp;
      const right = this.mulDiv();
      left = this.marca({ kind: 'binary', op, left, right }, desde);
    }
    return left;
  }
  private mulDiv(): AstNode {
    const desde = this.p;
    let left = this.power();
    while (this.isOp('*', '/')) {
      const op = this.next().v as BinOp;
      const right = this.power();
      left = this.marca({ kind: 'binary', op, left, right }, desde);
    }
    return left;
  }
  private power(): AstNode {
    // Asocia por la IZQUIERDA, como Excel: 2^3^2 es 64, no 512.
    const desde = this.p;
    let left = this.unary();
    while (this.isOp('^')) {
      this.next();
      left = this.marca({ kind: 'binary', op: '^', left, right: this.unary() }, desde);
    }
    return left;
  }
  private unary(): AstNode {
    if (this.isOp('-', '+')) {
      const desde = this.p;
      const op = this.next().v as '-' | '+';
      return this.marca({ kind: 'unary', op, operand: this.unary() }, desde);
    }
    return this.postfix();
  }
  private postfix(): AstNode {
    const desde = this.p;
    let node = this.interseccion();
    while (this.peek()?.t === 'percent') {
      this.next();
      node = this.marca({ kind: 'percent', operand: node }, desde);
    }
    return node;
  }

  /** «B:B 3:3»: dos referencias separadas solo por un espacio. */
  private interseccion(): AstNode {
    const desde = this.p;
    if (this.peek()?.t === 'at') {
      this.next();
      return this.marca({ kind: 'implicit', operand: this.interseccion() }, desde);
    }
    let left = this.rango();
    for (;;) {
      const t = this.peek();
      const abre =
        t?.t === 'word' ||
        t?.t === 'qsheet' ||
        t?.t === 'lparen' ||
        (t?.t === 'num' && this.toks[this.p + 1]?.t === 'colon'); // una fila: «3:3»
      if (!abre || !t.esp || !esReferible(left)) return left;
      const right = this.rango();
      if (!esReferible(right)) throw new ParseError('la intersección pide dos referencias');
      left = this.marca({ kind: 'refop', op: ' ', left, right }, desde);
    }
  }

  /** «A1:INDEX(…)»: un rango con algún extremo que no es una celda escrita (los demás los
   *  cierra `finishRange`), y detrás el «#» de lo derramado. */
  private rango(): AstNode {
    const desde = this.p;
    let left = this.derramado();
    while (this.peek()?.t === 'colon') {
      if (!esReferible(left)) throw new ParseError('«:» une dos referencias');
      this.next();
      const right = this.derramado();
      if (!esReferible(right)) throw new ParseError('se esperaba una referencia tras «:»');
      left = this.marca({ kind: 'refop', op: ':', left, right }, desde);
    }
    return left;
  }

  private derramado(): AstNode {
    const desde = this.p;
    const node = this.aplicacion();
    const t = this.peek();
    if (t?.t !== 'hash' || t.esp || !esReferible(node)) return node;
    this.next();
    return this.marca({ kind: 'spill', operand: node }, desde);
  }

  /** Llamadas inmediatas encadenadas tras un primario: `LAMBDA(x,x*2)(5)`,
   *  `LAMBDA(x,LAMBDA(y,x+y))(2)(3)` o `(LAMBDA(x,x*2))(5)`. Con un espacio delante de «(»
   *  solo aplica sobre LAMBDA, para no chocar con el operador de intersección. */
  private aplicacion(): AstNode {
    const desde = this.p;
    let node = this.marca(this.primary(), desde); // con sus paréntesis, si los lleva
    for (
      let t = this.peek();
      t?.t === 'lparen' && esInvocable(node) && (!t.esp || esLambdaNodo(node));
      t = this.peek()
    ) {
      node = this.marca({ kind: 'apply', fn: node, args: this.argumentos() }, desde);
    }
    return node;
  }

  /** Lee «(arg1, arg2, …)», admitiendo argumentos omitidos entre separadores. */
  private argumentos(): AstNode[] {
    this.next(); // «(»
    const args: AstNode[] = [];
    // Un argumento puede faltar entre dos separadores o antes del «)» tras un «,»;
    // «F()» sin nada sigue siendo cero argumentos.
    const argumento = (): AstNode => {
      const t = this.peek()?.t;
      return t === 'sep' || t === 'rparen' ? { kind: 'empty' } : this.compare();
    };
    if (this.peek()?.t !== 'rparen') {
      args.push(argumento());
      while (this.peek()?.t === 'sep') {
        this.next();
        args.push(argumento());
      }
    }
    const close = this.next();
    if (close.t !== 'rparen') throw new ParseError('falta «)» en la llamada');
    return args;
  }

  private primary(): AstNode {
    const t = this.next();
    if (t.t === 'num') {
      // Fila desnuda como extremo izquierdo de un rango de filas enteras: «3:5»
      // (el lexer tokeniza «3» como número, no como palabra).
      if (this.peek()?.t === 'colon') {
        const a = parseRefEnd(t.v);
        if (a && a.kind === 'row') {
          this.next(); // «:»
          return this.finishRange(a, undefined);
        }
      }
      return { kind: 'num', value: Number(t.v) };
    }
    if (t.t === 'str') return { kind: 'str', value: t.v };
    if (t.t === 'array') return { kind: 'array', rows: parseArrayLiteral(t.v) };
    if (t.t === 'lparen') {
      let e = this.compare();
      // Dentro de unos paréntesis que no son de una función, el separador es la UNIÓN.
      while (this.peek()?.t === 'sep') {
        this.next();
        const right = this.compare();
        if (!esReferible(e) || !esReferible(right))
          throw new ParseError('la unión pide referencias');
        e = { kind: 'refop', op: ',', left: e, right };
      }
      const close = this.next();
      if (close.t !== 'rparen') throw new ParseError('falta «)»');
      return e;
    }
    if (t.t === 'err') return this.error(t);
    if (t.t === 'word' || t.t === 'qsheet') return this.reference(t);
    // Corchete suelto `[@Columna]` / `[Columna]`: referencia estructurada de la
    // tabla implícita (la que contiene la celda que se evalúa).
    if (t.t === 'bracket') return structuredNode('', t.v);
    throw new ParseError(`token inesperado: «${t.v}»`);
  }

  /**
   * Un error escrito. Al borrar una hoja, Excel deja `#REF!A1` (o `#REF!$A$1:B2`): la
   * dirección que sigue ya no dice nada, y todo ello vale `#REF!`.
   */
  private error(t: Tok): AstNode {
    const value = ERRORES_LITERALES[t.v.toUpperCase()] ?? ERR.NAME;
    if (value === ERR.REF) {
      const pegada = (): boolean => {
        const w = this.peek();
        return !!w && !w.esp && (w.t === 'word' || w.t === 'num') && parseRefEnd(w.v) !== null;
      };
      if (pegada()) {
        this.next();
        if (this.peek()?.t === 'colon') {
          this.next();
          if (!pegada()) throw new ParseError('se esperaba una referencia tras «:»');
          this.next();
        }
      }
    }
    return { kind: 'err', value };
  }

  /** ¿Lo que sigue al «:» es el otro extremo escrito de un rango (y no una llamada, otra
   *  hoja o un nombre)? */
  private cierraRango(kind: RefEndKind): boolean {
    const b = this.toks[this.p + 1];
    if (!b || (b.t !== 'word' && b.t !== 'num')) return false;
    const tras = this.toks[this.p + 2]?.t;
    if (tras === 'lparen' || tras === 'bang') return false;
    return kind !== 'cell' || parseRefEnd(b.v) !== null;
  }

  /** Resuelve una palabra/hoja en ref, rango, llamada, booleano o nombre. */
  private reference(head: Tok): AstNode {
    let sheet: string | undefined;
    let word = head;
    // Un tramo de hojas sin comillas: `Ene:Dic!B5`. Con ellas ya llega en una pieza.
    if (
      head.t === 'word' &&
      this.peek()?.t === 'colon' &&
      this.toks[this.p + 1]?.t === 'word' &&
      this.toks[this.p + 2]?.t === 'bang'
    ) {
      const otra = this.toks[this.p + 1]!.v;
      // `A1:Hoja2!B9` no es un tramo sino un rango raro: «A1» no puede ser una hoja.
      if (parseRefEnd(head.v)?.kind !== 'cell') {
        this.p += 2;
        head = { t: 'qsheet', v: `${head.v}:${otra}` };
      }
    }
    if (this.peek()?.t === 'bang') {
      this.next(); // '!'
      sheet = head.v;
      const ref = this.next();
      if (ref.t === 'err') return this.error(ref); // `Hoja1!#REF!`
      // Tras «!» va una referencia: word (A1, A, $1…) o un num (fila desnuda: Hoja1!3:5).
      if (ref.t !== 'word' && ref.t !== 'num')
        throw new ParseError('se esperaba una referencia tras «!»');
      word = ref;
    }

    // Referencia estructurada `Tabla[Columna]`: palabra (no cualificada, las
    // tablas son globales) seguida de un corchete.
    if (!sheet && this.peek()?.t === 'bracket') {
      return structuredNode(word.v, this.next().v);
    }

    // Llamada a función: palabra (no cualificada) seguida de «(».
    if (!sheet && this.peek()?.t === 'lparen') {
      return { kind: 'call', name: word.v, args: this.argumentos() };
    }

    const up = word.v.toUpperCase();
    if (!sheet && up === 'TRUE') return { kind: 'bool', value: true };
    if (!sheet && up === 'FALSE') return { kind: 'bool', value: false };

    const end = parseRefEnd(word.v);
    if (end) {
      if (this.peek()?.t === 'colon' && this.cierraRango(end.kind)) {
        this.next();
        return this.finishRange(end, sheet); // A1:B2, A:C, $1:$3, Hoja1!A:A…
      }
      // Solo una CELDA suelta es referencia; una columna/fila sola («A», «$3») no
      // lo es → cae a nombre (dará #NAME? al evaluar, como Excel).
      if (end.kind === 'cell') return { kind: 'ref', ref: endRef(end, sheet) };
    }

    return { kind: 'name', name: word.v, sheet };
  }

  /**
   * Cierra un rango tras el «:»: parsea el extremo derecho (word o num), exige
   * que ambos extremos sean del MISMO tipo (celda/columna/fila) y normaliza los
   * de eje entero invertidos (C:A → A:C, 5:3 → 3:5). El extremo derecho hereda la
   * hoja del izquierdo.
   */
  private finishRange(a: RefEnd, sheet: string | undefined): AstNode {
    const bTok = this.next();
    const b = bTok.t === 'word' || bTok.t === 'num' ? parseRefEnd(bTok.v) : null;
    if (!b) throw new ParseError('se esperaba una referencia tras «:»');
    if (a.kind !== b.kind) throw new ParseError('extremos de rango incompatibles');
    if (a.kind === 'cell') return { kind: 'range', a: endRef(a, sheet), b: endRef(b, sheet) };
    const whole: 'col' | 'row' = a.kind === 'col' ? 'col' : 'row';
    const swap = whole === 'col' ? a.col > b.col : a.row > b.row;
    const [lo, hi] = swap ? [b, a] : [a, b];
    return { kind: 'range', a: endRef(lo, sheet), b: endRef(hi, sheet), whole };
  }
}

/* ---------- Referencias estructuradas de tabla ---------- */

/** Construye el nodo `structured` a partir del nombre de tabla y el texto crudo
 *  interior del corchete (ya sin los corchetes exteriores). */
const structuredNode = (table: string, inner: string): AstNode => {
  return { kind: 'structured', table, ...parseBracketSpec(inner) };
};

/** Quita el apóstrofo que escapa a un carácter especial de tabla (`[ ] # ' @`). */
const unescapeSpec = (s: string): string => s.replace(/'([[\]#'@])/g, '$1');

/** Mapea una palabra clave de área `#…` (ES/EN) a su área, o a la marca de fila
 *  actual (`#Esta fila`/`#This Row`), o undefined si no la reconoce. */
const specifierArea = (s: string): TableArea | 'thisRow' | undefined => {
  switch (s.slice(1).replace(/\s+/g, '').toLowerCase()) {
    case 'todo':
    case 'all':
      return 'all';
    case 'datos':
    case 'data':
      return 'data';
    case 'cabeceras':
    case 'encabezados':
    case 'headers':
    case 'header':
      return 'headers';
    case 'totales':
    case 'totals':
    case 'total':
      return 'totals';
    case 'estafila':
    case 'thisrow':
      return 'thisRow';
    default:
      return undefined; // `#desconocido` → no aporta (la ref quedará sin resolver)
  }
};

/** Clasifica un especificador simple: `#Área`, `@Columna`/`@`, o un nombre de
 *  columna. El prefijo `#`/`@` se mira SIN desescapar (así `['@Total]` es una
 *  columna literal, no la fila actual); el nombre sí se desescapa. */
const classifyPart = (raw: string): { column?: string; area?: TableArea; thisRow?: boolean } => {
  const t = raw.trim();
  if (t.startsWith('#')) {
    const a = specifierArea(t);
    if (a === 'thisRow') return { thisRow: true };
    // Un área que no existe se pide como columna, que tampoco: #REF!, y no los datos.
    return a ? { area: a } : { column: t };
  }
  if (t.startsWith('@')) {
    const rest = t.slice(1).trim();
    return rest ? { thisRow: true, column: unescapeSpec(rest) } : { thisRow: true };
  }
  return { column: unescapeSpec(t) };
};

/** Extrae los grupos `[…]` de un especificador anidado `[#Datos],[Columna]`, con el
 *  separador que llevan delante, respetando el escape con apóstrofo. Un solo recorrido O(n). */
const bracketGroups = (inner: string): { texto: string; tramo: boolean }[] => {
  const parts: { texto: string; tramo: boolean }[] = [];
  let i = 0;
  let tramo = false;
  while (i < inner.length) {
    if (inner[i] !== '[') {
      if (inner[i] === ':') tramo = true;
      i++; // separadores (coma/espacio) entre grupos
      continue;
    }
    let depth = 1;
    let j = i + 1;
    let out = '';
    while (j < inner.length && depth > 0) {
      const c = inner[j]!;
      if (c === "'") {
        out += c + (inner[j + 1] ?? ''); // el escape lo deshace classifyPart
        j += 2;
        continue;
      }
      if (c === '[') depth++;
      else if (c === ']') {
        depth--;
        if (depth === 0) break;
      }
      out += c;
      j++;
    }
    parts.push({ texto: out, tramo });
    tramo = false;
    i = j + 1;
  }
  return parts;
};

export interface BracketSpec {
  column: string | undefined;
  columnTo?: string;
  area: TableArea;
  thisRow: boolean;
}

/** Dos áreas a la vez: `[#Encabezados],[#Datos]` y `[#Datos],[#Totales]`; otra pareja es todo. */
const areaDe = (areas: ReadonlySet<TableArea>): TableArea => {
  if (areas.size === 0) return 'data';
  if (areas.size === 1) return [...areas][0]!;
  if (areas.size > 2 || !areas.has('data')) return 'all';
  return areas.has('headers') ? 'headersData' : areas.has('totals') ? 'dataTotals' : 'all';
};

/**
 * Interpreta el texto interior de un corchete estructurado en (columnas, área,
 * fila-actual). Formas soportadas: `Columna`, `@Columna`, `#Datos`/`#Todo`/
 * `#Encabezados`/`#Totales` (ES y EN), la forma anidada `[#Datos],[Columna]` y los tramos
 * `[Ene]:[Mar]` y `@[Ene]:[Mar]`. Función PURA (exportada para tests).
 */
export const parseBracketSpec = (inner: string): BracketSpec => {
  let trimmed = inner.trim();
  let thisRow = false;
  if (/^@\s*\[/.test(trimmed)) {
    thisRow = true;
    trimmed = trimmed.slice(1).trim();
  }
  const parts = trimmed.startsWith('[')
    ? bracketGroups(trimmed)
    : [{ texto: trimmed, tramo: false }];
  const areas = new Set<TableArea>();
  let column: string | undefined;
  let columnTo: string | undefined;
  for (const p of parts) {
    const c = classifyPart(p.texto);
    if (c.area) areas.add(c.area);
    if (c.thisRow) thisRow = true;
    if (c.column === undefined) continue;
    if (p.tramo && column !== undefined) columnTo = c.column;
    else column = c.column;
  }
  const spec = { column, area: areaDe(areas), thisRow };
  return columnTo === undefined ? spec : { ...spec, columnTo };
};

/**
 * Parsea una expresión de fórmula. Acepta un «=» inicial opcional (así puede
 * recibir el texto crudo de la celda o solo la expresión). Lanza ParseError.
 */
export function parseFormula(input: string): AstNode {
  let src = input;
  if (src.startsWith('=')) src = src.slice(1);
  return new Parser(lex(src)).parse();
}

/** `parseFormula` de una expresión SIN su «=», y dónde está cada nodo en ella (los argumentos
 *  omitidos, no). */
export function parseConTramos(src: string): { ast: AstNode; donde: Map<AstNode, Tramo> } {
  const tramos: Tramo[] = [];
  const donde = new Map<AstNode, Tramo>();
  const ast = new Parser(lex(src, tramos), tramos, donde).parse();
  return { ast, donde };
}
