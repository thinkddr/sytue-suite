/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El aspecto de un gráfico de Diapos o de Docus: su título, su leyenda, sus etiquetas y sus colores.
 */
import type { JSX } from 'preact';
import { Checkbox } from '@sytue/ui';
import { CHART_SERIES, colorDeSerie, slideChartData } from './grafico';
import type { SlideChart } from '../types';
import { useT } from '../context';

const FOCUS_RING = 'sytue-focus-ring';

/** Lo que cambia; `undefined` quita el campo. */
export type CambioDeGrafico = { [K in keyof SlideChart]?: SlideChart[K] | undefined };

export function AspectoDelGrafico({
  chart,
  onChange,
}: {
  chart: SlideChart;
  onChange: (p: CambioDeGrafico) => void;
}): JSX.Element {
  const t = useT();
  const datos = slideChartData(chart);
  // En un circular cada color es de una porción; en los demás, de una serie.
  const nombres = chart.type === 'pie' ? datos.labels : datos.series.map((s) => s.name);
  const color = (k: number, hex: string): void => {
    const lista = Array.from({ length: Math.max(chart.colors?.length ?? 0, k + 1) }, (_, i) =>
      i === k
        ? hex === CHART_SERIES[k % CHART_SERIES.length]
          ? ''
          : hex
        : (chart.colors?.[i] ?? ''),
    );
    while (lista.length > 0 && lista[lista.length - 1] === '') lista.pop();
    onChange({ colors: lista.length > 0 ? lista : undefined });
  };
  const campo = `border-border bg-surface text-text h-6 min-h-[24px] rounded-sm border px-1 text-xs ${FOCUS_RING}`;
  return (
    <div class="flex shrink-0 flex-wrap items-center gap-x-4 gap-y-1 px-3 pt-1">
      <label class="text-text-muted flex items-center gap-1 text-xs">
        {t('chart.field.title')}
        <input
          class={`${campo} w-40`}
          value={chart.title ?? ''}
          maxLength={120}
          onInput={(e) => onChange({ title: e.currentTarget.value || undefined })}
        />
      </label>
      <label class="text-text-muted flex items-center gap-1 text-xs">
        {t('chart.legend')}
        <select
          class={campo}
          value={chart.legend ?? ''}
          onChange={(e) => {
            const v = e.currentTarget.value;
            onChange({ legend: v === 'bottom' || v === 'right' ? v : undefined });
          }}
        >
          <option value="">{t('chart.legend.none')}</option>
          <option value="bottom">{t('chart.legend.bottom')}</option>
          <option value="right">{t('chart.legend.right')}</option>
        </select>
      </label>
      <label class="text-text-muted flex items-center gap-1 text-xs">
        <Checkbox
          checked={chart.labels === true}
          onChange={(e) => onChange({ labels: e.currentTarget.checked ? true : undefined })}
        />
        {t('chart.labels')}
      </label>
      <span class="flex flex-wrap items-center gap-1">
        {nombres.slice(0, 12).map((n, k) => (
          <input
            key={k}
            type="color"
            class={`h-6 w-7 cursor-pointer rounded-sm border-0 bg-transparent p-0 ${FOCUS_RING}`}
            aria-label={t('chart.series.color', { name: n || String(k + 1) })}
            title={t('chart.series.color', { name: n || String(k + 1) })}
            value={colorDeSerie(chart, k).toLowerCase()}
            // `change`: un guardado al cerrar el selector, no uno por paso del arrastre.
            onChange={(e) => color(k, e.currentTarget.value.toUpperCase())}
          />
        ))}
        {chart.colors && (
          <button
            type="button"
            class={`text-text-muted hover:bg-bg-subtle inline-flex h-6 min-h-[24px] items-center rounded-sm px-2 text-xs ${FOCUS_RING}`}
            onClick={() => onChange({ colors: undefined })}
          >
            {t('chart.series.auto')}
          </button>
        )}
      </span>
    </div>
  );
}
