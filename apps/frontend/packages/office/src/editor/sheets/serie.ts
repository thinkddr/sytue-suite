/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Rellenar una SERIE: lineal, geométrica, por días, por días laborables, por meses, por años
 * y de texto (los días y los meses del idioma, o un texto que acaba en número). Puro: el
 * lienzo escribe lo que sale en una sola operación. La app nativa hace lo mismo
 * (`apps/fyne/calcus/serie.go`), con los mismos vectores
 * (`test/vectores/calcus-funciones.json`).
 */
import { formatNumber } from '@sytue/formula/ligero';
import type { NumFmt } from '../types';
import { diaDeSemana, fechaDeSerial, serialDeFecha } from './periodos';

export const TIPOS_SERIE = ['linear', 'growth', 'day', 'weekday', 'month', 'year', 'text'] as const;
export type TipoSerie = (typeof TIPOS_SERIE)[number];

export interface OrdenSerie {
  type: TipoSerie;
  step: number;
  /** Valor en el que se para; ausente = hasta el final de la selección. */
  stop?: number;
}

/** Las que escriben fechas: su resultado necesita formato de fecha. */
export const esSerieDeFechas = (t: TipoSerie): boolean =>
  t === 'day' || t === 'weekday' || t === 'month' || t === 'year';

export function saneaSerie(v: unknown): OrdenSerie | null {
  if (typeof v !== 'object' || v === null) return null;
  const o = v as Partial<OrdenSerie>;
  if (!(TIPOS_SERIE as readonly unknown[]).includes(o.type)) return null;
  if (typeof o.step !== 'number' || !Number.isFinite(o.step)) return null;
  // Un paso de fechas o de texto cuenta días, meses o puestos enteros.
  const entero = o.type !== 'linear' && o.type !== 'growth';
  const out: OrdenSerie = { type: o.type!, step: entero ? Math.trunc(o.step) : o.step };
  if (typeof o.stop === 'number' && Number.isFinite(o.stop)) out.stop = o.stop;
  return out;
}

/** A 15 cifras, las de una celda: sin esto 0,1 tres veces pasa de 0,3 y se queda sin el final. */
const redondo = (n: number): number => Number(formatNumber(n));

/**
 * Los valores de la serie, el primero incluido: como mucho `n`, y menos si antes se pasa de
 * `stop`. Un mes o un año después de un día 31 es el último de un mes más corto, y el
 * siguiente vuelve al 31: se cuenta siempre desde el primero.
 */
export function valoresDeSerie(inicio: number, o: OrdenSerie, n: number): number[] {
  const { a, m, d } = fechaDeSerial(inicio);
  const meses = (k: number): number => {
    const ultimo = fechaDeSerial(serialDeFecha(a, m + k + 1, 0)).d;
    return serialDeFecha(a, m + k, Math.min(d, ultimo));
  };
  const en = (i: number): number => {
    switch (o.type) {
      case 'growth':
        return redondo(inicio * o.step ** i);
      case 'weekday':
        return laborable(inicio, i * o.step);
      case 'month':
        return meses(i * o.step);
      case 'year':
        return meses(i * o.step * 12);
      default:
        return redondo(inicio + i * o.step);
    }
  };
  const out = [inicio];
  const sentido = Math.sign(en(1) - inicio);
  for (let i = 1; i < n; i++) {
    const v = en(i);
    if (!Number.isFinite(v)) break;
    if (o.stop !== undefined && sentido !== 0 && (v - o.stop) * sentido > 0) break;
    out.push(v);
  }
  return out;
}

/** El día laborable (de lunes a viernes) que cae `k` después de `inicio`. */
function laborable(inicio: number, k: number): number {
  const s = Math.floor(inicio);
  const w = diaDeSemana(s);
  // Desde un sábado o un domingo se cuenta desde el viernes de antes (o el lunes, hacia atrás).
  const base = w > 4 ? (k > 0 ? s - (w - 4) : k < 0 ? s + (7 - w) : s) : s;
  if (k === 0) return inicio;
  const dia = diaDeSemana(base);
  const total = dia + k;
  const semanas = Math.floor(total / 5);
  return base - dia + semanas * 7 + (total - semanas * 5);
}

/**
 * Los textos de una serie: si `inicio` es de una de las `listas` (días y meses del idioma)
 * sigue por ella dando la vuelta y con las mayúsculas que traía; si acaba en número, el
 * número sigue («Fase 1», «Fase 2») con sus ceros delante. null si no es de ninguna serie.
 */
export function textosDeSerie(
  inicio: string,
  paso: number,
  n: number,
  listas: readonly (readonly string[])[],
): string[] | null {
  const t = inicio.trim();
  const clave = t.toLowerCase();
  for (const l of listas) {
    const i = l.findIndex((x) => x.toLowerCase() === clave);
    if (i < 0) continue;
    return Array.from({ length: n }, (_, k) =>
      conMayusculasDe(t, l[(((i + k * paso) % l.length) + l.length) % l.length]!),
    );
  }
  const m = /^(.*?)(\d{1,15})$/s.exec(inicio);
  if (!m) return null;
  const out: string[] = [];
  for (let k = 0; k < n; k++) {
    const v = Number(m[2]) + k * paso;
    if (v < 0) break;
    out.push(m[1]! + String(v).padStart(m[2]!.length, '0'));
  }
  return out;
}

function conMayusculasDe(modelo: string, texto: string): string {
  if (modelo.length > 1 && modelo === modelo.toUpperCase() && modelo !== modelo.toLowerCase())
    return texto.toUpperCase();
  const primera = modelo.charAt(0);
  const a = texto.charAt(0);
  return (primera !== primera.toLowerCase() ? a.toUpperCase() : a.toLowerCase()) + texto.slice(1);
}

/** Días y meses del idioma, largos y cortos, para `textosDeSerie`. */
export function listasDelIdioma(idioma: string): string[][] {
  const lista = (n: number, op: Intl.DateTimeFormatOptions, fecha: (i: number) => number) => {
    const f = new Intl.DateTimeFormat(idioma, { ...op, timeZone: 'UTC' });
    return Array.from({ length: n }, (_, i) => f.format(fecha(i)));
  };
  // El 1 de enero de 2024 fue lunes.
  const dia = (i: number): number => Date.UTC(2024, 0, 1 + i);
  const mes = (i: number): number => Date.UTC(2024, i, 1);
  return [
    lista(7, { weekday: 'long' }, dia),
    lista(7, { weekday: 'short' }, dia),
    lista(12, { month: 'long' }, mes),
    lista(12, { month: 'short' }, mes),
  ];
}

/**
 * La serie que sugieren las dos primeras celdas: con dos números, la diferencia; con dos
 * fechas del mismo día del mes, los meses que las separan; con un texto, el siguiente.
 */
export function serieSugerida(
  a: number | string,
  b: number | string | null,
  esFecha: boolean,
): OrdenSerie {
  if (typeof a !== 'number') return { type: 'text', step: 1 };
  if (!esFecha) return { type: 'linear', step: typeof b === 'number' ? redondo(b - a) : 1 };
  if (typeof b !== 'number') return { type: 'day', step: 1 };
  const x = fechaDeSerial(a);
  const y = fechaDeSerial(b);
  const meses = (y.a - x.a) * 12 + y.m - x.m;
  if (x.d === y.d && meses !== 0)
    return meses % 12 === 0 ? { type: 'year', step: meses / 12 } : { type: 'month', step: meses };
  return { type: 'day', step: Math.round(b - a) };
}

/** ¿Pone fechas el formato? El propio, o una máscara con el día o el año. */
export const esFormatoDeFecha = (f: NumFmt | undefined): boolean =>
  f?.id === 'date' ||
  (f?.id === 'custom' && /[dy]/i.test((f.mask ?? '').replace(/"[^"]*"|\\.|\[[^\]]*\]/g, '')));

/**
 * Lo que escribe arrastrar unas celdas: `cuantas` textos detrás de las `semillas`, que van en
 * el orden en que se arrastra (al subir o ir a la izquierda, `atras`, del revés). null si no
 * hacen una serie, y entonces se copian.
 */
export function serieArrastrada(
  semillas: readonly unknown[],
  fecha: boolean,
  cuantas: number,
  atras: boolean,
  listas: readonly (readonly string[])[],
): string[] | null {
  const n = semillas.length;
  const uno = atras ? -1 : 1;
  if (semillas.every((x) => typeof x === 'number')) {
    let o: OrdenSerie | null = fecha ? { type: 'day', step: uno } : null;
    if (n > 1) {
      o = serieSugerida(semillas[0]!, semillas[1]!, fecha);
      const sale = valoresDeSerie(semillas[0]!, o, n);
      if (!semillas.every((x, i) => x === sale[i])) o = null;
    }
    if (o)
      return valoresDeSerie(semillas[0]!, o, n + cuantas)
        .slice(n)
        .map(formatNumber);
    return n > 1 && !fecha ? recta(semillas, cuantas) : null;
  }
  if (!semillas.every((x) => typeof x === 'string' && x !== '')) return null;
  const [a, b] = semillas as string[];
  const paso = n > 1 ? pasoDeTextos(a!, b!, listas) : uno;
  const sale = paso === null ? null : textosDeSerie(a!, paso, n + cuantas, listas);
  return sale && semillas.every((x, i) => x === sale[i]) ? sale.slice(n) : null;
}

/** Los puntos que siguen en la recta que mejor pasa por los que hay. */
function recta(ys: readonly number[], cuantas: number): string[] {
  const n = ys.length;
  const mx = (n - 1) / 2;
  const my = ys.reduce((s, y) => s + y, 0) / n;
  let xy = 0;
  let xx = 0;
  ys.forEach((y, x) => {
    xy += (x - mx) * (y - my);
    xx += (x - mx) ** 2;
  });
  return Array.from({ length: cuantas }, (_, i) => formatNumber(my + (xy / xx) * (n + i - mx)));
}

/** De cuánto en cuánto va una serie que empieza por esos dos textos; null si no lo es. */
function pasoDeTextos(a: string, b: string, listas: readonly (readonly string[])[]): number | null {
  const [x, y] = [a.trim().toLowerCase(), b.trim().toLowerCase()];
  for (const l of listas) {
    const i = l.findIndex((t) => t.toLowerCase() === x);
    const j = l.findIndex((t) => t.toLowerCase() === y);
    if (i >= 0 && j >= 0) return j - i;
  }
  const numero = (t: string): RegExpExecArray | null => /^(.*?)(\d{1,15})$/s.exec(t);
  const [m, o] = [numero(a), numero(b)];
  return m && o && m[1] === o[1] ? Number(o[2]) - Number(m[2]) : null;
}
