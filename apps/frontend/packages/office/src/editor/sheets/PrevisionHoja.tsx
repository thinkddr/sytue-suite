/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El cuadro de la hoja de previsión: de dónde salen las fechas y los valores, cuántos periodos
 * se prevén y con qué modelo. Dice qué falla de los datos mientras se escribe.
 */
import type { JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import { Checkbox, FieldGroup, Input, Select } from '@sytue/ui';
import type { DocsKey } from '../../i18n';
import { useT } from '../context';
import { Cuadro } from './CuadroHoja';
import type { Salidas } from './DialogosHoja';
import { parseEsNumberStrict } from './format';
import {
  MAX_PERIODOS_PREVISTOS,
  maxEstacion,
  periodosPorDefecto,
  type OrdenPrevision,
  type SeriePrevista,
} from './prevision';
import type { FalloPrevision } from './prevision-hoja';

/** Qué hacer con los valores de una misma fecha: el número es el de FORECAST.ETS. */
const REPETIDAS: readonly [number, DocsKey][] = [
  [1, 'query.agg.avg'],
  [7, 'query.agg.sum'],
  [2, 'query.agg.count'],
  [4, 'query.agg.max'],
  [6, 'query.agg.min'],
  [5, 'sheet.forecast.median'],
];

export interface DialogoPrevision {
  cmd: 'forecast';
  /** Los rangos que se proponen; '' si no se ha visto ninguno. */
  time: string;
  values: string;
  leer: (o: Pick<OrdenPrevision, 'time' | 'values' | 'agg'>) => SeriePrevista | FalloPrevision;
}

export function Prevision({ d, onClose, onHacer }: Salidas & { d: DialogoPrevision }): JSX.Element {
  const t = useT();
  const id = useId();
  const [time, setTime] = useState(d.time);
  const [values, setValues] = useState(d.values);
  const [periodos, setPeriodos] = useState('');
  const [conLimites, setConLimites] = useState(true);
  const [confianza, setConfianza] = useState('95');
  const [estacion, setEstacion] = useState<'auto' | 'none' | 'manual'>('auto');
  const [cada, setCada] = useState('12');
  const [zeros, setZeros] = useState(false);
  const [agg, setAgg] = useState(1);
  const [bars, setBars] = useState(false);
  const [stats, setStats] = useState(false);

  const escritos = time.trim() !== '' && values.trim() !== '';
  const serie = escritos ? d.leer({ time, values, agg }) : null;
  const bien = serie !== null && typeof serie !== 'string' ? serie : null;
  const tope = bien ? maxEstacion(bien) : 0;
  const entero = (texto: string, lo: number, hi: number): number | null => {
    const n = parseEsNumberStrict(texto);
    return n !== null && Number.isInteger(n) && n >= lo && n <= hi ? n : null;
  };
  const nPeriodos = entero(periodos, 1, MAX_PERIODOS_PREVISTOS);
  const nCada = entero(cada, 2, tope);
  const nConfianza = parseEsNumberStrict(confianza);
  const malPeriodos = periodos.trim() !== '' && nPeriodos === null;
  const malCada = estacion === 'manual' && bien !== null && nCada === null;
  const malConfianza = conLimites && (nConfianza === null || nConfianza <= 0 || nConfianza >= 100);

  const errorDe = (cual: 'time' | 'values'): string | undefined => {
    if (serie === 'range') return cual === 'values' ? t('sheet.consolidate.bad') : undefined;
    if (serie !== cual) return undefined;
    return t(cual === 'time' ? 'sheet.forecast.badTime' : 'sheet.forecast.badValues');
  };
  const orden = (): OrdenPrevision => ({
    time: time.trim(),
    values: values.trim(),
    ...(nPeriodos !== null && { periods: nPeriodos }),
    ...(conLimites && nConfianza !== null && { confidence: nConfianza / 100 }),
    ...(estacion === 'none' && { season: 0 }),
    ...(estacion === 'manual' && nCada !== null && { season: nCada }),
    ...(zeros && { zeros }),
    ...(agg !== 1 && { agg }),
    ...(bars && { bars }),
    ...(stats && { stats }),
  });

  const campo = (
    clave: DocsKey,
    valor: string,
    poner: (v: string) => void,
    extra: { error?: string | undefined; mal?: boolean; numero?: boolean; ph?: string } = {},
  ): JSX.Element => (
    <FieldGroup
      label={t(clave)}
      htmlFor={`${id}-${clave}`}
      {...(extra.error ? { error: extra.error } : {})}
    >
      <Input
        id={`${id}-${clave}`}
        value={valor}
        {...(extra.numero ? { inputMode: 'decimal' as const } : {})}
        {...(extra.ph ? { placeholder: extra.ph } : {})}
        invalid={extra.error !== undefined || extra.mal === true}
        onInput={(e) => poner(e.currentTarget.value)}
      />
    </FieldGroup>
  );
  const lista = <T extends string>(
    clave: DocsKey,
    valor: T,
    poner: (v: T) => void,
    opciones: readonly (readonly [T, DocsKey])[],
  ): JSX.Element => (
    <FieldGroup label={t(clave)} htmlFor={`${id}-${clave}`}>
      <Select
        id={`${id}-${clave}`}
        value={valor}
        onChange={(e) => poner(e.currentTarget.value as T)}
      >
        {opciones.map(([v, k]) => (
          <option key={v} value={v}>
            {t(k)}
          </option>
        ))}
      </Select>
    </FieldGroup>
  );

  return (
    <Cuadro
      titulo={t('sheet.forecast')}
      size="md"
      apagado={!bien || malPeriodos || malCada || malConfianza}
      onClose={onClose}
      onAceptar={() => onHacer('forecast', JSON.stringify(orden()))}
    >
      <div class="grid gap-3 sm:grid-cols-2">
        {campo('sheet.forecast.time', time, setTime, { error: errorDe('time') })}
        {campo('sheet.forecast.values', values, setValues, { error: errorDe('values') })}
        {campo('sheet.forecast.periods', periodos, setPeriodos, {
          mal: malPeriodos,
          numero: true,
          ...(bien && { ph: String(periodosPorDefecto(bien.xs.length)) }),
        })}
        {lista('chart.field.type', bars ? 'bar' : 'line', (v) => setBars(v === 'bar'), [
          ['line', 'chart.type.line'],
          ['bar', 'chart.type.bar'],
        ])}
        {lista('sheet.forecast.season', estacion, setEstacion, [
          ['auto', 'sheet.forecast.season.auto'],
          ['none', 'sheet.forecast.season.none'],
          ['manual', 'sheet.forecast.season.manual'],
        ])}
        {estacion === 'manual' &&
          campo('sheet.forecast.season.every', cada, setCada, {
            numero: true,
            error: malCada ? t('sheet.forecast.badSeason', { n: tope }) : undefined,
          })}
        {lista('sheet.forecast.missing', zeros ? 'zero' : 'fill', (v) => setZeros(v === 'zero'), [
          ['fill', 'sheet.forecast.missing.fill'],
          ['zero', 'sheet.forecast.missing.zero'],
        ])}
        {lista(
          'sheet.forecast.repeated',
          String(agg),
          (v) => setAgg(Number(v)),
          REPETIDAS.map(([n, k]) => [String(n), k] as const),
        )}
        {conLimites &&
          campo('sheet.forecast.confidence', confianza, setConfianza, {
            mal: malConfianza,
            numero: true,
          })}
      </div>
      <div class="flex flex-col gap-1.5">
        <Checkbox
          label={t('sheet.forecast.bounds')}
          checked={conLimites}
          onChange={(e) => setConLimites(e.currentTarget.checked)}
        />
        <Checkbox
          label={t('sheet.forecast.stats')}
          checked={stats}
          onChange={(e) => setStats(e.currentTarget.checked)}
        />
      </div>
    </Cuadro>
  );
}
