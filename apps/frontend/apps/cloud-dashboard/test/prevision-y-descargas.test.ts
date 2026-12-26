/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Previsión del mes y ficheros que se descargan: las cifras salen de la tarifa, y nada de
 * lo que alguien escribió en una base se ejecuta al abrir el CSV.
 */
import { expect, test } from 'bun:test';
import { appT } from '../src/i18n/index.js';
import {
  consumoEnCsv,
  cuotaDeFactura,
  facturaEnCsv,
  resultadoEnCsv,
  resultadoEnJson,
} from '../src/lib/descargas.js';
import { preverMes } from '../src/lib/prevision.js';
import { METRICS, metricUnit, round2 } from '../src/lib/pricing.js';
import type { Invoice } from '../src/lib/cloud.js';

const t = appT('en');
const PLAN = { baseEur: 20, included: { compute_gb_hours: 100, build_minutes: 1000 } };

test('proyecta lo que va de mes, resta lo incluido y suma la cuota', () => {
  // 10 días enteros de un mes de 31: 100 GB·h se convierten en 310, 210 por encima.
  const p = preverMes(
    [{ metric: 'compute_gb_hours', total: 100 }],
    PLAN,
    [],
    new Date('2026-12-11T00:00:00Z'),
  )!;
  expect([p.dias, p.diasDelMes]).toEqual([10, 31]);
  expect(p.lineas[0]?.previsto).toBe(310);
  const coste = Math.round(210 * METRICS.compute_gb_hours!.pricePerUnit * 100) / 100;
  expect(p.total).toBe(20 + coste);
});

test('la tarifa que manda el servicio gana a la de la tabla', () => {
  const p = preverMes(
    [{ metric: 'compute_gb_hours', total: 100 }],
    PLAN,
    [{ metric: 'compute_gb_hours', priceEur: 1 }],
    new Date('2026-12-11T00:00:00Z'),
  )!;
  expect(p.total).toBe(230);
});

// 25 GB guardados todo diciembre llevan 25 × 10/31 GB·mes el día 11, y acaban en 25: justo lo
// que incluye Pro, sin coste.
test('el almacenamiento se prevé como lo demás, y lo que no tiene tarifa no se factura', () => {
  const p = preverMes(
    [
      { metric: 'storage_gb', total: (25 * 10) / 31 },
      { metric: 'metrica_nueva', total: 99 },
    ],
    { ...PLAN, included: { storage_gb: 25 } },
    [],
    new Date('2026-12-11T00:00:00Z'),
  )!;
  expect(p.lineas.map((l) => [l.metric, round2(l.previsto), l.coste])).toEqual([
    ['storage_gb', 25, 0],
  ]);
});

// Lo que manda el servicio es `gb_month`, `gb_hours` y `minutes`: son claves, no unidades
// que se puedan leer.
test('la unidad se enseña en el idioma de quien mira, no como la manda el servicio', () => {
  expect(metricUnit(t, 'storage_gb', 'gb_month')).toBe('GB·month');
  expect(metricUnit(appT('es'), 'storage_gb', 'gb_month')).toBe('GB·mes');
  expect(metricUnit(t, 'compute_gb_hours', 'gb_hours')).toBe('GB·h');
  expect(metricUnit(t, 'metrica_nueva', 'uds')).toBe('uds');
  const csv = consumoEnCsv(t, [
    {
      projectId: 'p',
      slug: 'x',
      name: 'X',
      metrics: [{ metric: 'storage_gb', total: 2, unit: 'gb_month' }],
    },
  ]);
  expect(csv).toContain(',2,GB·month,0.04');
});

test('el primer día no se prevé nada', () => {
  expect(preverMes([], PLAN, [], new Date('2026-12-01T03:00:00Z'))).toBeNull();
});

test('el resultado en CSV: los números cuentan y las fórmulas quedan en texto', () => {
  const r = {
    columns: ['=1+1', 'saldo', 'nota'],
    rows: [
      { '=1+1': '=HYPERLINK("https://malo")', saldo: -5, nota: null },
      { '=1+1': '-5', saldo: 2.5, nota: { a: 1 } },
    ],
  };
  const [cabecera, primera, segunda] = resultadoEnCsv(r).split('\r\n');
  expect(cabecera).toBe("'=1+1,saldo,nota");
  expect(primera).toContain(`"'=HYPERLINK(""https://malo"")",-5,`);
  // Un texto que empieza por «-» también es una fórmula; el número, no.
  expect(segunda).toStartWith("'-5,2.5,");
  expect(JSON.parse(resultadoEnJson(r))).toEqual(r.rows);
});

const factura = {
  id: 'f1',
  periodFrom: '2026-11-01',
  periodTo: '2026-11-30',
  status: 'issued',
  totalEur: 22.5,
  subtotalEur: 2.5,
  lines: [{ metric: 'build_minutes', quantity: 250, unitPriceEur: 0.01, subtotalEur: 2.5 }],
} as unknown as Invoice;

test('la factura descargada cuadra: líneas más cuota del plan igual al total', () => {
  expect(cuotaDeFactura(factura)).toBe(20);
  const filas = facturaEnCsv(t, factura).trim().split('\r\n');
  const importes = filas.slice(1).map((f) => Number(f.split(',').at(-1)));
  expect(importes).toEqual([2.5, 20, 22.5]);
});

test('el consumo por proyecto no deja que un nombre sea una fórmula', () => {
  const csv = consumoEnCsv(t, [
    { slug: 'x', name: '@SUM(A1)', metrics: [{ metric: 'build_minutes', total: 10, unit: 'min' }] },
  ] as unknown as Parameters<typeof consumoEnCsv>[1]);
  expect(csv).toContain("\r\n'@SUM(A1),");
});
