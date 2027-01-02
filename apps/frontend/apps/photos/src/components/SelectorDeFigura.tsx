/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las formas que se pueden dibujar, cada una con su dibujo. El dibujo lo escribe el núcleo
 * (`ACTUALIZAR_GLIFOS=1 go test ./apps/photos -run Selector`, en `apps/fyne`).
 */
import type { JSX } from 'preact';
import { cx } from '@sytue/ui';
import { FORMAS, type Forma } from '../editor/catalogo-formas.js';
import glifos from '../editor/glifos-de-formas.json';
import type { T } from '../i18n/index.js';

const TODAS = Object.keys(FORMAS) as Forma[];
/** Las que no encierran nada: se ve su línea. */
const SOLO_LINEA: readonly Forma[] = ['linea', 'espiral'];

export function SelectorDeFigura({
  t,
  elegida,
  alElegir,
}: {
  t: T;
  elegida: Forma | null;
  alElegir: (f: Forma) => void;
}): JSX.Element {
  return (
    <div
      role="group"
      aria-label={t('editor.shape')}
      class="grid grid-cols-[repeat(auto-fill,minmax(2.25rem,1fr))] gap-0.5 pointer-coarse:grid-cols-[repeat(auto-fill,minmax(max(44px,2.75rem),1fr))]"
    >
      {TODAS.map((f) => {
        const solo = SOLO_LINEA.includes(f);
        const nombre = t(FORMAS[f].rotulo);
        return (
          <button
            key={f}
            type="button"
            aria-label={nombre}
            title={nombre}
            aria-pressed={f === elegida}
            onClick={() => alElegir(f)}
            class={cx(
              'sytue-focus-ring grid aspect-square place-items-center rounded-sm transition-colors duration-150',
              f === elegida
                ? 'bg-selected text-text'
                : 'text-text-muted hover:bg-surface hover:text-text',
            )}
          >
            <svg
              aria-hidden="true"
              viewBox="-0.06 -0.06 1.12 1.12"
              class="size-5 overflow-visible"
              fill={solo ? 'none' : 'currentColor'}
              fill-rule="evenodd"
              {...(solo ? { stroke: 'currentColor', 'stroke-width': 0.08 } : {})}
            >
              <path d={glifos[f]} />
            </svg>
          </button>
        );
      })}
    </div>
  );
}
