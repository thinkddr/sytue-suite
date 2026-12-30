/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CAMPOS CALCULADOS de una tabla dinámica: una fórmula sobre los campos del origen
 * («=Importe/Unidades»). Como en Excel, cada nombre vale la SUMA de ese campo en los
 * registros de la casilla, así que el total no es la suma de lo de arriba sino la fórmula
 * hecha con los totales. Un nombre con espacios u otros signos va entre comillas simples.
 *
 * La fórmula no ve la hoja: ni celdas, ni rangos, ni nombres definidos. Es el mismo cálculo
 * que `apps/nucleo/formula/analisis/dinamica_calculo.go`.
 */
import { Engine, FormulaError } from '@sytue/formula/motor';

const FICHA =
  /"(?:[^"]|"")*"|'(?:[^']|'')+'|(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?|[\p{L}_][\p{L}\p{N}_.]*|\s+|./gsu;
const PALABRA = /^[\p{L}_][\p{L}\p{N}_.]*$/u;
const LOGICO = /^(?:true|false)$/i;

/** Una fórmula lista: los campos que lee y lo que da con la suma de cada uno, en ese orden. */
export interface Calculo {
  fields: number[];
  valor: (sumas: readonly number[]) => number | string;
}

/** Cómo se escribe el nombre de un campo en una fórmula. */
export const nombreEnFormula = (n: string): string =>
  PALABRA.test(n) && !LOGICO.test(n) ? n : `'${n.replaceAll("'", "''")}'`;

/** Los trozos de la fórmula: el texto tal cual y, en su sitio, el índice de cada campo. null si
 *  nombra algo que no es un campo o una función. */
function trozosDe(formula: string, nombres: readonly string[]): (string | number)[] | null {
  const fichas = formula.replace(/^\s*=/, '').match(FICHA) ?? [];
  const iguales = nombres.map((n) => n.trim().toLowerCase());
  const out: (string | number)[] = [];
  for (const [i, x] of fichas.entries()) {
    const comillas = x.length > 1 && x.startsWith("'");
    if (!comillas && !PALABRA.test(x)) {
      if (/^[:!$[\]']$/.test(x)) return null;
      out.push(x);
      continue;
    }
    const llama = fichas[i + 1]?.trim() === '' ? fichas[i + 2] : fichas[i + 1];
    if (!comillas && (llama === '(' || LOGICO.test(x))) {
      out.push(x);
      continue;
    }
    const nombre = comillas ? x.slice(1, -1).replaceAll("''", "'") : x;
    const f = iguales.indexOf(nombre.trim().toLowerCase());
    if (f < 0) return null;
    out.push(f);
  }
  return out.some((x) => typeof x === 'number' || x.trim() !== '') ? out : null;
}

/** ¿Se entiende la fórmula con esos campos? Es lo que mira el cuadro antes de aceptarla. */
export function calculoVale(formula: string, nombres: readonly string[]): boolean {
  const c = calculoDe(formula, nombres);
  return c.valor(c.fields.map(() => 1)) !== '#NAME?';
}

/** La fórmula lista para calcularse. La que no se entiende da siempre #NAME?. */
export function calculoDe(formula: string, nombres: readonly string[]): Calculo {
  const trozos = trozosDe(formula, nombres);
  if (!trozos) return { fields: [], valor: () => '#NAME?' };
  const fields = [...new Set(trozos.filter((x) => typeof x === 'number'))];
  const motor = new Engine();
  return {
    fields,
    valor: (sumas) => {
      const f = trozos.map((x) => (typeof x === 'number' ? `(${sumas[fields.indexOf(x)]})` : x));
      const v = motor.evaluate('', `=${f.join('')}`);
      if (v instanceof FormulaError) return v.code;
      if (typeof v === 'boolean') return v ? 1 : 0;
      if (typeof v === 'string') return v === '' ? 0 : '#VALUE!';
      return Number.isFinite(v) ? v : '#NUM!';
    },
  };
}
