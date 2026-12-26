/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el panel deja llevarse como fichero: el resultado de una consulta, el consumo y las
 * líneas de una factura. Compone texto; bajarlo es cosa de quien pulsa.
 */
import { aCsv } from '@sytue/config/csv';
import { metricLabel, type T } from '../i18n/index.js';
import type { Invoice, ProjectUsage } from './cloud.js';
import { cellToString } from './format.js';
import { estimateCost, metricUnit, round2 } from './pricing.js';
import type { SqlResult } from './types.js';

/**
 * El resultado en CSV. Un número va tal cual y un texto pasa por `csvCell`: lo que hay en
 * una base lo escribió cualquiera, y `=HYPERLINK(…)` en una celda se ejecuta al abrirla.
 */
export function resultadoEnCsv(r: Pick<SqlResult, 'columns' | 'rows'>): string {
  return aCsv([
    r.columns,
    ...r.rows.map((fila) =>
      r.columns.map((c) => {
        const v = fila[c];
        return typeof v === 'number' ? v : cellToString(v);
      }),
    ),
  ]);
}

export const resultadoEnJson = (r: Pick<SqlResult, 'rows'>): string =>
  `${JSON.stringify(r.rows, null, 2)}\n`;

/** El consumo del mes: una fila por proyecto y métrica, con su coste estimado. */
export function consumoEnCsv(t: T, uso: readonly ProjectUsage[]): string {
  return aCsv([
    [
      t('usage.col.project'),
      t('invoice.col.concept'),
      t('invoice.col.usage'),
      t('usage.csv.unit'),
      `${t('usage.col.cost')} (EUR)`,
    ],
    ...uso.flatMap((p) =>
      p.metrics.map((m) => [
        p.name,
        metricLabel(t, m.metric),
        round2(m.total),
        metricUnit(t, m.metric, m.unit),
        estimateCost([{ metric: m.metric, total: m.total }]).total,
      ]),
    ),
  ]);
}

/** Lo que suma el total de una factura por encima de sus líneas: la cuota del plan. */
export function cuotaDeFactura(f: Pick<Invoice, 'lines' | 'subtotalEur' | 'totalEur'>): number {
  const subtotal = f.subtotalEur ?? f.lines.reduce((suma, l) => suma + l.subtotalEur, 0);
  return Math.max(0, round2(f.totalEur - subtotal));
}

/** Las líneas de una factura, con la cuota del plan y el total que emitió el servicio. */
export function facturaEnCsv(t: T, f: Invoice): string {
  const cuota = cuotaDeFactura(f);
  return aCsv([
    [
      t('invoice.col.concept'),
      t('invoice.col.usage'),
      t('usage.csv.unit'),
      `${t('invoice.col.unitPrice')} (EUR)`,
      `${t('invoice.col.subtotal')} (EUR)`,
    ],
    ...f.lines.map((l) => [
      metricLabel(t, l.metric),
      l.quantity,
      metricUnit(t, l.metric),
      l.unitPriceEur,
      l.subtotalEur,
    ]),
    ...(cuota > 0 ? [[t('invoice.planFee'), '', '', '', cuota]] : []),
    [t('common.total'), '', '', '', f.totalEur],
  ]);
}
