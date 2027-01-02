/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel «Datos» del editor: las tablas de la base y sus campos. Marcar un campo lo pone
 * en el objeto elegido, en el sitio que le toca; sin ninguno elegido, crea uno. También se
 * arrastra hasta un sitio concreto o hasta el lienzo, que es el atajo de quien usa ratón.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Checkbox, Icon, Input, cx, type IconName } from '@sytue/ui';
import { contiene } from '@sytue/i18n';
import type { BasesField, BasesTable, BasesVisual } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { efectivo } from '../lib/formulas.js';
import { TIPO_CAMPO } from './Lienzo.js';
import { camposUsados } from './modelo.js';

const ICONO: Partial<Record<BasesField['kind'], IconName>> = {
  number: 'chart',
  date: 'calendar',
  checkbox: 'check',
  select: 'tag',
  multiselect: 'tag',
  link: 'link',
  attachment: 'clip',
};

export function PanelCampos(p: {
  t: T;
  tablas: readonly BasesTable[];
  elegido: BasesVisual | null;
  onAlternar: (campo: BasesField) => void;
}): JSX.Element {
  const { t, tablas, elegido } = p;
  const [busca, setBusca] = useState('');
  const [plegadas, setPlegadas] = useState<ReadonlySet<string>>(new Set());
  const usados = elegido ? camposUsados(elegido) : new Set<string>();
  const q = busca.trim();
  return (
    <section class="flex min-h-0 flex-1 flex-col gap-2 p-3" aria-label={t('report.fields')}>
      <h2 class="text-text text-sm font-semibold">{t('report.fields')}</h2>
      <Input
        type="search"
        size="sm"
        aria-label={t('record.search', { name: t('report.fields') })}
        placeholder={t('record.search', { name: t('report.fields') })}
        value={busca}
        onInput={(e) => setBusca(e.currentTarget.value)}
      />
      <div class="min-h-0 flex-1 overflow-y-auto">
        {tablas.map((tabla) => {
          const campos = tabla.fields.filter(
            (c) => !q || contiene(c.name, q) || contiene(tabla.name, q),
          );
          if (q && campos.length === 0) return null;
          const abierta = q !== '' || !plegadas.has(tabla.id);
          return (
            <div key={tabla.id}>
              <button
                type="button"
                class="text-text hover:bg-bg-subtle flex w-full items-center gap-1.5 rounded-sm py-1 text-start text-sm font-medium"
                aria-expanded={abierta}
                onClick={() =>
                  setPlegadas((s) => {
                    const n = new Set(s);
                    if (!n.delete(tabla.id)) n.add(tabla.id);
                    return n;
                  })
                }
              >
                <Icon name={abierta ? 'chevronDown' : 'chevronRight'} size={14} />
                <Icon name={tabla.feed ? 'database' : 'table'} size={14} />
                <span class="min-w-0 truncate">{tabla.name}</span>
              </button>
              {abierta ? (
                <ul class="flex flex-col gap-0.5 py-0.5 ps-5">
                  {campos.map((c) => (
                    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- arrastrar es el atajo del ratón; la casilla hace lo mismo
                    <li
                      key={c.id}
                      class="hover:bg-bg-subtle flex min-h-[24px] min-w-0 cursor-grab items-center gap-1.5 rounded-sm"
                      draggable
                      onDragStart={(e) => {
                        e.dataTransfer?.setData(TIPO_CAMPO, c.id);
                        if (e.dataTransfer) e.dataTransfer.effectAllowed = 'copy';
                      }}
                    >
                      <Checkbox
                        label={c.name}
                        class="min-h-[24px] min-w-0 flex-1"
                        checked={usados.has(c.id)}
                        onChange={() => p.onAlternar(c)}
                      />
                      <span
                        class={cx('text-text-muted ms-auto shrink-0 pe-1')}
                        title={t(`field.kind.${c.kind}`)}
                      >
                        <Icon name={ICONO[efectivo(c).kind] ?? 'text'} size={12} />
                      </span>
                    </li>
                  ))}
                </ul>
              ) : null}
            </div>
          );
        })}
      </div>
    </section>
  );
}
