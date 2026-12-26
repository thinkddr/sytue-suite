/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { agrupar, leerResumen } from './analitica';

const detalle = (desde: string, hasta: string, puntos: Record<string, number> = {}) => ({
  desde,
  hasta,
  puntos: Object.entries(puntos).map(([dia, pageviews]) => ({ dia, pageviews })),
  paginas: [],
  procedencia: [],
});

test('un servicio anterior solo da los totales, y se sabe', () => {
  expect(leerResumen({ totals: { pageviews: 7, visitors: 3 } })).toEqual({
    pageviews: 7,
    visitors: 3,
    detalle: null,
  });
  // Un periodo a medias o con otra forma no es un periodo.
  expect(leerResumen({ totals: {}, from: '2026-01-01' })?.detalle).toBeNull();
  expect(leerResumen({ totals: {}, from: 'ayer', to: 'hoy' })?.detalle).toBeNull();
  expect(leerResumen(null)).toBeNull();
});

test('un periodo sin datos llega con las listas ausentes o nulas', () => {
  expect(
    leerResumen({ totals: null, from: '2026-09-01', to: '2026-09-07', points: null })?.detalle,
  ).toEqual(detalle('2026-09-01', '2026-09-07'));
});

test('los días sin visitas son ceros, no huecos', () => {
  const barras = agrupar(detalle('2026-02-26', '2026-03-02', { '2026-02-28': 4 }));
  expect(barras.map((b) => [b.desde, b.pageviews])).toEqual([
    ['2026-02-26', 0],
    ['2026-02-27', 0],
    ['2026-02-28', 4],
    ['2026-03-01', 0],
    ['2026-03-02', 0],
  ]);
});

test('un trimestre va por semanas y un año por meses, sin perder ni una visita', () => {
  const visitas = { '2025-10-02': 1, '2026-03-31': 2, '2026-04-01': 4, '2026-10-01': 8 };
  const anio = agrupar(detalle('2025-10-02', '2026-10-01', visitas));
  expect(anio).toHaveLength(13);
  expect(anio.find((b) => b.desde === '2026-04-01')).toEqual({
    desde: '2026-04-01',
    hasta: '2026-04-30',
    pageviews: 4,
  });
  expect(anio.reduce((n, b) => n + b.pageviews, 0)).toBe(15);
  const trimestre = agrupar(detalle('2026-01-02', '2026-04-01', visitas));
  expect(trimestre).toHaveLength(13);
  expect(trimestre.at(-1)).toEqual({ desde: '2026-03-27', hasta: '2026-04-01', pageviews: 6 });
});
