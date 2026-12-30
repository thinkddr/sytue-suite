/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La LÍNEA DE TIEMPO de una serie: juntar los valores de un mismo instante y ver cada cuánto
 * va. La usan FORECAST.ETS y su familia (functions/ets.ts) y la hoja de previsión de Calcus,
 * que la sigue. Espejo en Go: apps/nucleo/formula/linea_tiempo.go.
 */
import { daysInMonth, serialFromYMD, ymdFromSerial } from './fechas.js';

const esEntero = (x: number): boolean => Number.isInteger(x);

function mediana(v: number[]): number {
  const s = [...v].sort((a, b) => a - b);
  const m = s.length >> 1;
  return s.length % 2 ? s[m]! : (s[m - 1]! + s[m]!) / 2;
}

/** Agrega los valores de un mismo instante: 0 y 1 media, 2 y 3 cuenta, 4 máximo, 5 mediana,
 *  6 mínimo, 7 suma (el orden de LibreOffice; Microsoft solo da la lista sin numerar). */
function agregar(v: number[], modo: number): number {
  switch (modo) {
    case 2:
    case 3:
      return v.length;
    case 4:
      return Math.max(...v);
    case 5:
      return mediana(v);
    case 6:
      return Math.min(...v);
    case 7:
      return v.reduce((a, b) => a + b, 0);
    default:
      return v.reduce((a, b) => a + b, 0) / v.length;
  }
}

/** Índice de mes (años·12 + mes) de un serial entero, y si es el último día del mes. */
export function mesDe(serial: number): { mes: number; dia: number; fin: boolean } {
  const f = ymdFromSerial(serial);
  const sig = ymdFromSerial(serial + 1);
  return { mes: f.y * 12 + f.m - 1, dia: f.d, fin: sig.d === 1 };
}

/** Ordena los pares (instante, valor) y junta los del mismo instante. */
export function juntarInstantes(
  pares: readonly (readonly [number, number])[],
  agregacion: number,
): { xs: number[]; ys: number[] } {
  const orden = [...pares].sort((a, b) => a[0] - b[0]);
  const xs: number[] = [];
  const ys: number[] = [];
  for (let i = 0; i < orden.length;) {
    let j = i;
    const grupo: number[] = [];
    while (j < orden.length && orden[j]![0] === orden[i]![0]) grupo.push(orden[j++]![1]);
    xs.push(orden[i]![0]);
    ys.push(agregar(grupo, agregacion));
    i = j;
  }
  return { xs, ys };
}

export interface LineaTiempo {
  /** Cada cuánto va (en meses si `mensual`). */
  paso: number;
  /** El primer instante (o su índice de mes si `mensual`). */
  origen: number;
  /** ¿Avanza por meses (el día del mes es el mismo) y no por días? */
  mensual: boolean;
  /** Día del mes de todos los puntos (0 si todos son fin de mes). */
  dia: number;
  /** Qué paso ocupa cada instante; el primero, el 0. */
  posiciones: number[];
}

/** Cada cuánto van esos instantes, ya en orden y sin repetir; null si son menos de tres o no
 *  llevan un paso constante (los que faltan no cuentan). */
export function lineaDeTiempo(xs: readonly number[]): LineaTiempo | null {
  if (xs.length < 3) return null;
  const multiplos = (p: number, v: number[]): boolean =>
    v.every((d) => {
      const q = d / p;
      return Math.abs(q - Math.round(q)) <= 1e-6 * Math.max(1, q);
    });
  const diferencias = (v: readonly number[]): number[] => v.slice(1).map((x, i) => x - v[i]!);
  const menor = (v: number[]): number => v.reduce((a, b) => Math.min(a, b), Infinity);
  // El paso es la menor diferencia; el resto han de ser múltiplos enteros suyos.
  const difs = diferencias(xs);
  const paso = menor(difs);
  if (multiplos(paso, difs)) {
    const origen = xs[0]!;
    const posiciones = xs.map((x) => Math.round((x - origen) / paso));
    return { paso, origen, mensual: false, dia: 0, posiciones };
  }
  // Pasos de un mes (o de varios): los días de cada mes difieren, pero el día del mes no.
  // ponytail: la línea mensual exige el mismo día del mes (o fin de mes) en todos los puntos.
  if (!xs.every(esEntero)) return null;
  const ms = xs.map(mesDe);
  const finDeMes = ms.every((m) => m.fin);
  if (!finDeMes && !ms.every((m) => m.dia === ms[0]!.dia)) return null;
  const idx = ms.map((m) => m.mes);
  const dm = diferencias(idx);
  const meses = menor(dm);
  if (meses < 1 || !multiplos(meses, dm)) return null;
  return {
    paso: meses,
    origen: idx[0]!,
    mensual: true,
    dia: finDeMes ? 0 : ms[0]!.dia,
    posiciones: idx.map((m) => Math.round((m - idx[0]!) / meses)),
  };
}

/** El instante del paso `p` de la línea, también más allá del último. */
export function instanteDe(l: LineaTiempo, p: number): number {
  const v = l.origen + p * l.paso;
  if (!l.mensual) return Number(v.toPrecision(15));
  const y = Math.floor(v / 12);
  const m = v - y * 12 + 1;
  const ultimo = daysInMonth(y, m);
  return serialFromYMD(y, m, l.dia === 0 ? ultimo : Math.min(l.dia, ultimo));
}
