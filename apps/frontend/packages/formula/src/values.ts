/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Valores de celda y errores canónicos de hoja de cálculo, más las reglas de
 * coacción (a número, texto, booleano) y comparación de la semántica
 * OpenFormula / ECMA-376. Código original (clean-room).
 */

import { parseDateTimeText } from './fechas.js';

/** Códigos de error canónicos de una hoja de cálculo. */
export type ErrorCode =
  | '#DIV/0!'
  | '#VALUE!'
  | '#NAME?'
  | '#REF!'
  | '#N/A'
  | '#NUM!'
  | '#NULL!'
  | '#SPILL!' // un array dinámico no cabe: choca con una celda ocupada
  | '#CALC!' // un array vacío (FILTER/UNIQUE sin resultados)
  | '#CIRC!' // referencia circular (equivalente a la #REF! circular de Excel)
  | '#BUSY!'; // la función aún no ha llegado (`perezosas.ts`): el de Excel para «calculando»

/** Un error de fórmula. Es un *valor* de celda: se propaga como tal. */
export class FormulaError {
  constructor(readonly code: ErrorCode) {}
  toString(): string {
    return this.code;
  }
}

/** Singletons de error: reutilízalos, no hace falta instanciar. */
export const ERR = {
  DIV0: new FormulaError('#DIV/0!'),
  VALUE: new FormulaError('#VALUE!'),
  NAME: new FormulaError('#NAME?'),
  REF: new FormulaError('#REF!'),
  NA: new FormulaError('#N/A'),
  NUM: new FormulaError('#NUM!'),
  NULL: new FormulaError('#NULL!'),
  SPILL: new FormulaError('#SPILL!'),
  CALC: new FormulaError('#CALC!'),
  CIRC: new FormulaError('#CIRC!'),
  BUSY: new FormulaError('#BUSY!'),
} as const;

/** El valor calculado de una celda o subexpresión. */
export type CellValue = number | string | boolean | FormulaError;

/**
 * Lo que se lee de una celda en la que no hay nada, y lo que vale un argumento que no se
 * escribió: 0 en una cuenta, "" en un texto, y al compararlo lo que haga falta (`A1=0` y
 * `A1=""` son ciertos los dos). El motor lo distingue de un texto vacío para eso y porque
 * una fórmula que lo devuelve da 0; no llega a la caché ni a `getValue`.
 */
export class Vacia {
  toString(): string {
    return '';
  }
}
export const VACIA = new Vacia();

/** Un valor tal como se leyó, distinguiendo la celda vacía del texto vacío. */
export type Valor = CellValue | Vacia;

/** El valor con la celda vacía como texto vacío, que es como la ven las funciones. */
export function sinVacia(v: Valor): CellValue {
  return v instanceof Vacia ? '' : v;
}

/** Una matriz con las celdas vacías como texto vacío. */
export function sinVacias(m: Valor[][]): CellValue[][] {
  return m.map((fila) => fila.map(sinVacia));
}

export function isError(v: Valor): v is FormulaError {
  return v instanceof FormulaError;
}

/**
 * Formatea un número al «General» aproximado: enteros tal cual, decimales
 * redondeados a 15 cifras significativas (colapsa el ruido binario de f64,
 * p. ej. 0.1+0.2 → «0.3»).
 */
export function formatNumber(n: number): string {
  if (!Number.isFinite(n)) return '#NUM!';
  const s = Number.isInteger(n) ? String(n) : String(Number(n.toPrecision(15)));
  // El exponente como en una hoja, con dos cifras y en mayúscula: 1E+21, 1.5E-07.
  return s.replace(
    /e([-+])(\d+)$/,
    (_t, signo: string, e: string) => `E${signo}${e.padStart(2, '0')}`,
  );
}

/**
 * Coacción a número (semántica de hoja): número→él mismo, booleano→1/0,
 * texto→parseado (vacío = 0; no numérico = #VALUE!), error→se propaga.
 */
export function coerceNumber(v: Valor): number | FormulaError {
  if (v instanceof Vacia) return 0;
  if (typeof v === 'number') return v;
  if (typeof v === 'boolean') return v ? 1 : 0;
  if (v instanceof FormulaError) return v;
  if (v.trim() === '') return 0; // las funciones ven '' en una celda vacía
  return numeroDeTexto(v) ?? ERR.VALUE;
}

const NUM_RE = /^[-+]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?$/;
/** «1,234.5» o «1.234,5»: miles de tres en tres. */
const MILES_RE = /^[-+]?\d{1,3}(?:(?:,\d{3})+(?:\.\d*)?|(?:\.\d{3})+,\d*|(?:\.\d{3}){2,})$/;
const FRACCION_RE = /^([-+]?)(\d+)\s+(\d+)\/(\d+)$/;

/**
 * El número que un texto dice, o undefined si no dice ninguno: es lo que Excel lee en
 * `="12"+1`, en VALUE("12 €") y en COUNTIF(…,">10:30"). Entiende el porcentaje, la moneda, los
 * negativos entre paréntesis o con el signo detrás, las fracciones («1 1/2»), las horas y las
 * fechas. La coma y el punto se distinguen por dónde están —«1.234,56» y «12,5» solo se
 * pueden leer de una forma—; si caben las dos, como en «1,234», manda el inglés de las
 * fórmulas.
 */
export function numeroDeTexto(texto: string): number | undefined {
  let s = texto.trim();
  if (NUM_RE.test(s)) return Number(s);
  let signo = 1;
  let cien = 1;
  if (/^\(.*\)$/.test(s)) {
    signo = -1;
    s = s.slice(1, -1).trim();
  } else if (/^[^-+]*\d\s*-$/.test(s)) {
    signo = -1;
    s = s.slice(0, -1).trim();
  }
  while (s.endsWith('%')) {
    cien *= 100;
    s = s.slice(0, -1).trim();
  }
  const signoMoneda = s.startsWith('+') || s.startsWith('-') ? s[0]! : '';
  const trasSigno = (signoMoneda ? s.slice(1) : s).trimStart();
  if (trasSigno.length > 0 && '$€£¥'.includes(trasSigno[0]!)) {
    s = signoMoneda + trasSigno.slice(1).trimStart();
  }
  if (s.length > 0 && '$€£¥'.includes(s[s.length - 1]!)) {
    s = s.slice(0, -1).trimEnd();
  }
  s = s.trim();
  const f = FRACCION_RE.exec(s);
  if (f && Number(f[4]) !== 0) {
    signo *= f[1] === '-' ? -1 : 1;
    return (signo * (Number(f[2]) + Number(f[3]) / Number(f[4]))) / cien;
  }
  if (MILES_RE.test(s)) {
    const coma = s.lastIndexOf(',') > s.lastIndexOf('.') && s.includes('.');
    const puntos = !s.includes(',');
    s = coma || puntos ? s.replaceAll('.', '').replace(',', '.') : s.replaceAll(',', '');
  } else if (/^[-+]?\d*,\d+$/.test(s)) s = s.replace(',', '.');
  if (NUM_RE.test(s)) return (signo * Number(s)) / cien;
  // Una fecha o una hora no llevan ni signo, ni moneda, ni porcentaje.
  return s === texto.trim() ? parseDateTimeText(s) : undefined;
}

/**
 * El número de un texto escrito como argumento de una función que agrega (SUM("2";1) = 3 en
 * Excel): como coerceNumber, pero el texto vacío no es un cero sino #VALUE!.
 */
export function numeroDeLiteral(v: string): number | FormulaError {
  return v.trim() === '' ? ERR.VALUE : coerceNumber(v);
}

/**
 * Coacción a texto: texto→él mismo, número→formateado, booleano→«TRUE»/«FALSE»,
 * error→se propaga.
 */
export function coerceText(v: Valor): string | FormulaError {
  if (v instanceof Vacia) return '';
  if (typeof v === 'string') return v;
  if (typeof v === 'number') return formatNumber(v);
  if (typeof v === 'boolean') return v ? 'TRUE' : 'FALSE';
  return v;
}

/**
 * Coacción a booleano: booleano→él mismo, número→(≠0), texto→TRUE/FALSE
 * (insensible a mayúsculas; vacío = FALSE; otro = #VALUE!), error→se propaga.
 */
export function coerceBoolean(v: Valor): boolean | FormulaError {
  if (v instanceof Vacia) return false;
  if (typeof v === 'boolean') return v;
  if (typeof v === 'number') return v !== 0;
  if (v instanceof FormulaError) return v;
  const t = v.trim().toUpperCase();
  if (t === '' || t === 'FALSE') return false;
  if (t === 'TRUE') return true;
  return ERR.VALUE;
}

/** Rango de tipos para comparar mixtos: número < texto < booleano. */
function rank(v: number | string | boolean): 0 | 1 | 2 {
  return typeof v === 'number' ? 0 : typeof v === 'string' ? 1 : 2;
}

/** Lo que vale una celda vacía al compararla con `v`. */
function vaciaJuntoA(v: Valor): CellValue {
  if (typeof v === 'number') return 0;
  return typeof v === 'boolean' ? false : '';
}

/**
 * Compara dos valores según la ordenación de hoja de cálculo. Devuelve
 * -1/0/1, o el error si alguno lo es. Texto insensible a mayúsculas; en
 * tipos distintos manda el rango número<texto<booleano.
 */
export function compareValues(x1: Valor, x2: Valor): number | FormulaError {
  const a = x1 instanceof Vacia ? vaciaJuntoA(x2) : x1;
  const b = x2 instanceof Vacia ? vaciaJuntoA(x1) : x2;
  if (a instanceof FormulaError) return a;
  if (b instanceof FormulaError) return b;
  const ra = rank(a);
  const rb = rank(b);
  if (ra !== rb) return ra < rb ? -1 : 1;
  if (typeof a === 'number' && typeof b === 'number') return a < b ? -1 : a > b ? 1 : 0;
  if (typeof a === 'boolean' && typeof b === 'boolean') {
    const x = a ? 1 : 0;
    const y = b ? 1 : 0;
    return x < y ? -1 : x > y ? 1 : 0;
  }
  const x = String(a).toUpperCase();
  const y = String(b).toUpperCase();
  return x < y ? -1 : x > y ? 1 : 0;
}

/* ---------- Lo que dice el texto de una celda ---------- */

/**
 * Lo que vale una celda sin fórmula por el texto que guarda: un número si parsea limpio
 * (admite «%» final), TRUE/FALSE, o el texto tal cual (incl. HTML). El apóstrofo que fuerza a
 * leerla como texto no es parte de él (ver `textoForzado`).
 */
export function valorLiteral(raw: string): CellValue {
  const v = literalSinForzar(raw);
  return typeof v === 'string' ? textoDeLiteral(v) : v;
}

function literalSinForzar(raw: string): CellValue {
  const t = raw.trim();
  if (t === '') return '';
  const up = t.toUpperCase();
  if (up === 'TRUE') return true;
  if (up === 'FALSE') return false;
  let s = t;
  let pct = false;
  if (s.endsWith('%')) {
    pct = true;
    s = s.slice(0, -1).trim();
  }
  if (NUM_RE.test(s)) {
    const n = Number(s);
    return pct ? n / 100 : n;
  }
  return raw;
}

/** ¿Guardado sin más se leería como otra cosa: una fórmula, un número o un booleano? */
function seLeeDeOtroModo(texto: string): boolean {
  if (/^\s*\{?=/.test(texto)) return true;
  if (texto.startsWith("'")) return seLeeDeOtroModo(texto.slice(1));
  return typeof literalSinForzar(texto) !== 'string';
}

/**
 * El texto como se guarda en una celda para que siga siendo texto: «007», «1.5» o «=nota» con
 * un apóstrofo delante, como en cualquier hoja de cálculo, y los demás tal cual.
 */
export function textoForzado(texto: string): string {
  return seLeeDeOtroModo(texto) ? `'${texto}` : texto;
}

/** El texto de una celda sin el apóstrofo que lo fuerza. Un «'90s» de verdad no lo lleva. */
export function textoDeLiteral(raw: string): string {
  return raw.startsWith("'") && seLeeDeOtroModo(raw.slice(1)) ? raw.slice(1) : raw;
}
