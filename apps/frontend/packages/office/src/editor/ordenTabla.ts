/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El orden de «Ordenar tabla»: por texto, por número o por fecha, con la forma de escribir las
 * cifras del idioma del documento. Puro; mismos vectores que `rico.OrdenDeFilas`
 * (`test/vectores/docus-funciones.json`).
 */
import { ordenDeTextos } from './canvas/exec';

export type TipoDeOrden = 'auto' | 'texto' | 'numero' | 'fecha';

/** Los idiomas del catálogo que escriben el decimal con punto; los demás, con coma. */
const CON_PUNTO = new Set(['en', 'ga', 'mt']);

/** El número que escribe `texto` («1.234,50 €», «-3 %»), o null si no es un número. */
export function numeroDe(texto: string, idioma = ''): number | null {
  // Fuera la moneda, el tanto por ciento y los espacios, también los de millares.
  let s = texto.replace(/[\s\u00a0\u202f'’%‰\p{Sc}]/gu, '').replace(/−/g, '-');
  s = s.replace(/^(?:EUR|USD|GBP|CHF)|(?:EUR|USD|GBP|CHF|kr|zł|Kč|Ft|lei|лв\.?)$/i, '');
  const neg = /^\((.+)\)$/.exec(s); // «(12)», el negativo de contabilidad
  if (neg) s = `-${neg[1]}`;
  if (!/^[+-]?[\d.,]*\d[\d.,]*$/.test(s)) return null;
  const punto = CON_PUNTO.has(idioma.toLowerCase().split('-')[0]!);
  const [p, c] = [s.lastIndexOf('.'), s.lastIndexOf(',')];
  let decimal = '';
  if (p >= 0 && c >= 0) decimal = p > c ? '.' : ',';
  else if (p >= 0 || c >= 0) {
    const signo = p >= 0 ? '.' : ',';
    const deMillares = signo === (punto ? ',' : '.');
    const repetido = s.indexOf(signo) !== s.lastIndexOf(signo);
    // «1.234» son mil doscientos treinta y cuatro en español; «1.5», uno y medio en todas.
    if (!repetido && !(deMillares && /[.,]\d{3}$/.test(s))) decimal = signo;
  }
  const limpio =
    decimal === '.'
      ? s.replace(/,/g, '')
      : decimal === ','
        ? s.replace(/\./g, '').replace(',', '.')
        : s.replace(/[.,]/g, '');
  const n = Number(limpio);
  return Number.isFinite(n) ? n : null;
}

/** La fecha que escribe `texto` como AAAAMMDD, o null. Día primero, como en toda la Unión. */
export function fechaDe(texto: string): number | null {
  const s = texto.trim();
  const iso = /^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})$/.exec(s);
  const dia = /^(\d{1,2})[-/.]\s?(\d{1,2})[-/.]\s?(\d{4}|\d{2})\.?$/.exec(s);
  const m = iso ? [iso[1], iso[2], iso[3]] : dia ? [dia[3], dia[2], dia[1]] : null;
  if (!m) return null;
  const [escrito, mes, d] = m.map(Number) as [number, number, number];
  const a = m[0]!.length === 2 ? escrito + (escrito < 70 ? 2000 : 1900) : escrito;
  const f = new Date(Date.UTC(a, mes - 1, d));
  if (f.getUTCMonth() !== mes - 1 || f.getUTCDate() !== d) return null; // 31/02
  return a * 10000 + mes * 100 + d;
}

/** El tipo de una columna: el que cumplen TODAS sus celdas con algo escrito. */
export function tipoDeColumna(
  valores: readonly string[],
  idioma = '',
): Exclude<TipoDeOrden, 'auto'> {
  const con = valores.filter((v) => v.trim() !== '');
  if (con.length === 0) return 'texto';
  if (con.every((v) => fechaDe(v) !== null)) return 'fecha';
  if (con.every((v) => numeroDe(v, idioma) !== null)) return 'numero';
  return 'texto';
}

/**
 * Los índices de `valores` ordenados. Lo vacío y lo que no se entiende como número o fecha
 * queda al final en los dos sentidos, en su orden: no hay sitio que darle entre los demás.
 */
export function ordenDeFilas(
  valores: readonly string[],
  tipo: TipoDeOrden,
  desc: boolean,
  idioma = '',
): number[] {
  const t = tipo === 'auto' ? tipoDeColumna(valores, idioma) : tipo;
  const clave = (v: string): number | null =>
    t === 'fecha' ? fechaDe(v) : t === 'numero' ? numeroDe(v, idioma) : v.trim() === '' ? null : 0;
  const claves = valores.map(clave);
  const con = valores.map((_, i) => i).filter((i) => claves[i] !== null);
  const sin = valores.map((_, i) => i).filter((i) => claves[i] === null);
  const orden =
    t === 'texto'
      ? ordenDeTextos(
          con.map((i) => valores[i]!.trim()),
          desc,
          idioma || undefined,
        ).map((k) => con[k]!)
      : con.sort((a, b) => (desc ? -1 : 1) * (claves[a]! - claves[b]!));
  return [...orden, ...sin];
}
