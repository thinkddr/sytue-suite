/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Alineación, tamaño y grosor del texto de un bloque. Vacío es «el del tema»: así un cambio de
 * tipografía del sitio llega también a los bloques que no se han tocado.
 */

import { useId } from 'preact/hooks';
import type { JSX } from 'preact';
import type { EstiloTexto } from '@sytue/pages-render';
import { Button, FieldGroup, Input, SegmentedControl, Select } from '@sytue/ui';
import { TACTIL, traductorDe, type ContextoEditor } from '../contexto';
import type { ParcheEstilo } from '../modelo/operaciones';

const ALINEAR = ['start', 'center', 'end', 'justify'] as const;
const PESOS = [400, 500, 600, 700, 800] as const;
/** Los del validador. */
const TAMANO = { min: 8, max: 160 };

interface ControlesTextoProps {
  ctx: Pick<ContextoEditor, 'locale'>;
  /** El que se ve en el punto de corte activo. */
  texto: EstiloTexto | undefined;
  conAlineacion: boolean;
  onCambiar: (parche: ParcheEstilo['text'], tecleo?: boolean) => void;
}

export function ControlesTexto({
  ctx,
  texto,
  conAlineacion,
  onCambiar,
}: ControlesTextoProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const id = useId();
  return (
    <div class="flex flex-col gap-2">
      {conAlineacion ? (
        <div class="flex flex-col gap-1">
          <div class="flex items-center justify-between">
            <span class="text-text-muted text-xs">{t('editor.text.align')}</span>
            {texto?.align ? (
              <Button size="sm" variant="ghost" onClick={() => onCambiar({ align: undefined })}>
                {t('editor.text.from_theme')}
              </Button>
            ) : null}
          </div>
          <SegmentedControl
            aria-label={t('editor.text.align')}
            rejilla={2}
            opciones={ALINEAR.map((a) => ({ valor: a, rotulo: t(`editor.text.align.${a}`) }))}
            valor={texto?.align ?? 'start'}
            onChange={(align) => onCambiar({ align })}
          />
        </div>
      ) : null}
      <div class="grid grid-cols-2 gap-2">
        <FieldGroup label={t('editor.text.size')} htmlFor={`${id}-tamano`}>
          <Input
            id={`${id}-tamano`}
            type="number"
            size="sm"
            class={`w-full ${TACTIL}`}
            min={TAMANO.min}
            max={TAMANO.max}
            placeholder={t('editor.text.from_theme')}
            value={texto?.size ?? ''}
            onChange={(e) => {
              const n = Math.round(e.currentTarget.valueAsNumber);
              const size = Number.isFinite(n)
                ? Math.min(TAMANO.max, Math.max(TAMANO.min, n))
                : undefined;
              e.currentTarget.value = String(size ?? '');
              onCambiar({ size });
            }}
          />
        </FieldGroup>
        <FieldGroup label={t('editor.text.weight')} htmlFor={`${id}-peso`}>
          <Select
            id={`${id}-peso`}
            size="sm"
            class={`w-full ${TACTIL}`}
            value={String(texto?.weight ?? '')}
            onChange={(e) => {
              const v = e.currentTarget.value;
              onCambiar({ weight: v ? (Number(v) as (typeof PESOS)[number]) : undefined });
            }}
          >
            <option value="">{t('editor.text.from_theme')}</option>
            {PESOS.map((p) => (
              <option key={p} value={p}>
                {t(`editor.text.weight.${p}`)}
              </option>
            ))}
          </Select>
        </FieldGroup>
      </div>
    </div>
  );
}
