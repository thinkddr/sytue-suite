/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Gráficos incrustados de la hoja de cálculo: renderer SVG PROPIO (clean-room, sin
 * librerías) sobre los VALORES calculados de un rango (engine.getValue) o de una tabla
 * dinámica. La tarjeta flota sobre la rejilla, se arrastra por su cabecera, cambia de
 * tamaño por su esquina y persiste x/y/w/h en el ChartSpec al soltar.
 *
 * La geometría es una ESCENA pura (`vistaGrafico.ts`, con `escena.ts` y
 * `escenaEspecial.ts`): rectángulos, trazos, círculos, líneas y textos ya colocados. Este
 * fichero la pinta como SVG; la app nativa (`apps/fyne/calcus/graficos.go`) la porta y la
 * pinta con las mismas coordenadas, y `test/vectores/calcus.ts` comprueba que las dos
 * escenas son la misma.
 *
 * Diseño: papel blanco SIEMPRE (como las celdas), retícula de hairlines 1 px,
 * ejes/rótulos recesivos en tinta apagada y series con el subconjunto AA de
 * CONTENT_PALETTE (≥3:1 sobre blanco, orden FIJO, validado también para daltonismo).
 * Se SALTAN #FFFFFF (blanco), #94A3B8 (casi blanco, 2,6:1), #F97316 (2,8:1) y
 * #0A0A0A (la tinta, reservada a texto); #475569 lee como gris, tampoco es serie.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import { numToCol } from '@sytue/formula/ligero';
import { Input, Select, Checkbox } from '@sytue/ui';
import type { CellValue, Engine } from '@sytue/formula/motor';
import type {
  ChartAnalysis,
  ChartBlanks,
  ChartErrors,
  ChartLegend,
  ChartSpec,
  ChartTrend,
  SheetData,
} from '../types';
import { useT } from '../context';
import type { DocsKey } from '../../i18n';
import { EditorIcon } from '../icons';
import {
  CHART_POS_MAX,
  CHART_SIZE_MAX,
  CHART_SIZE_MIN,
  PIVOT_CHART_TYPES,
  verCelda,
  origenGrafico,
  parseEsNumberStrict,
  parseRangeRef,
  sheetPrefix,
} from './format';
import {
  AXIS_COLOR,
  AXIS_TYPES,
  CARTESIAN_TYPES,
  CHART_K,
  DEFAULT_PLOT_H,
  DEFAULT_PLOT_W,
  INK,
  MUTED,
  SERIES_COLORS,
  STACKABLE_TYPES,
  extractChartData,
  px,
  seriesColor,
  type ChartScene,
} from './escena';
import { MAX_INTERVALOS } from './escenaEspecial';
import { MarcasSvg } from './MarcasSvg';
import { regionHoja } from './numfmt-mask';
import { pivotChartData } from './pivot-hoja';
import type { SheetPivot } from './pivot';
import { MAX_GRADO, MIN_GRADO, TENDENCIAS, admiteTendencia } from './tendencia';
import { admiteHuecos, admiteLimites } from './ejeGrafico';
import { ERRORES, conCantidad, errorPorDefecto } from './errores';
import { chartView, legendVisible } from './vistaGrafico';

const FOCUS_RING = 'sytue-focus-ring';

/* ---------- Pintar la escena como SVG ---------- */

function SceneSvg({ scene, label }: { scene: ChartScene; label: string }): JSX.Element {
  return (
    <svg
      viewBox={`0 0 ${scene.w} ${scene.h}`}
      class="block w-full"
      role="img"
      aria-label={label}
      style={{ height: `${px(scene.h * CHART_K)}px` }}
    >
      <MarcasSvg marks={scene.marks} />
    </svg>
  );
}

/* ---------- Tarjeta flotante ---------- */

/** Tipo → CLAVE del catálogo (no rótulo): un mapa de módulo con texto se
 *  congelaría con el idioma de la primera carga. La `t` lo resuelve al pintar. */
const TYPE_KEY: Record<ChartSpec['type'], DocsKey> = {
  bar: 'chart.type.bar',
  hbar: 'chart.type.hbar',
  line: 'chart.type.line',
  area: 'chart.type.area',
  combo: 'chart.type.combo',
  pie: 'chart.type.pie',
  donut: 'chart.type.donut',
  scatter: 'chart.type.scatter',
  radar: 'chart.type.radar',
  waterfall: 'chart.type.waterfall',
  histogram: 'chart.type.histogram',
  pareto: 'chart.type.pareto',
  funnel: 'chart.type.funnel',
  box: 'chart.type.box',
  treemap: 'chart.type.treemap',
  sunburst: 'chart.type.sunburst',
  bubble: 'chart.type.bubble',
  stock: 'chart.type.stock',
};

/** Posiciones de la leyenda con su clave. */
export const LEGEND_OPTIONS: { value: ChartLegend; labelKey: DocsKey }[] = [
  { value: 'bottom', labelKey: 'chart.legend.bottom' },
  { value: 'top', labelKey: 'chart.legend.top' },
  { value: 'right', labelKey: 'chart.legend.right' },
  { value: 'none', labelKey: 'chart.legend.none' },
];

const TENDENCIA_KEY: Record<ChartTrend, DocsKey> = {
  linear: 'chart.trend.linear',
  avg: 'chart.trend.avg',
  exp: 'chart.trend.exp',
  log: 'chart.trend.log',
  power: 'chart.trend.power',
  poly: 'chart.trend.poly',
};

const ERROR_KEY: Record<ChartErrors, DocsKey> = {
  stderr: 'chart.errors.stderr',
  percent: 'chart.errors.percent',
  stdev: 'chart.errors.stdev',
  fixed: 'chart.errors.fixed',
  custom: 'chart.errors.custom',
};

/** Un número del modelo, como lo teclea aquí una persona. */
const numeroEditable = (n: number | undefined): string =>
  n === undefined ? '' : String(n).replace('.', regionHoja().decimal);

/** Unas barras de error como se editan: su cantidad y los rangos de sus valores propios. */
interface EdicionErrores {
  tipo: ChartErrors | '';
  cantidad: string;
  mas: string;
  menos: string;
}

/** La tendencia y las barras de error como se editan: las del gráfico o las de una serie. */
interface EdicionAnalisis {
  trend: ChartTrend | '';
  periodo: string;
  grado: string;
  ecuacion: boolean;
  delante: string;
  atras: string;
  errors: EdicionErrores;
  errorsX: EdicionErrores;
}

const edicionDe = (a: ChartAnalysis): EdicionAnalisis => ({
  trend: a.trend ?? '',
  periodo: String(a.trendPeriod ?? 2),
  grado: String(a.trendOrder ?? MIN_GRADO),
  ecuacion: a.trendEq === true,
  delante: numeroEditable(a.trendForward),
  atras: numeroEditable(a.trendBackward),
  errors: {
    tipo: a.errors ?? '',
    cantidad: numeroEditable(a.errorValue),
    mas: a.errorPlus ?? '',
    menos: a.errorMinus ?? '',
  },
  errorsX: {
    tipo: a.errorsX ?? '',
    cantidad: numeroEditable(a.errorXValue),
    mas: a.errorXPlus ?? '',
    menos: a.errorXMinus ?? '',
  },
});

/** Todas las series, al elegir de cuál son la tendencia y las barras de error. */
const TODAS = -1;

/** Lo que cambia en un gráfico; una clave a `undefined` se quita del modelo. */
export type ParcheGrafico = { [K in keyof ChartSpec]?: ChartSpec[K] | undefined };

/** La tarjeta vive dentro del lienzo (`data-sin-tactil`), así que sus controles traen aquí su
 *  suelo táctil. Una casilla suelta mide 16 y la fila lleva dos: con el dedo, cada una tiene
 *  su caja de 44. */
const DIANA_DE_MARCA =
  'grid place-items-center pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]';

/** Editor del gráfico: datos (tipo, rango, filas/columnas), título y ejes, leyenda,
 *  etiquetas, retícula, apilado y, por serie, color, línea (combinado) y eje 2º.
 *  Ocupa el cuerpo de la tarjeta al pulsar el ajuste. */
function ChartEditor({
  spec,
  hojas,
  activa,
  seriesNames,
  categorias,
  onApply,
  onCancel,
}: {
  spec: ChartSpec;
  /** Las hojas del libro y la del gráfico: sus datos pueden estar en otra. */
  hojas: readonly string[];
  activa: string;
  seriesNames: string[];
  /** Los rótulos de sus categorías: en una cascada se marca cuáles son un total. */
  categorias: () => string[];
  onApply: (patch: ParcheGrafico) => void;
  onCancel: () => void;
}): JSX.Element {
  const t = useT();
  const [type, setType] = useState<ChartSpec['type']>(spec.type);
  const [title, setTitle] = useState(spec.title ?? '');
  const [range, setRange] = useState(sheetPrefix(spec.sheet) + spec.range);
  const [byRow, setByRow] = useState(spec.byRow === true);
  const [stacked, setStacked] = useState(spec.stacked === true);
  const [legend, setLegend] = useState<ChartLegend>(spec.legend ?? 'bottom');
  const [labels, setLabels] = useState(spec.labels === true);
  const [grid, setGrid] = useState(spec.grid !== false);
  const [xTitle, setXTitle] = useState(spec.xTitle ?? '');
  const [yTitle, setYTitle] = useState(spec.yTitle ?? '');
  const [colors, setColors] = useState<string[]>(spec.colors ?? []);
  const [lineSeries, setLineSeries] = useState<number[]>(spec.lineSeries ?? []);
  const [secondaryAxis, setSecondaryAxis] = useState<number[]>(spec.secondaryAxis ?? []);
  const [comun, setComun] = useState(() => edicionDe(spec));
  /** Las de las series que llevan otras, por su puesto. */
  const [suyas, setSuyas] = useState<ReadonlyMap<number, EdicionAnalisis>>(
    () => new Map(spec.seriesAnalysis?.flatMap((a, k) => (a ? [[k, edicionDe(a)]] : []))),
  );
  /** De quién se editan: si alguna lleva las suyas, se abre por ella. */
  const [elegida, setElegida] = useState(() => spec.seriesAnalysis?.findIndex(Boolean) ?? TODAS);
  const para = elegida < seriesNames.length ? elegida : TODAS;
  const [percent, setPercent] = useState(spec.percent === true);
  const [min, setMin] = useState(numeroEditable(spec.min));
  const [max, setMax] = useState(numeroEditable(spec.max));
  const [log, setLog] = useState(spec.log === true);
  const [secMin, setSecMin] = useState(numeroEditable(spec.secMin));
  const [secMax, setSecMax] = useState(numeroEditable(spec.secMax));
  const [secLog, setSecLog] = useState(spec.secLog === true);
  const [blanks, setBlanks] = useState<ChartBlanks | ''>(spec.blanks ?? '');
  const [totals, setTotals] = useState<number[]>(spec.totals ?? []);
  const [bins, setBins] = useState(String(spec.bins ?? ''));
  // El de siempre vale aunque su hoja ya no esté: se puede cambiar lo demás.
  const origen =
    range === sheetPrefix(spec.sheet) + spec.range
      ? { range: spec.range, sheet: spec.sheet }
      : origenGrafico(range, hojas, activa);
  const apilado = STACKABLE_TYPES.has(type) && stacked;
  const conTendencia = admiteTendencia({ type, stacked: apilado });
  const conLimites = admiteLimites({ type, stacked: apilado, percent });
  const conSecundario =
    CARTESIAN_TYPES.has(type) &&
    !apilado &&
    secondaryAxis.length > 0 &&
    secondaryAxis.length < seriesNames.length;
  const conErroresX = type === 'scatter';
  /** El rango de unas barras de error, que es de la hoja de los datos. */
  const rangoDeErrores = (texto: string): string | null => {
    const o = origenGrafico(texto, hojas, origen?.sheet ?? activa);
    return o && o.sheet === undefined ? o.range : null;
  };
  /** ¿Se entienden sus rangos? Hace falta uno de los dos lados. */
  const erroresValen = (e: EdicionErrores): boolean =>
    e.tipo !== 'custom' ||
    ((e.mas.trim() !== '' || e.menos.trim() !== '') &&
      [e.mas, e.menos].every((x) => x.trim() === '' || rangoDeErrores(x) !== null));
  const vale =
    origen !== null &&
    [comun, ...suyas.values()].every(
      (a) => (!conTendencia || erroresValen(a.errors)) && (!conErroresX || erroresValen(a.errorsX)),
    );
  const { trend, periodo, grado, ecuacion, delante, atras, errors, errorsX } =
    suyas.get(para) ?? comun;
  /** Lo cambia a quien esté elegido; si son todas, también a las que llevan las suyas. */
  const cambiar = (cambio: Partial<EdicionAnalisis>): void => {
    if (para === TODAS) {
      setComun({ ...comun, ...cambio });
      setSuyas(new Map([...suyas].map(([k, a]) => [k, { ...a, ...cambio }])));
    } else setSuyas(new Map(suyas).set(para, { ...(suyas.get(para) ?? comun), ...cambio }));
  };

  const toggle = (arr: number[], set: (v: number[]) => void, k: number): void =>
    set(arr.includes(k) ? arr.filter((x) => x !== k) : [...arr, k].sort((a, b) => a - b));

  const limite = (v: string): number | undefined => parseEsNumberStrict(v) ?? undefined;

  /** La tendencia y las barras de error tal y como se guardan. */
  const analisis = (
    a: EdicionAnalisis,
  ): { [K in keyof ChartAnalysis]-?: ChartAnalysis[K] | undefined } => {
    const recta = conTendencia && a.trend !== '' && a.trend !== 'avg';
    const barras = (e: EdicionErrores, si: boolean) => ({
      tipo: (si && e.tipo) || undefined,
      cantidad: si && e.tipo && conCantidad(e.tipo) ? limite(e.cantidad) : undefined,
      mas: (si && e.tipo === 'custom' && rangoDeErrores(e.mas)) || undefined,
      menos: (si && e.tipo === 'custom' && rangoDeErrores(e.menos)) || undefined,
    });
    const y = barras(a.errors, conTendencia);
    const x = barras(a.errorsX, conErroresX);
    return {
      trend: conTendencia && a.trend !== '' ? a.trend : undefined,
      trendPeriod: conTendencia && a.trend === 'avg' ? Number(a.periodo) || 2 : undefined,
      trendOrder: conTendencia && a.trend === 'poly' ? Number(a.grado) || MIN_GRADO : undefined,
      trendEq: (recta && a.ecuacion) || undefined,
      trendForward: recta ? limite(a.delante) : undefined,
      trendBackward: recta ? limite(a.atras) : undefined,
      errors: y.tipo,
      errorValue: y.cantidad,
      errorPlus: y.mas,
      errorMinus: y.menos,
      errorsX: x.tipo,
      errorXValue: x.cantidad,
      errorXPlus: x.mas,
      errorXMinus: x.menos,
    };
  };

  /** Las de las series que llevan otras que las del gráfico. */
  const analisisPorSerie = (): (ChartAnalysis | null)[] | undefined => {
    if (!conTendencia) return undefined;
    const todas = JSON.stringify(analisis(comun));
    return Array.from({ length: Math.max(0, ...[...suyas.keys()].map((k) => k + 1)) }, (_, k) => {
      const a = suyas.get(k);
      const suya = a && JSON.stringify(analisis(a));
      return suya === undefined || suya === todas ? null : (JSON.parse(suya) as ChartAnalysis);
    });
  };

  const apply = (): void => {
    if (!origen || !vale) return;
    onApply({
      type,
      title: title.trim(),
      range: origen.range,
      sheet: origen.sheet,
      byRow,
      stacked: apilado,
      percent: (apilado && percent) || undefined,
      min: conLimites ? limite(min) : undefined,
      max: conLimites ? limite(max) : undefined,
      log: (conLimites && log) || undefined,
      secMin: conSecundario ? limite(secMin) : undefined,
      secMax: conSecundario ? limite(secMax) : undefined,
      secLog: (conSecundario && secLog) || undefined,
      legend,
      labels,
      grid,
      xTitle: AXIS_TYPES.has(type) ? xTitle.trim() : '',
      yTitle: AXIS_TYPES.has(type) ? yTitle.trim() : '',
      colors,
      lineSeries: type === 'combo' ? lineSeries : [], // se limpia al cambiar de tipo
      secondaryAxis: CARTESIAN_TYPES.has(type) && !stacked ? secondaryAxis : [],
      ...analisis(comun),
      seriesAnalysis: analisisPorSerie(),
      blanks: (admiteHuecos(type) && blanks) || undefined,
      totals: type === 'waterfall' ? totals : undefined,
      bins: type === 'histogram' && bins.trim() !== '' ? Number(bins) : undefined,
    });
  };

  const showAxisSeries = CARTESIAN_TYPES.has(type) && seriesNames.length > 0;
  const field = (key: DocsKey, body: JSX.Element): JSX.Element => (
    <label class="block">
      <span class="text-2xs mb-0.5 block" style={{ color: MUTED }}>
        {t(key)}
      </span>
      {body}
    </label>
  );
  const check = (key: DocsKey, value: boolean, set: (v: boolean) => void): JSX.Element => (
    <label class="text-text flex cursor-pointer items-center gap-1.5 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]">
      <Checkbox checked={value} onChange={() => set(!value)} />
      {t(key)}
    </label>
  );

  /** Una cifra que se puede dejar en blanco: entonces, la que salga sola. */
  const numero = (
    value: string,
    set: (v: string) => void,
    marca = t('chart.series.auto'),
  ): JSX.Element => (
    <Input
      size="sm"
      inputMode="decimal"
      value={value}
      placeholder={marca}
      invalid={value.trim() !== '' && parseEsNumberStrict(value) === null}
      onInput={(e) => set(e.currentTarget.value)}
    />
  );

  /** El rango de las cantidades de unas barras de error. */
  const rangoPropio = (value: string, set: (v: string) => void): JSX.Element => (
    <Input
      size="sm"
      value={value}
      placeholder="D2:D7"
      invalid={value.trim() !== '' && rangoDeErrores(value) === null}
      onInput={(e) => set(e.currentTarget.value)}
    />
  );
  const barrasDeError = (
    clave: DocsKey,
    e: EdicionErrores,
    set: (v: EdicionErrores) => void,
  ): JSX.Element => (
    <>
      <div class={e.tipo !== '' && conCantidad(e.tipo) ? 'grid grid-cols-2 gap-1.5' : undefined}>
        {field(
          clave,
          <Select
            size="sm"
            value={e.tipo}
            onChange={(ev) =>
              // La cantidad de una no vale para otra.
              set({ ...e, tipo: ev.currentTarget.value as ChartErrors | '', cantidad: '' })
            }
          >
            <option value="">{t('chart.errors.none')}</option>
            {ERRORES.map((v) => (
              <option key={v} value={v}>
                {t(ERROR_KEY[v])}
              </option>
            ))}
          </Select>,
        )}
        {e.tipo !== '' &&
          conCantidad(e.tipo) &&
          field(
            'chart.errors.amount',
            numero(
              e.cantidad,
              (cantidad) => set({ ...e, cantidad }),
              String(errorPorDefecto(e.tipo)),
            ),
          )}
      </div>
      {e.tipo === 'custom' && (
        <div class="grid grid-cols-2 gap-1.5">
          {field(
            'chart.errors.plus',
            rangoPropio(e.mas, (mas) => set({ ...e, mas })),
          )}
          {field(
            'chart.errors.minus',
            rangoPropio(e.menos, (menos) => set({ ...e, menos })),
          )}
        </div>
      )}
    </>
  );

  return (
    <div class="flex flex-col gap-2 p-2" role="group" aria-label={t('chart.edit')}>
      {field(
        'chart.field.type',
        <Select
          size="sm"
          value={type}
          onChange={(e) => setType(e.currentTarget.value as ChartSpec['type'])}
        >
          {/* OJO: la variable del map NO se llama `t` — ensombrecería la `t` de traducción. */}
          {(spec.pivot ? PIVOT_CHART_TYPES : (Object.keys(TYPE_KEY) as ChartSpec['type'][])).map(
            (option) => (
              <option key={option} value={option}>
                {t(TYPE_KEY[option])}
              </option>
            ),
          )}
        </Select>,
      )}
      {field(
        'chart.field.title',
        <Input
          size="sm"
          value={title}
          placeholder={t('chart.defaultTitle', {
            type: t(TYPE_KEY[type]),
            range: spec.pivot ?? range,
          })}
          onInput={(e) => setTitle(e.currentTarget.value)}
        />,
      )}
      {spec.pivot ? (
        <p class="m-0 text-xs" style={{ color: MUTED }}>
          {t('chart.fromPivot', { name: spec.pivot })}
        </p>
      ) : (
        <>
          {field(
            'chart.field.range',
            <Input
              size="sm"
              value={range}
              invalid={!origen}
              onInput={(e) => setRange(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  e.preventDefault();
                  apply();
                }
              }}
            />,
          )}
          {check('chart.byRow', byRow, setByRow)}
        </>
      )}
      {AXIS_TYPES.has(type) && (
        <div class="grid grid-cols-2 gap-1.5">
          {field(
            'chart.xTitle',
            <Input size="sm" value={xTitle} onInput={(e) => setXTitle(e.currentTarget.value)} />,
          )}
          {field(
            'chart.yTitle',
            <Input size="sm" value={yTitle} onInput={(e) => setYTitle(e.currentTarget.value)} />,
          )}
        </div>
      )}
      {field(
        'chart.legend',
        <Select
          size="sm"
          value={legend}
          onChange={(e) => setLegend(e.currentTarget.value as ChartLegend)}
        >
          {LEGEND_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {t(o.labelKey)}
            </option>
          ))}
        </Select>,
      )}
      <div class="flex flex-col gap-1">
        {check('chart.labels', labels, setLabels)}
        {AXIS_TYPES.has(type) && check('chart.grid', grid, setGrid)}
        {STACKABLE_TYPES.has(type) && check('chart.stacked', stacked, setStacked)}
        {apilado && check('chart.percent', percent, setPercent)}
        {conLimites && check('chart.axis.log', log, setLog)}
      </div>
      {conLimites && (
        <div class="grid grid-cols-2 gap-1.5">
          {field('chart.axis.min', numero(min, setMin))}
          {field('chart.axis.max', numero(max, setMax))}
        </div>
      )}
      {conSecundario && (
        <>
          <div class="grid grid-cols-2 gap-1.5">
            {field('chart.axis2.min', numero(secMin, setSecMin))}
            {field('chart.axis2.max', numero(secMax, setSecMax))}
          </div>
          {check('chart.axis2.log', secLog, setSecLog)}
        </>
      )}
      {type === 'histogram' &&
        field(
          'chart.bins',
          <Input
            size="sm"
            type="number"
            min={1}
            max={MAX_INTERVALOS}
            value={bins}
            placeholder={t('chart.series.auto')}
            onInput={(e) => setBins(e.currentTarget.value)}
          />,
        )}
      {type === 'waterfall' && (
        <fieldset class="m-0 border-0 p-0">
          <legend class="text-2xs mb-0.5 p-0" style={{ color: MUTED }}>
            {t('chart.totals')}
          </legend>
          <div class="flex max-h-28 flex-col gap-0.5 overflow-y-auto">
            {categorias().map((name, i) => (
              <label
                key={i}
                class="text-text flex cursor-pointer items-center gap-1.5 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]"
              >
                <Checkbox
                  checked={totals.includes(i)}
                  onChange={() => toggle(totals, setTotals, i)}
                />
                <span class="min-w-0 truncate">{name || String(i + 1)}</span>
              </label>
            ))}
          </div>
        </fieldset>
      )}
      {conTendencia &&
        seriesNames.length > 1 &&
        field(
          'chart.analysis.series',
          <Select
            size="sm"
            value={String(para)}
            onChange={(e) => setElegida(Number(e.currentTarget.value))}
          >
            <option value={String(TODAS)}>{t('chart.analysis.all')}</option>
            {seriesNames.map((name, k) => (
              <option key={k} value={String(k)}>
                {name || String(k + 1)}
              </option>
            ))}
          </Select>,
        )}
      {conTendencia && (
        <div class={trend === 'avg' || trend === 'poly' ? 'grid grid-cols-2 gap-1.5' : undefined}>
          {field(
            'chart.trend',
            <Select
              size="sm"
              value={trend}
              onChange={(e) => cambiar({ trend: e.currentTarget.value as ChartTrend | '' })}
            >
              <option value="">{t('chart.trend.none')}</option>
              {TENDENCIAS.map((v) => (
                <option key={v} value={v}>
                  {t(TENDENCIA_KEY[v])}
                </option>
              ))}
            </Select>,
          )}
          {trend === 'avg' &&
            field(
              'chart.trend.period',
              <Input
                size="sm"
                type="number"
                min={2}
                max={99}
                value={periodo}
                onInput={(e) => cambiar({ periodo: e.currentTarget.value })}
              />,
            )}
          {trend === 'poly' &&
            field(
              'chart.trend.order',
              <Input
                size="sm"
                type="number"
                min={MIN_GRADO}
                max={MAX_GRADO}
                value={grado}
                onInput={(e) => cambiar({ grado: e.currentTarget.value })}
              />,
            )}
        </div>
      )}
      {conTendencia && trend !== '' && trend !== 'avg' && (
        <>
          <div class="grid grid-cols-2 gap-1.5">
            {field(
              'chart.trend.forward',
              numero(delante, (v) => cambiar({ delante: v }), '0'),
            )}
            {field(
              'chart.trend.backward',
              numero(atras, (v) => cambiar({ atras: v }), '0'),
            )}
          </div>
          {check('chart.trend.eq', ecuacion, (v) => cambiar({ ecuacion: v }))}
        </>
      )}
      {conTendencia && barrasDeError('chart.errors', errors, (e) => cambiar({ errors: e }))}
      {conErroresX && barrasDeError('chart.errorsX', errorsX, (e) => cambiar({ errorsX: e }))}
      {admiteHuecos(type) &&
        field(
          'chart.blanks',
          <Select
            size="sm"
            value={blanks}
            onChange={(e) => setBlanks(e.currentTarget.value as ChartBlanks | '')}
          >
            <option value="">{t('chart.blanks.zero')}</option>
            <option value="gap">{t('chart.blanks.gap')}</option>
            <option value="span">{t('chart.blanks.span')}</option>
          </Select>,
        )}
      {seriesNames.length > 0 && (
        <div>
          <div class="text-2xs mb-0.5 flex items-center justify-between" style={{ color: MUTED }}>
            <span>{t('chart.series')}</span>
            {showAxisSeries && (
              <span class="flex gap-2">
                {type === 'combo' && <span>{t('chart.series.line')}</span>}
                {!stacked && <span>{t('chart.series.secondaryAxis')}</span>}
              </span>
            )}
          </div>
          <div class="flex flex-col gap-0.5">
            {seriesNames.map((name, k) => (
              <div key={k} class="text-text flex items-center justify-between gap-2 text-xs">
                <span class="flex min-w-0 flex-1 items-center gap-1.5">
                  <select
                    class={`h-5 w-9 shrink-0 rounded-sm border border-[var(--sytue-border)] bg-transparent text-xs pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:w-11 ${FOCUS_RING}`}
                    style={{ color: seriesColor({ colors, type }, k) }}
                    aria-label={t('chart.series.color', { name })}
                    value={colors[k] ?? ''}
                    onChange={(e) => {
                      const next = colors.slice();
                      while (next.length <= k) next.push('');
                      next[k] = e.currentTarget.value;
                      setColors(next);
                    }}
                  >
                    <option value="" title={t('chart.series.auto')}>
                      ■
                    </option>
                    {SERIES_COLORS.map((c) => (
                      <option key={c} value={c} style={{ color: c }}>
                        ■
                      </option>
                    ))}
                  </select>
                  <span class="min-w-0 flex-1 truncate">{name}</span>
                </span>
                {showAxisSeries && (
                  <span class="flex items-center gap-2">
                    {type === 'combo' && (
                      <label class={DIANA_DE_MARCA}>
                        <Checkbox
                          class="accent-primary"
                          aria-label={t('chart.series.line.label', { name })}
                          checked={lineSeries.includes(k)}
                          onChange={() => toggle(lineSeries, setLineSeries, k)}
                        />
                      </label>
                    )}
                    {!stacked && (
                      <label class={DIANA_DE_MARCA}>
                        <Checkbox
                          class="accent-primary"
                          aria-label={t('chart.series.secondaryAxis.label', { name })}
                          checked={secondaryAxis.includes(k)}
                          onChange={() => toggle(secondaryAxis, setSecondaryAxis, k)}
                        />
                      </label>
                    )}
                  </span>
                )}
              </div>
            ))}
          </div>
        </div>
      )}
      <div class="flex gap-1.5">
        <button
          type="button"
          class={`border-border bg-surface text-text hover:bg-bg-subtle h-6 flex-1 rounded-sm border px-2 text-xs disabled:pointer-events-none disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)] ${FOCUS_RING}`}
          disabled={!vale}
          onClick={apply}
        >
          {t('action.apply')}
        </button>
        <button
          type="button"
          class={`border-border bg-surface text-text hover:bg-bg-subtle h-6 flex-1 rounded-sm border px-2 text-xs pointer-coarse:min-h-[max(44px,2.75rem)] ${FOCUS_RING}`}
          onClick={onCancel}
        >
          {t('action.cancel')}
        </button>
      </div>
    </div>
  );
}

export interface SheetChartProps {
  spec: ChartSpec;
  engine: Engine;
  /** Las hojas del libro y la que enseña el gráfico: los datos salen de esta o de otra
   *  (`spec.sheet`), con sus formatos y sus tablas dinámicas. */
  hojas: readonly SheetData[];
  activa: SheetData;
  /** Factor del zoom CSS de la rejilla (ctx.ui.zoom/100): corrige los deltas del puntero. */
  zoom: number;
  onMove: (x: number, y: number) => void;
  onRemove: () => void;
  /** Aplica un parche al ChartSpec (tipo/título/rango/series/tamaño); el lienzo lo sanea. */
  onEdit: (patch: ParcheGrafico) => void;
}

/** Paso del teclado al cambiar el tamaño con el asa enfocada. */
const RESIZE_STEP = 10;

const clampSize = (v: number): number =>
  Math.min(CHART_SIZE_MAX, Math.max(CHART_SIZE_MIN, Math.round(v)));

export function SheetChart({
  spec,
  engine,
  hojas,
  activa,
  zoom,
  onMove,
  onRemove,
  onEdit,
}: SheetChartProps): JSX.Element {
  const t = useT();
  /** Desplazamiento del arrastre en curso (transform de previsualización). */
  const [drag, setDrag] = useState<{ dx: number; dy: number } | null>(null);
  const dragRef = useRef<{ x0: number; y0: number; dx: number; dy: number } | null>(null);
  /** Tamaño provisional mientras se arrastra la esquina. */
  const [size, setSize] = useState<{ w: number; h: number } | null>(null);
  const sizeRef = useRef<{ x0: number; y0: number; w: number; h: number } | null>(null);
  const [editing, setEditing] = useState(false);

  const x = spec.x ?? 96;
  const y = spec.y ?? 48;

  const onPointerDown = (e: PointerEvent): void => {
    e.preventDefault(); // ni selección de texto ni foco robado a la rejilla
    dragRef.current = { x0: e.clientX, y0: e.clientY, dx: 0, dy: 0 };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };
  const onPointerMove = (e: PointerEvent): void => {
    const d = dragRef.current;
    if (!d) return;
    d.dx = (e.clientX - d.x0) / zoom;
    d.dy = (e.clientY - d.y0) / zoom;
    setDrag({ dx: d.dx, dy: d.dy });
  };
  const onPointerEnd = (commit: boolean): void => {
    const d = dragRef.current;
    dragRef.current = null;
    setDrag(null);
    if (commit && d && (d.dx !== 0 || d.dy !== 0)) {
      onMove(
        Math.min(CHART_POS_MAX, Math.max(0, Math.round(x + d.dx))),
        Math.min(CHART_POS_MAX, Math.max(0, Math.round(y + d.dy))),
      );
    }
  };

  const baseW = spec.w ?? DEFAULT_PLOT_W;
  const baseH = spec.h ?? DEFAULT_PLOT_H;
  const onResizeDown = (e: PointerEvent): void => {
    e.preventDefault();
    e.stopPropagation();
    sizeRef.current = { x0: e.clientX, y0: e.clientY, w: baseW, h: baseH };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };
  const onResizeMove = (e: PointerEvent): void => {
    const s = sizeRef.current;
    if (!s) return;
    setSize({
      w: clampSize(s.w + (e.clientX - s.x0) / zoom),
      h: clampSize(s.h + (e.clientY - s.y0) / zoom),
    });
  };
  const onResizeEnd = (commit: boolean): void => {
    sizeRef.current = null;
    const s = size;
    setSize(null);
    if (commit && s && (s.w !== baseW || s.h !== baseH)) onEdit({ w: s.w, h: s.h });
  };
  const onResizeKey = (e: KeyboardEvent): void => {
    const d: Record<string, [number, number]> = {
      ArrowRight: [RESIZE_STEP, 0],
      ArrowLeft: [-RESIZE_STEP, 0],
      ArrowDown: [0, RESIZE_STEP],
      ArrowUp: [0, -RESIZE_STEP],
    };
    const step = d[e.key];
    if (!step) return;
    e.preventDefault();
    onEdit({ w: clampSize(baseW + step[0]), h: clampSize(baseH + step[1]) });
  };

  const shown: ChartSpec = size ? { ...spec, w: size.w, h: size.h } : spec;
  // La hoja de los datos; sin ella (se borró), no hay rango que pintar.
  const de = spec.sheet === undefined ? activa : hojas.find((h) => h.name === spec.sheet);
  const formats = de?.formats;
  const pivots: readonly SheetPivot[] | undefined = de?.pivots;
  const get = (c: number, r: number): CellValue =>
    de ? engine.getValue(de.name, `${numToCol(c)}${r + 1}`) : '';
  const ver = (c: number, r: number): string =>
    verCelda(get(c, r), formats?.[`${numToCol(c)}${r + 1}`]);
  const sangria = (c: number, r: number): number =>
    de?.styles?.[`${numToCol(c)}${r + 1}`]?.indent ?? 0;
  const pv = spec.pivot === undefined ? undefined : pivots?.find((p) => p.name === spec.pivot);
  const view = chartView(
    de ? shown : { ...shown, range: '' },
    get,
    {
      otros: t('chart.other'),
      tendencia: (name) => t('chart.trend.of', { name }),
      sube: t('chart.up'),
      baja: t('chart.down'),
      total: t('chart.total'),
      acumulado: t('chart.cumulative'),
    },
    { ver, datos: pv ? pivotChartData(pv, get, ver, sangria) : null },
  );
  const categorias = (): string[] => {
    const rect = parseRangeRef(spec.range);
    if (!rect) return [];
    return extractChartData(rect, get, spec.byRow === true, false, ver).labels.slice(0, 100);
  };
  const typeLabel = t(TYPE_KEY[spec.type]);
  const origen = pv ? pv.name : sheetPrefix(spec.sheet) + spec.range;
  const title = spec.title ?? t('chart.defaultTitle', { type: typeLabel, range: origen });
  const withLegend = legendVisible(shown, view.legend.length);
  const legendEl = withLegend ? (
    <div
      class={
        shown.legend === 'right'
          ? 'border-border flex w-24 shrink-0 flex-col gap-0.5 border-l px-2 py-1'
          : `border-border flex flex-wrap gap-x-3 gap-y-0.5 px-2 py-1 ${shown.legend === 'top' ? 'border-b' : 'border-t'}`
      }
      style={{ color: MUTED }}
    >
      {view.legend.map((it, i) => (
        <span key={i} class="text-2xs inline-flex min-w-0 items-center gap-1">
          <span
            aria-hidden="true"
            class="h-2 w-2 shrink-0 rounded-[2px]"
            style={{ background: it.color }}
          />
          <span class="max-w-24 truncate">{it.name}</span>
        </span>
      ))}
    </div>
  ) : null;

  return (
    <section
      data-grafico
      class="sytue-papel border-border bg-surface absolute z-10 max-w-[calc(100vw-16px)] overflow-hidden rounded-lg border shadow-[var(--shadow-md)] select-none"
      style={{
        left: `${x}px`,
        top: `${y}px`,
        width: `${px((shown.w ?? DEFAULT_PLOT_W) + 2)}px`,
        transform: drag ? `translate(${drag.dx}px, ${drag.dy}px)` : undefined,
      }}
      aria-label={t('chart.card.label', { title })}
    >
      {/* Cabecera: asa de arrastre + editar + borrar. */}
      <div
        class="border-border flex h-7 cursor-move items-center gap-1.5 border-b px-2"
        style={{ touchAction: 'none', color: MUTED }}
        title={t('chart.drag')}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={() => onPointerEnd(true)}
        onPointerCancel={() => onPointerEnd(false)}
      >
        <EditorIcon name="chart" size="sm" />
        <span class="min-w-0 flex-1 truncate text-xs font-medium" style={{ color: INK }}>
          {title}
        </span>
        <button
          type="button"
          class={`hover:bg-bg-subtle inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-sm ${FOCUS_RING}`}
          aria-label={t('chart.edit')}
          title={t('chart.edit')}
          aria-pressed={editing}
          onPointerDown={(e) => e.stopPropagation()}
          onClick={() => setEditing((v) => !v)}
        >
          <EditorIcon name="settings" size="sm" />
        </button>
        <button
          type="button"
          class={`hover:bg-bg-subtle inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-sm ${FOCUS_RING}`}
          aria-label={t('chart.remove')}
          title={t('chart.remove')}
          onPointerDown={(e) => e.stopPropagation()}
          onClick={onRemove}
        >
          <EditorIcon name="close" size="sm" />
        </button>
      </div>

      {editing ? (
        <ChartEditor
          spec={spec}
          hojas={hojas.map((h) => h.name)}
          activa={activa.name}
          seriesNames={view.seriesNames}
          categorias={categorias}
          onApply={(patch) => {
            onEdit(patch);
            setEditing(false);
          }}
          onCancel={() => setEditing(false)}
        />
      ) : view.empty ? (
        <div class="grid h-28 place-items-center text-xs" style={{ color: MUTED }}>
          {t('chart.empty')}
        </div>
      ) : (
        <>
          {shown.legend === 'top' && legendEl}
          <div class={shown.legend === 'right' && withLegend ? 'flex' : undefined}>
            <div class="min-w-0 flex-1">
              <SceneSvg
                scene={view.scene}
                // Sin `.toLowerCase()`: en alemán los sustantivos van en mayúscula.
                label={t('chart.aria', { type: typeLabel, range: origen })}
              />
            </div>
            {shown.legend === 'right' && legendEl}
          </div>
          {(shown.legend ?? 'bottom') === 'bottom' && legendEl}
        </>
      )}
      {/* Asa de la esquina: arrastrar (o flechas con el foco) cambia el tamaño. */}
      {!editing && (
        <div
          role="slider"
          tabIndex={0}
          aria-label={t('chart.resize')}
          aria-valuenow={Math.round(shown.w ?? DEFAULT_PLOT_W)}
          aria-valuemin={CHART_SIZE_MIN}
          aria-valuemax={CHART_SIZE_MAX}
          aria-valuetext={`${Math.round(shown.w ?? DEFAULT_PLOT_W)} × ${Math.round(shown.h ?? DEFAULT_PLOT_H)}`}
          class={`absolute right-0.5 bottom-0.5 h-2.5 w-2.5 cursor-nwse-resize border-r-2 border-b-2 ${FOCUS_RING}`}
          style={{ touchAction: 'none', borderColor: AXIS_COLOR }}
          onPointerDown={onResizeDown}
          onPointerMove={onResizeMove}
          onPointerUp={() => onResizeEnd(true)}
          onPointerCancel={() => onResizeEnd(false)}
          onKeyDown={onResizeKey}
        />
      )}
    </section>
  );
}
