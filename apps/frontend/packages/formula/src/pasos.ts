/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EVALUAR UNA FÓRMULA PASO A PASO, como «Evaluar fórmula» de Excel: qué parte se calcula en
 * cada momento, qué da, y cómo queda la fórmula. Cada parte se evalúa como está escrita en la
 * fórmula de verdad, no con los valores ya puestos: SUM(A1,3) con un texto en A1 no es lo
 * mismo que SUM("5",3). El motor de Go hace lo mismo (`apps/nucleo/formula/pasos.go`), con los
 * mismos vectores (`apps/nucleo/formula/testdata/pasos.json`).
 */
import type { Engine } from './engine.js';
import { parseConTramos, type AstNode, type CellRef, type Tramo } from './parser.js';
import { coerceBoolean, ERR, formatNumber, isError, type CellValue } from './values.js';

/** La fórmula antes del paso, en tres trozos —`parte` es lo que se calcula—, y lo que da.
 *  Todo como se guarda: con los nombres en inglés y el punto decimal. */
export interface PasoDeFormula {
  antes: string;
  parte: string;
  despues: string;
  valor: string;
  /** La celda que se lee, si el paso es leer una. */
  celda?: CellRef;
}

/** Una fórmula de más pasos se calcula de una vez a partir de ahí. */
const MAX_PASOS = 300;
const MAX_VALORES = 40;

/** Las que ligan nombres dentro de sus argumentos: por dentro no se pueden calcular sueltas. */
const OPACAS = new Set(
  'LET LAMBDA MAP REDUCE SCAN BYROW BYCOL MAKEARRAY ISOMITTED GROUPBY PIVOTBY'.split(' '),
);
/** Las que miran la referencia y no lo que hay en ella. */
const DE_REFERENCIA = new Set(
  'ROW ROWS COLUMN COLUMNS OFFSET CELL FORMULATEXT ISFORMULA ISREF AREAS SHEET SHEETS SUBTOTAL AGGREGATE GETPIVOTDATA'.split(
    ' ',
  ),
);
/** De estas solo se calcula de antemano lo que decide qué rama se toma. */
const ELIGEN = new Set(['IFS', 'SWITCH', 'CHOOSE']);

const comoSeEscribe = (v: CellValue): string => {
  if (isError(v)) return v.code;
  if (typeof v === 'number') return formatNumber(v);
  if (typeof v === 'boolean') return v ? 'TRUE' : 'FALSE';
  return `"${v.replaceAll('"', '""')}"`;
};

function comoSeEscriben(m: readonly CellValue[][]): string {
  if (m.length === 1 && m[0]!.length === 1) return comoSeEscribe(m[0]![0]!);
  let quedan = MAX_VALORES;
  const filas: string[] = [];
  for (const f of m) {
    if (quedan <= 0) break;
    filas.push(f.slice(0, quedan).map(comoSeEscribe).join(','));
    quedan -= f.length;
  }
  return `{${filas.join(';')}${quedan < 0 || filas.length < m.length ? '…' : ''}}`;
}

/** Los pasos de `formula` como si estuviera en (`col`, `row`) de `hoja`. [] si no se entiende o
 *  no hay nada que calcular (`=5`). */
export function pasosDeFormula(
  motor: Pick<Engine, 'evaluateMatrix'>,
  hoja: string,
  formula: string,
  col: number,
  row: number,
): PasoDeFormula[] {
  const src = formula.startsWith('=') ? formula.slice(1) : formula;
  let ast: AstNode;
  let donde: Map<AstNode, Tramo>;
  try {
    ({ ast, donde } = parseConTramos(src));
  } catch {
    return [];
  }
  const pasos: PasoDeFormula[] = [];
  // Lo ya calculado, en orden y sin solaparse.
  let hechos: { ini: number; fin: number; valor: string }[] = [];
  const texto = (ini: number, fin: number): string => {
    let out = '';
    let i = ini;
    for (const h of hechos) {
      if (h.ini < ini || h.fin > fin) continue;
      out += src.slice(i, h.ini) + h.valor;
      i = h.fin;
    }
    return out + src.slice(i, fin);
  };
  const valor = (n: AstNode): CellValue[][] => {
    const [ini, fin] = donde.get(n)!;
    return motor.evaluateMatrix(hoja, src.slice(ini, fin), col, row);
  };
  const unico = (m: CellValue[][]): CellValue | null =>
    m.length === 1 && m[0]!.length === 1 ? m[0]![0]! : null;
  const lleno = (n: AstNode): boolean => pasos.length >= MAX_PASOS && n !== ast;
  const paso = (n: AstNode, m?: CellValue[][]): void => {
    if (lleno(n)) return;
    const [ini, fin] = donde.get(n)!;
    const v = comoSeEscriben(m ?? valor(n));
    pasos.push({
      antes: texto(0, ini),
      parte: texto(ini, fin),
      despues: texto(fin, src.length),
      valor: v,
      ...(n.kind === 'ref' ? { celda: n.ref } : {}),
    });
    const i = hechos.findIndex((h) => h.ini >= ini);
    hechos = hechos.filter((h) => h.fin <= ini || h.ini >= fin);
    hechos.splice(i < 0 ? hechos.length : i, 0, { ini, fin, valor: v });
  };
  const llamada = (n: Extract<AstNode, { kind: 'call' }>): void => {
    const nombre = n.name.toUpperCase();
    const [primero] = n.args;
    if (OPACAS.has(nombre) || !primero) return;
    if (nombre === 'IF') {
      recorrer(primero);
      const v = primero.kind === 'empty' ? null : unico(valor(primero));
      const si = v === null ? null : coerceBoolean(v);
      const rama = typeof si === 'boolean' ? n.args[si ? 1 : 2] : undefined;
      if (rama) recorrer(rama);
    } else if (nombre === 'IFERROR' || nombre === 'IFNA') {
      recorrer(primero);
      const v = primero.kind === 'empty' ? null : unico(valor(primero));
      const falla = v !== null && isError(v) && (nombre === 'IFERROR' || v.code === ERR.NA.code);
      if (falla && n.args[1]) recorrer(n.args[1]);
    } else if (ELIGEN.has(nombre)) {
      recorrer(primero);
    } else {
      const refs = DE_REFERENCIA.has(nombre);
      for (const a of n.args) if (!refs || !/^(?:ref|name|structured)$/.test(a.kind)) recorrer(a);
    }
  };
  const recorrer = (n: AstNode): void => {
    if (lleno(n)) return;
    switch (n.kind) {
      case 'ref':
        paso(n);
        break;
      case 'name':
      case 'structured': {
        const m = valor(n);
        if (n === ast || unico(m) !== null) paso(n, m); // un rango se queda como está escrito
        break;
      }
      case 'unary':
      case 'percent':
        if (n.operand.kind === 'num') break; // -5 y 5% ya son un valor
        recorrer(n.operand);
        paso(n);
        break;
      case 'binary':
        recorrer(n.left);
        recorrer(n.right);
        paso(n);
        break;
      case 'call':
        llamada(n);
        paso(n);
        break;
      case 'implicit':
      case 'apply':
        paso(n);
        break;
      case 'range':
      case 'refop':
      case 'spill':
        if (n === ast) paso(n);
        break;
      default: // lo que ya es un valor
    }
  };
  recorrer(ast);
  return pasos;
}
