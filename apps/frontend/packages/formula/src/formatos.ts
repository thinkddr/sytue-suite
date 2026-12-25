/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se enseña el valor de una celda en cada región: 1234,5 aquí es 1234.5 en inglés, y el
 * mismo importe, «1.234,50 €» o «€1,234.50». Los formatos con nombre son máscaras, así que
 * todo sale de mascara.ts.
 *
 * El gemelo de Go es apps/nucleo/numfmt.
 */
import type { RegionHoja } from './entrada.js';
import { MAX_SERIAL } from './fechas.js';
import { conMascara, type Enmascarado } from './mascara.js';
import { formatNumber, FormulaError, type CellValue } from './values.js';

/** El formato de una celda (`NumFmt` del editor). */
export interface FormatoDeCelda {
  id: string;
  decimals?: number | undefined;
  mask?: string | undefined;
}

/** La máscara de un formato con nombre en una región, con `d` decimales; '' si es General. */
export function mascaraDe(f: FormatoDeCelda, d: number, r: RegionHoja): string {
  const dec = d > 0 ? `.${'0'.repeat(d)}` : '';
  switch (f.id) {
    case 'number':
      return `0${dec}`;
    case 'thousands':
      return `#,##0${dec}`;
    case 'currency':
      return r.euros.replaceAll('#,##0', `#,##0${dec}`);
    case 'percent':
      return `0${dec}${r.porcentaje}%`;
    case 'date':
      return r.fecha;
    default:
      return f.id === 'custom' ? (f.mask ?? '') : '';
  }
}

/** Un número con el formato de su celda, y el color de un `[Rojo]` de su máscara. */
export function verNumero(n: number, f: FormatoDeCelda, d: number, r: RegionHoja): Enmascarado {
  const mask = mascaraDe(f, d, r);
  const fuera = f.id === 'date' && (n < 1 || n >= MAX_SERIAL + 1);
  if (mask === '' || fuera || !Number.isFinite(n)) return { text: verValor(n, r) };
  return conMascara(mask, n, r);
}

/** Un valor sin formato, como se lee en una celda en General. */
export function verValor(v: CellValue, r: RegionHoja): string {
  if (v instanceof FormulaError) return v.code;
  if (typeof v === 'number') return formatNumber(v).replace('.', r.decimal);
  if (typeof v !== 'boolean') return v;
  const en = v ? 'TRUE' : 'FALSE';
  return r.funciones[en] ?? en;
}
