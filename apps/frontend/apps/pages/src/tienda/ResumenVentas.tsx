/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Resumen de ventas de la tienda: ingresos, pedidos, ticket medio y lo más vendido, sobre los pedidos
 * que ya ha cargado la lista.
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { EmptyState, InlineHelp, SegmentedControl, Stat } from '@sytue/ui';
import { formatCurrency, formatDate, formatNumber, type Locale } from '@sytue/i18n';
import { PERIODOS } from '../lib/analitica.js';
import { TOPE_PEDIDOS, resumirVentas } from '../lib/ventas.js';
import type { Order, Traductor } from './tipos.js';

interface Props {
  pedidos: Order[];
  locale: Locale;
  t: Traductor;
}

export function ResumenVentas({ pedidos, locale, t }: Props): JSX.Element {
  const [dias, setDias] = useState(30);
  const moneda = pedidos[0]?.currency || 'EUR';
  const r = useMemo(
    () => resumirVentas(pedidos, new Date(Date.now() - dias * 86_400_000)),
    [pedidos, dias],
  );
  const importe = (cents: number) => formatCurrency(locale, cents / 100, moneda);
  const masAntiguo = pedidos.at(-1);

  return (
    <section
      aria-labelledby="ventas-titulo"
      class="border-border bg-surface space-y-4 rounded-xl border p-4 sm:p-6"
    >
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h3 id="ventas-titulo" class="sytue-h4 text-text">
          {t('sales.title')}
        </h3>
        <SegmentedControl
          size="sm"
          aria-label={t('analytics.period')}
          valor={String(dias)}
          onChange={(v) => setDias(Number(v))}
          opciones={PERIODOS.map((n) => ({
            valor: String(n),
            rotulo: t('analytics.days', { count: n }),
          }))}
        />
      </div>
      <p class="text-text-muted text-xs">{t('sales.excludes')}</p>
      {pedidos.length >= TOPE_PEDIDOS && masAntiguo ? (
        <InlineHelp tone="warning">
          {t('sales.truncated', {
            total: formatNumber(locale, TOPE_PEDIDOS),
            fecha: formatDate(locale, masAntiguo.created_at),
          })}
        </InlineHelp>
      ) : null}
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <Stat label={t('sales.revenue')} value={importe(r.ingresos)} />
        <Stat label={t('orders.title')} value={formatNumber(locale, r.pedidos)} />
        <Stat label={t('sales.average')} value={r.pedidos ? importe(r.medio) : '—'} />
      </div>
      <div>
        <h4 class="text-text text-sm font-semibold">{t('sales.top')}</h4>
        {r.masVendidos.length === 0 ? (
          <EmptyState compact headingLevel={4} title={t('sales.empty')} />
        ) : (
          <ol class="divide-border mt-1 divide-y">
            {r.masVendidos.map((v) => (
              <li key={v.sku} class="flex items-baseline justify-between gap-3 py-2 text-sm">
                <span class="text-text min-w-0 break-words">{v.nombre}</span>
                <span class="text-text-muted shrink-0 tabular-nums">
                  {t('sales.units', { count: v.unidades })} · {importe(v.importe)}
                </span>
              </li>
            ))}
          </ol>
        )}
      </div>
    </section>
  );
}
