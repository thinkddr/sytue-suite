/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El `Dropdown` de los «…» de la app: elegir algo lo cierra. El común, con hijos sueltos,
 * solo se cierra con Escape o pulsando fuera, y se quedaba abierto detrás del diálogo que
 * abría o encima de lo que acababa de cambiar.
 */
import type { JSX } from 'preact';
import { Dropdown, type DropdownProps } from '@sytue/ui';

export function MenuDeAcciones({ children, ...menu }: DropdownProps): JSX.Element {
  return (
    <Dropdown {...menu}>
      {(cerrar) => (
        <div
          role="presentation"
          class="contents"
          onClick={(e) => {
            if (!(e.target as Element).closest('[role="menuitem"]')) return;
            // El foco, al disparador antes de que el menú se vaya con él: un diálogo lo
            // devuelve a donde estaba al abrirse.
            document
              .querySelector<HTMLElement>('[aria-haspopup="menu"][aria-expanded="true"]')
              ?.focus({ preventScroll: true });
            cerrar();
          }}
        >
          {typeof children === 'function' ? children(cerrar) : children}
        </div>
      )}
    </Dropdown>
  );
}
