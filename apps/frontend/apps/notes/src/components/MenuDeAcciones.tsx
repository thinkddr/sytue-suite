/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El `Dropdown` de los «…» de la app: elegir algo lo cierra y devuelve el foco al
 * disparador (`cierraAlElegir` del `Dropdown` compartido).
 */
import type { JSX } from 'preact';
import { Dropdown, type DropdownProps } from '@sytue/ui';

export function MenuDeAcciones({ children, ...menu }: DropdownProps): JSX.Element {
  return (
    <Dropdown cierraAlElegir {...menu}>
      {children}
    </Dropdown>
  );
}
