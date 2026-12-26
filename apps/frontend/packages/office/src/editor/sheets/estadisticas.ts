/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ESTADÍSTICAS DE UNA COLUMNA: cuántas celdas tiene, cuántas vacías, cuántos valores
 * distintos, el mínimo, el máximo, la media y cómo se reparten. Puro. La app nativa hace lo
 * mismo (`apps/fyne/calcus/estadisticas.go`), con los mismos vectores
 * (`test/vectores/calcus-funciones.json`).
 */
import { FormulaError, formatNumber, type CellValue } from '@sytue/formula/ligero';

/** Un tramo de la distribución: de `desde` a `hasta`, o un `texto` que se repite. */
export interface Tramo {
  desde?: number;
  hasta?: number;
  texto?: string;
  n: number;
}

export interface EstadisticasColumna {
  total: number;
  vacias: number;
  unicos: number;
  numeros: number;
  textos: number;
  errores: number;
  suma?: number;
  media?: number;
  mediana?: number;
  min?: number;
  max?: number;
  /** Si hay números, en tramos iguales; si no, los textos que más se repiten. */
  reparto: Tramo[];
  /** `reparto` va por tramos de número. */
  porTramos: boolean;
}

const TRAMOS = 6;
const FRECUENTES = 6;

/** Las de una columna, celda a celda y en orden. Los lógicos cuentan como texto. */
export function estadisticasDeColumna(valores: readonly CellValue[]): EstadisticasColumna {
  const nums: number[] = [];
  const cuantos = new Map<string, number>();
  let vacias = 0;
  let errores = 0;
  for (const v of valores) {
    if (v === '') {
      vacias++;
      continue;
    }
    if (v instanceof FormulaError) errores++;
    else if (typeof v === 'number') nums.push(v);
    const clave =
      v instanceof FormulaError
        ? v.code
        : typeof v === 'number'
          ? formatNumber(v)
          : typeof v === 'boolean'
            ? v
              ? 'TRUE'
              : 'FALSE'
            : v;
    cuantos.set(clave, (cuantos.get(clave) ?? 0) + 1);
  }
  const llenas = valores.length - vacias;
  const out: EstadisticasColumna = {
    total: valores.length,
    vacias,
    unicos: cuantos.size,
    numeros: nums.length,
    textos: llenas - nums.length - errores,
    errores,
    reparto: [],
    porTramos: nums.length * 2 >= llenas && nums.length > 0,
  };
  if (nums.length > 0) {
    nums.sort((a, b) => a - b);
    const redondo = (n: number): number => Number(formatNumber(n));
    const suma = nums.reduce((s, n) => s + n, 0);
    const mitad = nums.length >> 1;
    out.suma = redondo(suma);
    out.media = redondo(suma / nums.length);
    out.mediana = redondo(
      nums.length % 2 === 1 ? nums[mitad]! : (nums[mitad - 1]! + nums[mitad]!) / 2,
    );
    out.min = nums[0]!;
    out.max = nums.at(-1)!;
    if (out.porTramos) out.reparto = tramos(nums, redondo);
  }
  if (!out.porTramos) {
    out.reparto = [...cuantos]
      // Los empates, por orden de aparición: `sort` es estable y el mapa conserva el suyo.
      .sort((a, b) => b[1] - a[1])
      .slice(0, FRECUENTES)
      .map(([texto, n]) => ({ texto, n }));
  }
  return out;
}

/** Tramos iguales de [mín, máx]; el último incluye el máximo. */
function tramos(nums: readonly number[], redondo: (n: number) => number): Tramo[] {
  const min = nums[0]!;
  const max = nums.at(-1)!;
  if (min === max) return [{ desde: min, hasta: max, n: nums.length }];
  const paso = (max - min) / TRAMOS;
  const out: Tramo[] = Array.from({ length: TRAMOS }, (_, i) => ({
    desde: redondo(min + i * paso),
    hasta: i === TRAMOS - 1 ? max : redondo(min + (i + 1) * paso),
    n: 0,
  }));
  for (const v of nums) out[Math.min(TRAMOS - 1, Math.floor((v - min) / paso))]!.n++;
  return out;
}
