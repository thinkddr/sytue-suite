// SPDX-License-Identifier: Apache-2.0
import { test, expect } from 'bun:test';
import type { BasesField, BasesRecord } from '@sytue/api-clients/bases';
import { useT as traductor } from '../i18n/index.js';
import {
  agruparAnalisis,
  presentar,
  estadistico,
  parejas,
  type Medida,
  type Plan,
} from './analisis.js';
const c = (await Bun.file(
  new URL('../../../../../fyne/apps/bases/testdata/analisis.json', import.meta.url),
).json()) as {
  x: number[];
  y: number[];
  series: number[];
  single: Record<string, number>;
  pairs: Record<string, number>;
  transforms: Record<string, number>;
};
const x = { id: 'x', kind: 'number' } as BasesField;
const p: Plan = {
  x,
  y: { ...x, id: 'y' },
  tramo: 'exact',
  medida: 'sum',
  orden: 'original',
  modo: 'raw',
  filtro: 'all',
  meta: 1,
  paso: 10,
  percentil: 90,
  busca: '',
  limite: 0,
};
test('mismas medidas y pares que en Fyne', () => {
  for (const [k, n] of Object.entries(c.single))
    expect(estadistico(k as Medida, c.x, 1, 87.5)).toBeCloseTo(n, 8);
  for (const [k, n] of Object.entries(c.pairs))
    expect(parejas(k as Medida, c.x, c.y)).toBeCloseTo(n, 8);
  expect(parejas('weighted', [1, 5], [1, 3])).toBe(4);
  expect(parejas('corr', [0, 0], [1, 2])).toBeNull();
  expect(estadistico('avg', [], 1, 90)).toBeNull();
});
test('las transformaciones operan sobre la serie filtrada antes de recortarla', () => {
  const grupos = c.series.map((valor, i) => ({ nombre: String(i), valor, n: 1, resultado: null }));
  for (const [k, n] of Object.entries(c.transforms))
    expect(presentar(grupos, { ...p, modo: k as Plan['modo'] }).at(-1)?.resultado).toBeCloseTo(
      n,
      8,
    );
  expect(presentar(grupos, { ...p, modo: 'share', orden: 'desc', limite: 1 })[0]?.resultado).toBe(
    50,
  );
  expect(presentar(grupos, { ...p, modo: 'rank' }).map((g) => g.resultado)).toEqual([2, 4, 2, 1]);
});
test('no inventa ceros y compara solo pares completos', () => {
  const rs = [{ data: { x: 0, y: 2 } }, { data: { x: 5 } }, { data: {} }] as BasesRecord[];
  for (const [k, n] of Object.entries({
    count: 3,
    filled: 2,
    empty: 1,
    coverage: 200 / 3,
    distinct: 2,
    unique: 100,
    repeat: 0,
    diff: -2,
  }))
    expect(
      agruparAnalisis(rs, { ...p, medida: k as Medida }, traductor('es'))[0]?.valor,
    ).toBeCloseTo(n, 8);
});
