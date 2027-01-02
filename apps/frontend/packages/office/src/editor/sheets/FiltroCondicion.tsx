/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Formulario «Filtrar por condición» del desplegable de una columna del autofiltro:
 * elige el operador y sus operandos (valor, rango, N, color) y devuelve una
 * `FilterCondition`. No filtra nada por sí mismo: la evalúa sheets/filtro.ts y la
 * guarda quien lo monta (el autofiltro compartido o una vista personal).
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, Input, Select } from '@sytue/ui';
import { useT } from '../context';
import type { FilterCondition, FilterOp } from '../types';
import type { ColorOrden } from './ordenar';
import { FILTER_OPS, operandCount, sanitizeFilterCond } from './filtro';
import { MuestrasDeColor } from './MuestrasDeColor';

interface Props {
  /** La condición que ya tiene la columna, si la tiene. */
  current?: FilterCondition | undefined;
  /** Los colores de relleno y de texto y los iconos que hay en la columna. */
  hay: Readonly<Record<ColorOrden, readonly string[]>>;
  /** `null` = quitar la condición. */
  onApply: (cond: FilterCondition | null) => void;
  onBack: () => void;
}

export function FiltroCondicion({ current, hay, onApply, onBack }: Props): JSX.Element {
  const t = useT();
  const [op, setOp] = useState<FilterOp>(current?.op ?? 'gt');
  const [a, setA] = useState(current?.a ?? '');
  const [b, setB] = useState(current?.b ?? '');
  const [n, setN] = useState(String(current?.n ?? 10));
  const [percent, setPercent] = useState(current?.percent === true);
  const [color, setColor] = useState(current?.color ?? current?.icon ?? '');

  const draft: Record<string, unknown> = { op, a, b, n: Number(n), percent, color, icon: color };
  const cond = sanitizeFilterCond(draft);
  const k = operandCount(op);
  const onKey = (e: KeyboardEvent): void => {
    if (e.key === 'Enter' && cond) onApply(cond);
  };

  return (
    <div class="flex w-64 flex-col gap-1.5 px-2 py-1.5">
      <div class="sytue-overline text-text-subtle">{t('filtro.byCondition')}</div>
      <Select
        size="sm"
        value={op}
        aria-label={t('filtro.byCondition')}
        onChange={(e) => {
          const next = e.currentTarget.value as FilterOp;
          setOp(next);
          setColor('');
        }}
      >
        {FILTER_OPS.map((o) => (
          <option key={o} value={o}>
            {t(`filtro.op.${o}`)}
          </option>
        ))}
      </Select>
      {k >= 1 && (
        <Input
          size="sm"
          value={a}
          aria-label={t('common.value')}
          placeholder={t('common.value')}
          onInput={(e) => setA(e.currentTarget.value)}
          onKeyDown={onKey}
        />
      )}
      {k === 2 && (
        <div class="flex items-center gap-1.5">
          <span class="text-text-muted text-xs">{t('filtro.and')}</span>
          <Input
            size="sm"
            value={b}
            aria-label={t('common.value')}
            placeholder={t('common.value')}
            onInput={(e) => setB(e.currentTarget.value)}
            onKeyDown={onKey}
          />
        </div>
      )}
      {(op === 'top' || op === 'bottom') && (
        <div class="flex items-center gap-1.5">
          <Input
            size="sm"
            type="number"
            min={1}
            value={n}
            aria-label={t('filtro.count')}
            onInput={(e) => setN(e.currentTarget.value)}
            onKeyDown={onKey}
          />
          <Select
            size="sm"
            value={percent ? 'p' : 'n'}
            aria-label={t('filtro.count')}
            onChange={(e) => setPercent(e.currentTarget.value === 'p')}
          >
            <option value="n">{t('filtro.count')}</option>
            <option value="p">{t('filtro.percent')}</option>
          </Select>
        </div>
      )}
      {(op === 'fill' || op === 'fontColor' || op === 'icon') && (
        <MuestrasDeColor
          colores={hay[op === 'fontColor' ? 'color' : op]}
          actual={color}
          rotulo={t(op === 'icon' ? 'filtro.icon' : 'filtro.color')}
          alElegir={setColor}
        />
      )}
      <div class="flex gap-1.5 pt-0.5">
        <Button
          variant="secondary"
          size="xs"
          class="flex-1"
          disabled={!cond}
          onClick={() => cond && onApply(cond)}
        >
          {t('action.apply')}
        </Button>
        {current && (
          <Button variant="ghost" size="xs" onClick={() => onApply(null)}>
            {t('filtro.clear')}
          </Button>
        )}
        <Button variant="ghost" size="xs" onClick={onBack}>
          {t('filtro.back')}
        </Button>
      </div>
    </div>
  );
}
