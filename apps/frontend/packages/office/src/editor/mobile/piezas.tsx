/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las piezas de la hoja inferior del teléfono: las usan `MobileInspectorSheet` y los
 * cuerpos que bajan con el editor de cada tipo (`HerramientasDeHoja`).
 */
import type { JSX } from 'preact';
import { cx } from '@sytue/ui';

// Su rótulo va en `line-clamp-2` y no en `truncate`: en media pantalla, «Insertar columna a la
// izquierda» y «…a la derecha» se cortaban las dos en «Insertar colum…».
export const TILE_BTN =
  'flex items-center gap-2.5 rounded-lg border border-border bg-bg-subtle ' +
  'min-h-[max(44px,2.75rem)] px-3 py-2 text-left text-sm font-medium text-text ' +
  'hover:bg-selected active:bg-selected transition-colors duration-150 ' +
  'motion-reduce:transition-none disabled:pointer-events-none disabled:opacity-40 sytue-focus-ring';

export function SectionLabel({ children }: { children: string }): JSX.Element {
  return <h3 class="sytue-overline text-text-subtle m-0 mb-1.5">{children}</h3>;
}

export function ToggleRow(props: {
  label: string;
  checked: boolean;
  disabled?: boolean;
  onToggle: () => void;
}): JSX.Element {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={props.checked}
      disabled={props.disabled}
      onMouseDown={(e) => e.preventDefault()}
      onClick={props.onToggle}
      class="hover:bg-bg-subtle sytue-focus-ring text-text flex min-h-[max(44px,2.75rem)] w-full items-center justify-between gap-3 rounded-lg px-2 text-left text-sm disabled:pointer-events-none disabled:opacity-40"
    >
      <span class="min-w-0 truncate font-medium">{props.label}</span>
      <span
        aria-hidden="true"
        class={cx(
          'inline-flex h-6 w-10 shrink-0 items-center rounded-full p-0.5 transition-colors motion-reduce:transition-none',
          props.checked ? 'bg-primary' : 'bg-border-strong',
        )}
      >
        <span
          class={cx(
            'bg-surface h-5 w-5 rounded-full shadow-[var(--shadow-xs)] transition-transform motion-reduce:transition-none',
            props.checked && 'translate-x-4',
          )}
        />
      </span>
    </button>
  );
}
