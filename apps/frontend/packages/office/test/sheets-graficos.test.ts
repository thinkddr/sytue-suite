/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cálculos de los gráficos que no pintan sus celdas tal cual, con cifras hechas a mano:
 * los vectores compartidos solo dicen que la web y la app nativa coinciden.
 *   cd apps/frontend/packages/office && bun test test/sheets-graficos.test.ts
 */
import { expect, test } from 'bun:test';
import type { CellValue } from '@sytue/formula/motor';
import type { ChartSpec } from '../src/editor/types';
import { TEXTOS_GRAFICO } from './vectores/calcus';
import {
  caja,
  cascada,
  cuadros,
  intervalos,
  jerarquia,
  pareto,
} from '../src/editor/sheets/escenaEspecial';
import { MUTED } from '../src/editor/sheets/escena';
import { FORMA_HOJA, conForma } from '../src/editor/sheets/forma';
import { CHART_TYPES } from '../src/editor/sheets/format';
import { chartView } from '../src/editor/sheets/vistaGrafico';

const hoja =
  (filas: CellValue[][]) =>
  (c: number, r: number): CellValue =>
    filas[r]?.[c] ?? '';

test('cascada: cada barra sale de donde acabó la anterior; un total, de cero', () => {
  expect(cascada([100, 50, -30, 120, -20], [0, 3])).toEqual([
    { desde: 0, hasta: 100, clase: 2 },
    { desde: 100, hasta: 150, clase: 0 },
    { desde: 150, hasta: 120, clase: 1 },
    { desde: 0, hasta: 120, clase: 2 },
    { desde: 120, hasta: 100, clase: 1 },
  ]);
});

test('histograma: el borde de arriba es del intervalo y el primero incluye el de abajo', () => {
  // De 0 a 10 en cinco: (0-2], (2-4]… y el 0, en el primero.
  expect(intervalos([0, 2, 2.1, 4, 10], 5).map((x) => [x.desde, x.hasta, x.n])).toEqual([
    [0, 2, 2],
    [2, 4, 2],
    [4, 6, 0],
    [6, 8, 0],
    [8, 10, 1],
  ]);
  // 1..100: σ = 29,01; Scott da 21,81, y el número redondo más cercano es 20.
  const cien = Array.from({ length: 100 }, (_, i) => i + 1);
  expect(intervalos(cien).map((x) => [x.desde, x.hasta, x.n])).toEqual([
    [0, 20, 20],
    [20, 40, 20],
    [40, 60, 20],
    [60, 80, 20],
    [80, 100, 20],
  ]);
  expect(intervalos([])).toEqual([]);
  expect(intervalos([7, 7, 7])).toEqual([{ desde: 7, hasta: 7, n: 3 }]);
  // Uno muy lejos de muchos juntos no llena la memoria de intervalos.
  const lejos = intervalos([...Array.from({ length: 100000 }, (_, i) => (i % 7) / 10), 1e9]);
  expect(lejos.length).toBeLessThanOrEqual(100);
  expect(lejos.reduce((s, x) => s + x.n, 0)).toBe(100001);
});

test('Pareto: junta las repetidas, ordena de mayor a menor y acumula hasta el cien', () => {
  expect(pareto(['a', 'b', 'a', 'c', 'd'], [10, 50, 20, 20, -5])).toEqual([
    { name: 'b', value: 50, acumulado: 50 },
    { name: 'a', value: 30, acumulado: 80 },
    { name: 'c', value: 20, acumulado: 100 },
  ]);
  expect(pareto(['a'], [0])).toEqual([]);
});

test('cajas: cuartiles exclusivos, bigotes a 1,5 veces la caja y los atípicos aparte', () => {
  // CUARTIL.EXC({1;2;3;4;5;6;7;8;30};1) = 2,5 y ;3) = 7,5.
  expect(caja([30, 1, 2, 3, 4, 5, 6, 7, 8])).toEqual({
    min: 1,
    max: 8,
    q1: 2.5,
    mediana: 5,
    q3: 7.5,
    media: 66 / 9,
    atipicos: [30],
  });
  expect(caja([4])).toMatchObject({ min: 4, q1: 4, mediana: 4, q3: 4, max: 4 });
  expect(caja([])).toBeNull();
});

test('jerarquía: los niveles son las columnas de delante y un rótulo vacío repite el de arriba', () => {
  const get = hoja([
    ['Zona', 'Ciudad', 'Ventas'],
    ['Norte', 'Bilbao', 10],
    ['', 'Oviedo', 30],
    ['Sur', 'Cádiz', 5],
    ['', 'Málaga', 'n/d'],
  ]);
  const ramas = jerarquia(
    { data: { labels: [], series: [] }, rect: { c1: 0, r1: 0, c2: 2, r2: 4 }, get },
    false,
  );
  expect(ramas.map((x) => [x.name, x.value, x.k, x.hijas.map((h) => h.name)])).toEqual([
    ['Norte', 40, 0, ['Oviedo', 'Bilbao']],
    ['Sur', 5, 1, ['Cádiz']],
  ]);
});

test('rectángulos: llenan su sitio en proporción a los valores, sin salirse', () => {
  const valores = [6, 6, 4, 3, 2, 2, 1];
  const piezas = cuadros(valores, { x: 0, y: 0, w: 6, h: 4 });
  piezas.forEach((p, i) => expect(p.w * p.h).toBeCloseTo(valores[i]!, 9));
  for (const p of piezas) {
    expect(p.x + p.w).toBeLessThanOrEqual(6 + 1e-9);
    expect(p.y + p.h).toBeLessThanOrEqual(4 + 1e-9);
  }
  // Los del artículo: los dos primeros, uno encima del otro, de 3 × 2.
  expect(piezas[0]).toEqual({ x: 0, y: 0, w: 3, h: 2 });
  expect(piezas[1]).toEqual({ x: 0, y: 2, w: 3, h: 2 });
});

test('ningún tipo se rompe sin datos, con una celda o con todo texto', () => {
  const hojas: CellValue[][][] = [
    [],
    [[5]],
    [
      ['a', 'b'],
      ['c', 'd'],
    ],
    [['a'], [-1]],
    [[0, 0, 0, 0, 0]],
  ];
  for (const type of CHART_TYPES)
    for (const filas of hojas)
      for (const range of ['A1', 'A1:A2', 'A1:E1', 'A1:E9'])
        for (const byRow of [false, true]) {
          const spec: ChartSpec = { id: 'g', type, range, labels: true, byRow };
          const v = chartView(spec, hoja(filas), TEXTOS_GRAFICO);
          const s = JSON.stringify(v.scene.marks, (_, x: unknown) =>
            typeof x === 'number' && !Number.isFinite(x) ? 'NOFINITO' : x,
          );
          expect(`${type} ${range} ${s}`).not.toMatch(/NOFINITO|NaN|Infinity|undefined/);
        }
});

test('los tipos nuevos y el gráfico dinámico piden la forma nueva; los de siempre, no', () => {
  const con = (g: Partial<ChartSpec>): number | undefined => {
    const charts: ChartSpec[] = [{ id: 'g', type: 'bar', range: 'A1:B2', ...g }];
    return conForma({ active: 0, sheets: [{ name: 'H', cells: {}, charts }] }).sheets[0]?.forma;
  };
  expect(con({})).toBeUndefined();
  expect(con({ type: 'sunburst' })).toBe(FORMA_HOJA);
  expect(con({ pivot: 'TD1' })).toBe(FORMA_HOJA);
});

test('una barra de error con valores propios mide lo que dice su celda', () => {
  // Un punto en 10 con +2 y −1, y otro en 20 con +4 y sin nada por abajo.
  const celdas = hoja([
    ['x', 'y', 'mas', 'menos'],
    [1, 10, 2, 1],
    [2, 20, -4, 'no'],
  ]);
  const base: ChartSpec = { id: 'g', type: 'scatter', range: 'A1:B3', min: 0, max: 40 };
  const lineas = (g: Partial<ChartSpec>) =>
    chartView({ ...base, ...g }, celdas, TEXTOS_GRAFICO)
      .scene.marks.flatMap((m) => (m.k === 'path' && m.stroke === MUTED ? [m.d] : []))
      .flatMap((d) => [...d.matchAll(/M(\S+) (\S+)L(\S+) ([^M]+)/g)])
      .map((m) => ({ x1: +m[1]!, y1: +m[2]!, x2: +m[3]!, y2: +m[4]! }));
  const pie = lineas({ errors: 'custom', errorPlus: 'C2:C3', errorMinus: 'D2:D3' });
  const altos = pie.filter((m) => m.x1 === m.x2).map((m) => Math.abs(m.y2 - m.y1));
  expect(altos).toHaveLength(2);
  expect(altos[1]! / altos[0]!).toBeCloseTo(4 / 3, 1);
  expect(pie).toHaveLength(2 + 3); // tres topes: el lado que mide cero no lleva
  // Tumbadas, las mismas cantidades corren por las equis.
  const lado = lineas({ errorsX: 'custom', errorXPlus: 'C2:C3', errorXMinus: 'D2:D3' });
  expect(lado.filter((m) => m.y1 === m.y2)).toHaveLength(2);
  // Sin cantidades no hay barras.
  expect(lineas({ errors: 'custom', errorPlus: 'F1:F9' })).toHaveLength(0);
});

test('una tendencia prolongada llega a donde le toca y abre el eje', () => {
  const celdas = hoja([
    ['x', 'y'],
    [1, 10],
    [2, 20],
    [3, 30],
  ]);
  const vista = (g: Partial<ChartSpec>) =>
    chartView(
      { id: 'g', type: 'line', range: 'A1:B4', trend: 'linear', ...g },
      celdas,
      TEXTOS_GRAFICO,
    ).scene.marks;
  const rotulos = (g: Partial<ChartSpec>): string[] =>
    vista(g).flatMap((m) => (m.k === 'text' ? [m.text] : []));
  // Con y = 10x y dos categorías de más, la recta sube a 50, que ya no cabía en el eje de 30.
  expect(rotulos({})).not.toContain('50');
  expect(rotulos({ trendForward: 2 })).toContain('50');
  // La media móvil no se prolonga.
  expect(vista({ trend: 'avg', trendForward: 2 })).toEqual(vista({ trend: 'avg' }));
});
