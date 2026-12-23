/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El PEGADO ESPECIAL: solo los valores, solo las fórmulas o solo el formato, sumando,
 * restando, multiplicando o dividiendo lo que ya hay, y cambiando filas por columnas. Aquí
 * va lo que no toca el portapapeles ni la hoja. La app nativa hace lo mismo
 * (`apps/fyne/calcus/pegado.go`), con los mismos vectores
 * (`test/vectores/calcus-funciones.json`).
 */
import { formatNumber } from '@sytue/formula/ligero';

export const QUE_PEGAR = ['all', 'values', 'formulas', 'formats'] as const;
export type QuePegar = (typeof QUE_PEGAR)[number];

export const OPERACIONES = ['add', 'sub', 'mul', 'div'] as const;
export type Operacion = (typeof OPERACIONES)[number];

export interface OrdenPegado {
  what: QuePegar;
  op?: Operacion;
  transpose?: true;
}

export function saneaPegado(v: unknown): OrdenPegado | null {
  if (typeof v !== 'object' || v === null) return null;
  const o = v as { what?: QuePegar; op?: Operacion; transpose?: unknown };
  if (!QUE_PEGAR.includes(o.what!)) return null;
  const out: OrdenPegado = { what: o.what! };
  // El formato no se suma.
  if (o.what !== 'formats' && o.op && OPERACIONES.includes(o.op)) out.op = o.op;
  if (o.transpose === true) out.transpose = true;
  return out;
}

/** Filas por columnas. Una fila más corta deja el hueco. */
export function transponer<T>(filas: readonly (readonly T[])[], hueco: T): T[][] {
  const ancho = filas.reduce((n, f) => Math.max(n, f.length), 0);
  return Array.from({ length: ancho }, (_, c) => filas.map((f) => f[c] ?? hueco));
}

const SIGNO: Record<Operacion, string> = { add: '+', sub: '-', mul: '*', div: '/' };

/** Lo que hay en una celda: su texto crudo («=…» si es fórmula) y su número, si lo tiene. */
export interface Operando {
  texto: string;
  num: number | null;
}

/**
 * Lo que queda al operar lo copiado sobre lo que hay: null si la celda no se toca (se copió
 * un hueco o un texto, o lo que hay es un texto). Una vacía cuenta como cero. Si hay alguna
 * fórmula, el resultado es otra fórmula, y así sigue viva; dividir por cero también la
 * deja escrita, para que se vea el error y no un número inventado.
 */
export function operarCelda(hay: Operando, copiado: Operando, op: Operacion): string | null {
  const vacia = hay.texto === '';
  const fHay = hay.texto.startsWith('=');
  const fCop = copiado.texto.startsWith('=');
  if (!fCop && copiado.num === null) return null;
  if (!fHay && !vacia && hay.num === null) return null;
  const a = vacia ? 0 : hay.num;
  const b = copiado.num;
  const cero = op === 'div' && !fCop && b === 0;
  if (!fHay && !fCop && !cero) {
    const r = op === 'add' ? a! + b! : op === 'sub' ? a! - b! : op === 'mul' ? a! * b! : a! / b!;
    return formatNumber(r);
  }
  const escrito = (o: Operando, formula: boolean, n: number | null): string => {
    if (formula) return `(${o.texto.slice(1)})`;
    return n! < 0 ? `(${formatNumber(n!)})` : formatNumber(n!);
  };
  return `=${escrito(hay, fHay, a)}${SIGNO[op]}${escrito(copiado, fCop, b)}`;
}
