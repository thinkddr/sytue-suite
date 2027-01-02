/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El cuadro de «Análisis rápido»: lo que más se hace con unos datos, a un clic y sobre lo
 * que hay elegido. Cada botón manda su comando y cierra. Lo que calcula está en
 * analisisRapido.ts; la app nativa monta el mismo en `apps/fyne/calcus/cuadro_analisis.go`.
 */
import type { JSX } from 'preact';
import { Button } from '@sytue/ui';
import type { DocsKey } from '../../i18n';
import { useT } from '../context';
import { HIGHLIGHT_PALETTE, SERIE } from '../ribbon/primitives';
import type { ChartSpec, CondRule } from '../types';
import { TOTALES_RAPIDOS, type OrdenAnalisis, type TotalRapido } from './analisisRapido';
import { Cuadro } from './CuadroHoja';
import type { Salidas } from './DialogosHoja';
import type { SheetCommand } from './mando';

export interface DialogoAnalisis {
  cmd: 'quickanalysis';
  /** Lo que se analiza, en A1. */
  rango: string;
  /** Hay números: sin ellos no hay barras, gráficos ni totales que valgan. */
  numeros: boolean;
  /** La primera fila son encabezados. */
  cabecera: boolean;
  /** Alguna regla de formato condicional es solo de estas celdas. */
  conReglas: boolean;
  /** La tabla dinámica que se propone, ya escrita como orden; null si no hay de qué. */
  dinamica: string | null;
}

/** Cómo se llama cada total: en el botón y en el rótulo que se escribe a su lado. */
export const ROTULO_TOTAL: Record<TotalRapido, DocsKey> = {
  SUM: 'query.agg.sum',
  AVERAGE: 'query.agg.avg',
  COUNT: 'pivot.agg.count',
  PCT: 'pivot.show.pctGrand',
  RUNNING: 'pivot.show.running',
};

const RESALTE = HIGHLIGHT_PALETTE[0];

const DE_NUMEROS: readonly [DocsKey, Omit<CondRule, 'range'>][] = [
  ['sheet.cond.dataBar', { kind: 'dataBar', color: SERIE.azul }],
  ['sheet.colorScale', { kind: 'colorScale', scale: [SERIE.verde, RESALTE, SERIE.rojo] }],
  ['sheet.iconSet', { kind: 'iconSet', icons: 'arrows' }],
  ['sheet.cond.above', { kind: 'above', fill: RESALTE }],
  ['sheet.quick.top', { kind: 'top', rank: 10, percent: true, fill: RESALTE }],
];
const DE_CUALQUIERA: readonly [DocsKey, Omit<CondRule, 'range'>][] = [
  ['sheet.cond.dup', { kind: 'dup', fill: RESALTE }],
  ['sheet.cond.unique', { kind: 'unique', fill: RESALTE }],
];

const GRAFICOS: readonly [DocsKey, ChartSpec['type']][] = [
  ['chart.kind.bar', 'bar'],
  ['chart.kind.hbar', 'hbar'],
  ['chart.kind.line', 'line'],
  ['chart.kind.area', 'area'],
  ['chart.kind.pie', 'pie'],
  ['chart.kind.scatter', 'scatter'],
];

export function AnalisisRapido({
  d,
  onClose,
  onHacer,
}: Salidas & { d: DialogoAnalisis }): JSX.Element {
  const t = useT();
  const boton = (
    clave: DocsKey,
    cmd: SheetCommand,
    orden: Record<string, unknown> | OrdenAnalisis | string,
  ): JSX.Element => (
    <Button
      key={clave}
      variant="secondary"
      size="sm"
      onClick={() => onHacer(cmd, typeof orden === 'string' ? orden : JSON.stringify(orden))}
    >
      {t(clave)}
    </Button>
  );
  const bloque = (titulo: DocsKey, botones: JSX.Element[]): JSX.Element => (
    <section class="flex flex-col gap-2" aria-label={t(titulo)}>
      <h3 class="text-text m-0 text-sm font-semibold">{t(titulo)}</h3>
      <div class="flex flex-wrap gap-2">{botones}</div>
    </section>
  );
  const totales = (side: 'below' | 'right'): JSX.Element[] =>
    TOTALES_RAPIDOS.map((total) => boton(ROTULO_TOTAL[total], 'quickanalysis', { total, side }));
  const reglas = [...(d.numeros ? DE_NUMEROS : []), ...DE_CUALQUIERA];
  return (
    <Cuadro titulo={t('sheet.quick')} size="md" accionDentro onClose={onClose}>
      <p class="sytue-meta m-0">{d.rango}</p>
      {bloque('cf.title', [
        ...reglas.map(([clave, r]) => boton(clave, 'condadd', { ...r, range: d.rango })),
        ...(d.conReglas ? [boton('sheet.quick.clear', 'quickanalysis', { clear: true })] : []),
      ])}
      {d.numeros && (
        <>
          {bloque(
            'slides.box.chart',
            GRAFICOS.map(([clave, type]) => boton(clave, 'chartadd', { type, range: d.rango })),
          )}
          {bloque('sheet.quick.below', totales('below'))}
          {bloque('sheet.quick.right', totales('right'))}
        </>
      )}
      {bloque('settings.table', [
        boton('data.table.format', 'tableadd', { range: d.rango, headers: d.cabecera }),
        ...(d.dinamica ? [boton('data.pivot', 'pivot', d.dinamica)] : []),
      ])}
      {d.numeros &&
        bloque('data.sparkline.title', [
          boton('spark.kind.line', 'quickanalysis', { spark: 'line' }),
          boton('spark.kind.column', 'quickanalysis', { spark: 'column' }),
          boton('spark.kind.winloss', 'quickanalysis', { spark: 'winloss' }),
        ])}
    </Cuadro>
  );
}
