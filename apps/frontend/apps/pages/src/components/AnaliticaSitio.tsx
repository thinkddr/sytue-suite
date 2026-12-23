/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Analítica de un sitio por periodo: totales, evolución, páginas más vistas y procedencia. Las
 * direcciones de las visitas las escribe quien visita, así que se pintan como texto, nunca enlazadas.
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import {
  BarChart,
  Button,
  EmptyState,
  InlineHelp,
  SegmentedControl,
  Skeleton,
  Stat,
} from '@sytue/ui';
import { formatDate, formatNumber, type Locale } from '@sytue/i18n';
import type { ClaveMensaje } from '../i18n/index.js';
import {
  PERIODOS,
  agrupar,
  leerResumen,
  type FilaAnalitica,
  type Periodo,
} from '../lib/analitica.js';
import { useCarga } from '../lib/carga.js';

interface Props {
  siteId: string;
  locale: Locale;
  t: (k: ClaveMensaje, params?: Record<string, string | number>) => string;
}

export function AnaliticaSitio({ siteId, locale, t }: Props): JSX.Element {
  const [dias, setDias] = useState<Periodo>(30);
  const { estado, datos, fallo, cargar } = useCarga(
    `/api/sites/${siteId}/analytics/summary?days=${dias}`,
    leerResumen,
  );
  const detalle = datos?.detalle ?? null;
  // Un servicio sin actualizar ignora el periodo: ofrecer a elegirlo sería mentir sobre las cifras.
  const soloTotales = datos !== null && detalle === null;

  const barras = useMemo(() => {
    if (!detalle) return [];
    const fecha = (dia: string, o: Intl.DateTimeFormatOptions) =>
      formatDate(locale, dia, { ...o, timeZone: 'UTC' });
    const grupos = agrupar(detalle);
    const meses = dias > 92;
    return grupos.map((b) => {
      const label = meses
        ? fecha(b.desde, { month: 'long', year: 'numeric' })
        : b.desde === b.hasta
          ? fecha(b.desde, { dateStyle: 'medium' })
          : `${fecha(b.desde, { dateStyle: 'medium' })} – ${fecha(b.hasta, { dateStyle: 'medium' })}`;
      // Con treinta barras no cabe un rótulo bajo cada una: se queda en la tabla y en el título.
      return grupos.length > 14
        ? { label, value: b.pageviews }
        : {
            label,
            value: b.pageviews,
            axisLabel: fecha(
              b.desde,
              meses ? { month: 'short' } : { day: 'numeric', month: 'numeric' },
            ),
          };
    });
  }, [detalle, dias, locale]);

  const desglose = (titulo: string, filas: FilaAnalitica[], ayuda?: string) => (
    <section class="min-w-0">
      <h3 class="sytue-h4 text-text">{titulo}</h3>
      {ayuda ? <p class="text-text-muted mt-1 text-xs">{ayuda}</p> : null}
      {filas.length === 0 ? (
        <EmptyState compact headingLevel={4} title={t('analytics.no_data')} />
      ) : (
        <ol class="divide-border mt-2 divide-y">
          {filas.map((f) => (
            <li key={f.value} class="flex items-baseline justify-between gap-3 py-2 text-sm">
              <span class="text-text min-w-0 break-all">
                {f.value === '(otras)' ? t('analytics.other') : f.value}
              </span>
              <span class="text-text-muted shrink-0 tabular-nums">
                {formatNumber(locale, f.pageviews)}
              </span>
            </li>
          ))}
        </ol>
      )}
    </section>
  );

  return (
    <div class="space-y-6">
      {soloTotales ? (
        <InlineHelp tone="info">{t('analytics.old_service')}</InlineHelp>
      ) : (
        <SegmentedControl
          aria-label={t('analytics.period')}
          valor={String(dias)}
          onChange={(v) => setDias(Number(v) as Periodo)}
          opciones={PERIODOS.map((n) => ({
            valor: String(n),
            rotulo: t('analytics.days', { count: n }),
          }))}
        />
      )}
      {estado === 'cargando' ? (
        <div
          class="grid grid-cols-1 gap-4 sm:grid-cols-2"
          aria-busy="true"
          aria-label={t('analytics.loading')}
        >
          <Skeleton height="5.5rem" class="rounded-lg" />
          <Skeleton height="5.5rem" class="rounded-lg" />
        </div>
      ) : estado === 'error' || !datos ? (
        <EmptyState
          tone="error"
          title={t('analytics.load_error')}
          description={t(fallo?.status === 503 ? 'analytics.unavailable' : 'sites.load_error_help')}
          action={
            <Button
              variant="secondary"
              onClick={() => {
                void cargar();
              }}
            >
              {t('sites.retry')}
            </Button>
          }
        />
      ) : (
        <>
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Stat label={t('analytics.visits')} value={formatNumber(locale, datos.pageviews)} />
            <Stat label={t('analytics.visitors')} value={formatNumber(locale, datos.visitors)} />
          </div>
          {detalle ? (
            <>
              <BarChart
                points={barras}
                seriesLabel={t('analytics.visits')}
                tableHeaders={[t('orders.col_date'), t('analytics.visits')]}
                formatValue={(n) => formatNumber(locale, n)}
              />
              <div class="grid grid-cols-1 gap-6 md:grid-cols-2">
                {desglose(t('analytics.top_pages'), detalle.paginas)}
                {desglose(t('analytics.sources'), detalle.procedencia, t('analytics.sources_help'))}
              </div>
            </>
          ) : null}
          <Button
            size="sm"
            variant="secondary"
            onClick={() => {
              void cargar(true);
            }}
          >
            {t('analytics.refresh')}
          </Button>
        </>
      )}
    </div>
  );
}
