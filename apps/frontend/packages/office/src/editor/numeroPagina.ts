/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El formato y el comienzo del número de página: «iii», «3». Van en el VALOR del campo que ya
 * existía (`data-page-field="lower-roman 3"`), así que una app sin actualizar lo conserva y
 * sigue editando; solo enseña la cifra corriente. Go: `rico.FormatoCampo`.
 */
import { romano } from './canvas/listas';

export const FORMATOS_DE_PAGINA = ['decimal', 'lower-roman', 'upper-roman'] as const;
export type FormatoDePagina = (typeof FORMATOS_DE_PAGINA)[number];

export interface NumeroDePagina {
  formato: FormatoDePagina;
  /** El número de la primera página. */
  desde: number;
}

export const PAGINA_CORRIENTE: NumeroDePagina = { formato: 'decimal', desde: 1 };

/** Lee el valor del atributo; lo que no se entiende es la numeración corriente. */
export function leerNumeroDePagina(valor: string | null | undefined): NumeroDePagina {
  const m = /^(decimal|lower-roman|upper-roman) (\d{1,4})$/.exec(valor ?? '');
  return m ? { formato: m[1] as FormatoDePagina, desde: Number(m[2]) } : PAGINA_CORRIENTE;
}

/** El valor que se guarda: la corriente, como siempre, vacía. */
export const valorDeNumero = (n: NumeroDePagina): string =>
  n.formato === 'decimal' && n.desde === 1 ? '' : `${n.formato} ${n.desde}`;

/** El número de la página `pagina` (la primera es la 1) escrito en su formato. */
export function numeroEscrito(pagina: number, n: NumeroDePagina): string {
  const x = Math.max(0, pagina - 1 + n.desde);
  const r = n.formato === 'decimal' ? String(x) : romano(x);
  return n.formato === 'upper-roman' ? r.toUpperCase() : r;
}
