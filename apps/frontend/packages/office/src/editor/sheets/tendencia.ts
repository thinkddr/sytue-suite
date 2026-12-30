/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LÍNEA DE TENDENCIA de una serie: la recta de mínimos cuadrados; la exponencial, la
 * logarítmica y la potencial, que son la misma recta con logaritmos en uno de los ejes o en
 * los dos; la polinómica, y la media móvil. Las fórmulas son las de Excel, también la de R²,
 * que se mide donde se ajusta la recta. Pura: la pinta `escena.ts`. La app nativa hace lo mismo (`apps/fyne/calcus/tendencia.go`), con los
 * mismos vectores (`test/vectores/calcus-funciones.json`).
 */
import type { ChartAnalysis, ChartSpec, ChartTrend } from '../types';

export const TENDENCIAS: readonly ChartTrend[] = ['linear', 'avg', 'exp', 'log', 'power', 'poly'];

/** El grado de una polinómica. */
export const MIN_GRADO = 2;
export const MAX_GRADO = 6;

const CON_TENDENCIA = new Set<ChartSpec['type']>([
  'bar',
  'hbar',
  'line',
  'area',
  'combo',
  'scatter',
]);

/** ¿Se le puede poner? Ni a los circulares ni al radar, que no tienen eje, ni a los apilados,
 *  donde lo que se ve de cada serie no es su valor. */
export function admiteTendencia(spec: Pick<ChartSpec, 'type' | 'stacked'>): boolean {
  return CON_TENDENCIA.has(spec.type) && spec.stacked !== true;
}

/** La tendencia y las barras de error de una serie, con el tipo de su gráfico. */
export type AnalisisDeSerie = ChartAnalysis & Pick<ChartSpec, 'type' | 'stacked'>;

/** Las de la serie `k`: las suyas, si las tiene, o las del gráfico. */
export function analisisDe(spec: ChartSpec, k: number): AnalisisDeSerie {
  const suyo = spec.seriesAnalysis?.[k];
  if (!suyo) return spec;
  return { ...suyo, type: spec.type, ...(spec.stacked === true && { stacked: true }) };
}

/** Las categorías de más que caben en un gráfico al prolongar su tendencia. */
const MAX_PROLONGADAS = 100;

/** Cuánto se prolonga una tendencia hacia atrás y hacia delante. En un gráfico de
 *  categorías, hacia atrás solo cabe la media que hay delante de la primera, como en Excel. */
export function alcance(spec: AnalisisDeSerie): { atras: number; delante: number } {
  if (!spec.trend || spec.trend === 'avg' || !admiteTendencia(spec))
    return { atras: 0, delante: 0 };
  const { trendForward: delante = 0, trendBackward: atras = 0 } = spec;
  return spec.type === 'scatter'
    ? { atras, delante }
    : { atras: Math.min(atras, 0.5), delante: Math.min(delante, MAX_PROLONGADAS) };
}

/** Las categorías vacías que hay que añadir detrás para que quepa lo que se prolongan sus `series`:
 *  hasta media, cabe en el sitio de la última. */
export const prolongadas = (spec: ChartSpec, series: number): number =>
  Math.max(
    0,
    ...Array.from({ length: series }, (_, k) =>
      Math.ceil(alcance(analisisDe(spec, k)).delante - 0.5),
    ),
  );

/** Dónde se dibuja la tendencia de `n` categorías (1, 2, 3…, como Excel), con lo prolongado. */
export function categoriasDe(spec: AnalisisDeSerie, n: number): number[] {
  const { atras, delante } = alcance(spec);
  const out = atras > 0 && n > 0 ? [1 - atras] : [];
  for (let i = 1; i <= n || i < n + delante; i++) out.push(i);
  if (delante > 0) out.push(n + delante);
  return out;
}

/** Un valor que cuenta: ni hueco ni NaN (la dispersión deja NaN en lo que no es número). */
const vale = (v: number | null | undefined): v is number =>
  typeof v === 'number' && Number.isFinite(v);

/** Una línea ajustada: lo que vale en cada `x`, su R² y cómo se escribe. */
export interface Ajuste {
  y: (x: number) => number;
  r2: number;
  /** Los coeficientes, del término independiente en adelante. En la exponencial y la
   *  potencial, el primero ya sin el logaritmo. */
  c: number[];
}

/** Resuelve `a · x = b` por eliminación con pivote; null si no tiene solución única. */
function resolver(a: number[][], b: number[]): number[] | null {
  const n = b.length;
  for (let k = 0; k < n; k++) {
    let p = k;
    for (let i = k + 1; i < n; i++) if (Math.abs(a[i]![k]!) > Math.abs(a[p]![k]!)) p = i;
    if (Math.abs(a[p]![k]!) < 1e-12) return null;
    [a[k], a[p]] = [a[p]!, a[k]!];
    [b[k], b[p]] = [b[p]!, b[k]!];
    for (let i = k + 1; i < n; i++) {
      const f = a[i]![k]! / a[k]![k]!;
      for (let j = k; j < n; j++) a[i]![j] = a[i]![j]! - f * a[k]![j]!;
      b[i] = b[i]! - f * b[k]!;
    }
  }
  const x = new Array<number>(n).fill(0);
  for (let i = n - 1; i >= 0; i--) {
    let s = b[i]!;
    for (let j = i + 1; j < n; j++) s -= a[i]![j]! * x[j]!;
    x[i] = s / a[i]![i]!;
  }
  return x;
}

/** Los coeficientes de la recta (`grado` 1) o del polinomio que mejor pasa por los puntos. */
function coeficientes(pts: readonly Punto[], grado: number): number[] | null {
  const n = pts.length;
  const mx = pts.reduce((s, p) => s + p.x, 0) / n;
  const my = pts.reduce((s, p) => s + p.y, 0) / n;
  if (grado === 1) {
    let sxy = 0;
    let sxx = 0;
    for (const p of pts) {
      sxy += (p.x - mx) * (p.y - my);
      sxx += (p.x - mx) ** 2;
    }
    const m = sxy / sxx;
    return [my - m * mx, m];
  }
  // Con las equis centradas y a escala, que con años (2024, 2025…) las potencias se comen
  // todos los decimales. Luego se deshace.
  const escala = Math.max(...pts.map((p) => Math.abs(p.x - mx)));
  const sumas = new Array<number>(2 * grado + 1).fill(0);
  const b = new Array<number>(grado + 1).fill(0);
  for (const p of pts) {
    const u = (p.x - mx) / escala;
    let pot = 1;
    for (let k = 0; k <= 2 * grado; k++) {
      sumas[k] = sumas[k]! + pot;
      if (k <= grado) b[k] = b[k]! + pot * p.y;
      pot *= u;
    }
  }
  const c = resolver(
    b.map((_, i) => b.map((__, j) => sumas[i + j]!)),
    b,
  );
  if (!c) return null;
  // Horner sobre polinomios: de `u` a `x = u·escala + mx`.
  let out = [c[grado]!];
  for (let k = grado - 1; k >= 0; k--) {
    const sig = new Array<number>(out.length + 1).fill(0);
    out.forEach((v, i) => {
      sig[i + 1] = sig[i + 1]! + v / escala;
      sig[i] = sig[i]! - (v * mx) / escala;
    });
    sig[0] = sig[0]! + c[k]!;
    out = sig;
  }
  return out;
}

interface Punto {
  x: number;
  y: number;
}

const puntosDe = (xs: readonly number[], ys: readonly (number | null)[]): Punto[] =>
  xs.flatMap((x, i) => {
    const y = ys[i];
    return vale(x) && vale(y) ? [{ x, y }] : [];
  });

/** Los coeficientes sin los que solo son el redondeo de las cuentas: los que, en el punto más
 *  lejano, no llegan a la diezmilmillonésima parte del que más pesa. */
function limpios(c: readonly number[], pts: readonly Punto[]): number[] {
  const lejos = Math.max(...pts.map((p) => Math.abs(p.x)));
  const pesos = c.map((v, k) => Math.abs(v) * lejos ** k);
  const tope = Math.max(...pesos) * 1e-10;
  return c.map((v, k) => (pesos[k]! < tope ? 0 : v));
}

/** La línea que mejor se ajusta; null si no hay de qué: menos de dos equis distintas, o un
 *  valor que no es positivo donde hace falta su logaritmo. Una polinómica no pasa del grado que
 *  admiten sus puntos. */
export function ajustar(
  xs: readonly number[],
  ys: readonly (number | null)[],
  tipo: Exclude<ChartTrend, 'avg'>,
  grado = MIN_GRADO,
): Ajuste | null {
  const pts = puntosDe(xs, ys);
  if (pts.length < 2) return null;
  const enX = tipo === 'log' || tipo === 'power';
  const enY = tipo === 'exp' || tipo === 'power';
  if (pts.some((p) => (enX && p.x <= 0) || (enY && p.y <= 0))) return null;
  const rectos = pts.map((p) => ({
    x: enX ? Math.log(p.x) : p.x,
    y: enY ? Math.log(p.y) : p.y,
  }));
  const tope = new Set(rectos.map((p) => p.x)).size - 1;
  const c = tope < 1 ? null : coeficientes(rectos, tipo === 'poly' ? Math.min(grado, tope) : 1);
  if (!c) return null;
  const recta = (x: number): number => c.reduceRight((s, k) => s * x + k, 0);
  const my = rectos.reduce((s, p) => s + p.y, 0) / rectos.length;
  let sobra = 0;
  let total = 0;
  for (const p of rectos) {
    sobra += (p.y - recta(p.x)) ** 2;
    total += (p.y - my) ** 2;
  }
  return {
    y: (x) => {
      const v = recta(enX ? Math.log(x) : x);
      return enY ? Math.exp(v) : v;
    },
    r2: total === 0 ? 1 : 1 - sobra / total,
    c: limpios(enY ? [Math.exp(c[0]!), ...c.slice(1)] : c, rectos),
  };
}

/**
 * El valor de la tendencia en cada `x`; null donde no la hay (los primeros puntos de una
 * media móvil). Los huecos de `ys` no cuentan. null entera si no hay de qué (`ajustar`).
 * `periodo` son los puntos de la media móvil, y en una polinómica, su grado. `en` son otras
 * equis donde evaluar la línea (la media móvil solo existe en sus propios puntos).
 */
export function tendencia(
  xs: readonly number[],
  ys: readonly (number | null)[],
  tipo: ChartTrend,
  periodo = 2,
  en: readonly number[] = xs,
): (number | null)[] | null {
  if (tipo !== 'avg') {
    const a = ajustar(xs, ys, tipo, periodo);
    return a && en.map(a.y);
  }
  if (puntosDe(xs, ys).length < Math.max(2, periodo)) return null;
  return xs.map((_, i) => {
    if (!vale(ys[i]) || i < periodo - 1) return null;
    const ventana = ys.slice(i - periodo + 1, i + 1).filter(vale);
    return ventana.reduce((s, v) => s + v, 0) / ventana.length;
  });
}

const SUPERINDICES = ['', '', '²', '³', '⁴', '⁵', '⁶'];

/** Un número de la ecuación: cuatro decimales, o en potencias de diez si no se vería. */
function cifra(n: number, coma: (s: string) => string): string {
  const abs = Math.abs(n);
  if (abs !== 0 && (abs < 0.00005 || abs >= 1e9)) {
    const e = Math.floor(Math.log10(abs) + 1e-9);
    return `${coma(String(Math.round((n / 10 ** e) * 100) / 100))}E${e < 0 ? '-' : '+'}${Math.abs(e)}`;
  }
  return coma(String(Math.round(n * 10000) / 10000));
}

/** «y = 2x + 1» y «R² = 0,98», como las rotula Excel. `coma` pone el separador de decimales. */
export function ecuacion(
  a: Ajuste,
  tipo: Exclude<ChartTrend, 'avg'>,
  coma: (s: string) => string,
): string {
  const n = (x: number): string => cifra(x, coma);
  const [b = 0, m = 0] = a.c;
  /** El coeficiente de delante: 1 no se escribe. */
  const por = (x: number): string => (n(x) === '1' ? '' : n(x) === '-1' ? '-' : n(x));
  const mas = (x: number): string => (x < 0 ? ` - ${n(-x)}` : ` + ${n(x)}`);
  let y = '';
  if (tipo === 'exp') y = `${por(b)}e^(${por(m)}x)`;
  else if (tipo === 'power') y = `${por(b)}x^${n(m)}`;
  else if (tipo === 'log') y = `${por(m)}ln(x)${n(b) === '0' || n(b) === '-0' ? '' : mas(b)}`;
  else {
    for (let k = a.c.length - 1; k >= 0; k--) {
      const v = a.c[k]!;
      if (n(Math.abs(v)) === '0') continue;
      const x = k === 0 ? '' : `x${SUPERINDICES[k] ?? ''}`;
      const abs = k === 0 ? n(Math.abs(v)) : por(Math.abs(v));
      y += y === '' ? `${v < 0 ? '-' : ''}${abs}${x}` : `${v < 0 ? ' - ' : ' + '}${abs}${x}`;
    }
    y ||= '0';
  }
  return `y = ${y} · R² = ${n(a.r2)}`;
}
