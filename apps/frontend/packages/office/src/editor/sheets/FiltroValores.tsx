/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los valores de una columna en el desplegable del autofiltro: buscar, marcarlos o
 * desmarcarlos todos —los que se ven, si se está buscando— y uno a uno. Marcado se ve;
 * desmarcado oculta sus filas.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { plegar } from '@sytue/i18n';
import { Checkbox, Input } from '@sytue/ui';
import { useT } from '../context';
import type { SlicerEntry } from './slicer';

/** Los que se pintan: una columna de miles tardaría en abrirse, y nadie la recorre a mano. */
const MAX_A_LA_VISTA = 500;

/** Con menos, se ven todos sin buscar. */
const PARA_BUSCAR = 8;

interface Props {
  entradas: readonly SlicerEntry[];
  /** Nombre accesible de la lista. */
  rotulo: string;
  onPoner: (valores: string[], oculto: boolean) => void;
}

const FILA =
  'text-text hover:bg-bg-subtle flex cursor-pointer items-center gap-2 px-2 py-0.5 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]';

export function FiltroValores({ entradas, rotulo, onPoner }: Props): JSX.Element {
  const t = useT();
  const [busca, setBusca] = useState('');
  const texto = (e: SlicerEntry): string => e.label ?? (e.value || t('slicer.blanks'));
  const q = plegar(busca.trim());
  const salen = q === '' ? entradas : entradas.filter((e) => plegar(texto(e)).includes(q));
  const ocultos = salen.filter((e) => e.hidden).length;
  return (
    <>
      {entradas.length > PARA_BUSCAR && (
        <div class="px-2 py-1">
          <Input
            size="sm"
            type="search"
            value={busca}
            placeholder={t('find.placeholder')}
            aria-label={t('find.placeholder')}
            onInput={(e) => setBusca(e.currentTarget.value)}
          />
        </div>
      )}
      <ul role="listbox" aria-label={rotulo}>
        {salen.length > 1 && (
          <li>
            <label class={FILA}>
              <Checkbox
                checked={ocultos === 0}
                indeterminate={ocultos > 0 && ocultos < salen.length}
                onChange={() =>
                  onPoner(
                    salen.map((e) => e.value),
                    ocultos === 0,
                  )
                }
              />
              <span class="min-w-0 flex-1 truncate">{t('sheet.filter.all')}</span>
            </label>
          </li>
        )}
        {salen.slice(0, MAX_A_LA_VISTA).map((e) => (
          <li key={e.value}>
            <label class={FILA}>
              <Checkbox checked={!e.hidden} onChange={() => onPoner([e.value], !e.hidden)} />
              <span class="min-w-0 flex-1 truncate">{texto(e)}</span>
            </label>
          </li>
        ))}
      </ul>
      {salen.length > MAX_A_LA_VISTA && (
        <p class="sytue-meta-dense w-0 min-w-full px-2 py-1">
          {t('sheet.filter.more', { count: MAX_A_LA_VISTA })}
        </p>
      )}
    </>
  );
}
