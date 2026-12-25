/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las líneas que cambian entre dos textos de una nota (client/diferencias.ts), en el
 * historial de versiones y en un conflicto. Cada una con su signo, su color y su nombre
 * para quien no los ve: nunca solo el color.
 */
import type { JSX } from 'preact';
import { useMemo } from 'preact/hooks';
import { cx } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { cambiosEntre } from '../client/diferencias.js';

interface Texto {
  title: string;
  content: string;
}

export function Cambios({ t, antes, ahora }: { t: T; antes: Texto; ahora: Texto }): JSX.Element {
  // Por sus textos: quien lo pinta hace el objeto de nuevo en cada pasada.
  const { title: tituloAntes, content: textoAntes } = antes;
  const { title, content } = ahora;
  const lineas = useMemo(
    () => cambiosEntre({ title: tituloAntes, content: textoAntes }, { title, content }),
    [tituloAntes, textoAntes, title, content],
  );
  if (lineas.length === 0) return <p class="text-text-muted text-sm">{t('versions.noChanges')}</p>;
  return (
    <ul class="grid text-sm">
      {lineas.map((l, i) => (
        <li
          key={i}
          class={cx(
            'flex gap-2 rounded-sm px-1.5 py-0.5',
            l.t === '+' && 'bg-success-bg text-success-text',
            l.t === '-' && 'bg-danger-bg text-danger-text',
            (l.t === '=' || l.t === '…') && 'text-text-muted',
          )}
        >
          <span aria-hidden="true" class="w-3 shrink-0 text-center font-mono font-semibold">
            {l.t === '-' ? '−' : l.t === '+' ? '+' : ''}
          </span>
          {l.t === '+' || l.t === '-' ? (
            <span class="sr-only">{t(l.t === '+' ? 'versions.added' : 'versions.removed')}: </span>
          ) : null}
          {/* Parten, no se desplazan de lado: en el teléfono ocupan lo que el recuadro. */}
          <span class="min-w-0 flex-1 [overflow-wrap:anywhere] whitespace-pre-wrap">
            {l.t === '…' ? '⋯' : l.s}
          </span>
        </li>
      ))}
    </ul>
  );
}
